package controllers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/Diary-hub/rmm-backend/internal/config"
	"github.com/Diary-hub/rmm-backend/internal/models"
)

func GetDevices(c *fiber.Ctx) error {
	var devices []models.Device

	// For now, we fetch all devices.
	// Later in Phase 4, we will filter this by SiteID based on the logged-in User.
	if err := config.DB.Find(&devices).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch devices",
		})
	}

	return c.Status(fiber.StatusOK).JSON(devices)
}
