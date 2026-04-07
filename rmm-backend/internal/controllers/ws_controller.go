package controllers

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"

	"github.com/Diary-hub/rmm-backend/internal/config"
	"github.com/Diary-hub/rmm-backend/internal/models"
	rmmWs "github.com/Diary-hub/rmm-backend/internal/websocket"
)

// WsUpgradeMiddleware ensures the incoming request is asking for a WebSocket upgrade
func WsUpgradeMiddleware(c *fiber.Ctx) error {
	if websocket.IsWebSocketUpgrade(c) {
		return c.Next()
	}
	return fiber.ErrUpgradeRequired
}

// AgentWebSocket handles the persistent connection
var AgentWebSocket = websocket.New(func(c *websocket.Conn) {
	// 1. Extract the token from the query parameter (e.g., ws://localhost:8080/api/v1/ws?token=abc...)
	token := c.Query("token")
	if token == "" {
		log.Println("WS Error: Missing token")
		c.Close()
		return
	}

	// 2. Authenticate the Device against the database
	var device models.Device
	if err := config.DB.Where("agent_token = ?", token).First(&device).Error; err != nil {
		log.Println("WS Error: Invalid agent token")
		c.Close()
		return
	}

	// 3. Device is authenticated! Mark as online in Database
	device.Status = "online"
	device.LastSeenAt = time.Now()
	config.DB.Save(&device)

	// 4. Register connection in our Hub
	client := &rmmWs.Client{
		DeviceID: device.ID,
		Conn:     c,
	}
	rmmWs.AppHub.Register(client)

	// 5. Ensure cleanup happens when the device disconnects
	defer func() {
		rmmWs.AppHub.Unregister(device.ID)

		// Mark as offline in DB
		device.Status = "offline"
		device.LastSeenAt = time.Now()
		config.DB.Save(&device)
		c.Close()
	}()

	// 6. The Read Loop (keeps the connection alive and listens for agent responses)
	// Inside the AgentWebSocket function, replace the ReadMessage loop with this:
	for {
		var incomingMsg map[string]interface{}
		err := c.ReadJSON(&incomingMsg)
		if err != nil {
			break // Connection dropped
		}

		// If the agent sends back a shell result, log it to the console
		// Inside AgentWebSocket for loop...
		if incomingMsg["type"] == "shell_result" {
			output := incomingMsg["output"].(string)

			if incomingMsg["error"] != nil && incomingMsg["error"] != "" {
				output += "\nERROR: " + incomingMsg["error"].(string)
			}

			// NEW: If an HTTP request is waiting, send the output down the channel!
			rmmWs.AppHub.Mu.RLock() // <-- Capital M
			if responseChan, exists := rmmWs.AppHub.Responses[device.ID]; exists {
				responseChan <- output
			}
			rmmWs.AppHub.Mu.RUnlock() // <-- Capital M
		}
	}
})
