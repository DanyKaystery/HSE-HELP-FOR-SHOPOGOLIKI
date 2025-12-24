package infrastructure

import (
	"context"
	"encoding/json"
	"time"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/payments/domain"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/models"
	"github.com/jackc/pgx/v5"
)

type InboxProcessor struct {
	conn      *pgx.Conn
	repo      *PaymentRepositoryPostgres
	interval  time.Duration
	batchSize int
}

func NewInboxProcessor(conn *pgx.Conn, repo *PaymentRepositoryPostgres, interval time.Duration, batchSize int) *InboxProcessor {
	return &InboxProcessor{conn: conn, repo: repo, interval: interval, batchSize: batchSize}
}

type paymentInboxRecord struct {
	ID          int64
	MessageID   string
	AggregateID string
	EventType   string
	Payload     []byte
	CreatedAt   time.Time
	ProcessedAt *time.Time
}

type OrderCreatedPayload struct {
	OrderID     string `json:"OrderID"`
	UserID      string `json:"UserID"`
	Amount      int64  `json:"Amount"`
	Description string `json:"Description"`
}

func (p *InboxProcessor) Run(ctx context.Context) error {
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

func (p *InboxProcessor) processBatch(ctx context.Context) error {
	tx, err := p.conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
SELECT id, message_id, aggregate_id, event_type, payload, created_at, processed_at
FROM payment_inbox
WHERE processed_at IS NULL
ORDER BY id
FOR UPDATE SKIP LOCKED
LIMIT $1
`, p.batchSize)
	if err != nil {
		return err
	}
	defer rows.Close()

	var records []paymentInboxRecord
	for rows.Next() {
		var r paymentInboxRecord
		if err := rows.Scan(&r.ID, &r.MessageID, &r.AggregateID, &r.EventType, &r.Payload, &r.CreatedAt, &r.ProcessedAt); err != nil {
			return err
		}
		records = append(records, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, r := range records {
		if err := p.handleRecord(ctx, tx, r); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (p *InboxProcessor) handleRecord(ctx context.Context, tx pgx.Tx, r paymentInboxRecord) error {
	if r.EventType != "order.created" {
		return p.markProcessed(ctx, tx, r.ID)
	}

	var payload OrderCreatedPayload
	if err := json.Unmarshal(r.Payload, &payload); err != nil {
		return p.markProcessed(ctx, tx, r.ID)
	}

	if payload.OrderID == "" || payload.UserID == "" {
		return p.markProcessed(ctx, tx, r.ID)
	}

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM payments WHERE orderid = $1)`, payload.OrderID).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return p.markProcessed(ctx, tx, r.ID)
	}

	amount, err := domain.NewMoneyAmount(payload.Amount)
	if err != nil {
		return p.markProcessed(ctx, tx, r.ID)
	}
	desc, err := domain.NewPaymentDescription(payload.Description)
	if err != nil {
		return p.markProcessed(ctx, tx, r.ID)
	}

	userID := models.NewUserID(payload.UserID)
	orderID := models.NewOrderID(payload.OrderID)

	now := time.Now().UTC()

	_, err = tx.Exec(ctx, `
INSERT INTO accounts (userid, balance, created_at, updated_at)
VALUES ($1, 0, $2, $2)
ON CONFLICT (userid) DO NOTHING
`, payload.UserID, now)
	if err != nil {
		return err
	}

	res, err := tx.Exec(ctx, `
UPDATE accounts
SET balance = balance - $1,
	updated_at = $2
WHERE userid = $3 AND balance >= $1
`, payload.Amount, now, payload.UserID)
	if err != nil {
		return err
	}

	payment, err := domain.NewPayment(orderID, userID, amount, desc)
	if err != nil {
		return err
	}

	if err := payment.StartProcessing(); err != nil {
		return err
	}

	if res.RowsAffected() == 1 {
		if err := payment.Finish(); err != nil {
			return err
		}
	} else {
		if err := payment.Cancel(); err != nil {
			return err
		}
	}

	if err := p.repo.SaveTx(ctx, tx, payment); err != nil {
		return err
	}

	payment.ClearEvents()
	return p.markProcessed(ctx, tx, r.ID)
}

func (p *InboxProcessor) markProcessed(ctx context.Context, tx pgx.Tx, id int64) error {
	now := time.Now().UTC()
	_, err := tx.Exec(ctx, `
UPDATE payment_inbox
SET processed_at = $1
WHERE id = $2 AND processed_at IS NULL
`, now, id)
	return err
}
