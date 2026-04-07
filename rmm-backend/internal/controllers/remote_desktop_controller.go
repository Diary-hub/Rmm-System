package controllers

import (
	"log"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/Diary-hub/rmm-backend/internal/config"
	"github.com/Diary-hub/rmm-backend/internal/models"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"github.com/wwt/guac" // Ensure this is the correct import
)

func RemoteDesktopStream(c *websocket.Conn) {

	// Check if the connection was actually upgraded
	if c == nil {
		log.Println("WebSocket connection is nil")
		return
	}

	deviceIDStr := strings.TrimSuffix(c.Query("device_id"), "?")
	deviceID, _ := strconv.ParseUint(deviceIDStr, 10, 32)

	var device models.Device
	if err := config.DB.First(&device, deviceID).Error; err != nil {
		c.WriteJSON(fiber.Map{"error": "Device not found"})
		c.Close()
		return
	}

	// 1. Connect to the guacd Docker container
	conn, err := net.Dial("tcp", "10.0.0.98:7000")
	if err != nil {
		log.Printf("Could not connect to guacd: %v", err)
		c.Close()
		return
	}

	widthStr := strings.TrimSuffix(c.Query("width", "1280"), "?")
	heightStr := strings.TrimSuffix(c.Query("height", "720"), "?")
	dpiStr := strings.TrimSuffix(c.Query("dpi", "96"), "?")

	width, _ := strconv.Atoi(widthStr)
	height, _ := strconv.Atoi(heightStr)
	dpi, _ := strconv.Atoi(dpiStr)

	// 2. Setup Guacamole Configuration
	guacConfig := guac.NewGuacamoleConfiguration()
	guacConfig.Protocol = "rdp"
	
	guacConfig.OptimalScreenWidth = width
	guacConfig.OptimalScreenHeight = height
	guacConfig.OptimalResolution = dpi
	guacConfig.ImageMimetypes = []string{"image/png", "image/jpeg", "image/webp"}
	guacConfig.AudioMimetypes = []string{"audio/L16", "audio/ogg"}

	guacConfig.Parameters = map[string]string{
		"hostname":       device.IPAddress,
		"port":           "3389",
		"username":       device.AdminUser,
		"password":       device.AdminPass,
		"security":       "nla",
		"ignore-cert":    "true",
		"disable-auth":   "false",
		"width":          widthStr,
		"height":         heightStr,
		"dpi":            dpiStr,
		"force-lossless": "false",
		"color-depth":    "32",
		"resize-method":  "display-update",
	}

	// 3. Create the Instruction Stream
	stream := guac.NewStream(conn, 30*time.Second)
	// 4. Create the Guacamole Client and perform handshake
	// In wwt/guac, NewClient usually takes the stream and the config
	// If the library version differs, we use the manual handshake pattern:
	err = stream.Handshake(guacConfig)
	if err != nil {
		log.Printf("Guacamole Handshake failed: %v", err)
		c.Close()
		return
	}

	log.Printf("RDP Session started for %s", device.Hostname)
	log.Printf("New UI Connection Received! Device ID: %s", c.Query("device_id"))

	// Use a channel to keep the main function alive
	done := make(chan struct{})

	// Instruction channel to safely decouple reading from network and writing to WS
	instChan := make(chan []byte, 1000)

	// 1. Reader Routine: Reads instructions from Guacd and pipes to channel
	go func() {
		defer close(instChan)
		for {
			instruction, err := stream.ReadSome()
			if err != nil {
				return
			}
			instChan <- instruction
		}
	}()

	// 2. Writer Routine: Drains channel into efficient WS text batches
	go func() {
		// Only close the done channel here to signal the main function to exit
		defer close(done)
		for {
			instruction, ok := <-instChan
			if !ok {
				return
			}

			batch := append([]byte{}, instruction...)

			// Greedily grab any other instantly available instructions 
			// without blocking on the network layer
		DrainLoop:
			for {
				select {
				case nextInst, open := <-instChan:
					if !open {
						break DrainLoop
					}
					batch = append(batch, nextInst...)
					// Optional: Break if payload gets too huge
					if len(batch) > 65536 {
						break DrainLoop
					}
				default:
					break DrainLoop
				}
			}

			if err := c.WriteMessage(websocket.TextMessage, batch); err != nil {
				return
			}
		}
	}()

	// 2. Data Relay Loop: Vue (WS) -> guacd (TCP)
	go func() {
		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				return
			}
			// Write directly to the Guacamole stream
			_, err = stream.Write(message)
			if err != nil {
				return
			}
		}
	}()

	// 3. Wait here until the 'guacd -> Vue' loop finishes
	<-done

	// 4. Manual Cleanup ONLY after the loops are finished
	conn.Close()
	log.Printf("RDP Session for %s has been cleaned up.", device.Hostname)
}
