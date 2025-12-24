package infrastructure

import (
	"sync"
)

type WebSocketHub struct {
	mu      sync.RWMutex
	clients map[*WebSocketClient]struct{}
}

func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{
		clients: make(map[*WebSocketClient]struct{}),
	}
}

func (h *WebSocketHub) Register(c *WebSocketClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = struct{}{}
}

func (h *WebSocketHub) Unregister(c *WebSocketClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, c)
}

func (h *WebSocketHub) Broadcast(message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for c := range h.clients {
		select {
		case c.send <- message:
		default:
		}
	}
}
