package main

import (
	"context"
	"log"
	"net/http"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/payments/infrastructure"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/api/docs/paymentsdocs"
)

// @title Payments Service API
// @version 1.0
// @description API для управления счетами и платежами.
// @host localhost:8083
// @BasePath /
// @schemes http
func main() {
	ctx := context.Background()

	cfgDB := infrastructure.LoadConfig()
	pool, err := pgxpool.New(ctx, cfgDB.PostgresDSN)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	hub := infrastructure.NewWebSocketHub()

	paymentRepo := infrastructure.NewPaymentRepositoryPostgresWithHub(pool, hub)
	paymentService := infrastructure.NewPaymentService(paymentRepo)

	accountRepo := infrastructure.NewAccountRepositoryPostgres(pool)
	accountService := infrastructure.NewAccountService(accountRepo)

	r := chi.NewRouter()
	r.Mount("/payments", paymentService.Routes())
	r.Mount("/", accountService.Routes())
	r.Get("/ws", infrastructure.HandleWebSocket(hub))

	// Swagger UI
	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.InstanceName("payments")))

	addr := ":8083"
	server := &http.Server{Addr: addr, Handler: r}

	log.Printf("starting payments HTTP+WS server on %s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
