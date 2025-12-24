package infrastructure

import (
	"context"
	"fmt"
	"time"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/bus"
	"github.com/jackc/pgx/v5"
)

type OrdersOutboxPoller struct {
	conn      *pgx.Conn
	bus       *bus.RabbitBus
	interval  time.Duration
	batchSize int
}

type ordersOutboxRecord struct {
	ID          int64
	AggregateID string
	EventType   string
	Payload     []byte
	CreatedAt   time.Time
	ProcessedAt *time.Time
}

func NewOrdersOutboxPoller(conn *pgx.Conn, bus *bus.RabbitBus, interval time.Duration, batchSize int) *OrdersOutboxPoller {
	return &OrdersOutboxPoller{conn: conn, bus: bus, interval: interval, batchSize: batchSize}
}

func (p *OrdersOutboxPoller) Run(ctx context.Context) error {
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

func (p *OrdersOutboxPoller) processBatch(ctx context.Context) error {
	tx, err := p.conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
SELECT id, aggregate_id, event_type, payload, created_at, processed_at
FROM order_outbox
WHERE processed_at IS NULL
ORDER BY id
FOR UPDATE SKIP LOCKED
LIMIT $1
`, p.batchSize)
	if err != nil {
		return err
	}
	defer rows.Close()

	var records []ordersOutboxRecord
	for rows.Next() {
		var r ordersOutboxRecord
		if err := rows.Scan(&r.ID, &r.AggregateID, &r.EventType, &r.Payload, &r.CreatedAt, &r.ProcessedAt); err != nil {
			return err
		}
		records = append(records, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, r := range records {
		msgID := fmt.Sprintf("%d", r.ID)
		if err := p.bus.PublishOrderCreatedWithID(ctx, msgID, r.Payload); err != nil {
			return err
		}

		now := time.Now().UTC()
		if _, err := tx.Exec(ctx, `
UPDATE order_outbox SET processed_at = $1 WHERE id = $2 AND processed_at IS NULL
`, now, r.ID); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}
