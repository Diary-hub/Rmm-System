package controllers

import (
	"github.com/Diary-hub/rmm-backend/internal/config"
	"github.com/Diary-hub/rmm-backend/internal/models"
	rmmWs "github.com/Diary-hub/rmm-backend/internal/websocket"
	"github.com/gofiber/fiber/v2"
)

// DTO for the Bulk Execution request
type BulkScriptRequest struct {
	ScriptID  uint   `json:"script_id"`
	DeviceIDs []uint `json:"device_ids"`
}

func GetScripts(c *fiber.Ctx) error {
	var scripts []models.Script
	if err := config.DB.Find(&scripts).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch scripts"})
	}
	return c.Status(fiber.StatusOK).JSON(scripts)
}

func ExecuteBulkScript(c *fiber.Ctx) error {
	var req BulkScriptRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid payload"})
	}

	// 1. Fetch the script content from DB
	var script models.Script
	if err := config.DB.First(&script, req.ScriptID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Script not found"})
	}

	// 2. Prepare the payload
	wsMsg := OutgoingWSMessage{
		Type:    "shell",
		Payload: script.Content,
	}

	successCount := 0
	offlineCount := 0

	// 3. Broadcast to all selected devices simultaneously
	for _, deviceID := range req.DeviceIDs {
		client, isOnline := rmmWs.AppHub.GetClient(deviceID)
		if isOnline {
			if err := client.Conn.WriteJSON(wsMsg); err == nil {
				successCount++
			}
		} else {
			offlineCount++
		}
	}

	// Note: For bulk commands, we don't wait for responses on an HTTP channel like we did for the Terminal.
	// In Phase 4, we will log the asynchronous results to a `command_logs` table.
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":         "Bulk execution initiated",
		"dispatched_to":   successCount,
		"offline_skipped": offlineCount,
	})
}
