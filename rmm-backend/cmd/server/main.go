package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"

	"github.com/Diary-hub/rmm-backend/internal/config"
	"github.com/Diary-hub/rmm-backend/internal/models"
	"github.com/Diary-hub/rmm-backend/internal/routes"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}
}

// NEW: Seeder function to ensure we have a test site
// Update your seedDatabase() function to include default scripts
func seedDatabase() {
	var count int64
	config.DB.Model(&models.Site{}).Count(&count)

	if count == 0 {
		site := models.Site{
			Name:              "Headquarters",
			RegistrationToken: "client-A-secret",
		}
		config.DB.Create(&site)
		log.Println("🌱 Seeded default Site")

	}
	site := models.Site{
		Name:              "Headquarters",
		RegistrationToken: "client-A-secret",
	}
	// NEW: Seed default scripts
	scripts := []models.Script{
		{SiteID: site.ID, Name: "Windows: Flush DNS Cache", Description: "Clears the DNS cache to resolve networking issues.", Language: "cmd", Content: "ipconfig /flushdns"},
		{SiteID: site.ID, Name: "Windows: Get System Info", Description: "Retrieves detailed OS configuration.", Language: "cmd", Content: "systeminfo"},
		{SiteID: site.ID, Name: "Linux: Update Packages", Description: "Runs apt-get update.", Language: "bash", Content: "apt-get update"},
	}
	config.DB.Create(&scripts)
	log.Println("🌱 Seeded default Scripts")
}

func main() {
	config.ConnectDB()

	log.Println("Running database migrations...")
	config.DB.AutoMigrate(&models.Site{}, &models.User{}, &models.Device{}, &models.Script{})

	// NEW: Call the seeder after migrations
	seedDatabase()

	app := fiber.New(fiber.Config{
		AppName: "RMM Backend Server v1.0",
	})

	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
	}))

	app.Get("/api/health", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{"status": "success"})
	})

	routes.SetupRoutes(app)

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Starting RMM Server on port " + port + "...")
	log.Fatal(app.Listen(":" + port))
}
