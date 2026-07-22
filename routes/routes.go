package routes

import (
	"bank-api/controllers"
	"bank-api/repositories"
	"bank-api/services"

	"github.com/gofiber/fiber/v2"
)

// RegisterRoutes wires up all application routes with dependency injection
func RegisterRoutes(app *fiber.App) {
	// Initialize repositories
	userRepo := repositories.NewUserRepository()
	accountRepo := repositories.NewAccountRepository()

	// Initialize services
	userService := services.NewUserService(userRepo)
	accountService := services.NewAccountService(accountRepo, userRepo)

	// Initialize controllers
	userCtrl := controllers.NewUserController(userService)
	accountCtrl := controllers.NewAccountController(accountService)

	// API version group
	api := app.Group("/api/v1")

	// Health check endpoint
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "Bank API is running",
			"version": "1.0.0",
		})
	})

	// Register route groups
	RegisterUserRoutes(api, userCtrl)
	RegisterAccountRoutes(api, accountCtrl)

	// Handle 404 Not Found
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Route not found",
		})
	})
}
