package main

import (
	"encoding/json"
	"fmt"
	"sync"
)

type Client struct {
	ID     string
	Events chan []byte
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]*Client
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]*Client),
	}
}

func (h *Hub) Subscribe(id string) *Client {
	h.mu.Lock()
	defer h.mu.Unlock()

	client := &Client{
		ID:     id,
		Events: make(chan []byte, 64),
	}
	h.clients[id] = client
	return client
}

func (h *Hub) Unsubscribe(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if client, ok := h.clients[id]; ok {
		close(client.Events)
		delete(h.clients, id)
	}
}

func (h *Hub) Broadcast(eventType string, data interface{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	payload, _ := json.Marshal(data)
	message := fmt.Sprintf("event: %s\ndata: %s\n\n", eventType, payload)

	for _, client := range h.clients {
		select {
		case client.Events <- []byte(message):
		default:
			// Client buffer full, skip
		}
	}
}

func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
