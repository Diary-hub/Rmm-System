package controllers

import (
	"io"
	"strconv"

	rmmWs "github.com/Diary-hub/rmm-backend/internal/websocket"
	"github.com/gofiber/fiber/v2"
)

// This struct matches what the Agent expects
type FileChunkMessage struct {
	Type     string `json:"type"`
	FileName string `json:"file_name"`
	FileData []byte `json:"file_data"`
	IsLast   bool   `json:"is_last"`
}

func UploadFileToDevice(c *fiber.Ctx) error {
	deviceIDStr := c.Params("id")
	deviceID, _ := strconv.ParseUint(deviceIDStr, 10, 32)

	// 1. Ensure device is online
	client, isOnline := rmmWs.AppHub.GetClient(uint(deviceID))
	if !isOnline {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "Device is offline"})
	}

	// 2. Get the file from the HTTP Request form data
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "No file uploaded"})
	}

	// 3. Open the file to read it
	fileData, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Cannot open file"})
	}
	defer fileData.Close()

	// 4. Read the file into chunks and stream to WebSocket
	buffer := make([]byte, 1024*512) // 512KB chunks
	fileName := file.Filename

	for {
		bytesRead, readErr := fileData.Read(buffer)

		isLast := false
		if readErr == io.EOF {
			break // End of file
		}
		if bytesRead < len(buffer) {
			isLast = true // This is the final chunk
		}

		// Push the chunk down the WebSocket
		chunkMsg := FileChunkMessage{
			Type:     "file_chunk",
			FileName: fileName,
			FileData: buffer[:bytesRead],
			IsLast:   isLast,
		}

		if err := client.Conn.WriteJSON(chunkMsg); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "WebSocket upload failed"})
		}

		if isLast {
			break
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "File transfer initiated"})
}
