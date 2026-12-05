// Package hub is the in-process fan-out for WebSocket subscribers.
package hub

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/mabed/mabed/indexer/internal/model"
)

type Hub struct {
	mu      sync.RWMutex
	clients map[*client]struct{}
	log     *slog.Logger
	up      websocket.Upgrader
}

type client struct {
	conn *websocket.Conn
	send chan []byte

	mu      sync.RWMutex
	types   []string
	address string
}

func New(log *slog.Logger) *Hub {
	return &Hub{
		clients: make(map[*client]struct{}),
		log:     log,
		up: websocket.Upgrader{
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
			CheckOrigin:     func(*http.Request) bool { return true },
		},
	}
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.up.Upgrade(w, r, nil)
	if err != nil {
		h.log.Warn("ws upgrade", "err", err)
		return
	}
	c := &client{conn: conn, send: make(chan []byte, 64)}
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()

	go h.writeLoop(c)
	h.readLoop(c)

	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
	close(c.send)
	_ = conn.Close()
}

func (h *Hub) readLoop(c *client) {
	c.conn.SetReadLimit(32 << 10)
	_ = c.conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	})
	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var subscription struct {
			Types   []string `json:"types"`
			Address string   `json:"address"`
		}
		if err := json.Unmarshal(raw, &subscription); err != nil {
			continue
		}
		c.mu.Lock()
		c.types = subscription.Types
		c.address = subscription.Address
		c.mu.Unlock()
		ack, _ := json.Marshal(map[string]any{
			"type": "subscribed", "types": subscription.Types, "address": subscription.Address,
		})
		select {
		case c.send <- ack:
		default:
		}
	}
}

func (h *Hub) writeLoop(c *client) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case payload, ok := <-c.send:
			if !ok {
				return
			}
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Publish sends payment events to matching subscribers without blocking the
// indexer. A slow client drops messages instead of stalling block processing.
func (h *Hub) Publish(payments []model.Payment) {
	if len(payments) == 0 {
		return
	}
	h.mu.RLock()
	clients := make([]*client, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.RUnlock()

	for _, payment := range payments {
		payload, err := json.Marshal(payment.Envelope())
		if err != nil {
			continue
		}
		for _, c := range clients {
			c.mu.RLock()
			types, address := c.types, c.address
			c.mu.RUnlock()
			if len(types) > 0 && !model.MatchEvent(types, payment.Type) {
				continue
			}
			if address != "" && !contains(payment.Addresses, address) {
				continue
			}
			select {
			case c.send <- payload:
			default:
			}
		}
	}
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
