package middleware

import (
	"bank-api/helpers"
	"bank-api/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// AuthRequired validates the JWT token and sets user context
func AuthRequired() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return helpers.Unauthorized(c, "Authorization header is required")
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return helpers.Unauthorized(c, "Authorization header format must be: Bearer <token>")
		}

		claims, err := utils.ValidateToken(parts[1])
		if err != nil {
			return helpers.Unauthorized(c, "Invalid or expired token")
		}

		// Set user information in context locals
		c.Locals("userID", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}

// AdminRequired ensures the authenticated user has admin role
func AdminRequired() fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, ok := c.Locals("role").(string)
		if !ok || role != "admin" {
			return helpers.Forbidden(c, "Admin access required")
		}
		return c.Next()
	}
}

// ErrorHandler handles application-wide errors
func ErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal server error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"message": message,
	})
}
