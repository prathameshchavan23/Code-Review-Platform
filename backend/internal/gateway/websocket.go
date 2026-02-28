package gateway

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type WSHub struct {
	clients   map[string]map[*websocket.Conn]bool // userID -> connections
	mu        sync.RWMutex
	broadcast chan WSMessage
}

type WSMessage struct {
	Type     string      `json:"type"`
	Payload  interface{} `json:"payload"`
	TargetID string      `json:"-"` // target user ID, empty = broadcast
}

func NewWSHub() *WSHub {
	hub := &WSHub{
		clients:   make(map[string]map[*websocket.Conn]bool),
		broadcast: make(chan WSMessage, 256),
	}
	go hub.run()
	return hub
}

func (h *WSHub) run() {
	for msg := range h.broadcast {
		h.mu.RLock()
		if msg.TargetID != "" {
			// Send to specific user
			if conns, ok := h.clients[msg.TargetID]; ok {
				for conn := range conns {
					if err := conn.WriteJSON(msg); err != nil {
						conn.Close()
						delete(conns, conn)
					}
				}
			}
		} else {
			// Broadcast to all
			for _, conns := range h.clients {
				for conn := range conns {
					if err := conn.WriteJSON(msg); err != nil {
						conn.Close()
						delete(conns, conn)
					}
				}
			}
		}
		h.mu.RUnlock()
	}
}

func (h *WSHub) AddClient(userID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[userID] == nil {
		h.clients[userID] = make(map[*websocket.Conn]bool)
	}
	h.clients[userID][conn] = true
	log.Printf("WebSocket client connected: %s", userID)
}

func (h *WSHub) RemoveClient(userID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if conns, ok := h.clients[userID]; ok {
		delete(conns, conn)
		if len(conns) == 0 {
			delete(h.clients, userID)
		}
	}
	log.Printf("WebSocket client disconnected: %s", userID)
}

func (h *WSHub) Send(msg WSMessage) {
	h.broadcast <- msg
}

func (h *WSHub) HandleWebSocket(w http.ResponseWriter, r *http.Request, userID string) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	h.AddClient(userID, conn)

	// Keep connection alive and handle disconnects
	go func() {
		defer func() {
			h.RemoveClient(userID, conn)
			conn.Close()
		}()
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				break
			}
		}
	}()
}
