package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/bus"
	"github.com/jackc/pgx/v5"
)

type InboxWriter struct {
	conn *pgx.Conn
}

func NewInboxWriter(conn *pgx.Conn) *InboxWriter {
	return &InboxWriter{
		conn: conn,
	}
}

func (w *InboxWriter) WriteMessage(ctx context.Context, messageID string, aggregateID string, eventType string, payload []byte) error {
	tx, err := w.conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO payment_inbox (message_id, aggregate_id, event_type, payload, created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (message_id) DO NOTHING`,
		messageID,
		aggregateID,
		eventType,
		payload,
		time.Now().UTC(),
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

type OrderCreatedMessage struct {
	OrderID     string `json:"OrderID"`
	UserID      string `json:"UserID"`
	Amount      int64  `json:"Amount"`
	Description string `json:"Description"`
}

type RabbitConsumer struct {
	bus    *bus.RabbitBus
	writer *InboxWriter
}

func NewRabbitConsumer(bus *bus.RabbitBus, writer *InboxWriter) *RabbitConsumer {
	return &RabbitConsumer{
		bus:    bus,
		writer: writer,
	}
}

func (c *RabbitConsumer) Run(ctx context.Context) error {
	deliveries, err := c.bus.ConsumeOrderCreated(ctx, "payments-consumer")
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case d, ok := <-deliveries:
			if !ok {
				return nil
			}

			var msg OrderCreatedMessage
			if err := json.Unmarshal(d.Body, &msg); err != nil {
				d.Nack(false, false)
				continue
			}

			aggregateID := msg.OrderID
			messageID := d.MessageId
			if messageID == "" {
				messageID = fmt.Sprintf("%d-%d", time.Now().UnixNano(), d.DeliveryTag)
			}

			err := c.writer.WriteMessage(ctx, messageID, aggregateID, d.Type, d.Body)
			if err != nil {
				d.Nack(false, true)
				continue
			}

			d.Ack(false)
		}
	}
}
