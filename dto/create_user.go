package dto

// CreateUserRequest defines the request body for user registration
type CreateUserRequest struct {
	FirstName string `json:"first_name" validate:"required,min=2,max=100"`
	LastName  string `json:"last_name"  validate:"required,min=2,max=100"`
	Email     string `json:"email"      validate:"required,email"`
	Phone     string `json:"phone"      validate:"required,min=10,max=20"`
	Password  string `json:"password"   validate:"required,min=8,max=72"`
}

// UpdateUserRequest defines the request body for user updates
type UpdateUserRequest struct {
	FirstName string `json:"first_name" validate:"omitempty,min=2,max=100"`
	LastName  string `json:"last_name"  validate:"omitempty,min=2,max=100"`
	Phone     string `json:"phone"      validate:"omitempty,min=10,max=20"`
}

// CreateAccountRequest defines the request body for account creation
type CreateAccountRequest struct {
	AccountType string `json:"account_type" validate:"required,oneof=savings checking business"`
	Currency    string `json:"currency"     validate:"omitempty,len=3"`
}

// DepositRequest defines the request body for deposits
type DepositRequest struct {
	Amount      float64 `json:"amount"      validate:"required,gt=0"`
	Description string  `json:"description" validate:"omitempty,max=255"`
}

// WithdrawRequest defines the request body for withdrawals
type WithdrawRequest struct {
	Amount      float64 `json:"amount"      validate:"required,gt=0"`
	Description string  `json:"description" validate:"omitempty,max=255"`
}

// TransferRequest defines the request body for transfers
type TransferRequest struct {
	ToAccountNumber string  `json:"to_account_number" validate:"required"`
	Amount          float64 `json:"amount"            validate:"required,gt=0"`
	Description     string  `json:"description"       validate:"omitempty,max=255"`
}
