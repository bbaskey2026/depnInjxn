package repositories

import (
	"bank-api/config"
	"bank-api/models"
	"errors"

	"gorm.io/gorm"
)

// AccountRepository defines the interface for account data operations
type AccountRepository interface {
	Create(account *models.Account) error
	FindByID(id uint) (*models.Account, error)
	FindByUserID(userID uint) ([]models.Account, error)
	FindByAccountNumber(accountNumber string) (*models.Account, error)
	FindAll(page, limit int) ([]models.Account, int64, error)
	Update(account *models.Account) error
	UpdateTx(tx *gorm.DB, account *models.Account) error // ← tx-aware update
	Delete(id uint) error
	CreateTransaction(transaction *models.Transaction) error
	CreateTransactionTx(tx *gorm.DB, transaction *models.Transaction) error // ← tx-aware create
	GetTransactions(accountID uint, page, limit int) ([]models.Transaction, int64, error)
}

// accountRepository implements AccountRepository
type accountRepository struct {
	db *gorm.DB
}

// NewAccountRepository creates a new AccountRepository instance
func NewAccountRepository() AccountRepository {
	return &accountRepository{db: config.DB}
}

// Create inserts a new account into the database
func (r *accountRepository) Create(account *models.Account) error {
	return r.db.Create(account).Error
}

// FindByID retrieves an account by its ID
func (r *accountRepository) FindByID(id uint) (*models.Account, error) {
	var account models.Account
	err := r.db.Preload("User").First(&account, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &account, nil
}

// FindByUserID retrieves all accounts belonging to a user
func (r *accountRepository) FindByUserID(userID uint) ([]models.Account, error) {
	var accounts []models.Account
	err := r.db.Where("user_id = ?", userID).Find(&accounts).Error
	return accounts, err
}

// FindByAccountNumber retrieves an account by its account number
func (r *accountRepository) FindByAccountNumber(accountNumber string) (*models.Account, error) {
	var account models.Account
	err := r.db.Where("account_number = ?", accountNumber).First(&account).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &account, nil
}

// FindAll retrieves all accounts with pagination
func (r *accountRepository) FindAll(page, limit int) ([]models.Account, int64, error) {
	var accounts []models.Account
	var total int64

	offset := (page - 1) * limit

	if err := r.db.Model(&models.Account{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.
		Preload("User").
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&accounts).Error

	return accounts, total, err
}

// Update saves changes to an existing account
func (r *accountRepository) Update(account *models.Account) error {
	return r.db.Save(account).Error
}

// UpdateTx saves changes to an existing account within a transaction
func (r *accountRepository) UpdateTx(tx *gorm.DB, account *models.Account) error {
	return tx.Save(account).Error
}

// Delete soft-deletes an account by ID
func (r *accountRepository) Delete(id uint) error {
	return r.db.Delete(&models.Account{}, id).Error
}

// CreateTransaction records a new transaction
func (r *accountRepository) CreateTransaction(transaction *models.Transaction) error {
	return r.db.Create(transaction).Error
}

// CreateTransactionTx records a new transaction within a database transaction
func (r *accountRepository) CreateTransactionTx(tx *gorm.DB, transaction *models.Transaction) error {
	return tx.Create(transaction).Error
}

// GetTransactions retrieves transactions for an account with pagination
func (r *accountRepository) GetTransactions(
	accountID uint, page, limit int,
) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * limit

	if err := r.db.Model(&models.Transaction{}).
		Where("account_id = ?", accountID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.
		Where("account_id = ?", accountID).
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&transactions).Error

	return transactions, total, err
}
