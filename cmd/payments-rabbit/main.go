package main

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/payments/infrastructure"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/bus"
)

func main() {
	ctx := context.Background()
	cfg := infrastructure.LoadConfig()

	connConsumer, err := pgx.Connect(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("connect postgres (consumer): %v", err)
	}
	defer connConsumer.Close(ctx)

	connInbox, err := pgx.Connect(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("connect postgres (inbox): %v", err)
	}
	defer connInbox.Close(ctx)

	connOutbox, err := pgx.Connect(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("connect postgres (outbox): %v", err)
	}
	defer connOutbox.Close(ctx)

	rabbitCfg := bus.LoadRabbitConfig()
	rabbitBus, err := bus.NewRabbitBus(rabbitCfg)
	if err != nil {
		log.Fatalf("connect rabbitmq: %v", err)
	}
	defer rabbitBus.Close()

	writer := infrastructure.NewPaymentsInboxWriter(connConsumer)
	consumer := infrastructure.NewPaymentsOrdersConsumer(rabbitBus, writer)

	repo := infrastructure.NewPaymentRepositoryPostgres(connInbox)
	inboxProcessor := infrastructure.NewInboxProcessor(connInbox, repo, 1*time.Second, 50)

	outboxPoller := infrastructure.NewPaymentOutboxPoller(connOutbox, rabbitBus, 1*time.Second, 50)

	go func() {
		if err := consumer.Run(ctx); err != nil {
			log.Printf("payments consumer stopped: %v", err)
		}
	}()

	go func() {
		if err := inboxProcessor.Run(ctx); err != nil {
			log.Printf("payments inbox processor stopped: %v", err)
		}
	}()

	log.Printf("starting payments outbox poller (rabbitmq)")
	if err := outboxPoller.Run(ctx); err != nil {
		log.Fatalf("payments outbox poller stopped: %v", err)
	}
}
