package routes

import (
	"sqlitego/handlers"

	"github.com/gofiber/fiber/v2"
)

// SetupRoutes configures all application routes
func SetupRoutes(app *fiber.App) {
	// API v1 routes
	api := app.Group("/api/v1")

	// Key-Value routes
	kv := api.Group("/kv")
	kv.Get("/", handlers.GetAllKeys)       // Get all key-value pairs (supports ?group= query param)
	kv.Get("/keys", handlers.ListKeys)     // List all keys (supports ?group= query param)
	kv.Get("/:key", handlers.GetValue)     // Get value by key (supports ?group= query param)
	kv.Post("/", handlers.SetValue)        // Set/Update key-value pair
	kv.Put("/:key", handlers.SetValue)     // Alternative: Update by key in URL
	kv.Delete("/:key", handlers.DeleteKey) // Delete key-value pair (supports ?group= query param)

	// Group routes
	groups := api.Group("/groups")
	groups.Get("/", handlers.ListGroups)           // List all group names
	groups.Get("/:group", handlers.GetByGroup)     // Get all key-value pairs in a group
	groups.Delete("/:group", handlers.DeleteGroup) // Delete all keys in a group

	// Health check route
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Key-Value Store Server is running",
		})
	})
}
