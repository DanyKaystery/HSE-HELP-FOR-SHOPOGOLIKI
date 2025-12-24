package main

import (
	"context"
	"log"
	"net/http"

	"github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/orders/infrastructure"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/api/docs/ordersdocs"
)

// @title Orders Service API
// @version 1.0
// @description API для управления заказами.
// @host localhost:8081
// @BasePath /
// @schemes http
func main() {
	ctx := context.Background()

	cfgDB := infrastructure.LoadConfig()
	conn, err := pgx.Connect(ctx, cfgDB.PostgresDSN)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer conn.Close(ctx)

	repo := infrastructure.NewOrderRepositoryPostgres(conn)
	service := infrastructure.NewOrderService(repo)

	r := chi.NewRouter()
	r.Mount("/", service.Routes())

	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.InstanceName("orders")))

	addr := ":8081"
	server := &http.Server{Addr: addr, Handler: r}

	log.Printf("starting orders HTTP server on %s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
