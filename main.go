package main

import (
	"bank-api/config"
	"bank-api/middleware"
	"bank-api/routes"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize database
	config.ConnectDatabase()

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "Bank API v1.0",
		ErrorHandler: middleware.ErrorHandler,
	})

	// Register global middleware
	middleware.RegisterMiddleware(app)

	// Register all routes
	routes.RegisterRoutes(app)

	// Get port from environment
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Server running on port %s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
