package bus

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitBus struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	cfg     RabbitConfig
}

func NewRabbitBus(cfg RabbitConfig) (*RabbitBus, error) {
	conn, err := amqp.Dial(cfg.URL)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	if err := declareOrders(ch, cfg); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	if err := declarePayments(ch, cfg); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	return &RabbitBus{conn: conn, channel: ch, cfg: cfg}, nil
}

func declareOrders(ch *amqp.Channel, cfg RabbitConfig) error {
	if err := ch.ExchangeDeclare(cfg.OrderExchange, "fanout", true, false, false, false, nil); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(cfg.OrderQueue, true, false, false, false, nil); err != nil {
		return err
	}
	return ch.QueueBind(cfg.OrderQueue, "", cfg.OrderExchange, false, nil)
}

func declarePayments(ch *amqp.Channel, cfg RabbitConfig) error {
	if err := ch.ExchangeDeclare(cfg.PaymentExchange, "fanout", true, false, false, false, nil); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(cfg.PaymentQueue, true, false, false, false, nil); err != nil {
		return err
	}
	return ch.QueueBind(cfg.PaymentQueue, "", cfg.PaymentExchange, false, nil)
}

func (b *RabbitBus) Close() error {
	if b.channel != nil {
		_ = b.channel.Close()
	}
	if b.conn != nil {
		return b.conn.Close()
	}
	return nil
}

func (b *RabbitBus) PublishOrderCreated(ctx context.Context, body []byte) error {
	return b.PublishOrderCreatedWithID(ctx, "", body)
}

func (b *RabbitBus) PublishOrderCreatedWithID(ctx context.Context, messageID string, body []byte) error {
	pub := amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		Type:         "order.created",
		DeliveryMode: amqp.Persistent,
	}
	if messageID != "" {
		pub.MessageId = messageID
	}
	return b.channel.PublishWithContext(ctx, b.cfg.OrderExchange, "", false, false, pub)
}

func (b *RabbitBus) ConsumeOrderCreated(ctx context.Context, consumerName string) (<-chan amqp.Delivery, error) {
	return b.channel.Consume(b.cfg.OrderQueue, consumerName, false, false, false, false, nil)
}

func (b *RabbitBus) PublishPaymentProcessed(ctx context.Context, body []byte) error {
	return b.PublishPaymentProcessedWithID(ctx, "", body)
}

func (b *RabbitBus) PublishPaymentProcessedWithID(ctx context.Context, messageID string, body []byte) error {
	pub := amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		Type:         "payment.processed",
		DeliveryMode: amqp.Persistent,
	}
	if messageID != "" {
		pub.MessageId = messageID
	}
	return b.channel.PublishWithContext(ctx, b.cfg.PaymentExchange, "", false, false, pub)
}

func (b *RabbitBus) ConsumePaymentProcessed(ctx context.Context, consumerName string) (<-chan amqp.Delivery, error) {
	return b.channel.Consume(b.cfg.PaymentQueue, consumerName, false, false, false, false, nil)
}
