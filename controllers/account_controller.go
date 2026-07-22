package controllers

import (
	"bank-api/dto"
	"bank-api/helpers"
	"bank-api/services"
	"bank-api/validators"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// AccountController handles HTTP requests for account operations
type AccountController struct {
	service services.AccountService
}

// NewAccountController creates a new AccountController instance
func NewAccountController(service services.AccountService) *AccountController {
	return &AccountController{service: service}
}

// CreateAccount godoc
// POST /api/v1/accounts
func (ctrl *AccountController) CreateAccount(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var req dto.CreateAccountRequest
	if err := c.BodyParser(&req); err != nil {
		return helpers.BadRequest(c, "Invalid request body", nil)
	}

	if errs := validators.ValidateStruct(&req); errs != nil {
		return helpers.BadRequest(c, "Validation failed", errs)
	}

	account, err := ctrl.service.CreateAccount(userID, &req)
	if err != nil {
		return helpers.InternalServerError(c, err.Error())
	}

	return helpers.Created(c, "Account created successfully", account)
}

// GetMyAccounts godoc
// GET /api/v1/accounts/my
func (ctrl *AccountController) GetMyAccounts(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	accounts, err := ctrl.service.GetByUserID(userID)
	if err != nil {
		return helpers.InternalServerError(c, err.Error())
	}

	return helpers.Success(c, "Accounts retrieved successfully", accounts)
}

// GetByID godoc
// GET /api/v1/accounts/:id
func (ctrl *AccountController) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return helpers.BadRequest(c, "Invalid account ID", nil)
	}

	userID := c.Locals("userID").(uint)
	isAdmin := c.Locals("role").(string) == "admin"

	account, err := ctrl.service.GetByID(uint(id), userID, isAdmin)
	if err != nil {
		if err.Error() == "access denied" {
			return helpers.Forbidden(c, err.Error())
		}
		return helpers.NotFound(c, err.Error())
	}

	return helpers.Success(c, "Account retrieved successfully", account)
}

// GetAll godoc
// GET /api/v1/accounts (admin only)
func (ctrl *AccountController) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	accounts, total, totalPages, err := ctrl.service.GetAll(page, limit)
	if err != nil {
		return helpers.InternalServerError(c, err.Error())
	}

	meta := &helpers.Meta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return helpers.SuccessWithMeta(c, "Accounts retrieved successfully", accounts, meta)
}

// Deposit godoc
// POST /api/v1/accounts/:id/deposit
func (ctrl *AccountController) Deposit(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return helpers.BadRequest(c, "Invalid account ID", nil)
	}

	userID := c.Locals("userID").(uint)

	var req dto.DepositRequest
	if err := c.BodyParser(&req); err != nil {
		return helpers.BadRequest(c, "Invalid request body", nil)
	}

	if errs := validators.ValidateStruct(&req); errs != nil {
		return helpers.BadRequest(c, "Validation failed", errs)
	}

	account, err := ctrl.service.Deposit(uint(id), userID, &req)
	if err != nil {
		if err.Error() == "access denied" {
			return helpers.Forbidden(c, err.Error())
		}
		return helpers.BadRequest(c, err.Error(), nil)
	}

	return helpers.Success(c, "Deposit successful", account)
}

// Withdraw godoc
// POST /api/v1/accounts/:id/withdraw
func (ctrl *AccountController) Withdraw(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return helpers.BadRequest(c, "Invalid account ID", nil)
	}

	userID := c.Locals("userID").(uint)

	var req dto.WithdrawRequest
	if err := c.BodyParser(&req); err != nil {
		return helpers.BadRequest(c, "Invalid request body", nil)
	}

	if errs := validators.ValidateStruct(&req); errs != nil {
		return helpers.BadRequest(c, "Validation failed", errs)
	}

	account, err := ctrl.service.Withdraw(uint(id), userID, &req)
	if err != nil {
		if err.Error() == "access denied" {
			return helpers.Forbidden(c, err.Error())
		}
		return helpers.BadRequest(c, err.Error(), nil)
	}

	return helpers.Success(c, "Withdrawal successful", account)
}

// Transfer godoc
// POST /api/v1/accounts/:id/transfer
func (ctrl *AccountController) Transfer(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return helpers.BadRequest(c, "Invalid account ID", nil)
	}

	userID := c.Locals("userID").(uint)

	var req dto.TransferRequest
	if err := c.BodyParser(&req); err != nil {
		return helpers.BadRequest(c, "Invalid request body", nil)
	}

	if errs := validators.ValidateStruct(&req); errs != nil {
		return helpers.BadRequest(c, "Validation failed", errs)
	}

	if err := ctrl.service.Transfer(uint(id), userID, &req); err != nil {
		if err.Error() == "access denied" {
			return helpers.Forbidden(c, err.Error())
		}
		return helpers.BadRequest(c, err.Error(), nil)
	}

	return helpers.Success(c, "Transfer successful", nil)
}

// GetTransactions godoc
// GET /api/v1/accounts/:id/transactions
func (ctrl *AccountController) GetTransactions(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return helpers.BadRequest(c, "Invalid account ID", nil)
	}

	userID := c.Locals("userID").(uint)
	isAdmin := c.Locals("role").(string) == "admin"
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	transactions, total, totalPages, err := ctrl.service.GetTransactions(
		uint(id), userID, page, limit, isAdmin,
	)
	if err != nil {
		if err.Error() == "access denied" {
			return helpers.Forbidden(c, err.Error())
		}
		return helpers.BadRequest(c, err.Error(), nil)
	}

	meta := &helpers.Meta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return helpers.SuccessWithMeta(c, "Transactions retrieved successfully", transactions, meta)
}

// DeleteAccount godoc
// DELETE /api/v1/accounts/:id
func (ctrl *AccountController) DeleteAccount(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return helpers.BadRequest(c, "Invalid account ID", nil)
	}

	userID := c.Locals("userID").(uint)
	isAdmin := c.Locals("role").(string) == "admin"

	if err := ctrl.service.DeleteAccount(uint(id), userID, isAdmin); err != nil {
		if err.Error() == "access denied" {
			return helpers.Forbidden(c, err.Error())
		}
		return helpers.BadRequest(c, err.Error(), nil)
	}

	return helpers.Success(c, "Account deleted successfully", nil)
}
