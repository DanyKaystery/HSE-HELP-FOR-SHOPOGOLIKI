package infrastructure

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

type OrdersInboxProcessor struct {
	conn      *pgx.Conn
	hub       *WebSocketHub
	interval  time.Duration
	batchSize int
}

type ordersInboxRecord struct {
	ID          int64
	MessageID   string
	AggregateID string
	EventType   string
	Payload     []byte
	CreatedAt   time.Time
	ProcessedAt *time.Time
}

type paymentProcessedPayload struct {
	OrderID string `json:"OrderID"`
	Status  string `json:"Status"`
}

type orderStatusChangedMsg struct {
	Type    string `json:"type"`
	OrderID string `json:"orderId"`
	Status  string `json:"status"`
}

func NewOrdersInboxProcessor(conn *pgx.Conn, hub *WebSocketHub, interval time.Duration, batchSize int) *OrdersInboxProcessor {
	return &OrdersInboxProcessor{conn: conn, hub: hub, interval: interval, batchSize: batchSize}
}

func (p *OrdersInboxProcessor) Run(ctx context.Context) error {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := p.processBatch(ctx); err != nil {
				return err
			}
		}
	}
}

func (p *OrdersInboxProcessor) processBatch(ctx context.Context) error {
	tx, err := p.conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
SELECT id, message_id, aggregate_id, event_type, payload, created_at, processed_at
FROM order_inbox
WHERE processed_at IS NULL
ORDER BY id
FOR UPDATE SKIP LOCKED
LIMIT $1
`, p.batchSize)
	if err != nil {
		return err
	}
	defer rows.Close()

	var records []ordersInboxRecord
	for rows.Next() {
		var r ordersInboxRecord
		if err := rows.Scan(&r.ID, &r.MessageID, &r.AggregateID, &r.EventType, &r.Payload, &r.CreatedAt, &r.ProcessedAt); err != nil {
			return err
		}
		records = append(records, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	var notifs [][]byte
	for _, r := range records {
		msg, err := p.handle(ctx, tx, r)
		if err != nil {
			return err
		}
		if msg != nil {
			notifs = append(notifs, msg)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	if p.hub != nil {
		for _, m := range notifs {
			p.hub.Broadcast(m)
		}
	}
	return nil
}

func (p *OrdersInboxProcessor) handle(ctx context.Context, tx pgx.Tx, r ordersInboxRecord) ([]byte, error) {
	if r.EventType != "payment.processed" {
		return nil, p.markProcessed(ctx, tx, r.ID)
	}

	var pp paymentProcessedPayload
	if err := json.Unmarshal(r.Payload, &pp); err != nil {
		return nil, p.markProcessed(ctx, tx, r.ID)
	}

	orderID := pp.OrderID
	if orderID == "" {
		orderID = r.AggregateID
	}
	if orderID == "" {
		return nil, p.markProcessed(ctx, tx, r.ID)
	}

	status := pp.Status
	if status != "FINISHED" && status != "CANCELLED" {
		return nil, p.markProcessed(ctx, tx, r.ID)
	}

	updatedAt := time.Now().UTC()
	res, err := tx.Exec(ctx, `
UPDATE orders SET status = $1, updated_at = $2
WHERE id = $3 AND status IN ('NEW','PROCESSING')
`, status, updatedAt, orderID)
	if err != nil {
		return nil, err
	}

	if err := p.markProcessed(ctx, tx, r.ID); err != nil {
		return nil, err
	}

	if res.RowsAffected() == 0 {
		return nil, nil
	}

	msg, err := json.Marshal(orderStatusChangedMsg{
		Type:    "order.status_changed",
		OrderID: orderID,
		Status:  status,
	})
	if err != nil {
		return nil, nil
	}
	return msg, nil
}

func (p *OrdersInboxProcessor) markProcessed(ctx context.Context, tx pgx.Tx, id int64) error {
	now := time.Now().UTC()
	_, err := tx.Exec(ctx, `
UPDATE order_inbox SET processed_at = $1 WHERE id = $2 AND processed_at IS NULL
`, now, id)
	return err
}
