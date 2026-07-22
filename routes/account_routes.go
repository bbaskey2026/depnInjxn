package routes

import (
	"bank-api/controllers"
	"bank-api/middleware"

	"github.com/gofiber/fiber/v2"
)

// RegisterAccountRoutes sets up all account-related routes
func RegisterAccountRoutes(api fiber.Router, ctrl *controllers.AccountController) {
	accounts := api.Group("/accounts", middleware.AuthRequired())

	// Customer & Admin routes
	accounts.Post("/", ctrl.CreateAccount)                  // POST   /api/v1/accounts
	accounts.Get("/my", ctrl.GetMyAccounts)                 // GET    /api/v1/accounts/my
	accounts.Get("/:id", ctrl.GetByID)                      // GET    /api/v1/accounts/:id
	accounts.Delete("/:id", ctrl.DeleteAccount)             // DELETE /api/v1/accounts/:id
	accounts.Post("/:id/deposit", ctrl.Deposit)             // POST   /api/v1/accounts/:id/deposit
	accounts.Post("/:id/withdraw", ctrl.Withdraw)           // POST   /api/v1/accounts/:id/withdraw
	accounts.Post("/:id/transfer", ctrl.Transfer)           // POST   /api/v1/accounts/:id/transfer
	accounts.Get("/:id/transactions", ctrl.GetTransactions) // GET    /api/v1/accounts/:id/transactions

	// Admin-only routes
	admin := accounts.Group("", middleware.AdminRequired())
	admin.Get("/", ctrl.GetAll) // GET    /api/v1/accounts
}
