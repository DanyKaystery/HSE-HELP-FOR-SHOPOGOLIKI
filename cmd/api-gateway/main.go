package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"

	"github.com/gorilla/websocket"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func newReverseProxy(target string) *httputil.ReverseProxy {
	u, err := url.Parse(target)
	if err != nil {
		panic(err)
	}
	return httputil.NewSingleHostReverseProxy(u)
}

var wsUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func wsProxyHandler(targetWS string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clientConn, err := wsUpgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer clientConn.Close()

		u, err := url.Parse(targetWS)
		if err != nil {
			return
		}

		serverConn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
		if err != nil {
			return
		}
		defer serverConn.Close()

		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()

		go func() {
			defer cancel()
			for {
				mt, msg, err := clientConn.ReadMessage()
				if err != nil {
					return
				}
				if err := serverConn.WriteMessage(mt, msg); err != nil {
					return
				}
			}
		}()

		for {
			select {
			case <-ctx.Done():
				return
			default:
				mt, msg, err := serverConn.ReadMessage()
				if err != nil {
					return
				}
				if err := clientConn.WriteMessage(mt, msg); err != nil {
					return
				}
			}
		}
	}
}

func main() {
	ordersURL := getenv("ORDERS_HTTP_URL", "http://orders-http:8081")
	paymentsURL := getenv("PAYMENTS_HTTP_URL", "http://payments-http:8083")

	ordersWSURL := getenv("ORDERS_WS_URL", "ws://orders-ws:8084/ws")
	paymentsWSURL := getenv("PAYMENTS_WS_URL", "ws://payments-http:8083/ws")

	ordersProxy := newReverseProxy(ordersURL)
	paymentsProxy := newReverseProxy(paymentsURL + "/payments")
	accountsProxy := newReverseProxy(paymentsURL)

	mux := http.NewServeMux()
	mux.Handle("/orders", ordersProxy)
	mux.Handle("/orders/", ordersProxy)
	mux.Handle("/payments", paymentsProxy)
	mux.Handle("/payments/", paymentsProxy)
	mux.Handle("/accounts", accountsProxy)
	mux.Handle("/accounts/", accountsProxy)

	mux.HandleFunc("/ws", wsProxyHandler(ordersWSURL))
	mux.HandleFunc("/ws/payments", wsProxyHandler(paymentsWSURL))

	addr := ":9095"
	log.Printf("starting api-gateway on %s", addr)

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("gateway error: %v", err)
	}

	_ = io.Discard
}
