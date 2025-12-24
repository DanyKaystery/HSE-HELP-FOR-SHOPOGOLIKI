package main

import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/payments/infrastructure"
)

func main() {
	ctx := context.Background()

	cfgDB := infrastructure.LoadConfig()
	conn, err := pgx.Connect(ctx, cfgDB.PostgresDSN)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer conn.Close(ctx)

	hub := infrastructure.NewWebSocketHub()
	repo := infrastructure.NewPaymentRepositoryPostgresWithHub(conn, hub)
	service := infrastructure.NewPaymentService(repo)

	r := chi.NewRouter()
	r.Mount("/", service.Routes())
	r.Get("/ws", infrastructure.HandleWebSocket(hub))

	addr := ":8083"

	server := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	log.Printf("starting payments HTTP+WS server on %s", addr)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
