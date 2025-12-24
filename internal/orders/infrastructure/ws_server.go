package infrastructure

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func StartWSServer(ctx context.Context, addr string, hub *WebSocketHub) error {
	r := chi.NewRouter()
	r.Get("/ws", HandleWebSocket(hub))

	srv := &http.Server{Addr: addr, Handler: r}

	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
