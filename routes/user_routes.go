package routes

import (
	"bank-api/controllers"
	"bank-api/middleware"

	"github.com/gofiber/fiber/v2"
)

// RegisterUserRoutes sets up all user-related routes
func RegisterUserRoutes(api fiber.Router, ctrl *controllers.UserController) {
	// Public auth routes (no authentication required)
	auth := api.Group("/auth")
	auth.Post("/register", ctrl.Register)
	auth.Post("/login", ctrl.Login)

	// Protected user routes
	users := api.Group("/users", middleware.AuthRequired())
	users.Get("/profile", ctrl.GetProfile) // GET  /api/v1/users/profile
	users.Put("/:id", ctrl.Update)         // PUT  /api/v1/users/:id

	// Admin-only user routes
	admin := users.Group("", middleware.AdminRequired())
	admin.Get("/", ctrl.GetAll)       // GET  /api/v1/users
	admin.Get("/:id", ctrl.GetByID)   // GET  /api/v1/users/:id
	admin.Delete("/:id", ctrl.Delete) // DELETE /api/v1/users/:id
}
