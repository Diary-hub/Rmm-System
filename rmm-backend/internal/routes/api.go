package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"

	"github.com/Diary-hub/rmm-backend/internal/controllers"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	// Agent Standard REST Endpoints
	agentGroup := api.Group("/agent")
	agentGroup.Post("/register", controllers.RegisterDevice)
	// Add this right below your agent endpoints
	deviceGroup := api.Group("/devices")
	deviceGroup.Get("/", controllers.GetDevices)
	deviceGroup.Post("/:id/command", controllers.RunCommand)
	deviceGroup.Post("/:id/upload", controllers.UploadFileToDevice)
	// WebSocket Endpoints
	// We use the middleware to ensure only WSS connections hit this endpoint
	wsGroup := api.Group("/ws")
	wsGroup.Use(controllers.WsUpgradeMiddleware)
	wsGroup.Get("/", controllers.AgentWebSocket)

	// Script Endpoints
	scriptGroup := api.Group("/scripts")
	scriptGroup.Get("/", controllers.GetScripts)
	scriptGroup.Post("/bulk-execute", controllers.ExecuteBulkScript)
	wsGroup.Get("/guacamole", websocket.New(controllers.RemoteDesktopStream, websocket.Config{
		Subprotocols: []string{"guacamole"},
	}))
}
