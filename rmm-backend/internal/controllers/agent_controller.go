package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/Diary-hub/rmm-backend/internal/config"
	"github.com/Diary-hub/rmm-backend/internal/models"
	"github.com/gofiber/fiber/v2"
)

// FIXED: We must explicitly tell the API to accept these new JSON fields
type RegisterDeviceRequest struct {
	RegistrationToken string `json:"registration_token"`
	UUID              string `json:"uuid"`
	Hostname          string `json:"hostname"`
	OSType            string `json:"os_type"`
	OSVersion         string `json:"os_version"`
	Platform          string `json:"platform"`       // NEW
	Architecture      string `json:"architecture"`   // NEW
	LastBootTime      string `json:"last_boot_time"` // NEW
	CPUName           string `json:"cpu_name"`       // NEW
	CPUCores          string `json:"cpu_cores"`      // NEW
	RAM               string `json:"ram"`            // NEW
	Disk              string `json:"disk"`           // NEW
	IPAddress         string `json:"ip_address"`
	MACAddress        string `json:"mac_address"`
	AgentVer          string `json:"agent_ver"`
}

// Helper function to generate a secure 64-character token
func generateSecureToken() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func RegisterDevice(c *fiber.Ctx) error {
	var req RegisterDeviceRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	var site models.Site
	if err := config.DB.Where("registration_token = ?", req.RegistrationToken).First(&site).Error; err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid registration token"})
	}

	// Parse the boot time string back into a Go time.Time object
	bootTime, _ := time.Parse(time.RFC3339, req.LastBootTime)

	var device models.Device
	result := config.DB.Where("uuid = ?", req.UUID).First(&device)

	newAgentToken := generateSecureToken()

	if result.RowsAffected == 0 {
		// FIXED: Map the new fields to the Database model
		device = models.Device{
			SiteID:       site.ID,
			UUID:         req.UUID,
			Hostname:     req.Hostname,
			AgentToken:   newAgentToken,
			OSType:       req.OSType,
			OSVersion:    req.OSVersion,
			Platform:     req.Platform,
			Architecture: req.Architecture,
			LastBootTime: bootTime,
			CPUName:      req.CPUName,
			CPUCores:     req.CPUCores,
			RAM:          req.RAM,
			Disk:         req.Disk,
			IPAddress:    req.IPAddress,
			MACAddress:   req.MACAddress,
			AgentVer:     req.AgentVer,
			Status:       "pending",
			LastSeenAt:   time.Now(),
		}
		config.DB.Create(&device)
	} else {
		// Update existing device with fresh hardware data
		device.Hostname = req.Hostname
		device.AgentToken = newAgentToken
		device.OSVersion = req.OSVersion
		device.Platform = req.Platform
		device.Architecture = req.Architecture
		device.LastBootTime = bootTime
		device.CPUName = req.CPUName
		device.CPUCores = req.CPUCores
		device.RAM = req.RAM
		device.Disk = req.Disk
		device.IPAddress = req.IPAddress
		device.MACAddress = req.MACAddress
		device.LastSeenAt = time.Now()
		config.DB.Save(&device)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":     "Device registered successfully",
		"agent_token": newAgentToken,
		"device_id":   device.ID,
	})
}
