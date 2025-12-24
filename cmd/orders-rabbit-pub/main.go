package main

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/orders/infrastructure"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/bus"
)

func main() {
	ctx := context.Background()

	cfgDB := infrastructure.LoadConfig()
	conn, err := pgx.Connect(ctx, cfgDB.PostgresDSN)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer conn.Close(ctx)

	rabbitCfg := bus.LoadRabbitConfig()
	rabbitBus, err := bus.NewRabbitBus(rabbitCfg)
	if err != nil {
		log.Fatalf("connect rabbitmq: %v", err)
	}
	defer rabbitBus.Close()

	poller := infrastructure.NewOrdersOutboxPoller(conn, rabbitBus, 1*time.Second, 50)

	log.Printf("starting orders outbox publisher (rabbitmq)")

	if err := poller.Run(ctx); err != nil {
		log.Fatalf("poller stopped: %v", err)
	}
}
