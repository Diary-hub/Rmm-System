package websocket

import (
	"log"
	"sync"

	"github.com/gofiber/websocket/v2"
)

// Client represents an active, connected Agent
type Client struct {
	DeviceID uint
	Conn     *websocket.Conn
}

// Hub maintains the set of active clients
type Hub struct {
	Mu        sync.RWMutex // FIXED: Capital 'M' makes it accessible outside this package
	clients   map[uint]*Client
	Responses map[uint]chan string
}

// Global Hub instance
var AppHub = &Hub{
	clients:   make(map[uint]*Client),
	Responses: make(map[uint]chan string),
}

// Register adds a client to the hub
func (h *Hub) Register(client *Client) {
	h.Mu.Lock() // Updated to Mu
	defer h.Mu.Unlock()
	h.clients[client.DeviceID] = client
	log.Printf("🔌 Device ID [%d] CONNECTED to Hub. Total active: %d", client.DeviceID, len(h.clients))
}

// Unregister removes a client from the hub
func (h *Hub) Unregister(deviceID uint) {
	h.Mu.Lock() // Updated to Mu
	defer h.Mu.Unlock()
	if _, ok := h.clients[deviceID]; ok {
		delete(h.clients, deviceID)
		log.Printf("❌ Device ID [%d] DISCONNECTED from Hub. Total active: %d", deviceID, len(h.clients))
	}
}

// GetClient retrieves a live connection (we will use this later to send commands)
func (h *Hub) GetClient(deviceID uint) (*Client, bool) {
	h.Mu.RLock() // Updated to Mu
	defer h.Mu.RUnlock()
	client, ok := h.clients[deviceID]
	return client, ok
}
