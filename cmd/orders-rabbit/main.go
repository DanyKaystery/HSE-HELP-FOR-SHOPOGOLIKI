package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/orders/infrastructure"
	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/pkg/shared/bus"
)

func main() {
	ctx := context.Background()

	cfgDB := infrastructure.LoadConfig()

	connConsumer, err := pgx.Connect(ctx, cfgDB.PostgresDSN)
	if err != nil {
		log.Fatalf("connect postgres (consumer): %v", err)
	}
	defer connConsumer.Close(ctx)

	connProcessor, err := pgx.Connect(ctx, cfgDB.PostgresDSN)
	if err != nil {
		log.Fatalf("connect postgres (processor): %v", err)
	}
	defer connProcessor.Close(ctx)

	rabbitCfg := bus.LoadRabbitConfig()
	rabbitBus, err := bus.NewRabbitBus(rabbitCfg)
	if err != nil {
		log.Fatalf("connect rabbitmq: %v", err)
	}
	defer rabbitBus.Close()

	hub := infrastructure.NewWebSocketHub()

	writer := infrastructure.NewOrdersInboxWriter(connConsumer)
	consumer := infrastructure.NewOrdersPaymentConsumer(rabbitBus, writer)

	processor := infrastructure.NewOrdersInboxProcessor(connProcessor, hub, 1*time.Second, 50)

	go func() {
		r := chi.NewRouter()
		r.Get("/ws", infrastructure.HandleWebSocket(hub))
		addr := ":8084"
		log.Printf("starting orders WS server on %s", addr)
		server := &http.Server{Addr: addr, Handler: r}
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("orders ws server stopped: %v", err)
		}
	}()

	go func() {
		if err := consumer.Run(ctx); err != nil {
			log.Printf("orders consumer stopped: %v", err)
		}
	}()

	if err := processor.Run(ctx); err != nil {
		log.Fatalf("orders inbox processor stopped: %v", err)
	}
}
