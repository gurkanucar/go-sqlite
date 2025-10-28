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
	kv.Get("/", handlers.GetAllKeys)       // Get all key-value pairs
	kv.Get("/keys", handlers.ListKeys)     // List all keys (without values)
	kv.Get("/:key", handlers.GetValue)     // Get value by key
	kv.Post("/", handlers.SetValue)        // Set/Update key-value pair
	kv.Put("/:key", handlers.SetValue)     // Alternative: Update by key in URL
	kv.Delete("/:key", handlers.DeleteKey) // Delete key-value pair

	// Health check route
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Key-Value Store Server is running",
		})
	})
}
