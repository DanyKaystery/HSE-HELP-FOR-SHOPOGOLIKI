package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/bus"
)

type orderCreatedPayload struct {
	OrderID      string `json:"OrderID"`
	UserID       string `json:"UserID"`
	Amount       int64  `json:"Amount"`
	Description  string `json:"Description"`
}

type PaymentsOrdersConsumer struct {
	bus    *bus.RabbitBus
	writer *PaymentsInboxWriter
}

func NewPaymentsOrdersConsumer(bus *bus.RabbitBus, writer *PaymentsInboxWriter) *PaymentsOrdersConsumer {
	return &PaymentsOrdersConsumer{bus: bus, writer: writer}
}

func (c *PaymentsOrdersConsumer) Run(ctx context.Context) error {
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

			var payload orderCreatedPayload
			if err := json.Unmarshal(d.Body, &payload); err != nil || payload.OrderID == "" {
				_ = d.Nack(false, false)
				continue
			}

			messageID := d.MessageId
			if messageID == "" {
				messageID = fmt.Sprintf("%d-%d", time.Now().UnixNano(), d.DeliveryTag)
			}

			if err := c.writer.WriteMessage(ctx, messageID, payload.OrderID, d.Type, d.Body); err != nil {
				_ = d.Nack(false, true)
				continue
			}

			_ = d.Ack(false)
		}
	}
}
