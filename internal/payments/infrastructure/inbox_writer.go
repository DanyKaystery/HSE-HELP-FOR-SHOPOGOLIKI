package infrastructure

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type PaymentsInboxWriter struct {
	conn *pgx.Conn
}

func NewPaymentsInboxWriter(conn *pgx.Conn) *PaymentsInboxWriter {
	return &PaymentsInboxWriter{conn: conn}
}

func (w *PaymentsInboxWriter) WriteMessage(ctx context.Context, messageID string, aggregateID string, eventType string, payload []byte) error {
	tx, err := w.conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
INSERT INTO payment_inbox (message_id, aggregate_id, event_type, payload, created_at)
VALUES ($1,$2,$3,$4,$5)
ON CONFLICT (message_id) DO NOTHING
`, messageID, aggregateID, eventType, payload, time.Now().UTC())
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
