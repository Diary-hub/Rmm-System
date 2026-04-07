package controllers

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	rmmWs "github.com/Diary-hub/rmm-backend/internal/websocket"
)

type CommandRequest struct {
	Command string `json:"command"`
}

type OutgoingWSMessage struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

func RunCommand(c *fiber.Ctx) error {
	deviceIDStr := c.Params("id")
	deviceID, _ := strconv.ParseUint(deviceIDStr, 10, 32)

	var req CommandRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid payload"})
	}

	client, isOnline := rmmWs.AppHub.GetClient(uint(deviceID))
	if !isOnline {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "Device is offline"})
	}

	// 1. Create a channel to listen for the response
	responseChan := make(chan string)

	rmmWs.AppHub.Mu.Lock() // <-- Capital M
	rmmWs.AppHub.Responses[uint(deviceID)] = responseChan
	rmmWs.AppHub.Mu.Unlock() // <-- Capital M

	// 2. Cleanup function to remove the channel when done
	defer func() {
		rmmWs.AppHub.Mu.Lock() // <-- Capital M
		delete(rmmWs.AppHub.Responses, uint(deviceID))
		rmmWs.AppHub.Mu.Unlock() // <-- Capital M
	}()

	// 3. Send the command to the agent
	wsMsg := OutgoingWSMessage{Type: "shell", Payload: req.Command}
	if err := client.Conn.WriteJSON(wsMsg); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to send command"})
	}

	// 4. Wait for the response (with a 10-second timeout)
	select {
	case result := <-responseChan:
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"output": result})
	case <-time.After(10 * time.Second):
		return c.Status(fiber.StatusRequestTimeout).JSON(fiber.Map{"error": "Command timed out"})
	}
}
