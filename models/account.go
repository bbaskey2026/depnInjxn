package models

import (
	"time"

	"gorm.io/gorm"
)

// AccountType defines the type of bank account
type AccountType string

// AccountStatus defines the status of a bank account
type AccountStatus string

const (
	AccountTypeSavings  AccountType = "savings"
	AccountTypeChecking AccountType = "checking"
	AccountTypeBusiness AccountType = "business"
)

const (
	AccountStatusActive   AccountStatus = "active"
	AccountStatusInactive AccountStatus = "inactive"
	AccountStatusFrozen   AccountStatus = "frozen"
)

// Account represents a bank account entity
type Account struct {
	ID            uint           `gorm:"primaryKey;autoIncrement"              json:"id"`
	UserID        uint           `gorm:"not null;index"                        json:"user_id"`
	User          User           `gorm:"foreignKey:UserID"                     json:"user,omitempty"`
	AccountNumber string         `gorm:"type:varchar(20);uniqueIndex;not null" json:"account_number"`
	AccountType   AccountType    `gorm:"type:varchar(20);not null"             json:"account_type"`
	Balance       float64        `gorm:"type:decimal(15,2);default:0"          json:"balance"`
	Currency      string         `gorm:"type:varchar(3);default:'USD'"         json:"currency"`
	Status        AccountStatus  `gorm:"type:varchar(20);default:'active'"     json:"status"`
	Transactions  []Transaction  `gorm:"foreignKey:AccountID"                  json:"transactions,omitempty"`
	CreatedAt     time.Time      `                                             json:"created_at"`
	UpdatedAt     time.Time      `                                             json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index"                                json:"-"`
}

// TableName overrides the table name
func (Account) TableName() string {
	return "accounts"
}

// Transaction represents a financial transaction
type Transaction struct {
	ID              uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	AccountID       uint      `gorm:"not null;index"           json:"account_id"`
	Amount          float64   `gorm:"type:decimal(15,2)"       json:"amount"`
	Type            string    `gorm:"type:varchar(20)"         json:"type"` // credit, debit
	Description     string    `gorm:"type:varchar(255)"        json:"description"`
	BalanceAfter    float64   `gorm:"type:decimal(15,2)"       json:"balance_after"`
	ReferenceNumber string    `gorm:"type:varchar(50);uniqueIndex" json:"reference_number"`
	CreatedAt       time.Time `                                json:"created_at"`
}

// TableName overrides the table name
func (Transaction) TableName() string {
	return "transactions"
}
