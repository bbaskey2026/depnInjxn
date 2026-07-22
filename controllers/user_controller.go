package controllers

import (
	"bank-api/dto"
	"bank-api/helpers"
	"bank-api/services"
	"bank-api/validators"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// UserController handles HTTP requests for user operations
type UserController struct {
	service services.UserService
}

// NewUserController creates a new UserController instance
func NewUserController(service services.UserService) *UserController {
	return &UserController{service: service}
}

// Register godoc
// POST /api/v1/auth/register
func (ctrl *UserController) Register(c *fiber.Ctx) error {
	var req dto.CreateUserRequest

	if err := c.BodyParser(&req); err != nil {
		return helpers.BadRequest(c, "Invalid request body", nil)
	}

	if errs := validators.ValidateStruct(&req); errs != nil {
		return helpers.BadRequest(c, "Validation failed", errs)
	}

	user, err := ctrl.service.Register(&req)
	if err != nil {
		if err.Error() == "email already registered" || err.Error() == "phone number already registered" {
			return helpers.Conflict(c, err.Error())
		}
		return helpers.InternalServerError(c, err.Error())
	}

	return helpers.Created(c, "User registered successfully", user)
}

// Login godoc
// POST /api/v1/auth/login
func (ctrl *UserController) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return helpers.BadRequest(c, "Invalid request body", nil)
	}

	if errs := validators.ValidateStruct(&req); errs != nil {
		return helpers.BadRequest(c, "Validation failed", errs)
	}

	response, err := ctrl.service.Login(&req)
	if err != nil {
		if err.Error() == "invalid email or password" {
			return helpers.Unauthorized(c, err.Error())
		}
		return helpers.BadRequest(c, err.Error(), nil)
	}

	return helpers.Success(c, "Login successful", response)
}

// GetProfile godoc
// GET /api/v1/users/profile
func (ctrl *UserController) GetProfile(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	user, err := ctrl.service.GetByID(userID)
	if err != nil {
		return helpers.NotFound(c, err.Error())
	}

	return helpers.Success(c, "Profile retrieved successfully", user)
}

// GetByID godoc
// GET /api/v1/users/:id
func (ctrl *UserController) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return helpers.BadRequest(c, "Invalid user ID", nil)
	}

	user, err := ctrl.service.GetByID(uint(id))
	if err != nil {
		return helpers.NotFound(c, err.Error())
	}

	return helpers.Success(c, "User retrieved successfully", user)
}

// GetAll godoc
// GET /api/v1/users
func (ctrl *UserController) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	users, total, totalPages, err := ctrl.service.GetAll(page, limit)
	if err != nil {
		return helpers.InternalServerError(c, err.Error())
	}

	meta := &helpers.Meta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return helpers.SuccessWithMeta(c, "Users retrieved successfully", users, meta)
}

// Update godoc
// PUT /api/v1/users/:id
func (ctrl *UserController) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return helpers.BadRequest(c, "Invalid user ID", nil)
	}

	// Ensure users can only update their own profile (unless admin)
	userID := c.Locals("userID").(uint)
	role := c.Locals("role").(string)
	if role != "admin" && userID != uint(id) {
		return helpers.Forbidden(c, "You can only update your own profile")
	}

	var req dto.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return helpers.BadRequest(c, "Invalid request body", nil)
	}

	if errs := validators.ValidateStruct(&req); errs != nil {
		return helpers.BadRequest(c, "Validation failed", errs)
	}

	user, err := ctrl.service.Update(uint(id), &req)
	if err != nil {
		return helpers.BadRequest(c, err.Error(), nil)
	}

	return helpers.Success(c, "User updated successfully", user)
}

// Delete godoc
// DELETE /api/v1/users/:id
func (ctrl *UserController) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return helpers.BadRequest(c, "Invalid user ID", nil)
	}

	if err := ctrl.service.Delete(uint(id)); err != nil {
		return helpers.NotFound(c, err.Error())
	}

	return helpers.Success(c, "User deleted successfully", nil)
}
