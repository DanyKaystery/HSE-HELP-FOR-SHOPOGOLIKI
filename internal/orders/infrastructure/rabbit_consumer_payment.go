package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/bus"
)

type paymentProcessedPayloadMsg struct {
	AggregateIDValue string `json:"AggregateIDValue"`
	OrderID          string `json:"OrderID"`
	Status           string `json:"Status"`
}

type OrdersPaymentConsumer struct {
	bus    *bus.RabbitBus
	writer *OrdersInboxWriter
}

func NewOrdersPaymentConsumer(bus *bus.RabbitBus, writer *OrdersInboxWriter) *OrdersPaymentConsumer {
	return &OrdersPaymentConsumer{bus: bus, writer: writer}
}

func (c *OrdersPaymentConsumer) Run(ctx context.Context) error {
	deliveries, err := c.bus.ConsumePaymentProcessed(ctx, "orders-consumer")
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

			messageID := d.MessageId
			if messageID == "" {
				messageID = fmt.Sprintf("%d-%d", time.Now().UnixNano(), d.DeliveryTag)
			}

			var pp paymentProcessedPayloadMsg
			if err := json.Unmarshal(d.Body, &pp); err != nil {
				_ = d.Nack(false, false)
				continue
			}

			orderID := pp.OrderID
			if orderID == "" {
				orderID = pp.AggregateIDValue
			}
			if orderID == "" {
				_ = d.Nack(false, false)
				continue
			}

			if err := c.writer.WriteMessage(ctx, messageID, orderID, d.Type, d.Body); err != nil {
				_ = d.Nack(false, true)
				continue
			}

			_ = d.Ack(false)
		}
	}
}
