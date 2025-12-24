package main

import (
	"context"
	"log"
	"time"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/payments/infrastructure"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/bus"
	"github.com/jackc/pgx/v5"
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

	repo := infrastructure.NewPaymentRepositoryPostgres(conn)

	inboxProcessor := infrastructure.NewInboxProcessor(conn, repo, 1*time.Second, 10)

	writer := infrastructure.NewInboxWriter(conn)
	consumer := infrastructure.NewRabbitConsumer(rabbitBus, writer)

	go func() {
		if err := consumer.Run(ctx); err != nil {
			log.Fatalf("consumer error: %v", err)
		}
	}()

	log.Printf("starting payments inbox processor")
	if err := inboxProcessor.Run(ctx); err != nil {
		log.Fatalf("inbox processor error: %v", err)
	}
}
