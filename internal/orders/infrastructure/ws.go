package infrastructure

import (
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type WebSocketHub struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]struct{}
}

func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{clients: make(map[*websocket.Conn]struct{})}
}

func (h *WebSocketHub) add(c *websocket.Conn) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *WebSocketHub) remove(c *websocket.Conn) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
	_ = c.Close()
}

func (h *WebSocketHub) Broadcast(msg []byte) {
	h.mu.RLock()
	for c := range h.clients {
		_ = c.WriteMessage(websocket.TextMessage, msg)
	}
	h.mu.RUnlock()
}

func HandleWebSocket(hub *WebSocketHub) http.HandlerFunc {
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

	return func(w http.ResponseWriter, r *http.Request) {
		c, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			http.Error(w, "ws upgrade failed", http.StatusBadRequest)
			return
		}
		hub.add(c)

		go func() {
			defer hub.remove(c)
			for {
				if _, _, err := c.ReadMessage(); err != nil {
					return
				}
			}
		}()
	}
}
