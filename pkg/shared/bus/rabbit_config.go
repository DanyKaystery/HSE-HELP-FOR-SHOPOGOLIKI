package bus

import "os"

type RabbitConfig struct {
	URL string

	OrderExchange string
	OrderQueue    string

	PaymentExchange string
	PaymentQueue    string
}

func LoadRabbitConfig() RabbitConfig {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		url = "amqp://user:pass@localhost:5672/"
	}

	return RabbitConfig{
		URL: url,

		OrderExchange: "orders",
		OrderQueue:    "orders.created",

		PaymentExchange: "payments",
		PaymentQueue:    "payments.processed",
	}
}
