package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	ordersInfra "github.com/DanyKaystery/HSE-HELP-FOR-SHOPOGOLIKI/internal/orders/infrastructure"
)

func main() {
	hub := ordersInfra.NewWebSocketHub()

	r := chi.NewRouter()
	r.Get("/ws", ordersInfra.HandleWebSocket(hub))

	addr := ":8084"
	log.Printf("starting orders WS server on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil && err != http.ErrServerClosed {
		log.Fatalf("orders ws server error: %v", err)
	}
}
