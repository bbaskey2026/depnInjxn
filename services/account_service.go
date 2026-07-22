package services

import (
	"bank-api/config"
	"bank-api/dto"
	"bank-api/models"
	"bank-api/repositories"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"time"

	"gorm.io/gorm"
)

// AccountService defines the interface for account business logic
type AccountService interface {
	CreateAccount(userID uint, req *dto.CreateAccountRequest) (*models.Account, error)
	GetByID(id, userID uint, isAdmin bool) (*models.Account, error)
	GetByUserID(userID uint) ([]models.Account, error)
	GetAll(page, limit int) ([]models.Account, int64, int, error)
	Deposit(accountID, userID uint, req *dto.DepositRequest) (*models.Account, error)
	Withdraw(accountID, userID uint, req *dto.WithdrawRequest) (*models.Account, error)
	Transfer(fromAccountID, userID uint, req *dto.TransferRequest) error
	GetTransactions(accountID, userID uint, page, limit int, isAdmin bool) ([]models.Transaction, int64, int, error)
	DeleteAccount(id, userID uint, isAdmin bool) error
}

// accountService implements AccountService
type accountService struct {
	repo     repositories.AccountRepository
	userRepo repositories.UserRepository
}

// NewAccountService creates a new AccountService instance
func NewAccountService(
	repo repositories.AccountRepository,
	userRepo repositories.UserRepository,
) AccountService {
	return &accountService{
		repo:     repo,
		userRepo: userRepo,
	}
}

// ─────────────────────────────────────────────
// CreateAccount creates a new bank account for a user
// ─────────────────────────────────────────────
func (s *accountService) CreateAccount(
	userID uint,
	req *dto.CreateAccountRequest,
) (*models.Account, error) {

	// Verify user exists
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("failed to verify user")
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	currency := req.Currency
	if currency == "" {
		currency = "USD"
	}

	account := &models.Account{
		UserID:        userID,
		AccountNumber: generateAccountNumber(),
		AccountType:   models.AccountType(req.AccountType),
		Balance:       0,
		Currency:      currency,
		Status:        models.AccountStatusActive,
	}

	if err := s.repo.Create(account); err != nil {
		return nil, errors.New("failed to create account")
	}

	return account, nil
}

// ─────────────────────────────────────────────
// GetByID retrieves an account by ID with ownership check
// ─────────────────────────────────────────────
func (s *accountService) GetByID(
	id, userID uint,
	isAdmin bool,
) (*models.Account, error) {

	account, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("failed to fetch account")
	}
	if account == nil {
		return nil, errors.New("account not found")
	}
	if !isAdmin && account.UserID != userID {
		return nil, errors.New("access denied")
	}

	return account, nil
}

// ─────────────────────────────────────────────
// GetByUserID retrieves all accounts for a specific user
// ─────────────────────────────────────────────
func (s *accountService) GetByUserID(userID uint) ([]models.Account, error) {
	accounts, err := s.repo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("failed to fetch accounts")
	}
	return accounts, nil
}

// ─────────────────────────────────────────────
// GetAll retrieves all accounts with pagination (admin only)
// ─────────────────────────────────────────────
func (s *accountService) GetAll(page, limit int) ([]models.Account, int64, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	accounts, total, err := s.repo.FindAll(page, limit)
	if err != nil {
		return nil, 0, 0, errors.New("failed to fetch accounts")
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	return accounts, total, totalPages, nil
}

// ─────────────────────────────────────────────
// Deposit adds funds to an account atomically
// ─────────────────────────────────────────────
func (s *accountService) Deposit(
	accountID, userID uint,
	req *dto.DepositRequest,
) (*models.Account, error) {

	// Fetch & validate account before opening a DB transaction
	account, err := s.repo.FindByID(accountID)
	if err != nil {
		return nil, errors.New("failed to fetch account")
	}
	if account == nil {
		return nil, errors.New("account not found")
	}
	if account.UserID != userID {
		return nil, errors.New("access denied")
	}
	if account.Status != models.AccountStatusActive {
		return nil, errors.New("account is not active")
	}

	// Run balance update + transaction record atomically
	txErr := config.DB.Transaction(func(tx *gorm.DB) error {
		account.Balance += req.Amount

		// Use tx-aware repository method so the update joins the transaction
		if err := s.repo.UpdateTx(tx, account); err != nil {
			return fmt.Errorf("failed to update balance: %w", err)
		}

		record := &models.Transaction{
			AccountID:       accountID,
			Amount:          req.Amount,
			Type:            "credit",
			Description:     req.Description,
			BalanceAfter:    account.Balance,
			ReferenceNumber: generateReferenceNumber(),
		}

		if err := s.repo.CreateTransactionTx(tx, record); err != nil {
			return fmt.Errorf("failed to record transaction: %w", err)
		}

		return nil
	})

	if txErr != nil {
		return nil, errors.New("failed to process deposit")
	}

	return account, nil
}

// ─────────────────────────────────────────────
// Withdraw removes funds from an account atomically
// ─────────────────────────────────────────────
func (s *accountService) Withdraw(
	accountID, userID uint,
	req *dto.WithdrawRequest,
) (*models.Account, error) {

	account, err := s.repo.FindByID(accountID)
	if err != nil {
		return nil, errors.New("failed to fetch account")
	}
	if account == nil {
		return nil, errors.New("account not found")
	}
	if account.UserID != userID {
		return nil, errors.New("access denied")
	}
	if account.Status != models.AccountStatusActive {
		return nil, errors.New("account is not active")
	}
	if account.Balance < req.Amount {
		return nil, errors.New("insufficient funds")
	}

	txErr := config.DB.Transaction(func(tx *gorm.DB) error {
		account.Balance -= req.Amount

		if err := s.repo.UpdateTx(tx, account); err != nil {
			return fmt.Errorf("failed to update balance: %w", err)
		}

		record := &models.Transaction{
			AccountID:       accountID,
			Amount:          req.Amount,
			Type:            "debit",
			Description:     req.Description,
			BalanceAfter:    account.Balance,
			ReferenceNumber: generateReferenceNumber(),
		}

		if err := s.repo.CreateTransactionTx(tx, record); err != nil {
			return fmt.Errorf("failed to record transaction: %w", err)
		}

		return nil
	})

	if txErr != nil {
		return nil, errors.New("failed to process withdrawal")
	}

	return account, nil
}

// ─────────────────────────────────────────────
// Transfer moves funds between two accounts atomically
// ─────────────────────────────────────────────
func (s *accountService) Transfer(
	fromAccountID, userID uint,
	req *dto.TransferRequest,
) error {

	// ── Pre-flight checks (outside the DB transaction) ──────────────────

	fromAccount, err := s.repo.FindByID(fromAccountID)
	if err != nil {
		return errors.New("failed to fetch source account")
	}
	if fromAccount == nil {
		return errors.New("source account not found")
	}
	if fromAccount.UserID != userID {
		return errors.New("access denied")
	}
	if fromAccount.Status != models.AccountStatusActive {
		return errors.New("source account is not active")
	}
	if fromAccount.Balance < req.Amount {
		return errors.New("insufficient funds")
	}

	toAccount, err := s.repo.FindByAccountNumber(req.ToAccountNumber)
	if err != nil {
		return errors.New("failed to fetch destination account")
	}
	if toAccount == nil {
		return errors.New("destination account not found")
	}
	if toAccount.Status != models.AccountStatusActive {
		return errors.New("destination account is not active")
	}
	if fromAccount.ID == toAccount.ID {
		return errors.New("cannot transfer to the same account")
	}

	// ── Atomic DB transaction ────────────────────────────────────────────

	refNumber := generateReferenceNumber()

	return config.DB.Transaction(func(tx *gorm.DB) error {
		// Debit source account
		fromAccount.Balance -= req.Amount
		if err := s.repo.UpdateTx(tx, fromAccount); err != nil {
			return fmt.Errorf("failed to debit source account: %w", err)
		}

		// Credit destination account
		toAccount.Balance += req.Amount
		if err := s.repo.UpdateTx(tx, toAccount); err != nil {
			return fmt.Errorf("failed to credit destination account: %w", err)
		}

		// Record debit leg for the sender
		debitRecord := &models.Transaction{
			AccountID: fromAccountID,
			Amount:    req.Amount,
			Type:      "debit",
			Description: fmt.Sprintf("Transfer to %s: %s",
				req.ToAccountNumber, req.Description),
			BalanceAfter:    fromAccount.Balance,
			ReferenceNumber: refNumber + "-D",
		}
		if err := s.repo.CreateTransactionTx(tx, debitRecord); err != nil {
			return fmt.Errorf("failed to record debit transaction: %w", err)
		}

		// Record credit leg for the receiver
		creditRecord := &models.Transaction{
			AccountID: toAccount.ID,
			Amount:    req.Amount,
			Type:      "credit",
			Description: fmt.Sprintf("Transfer from %s: %s",
				fromAccount.AccountNumber, req.Description),
			BalanceAfter:    toAccount.Balance,
			ReferenceNumber: refNumber + "-C",
		}
		if err := s.repo.CreateTransactionTx(tx, creditRecord); err != nil {
			return fmt.Errorf("failed to record credit transaction: %w", err)
		}

		return nil
	})
}

// ─────────────────────────────────────────────
// GetTransactions retrieves transactions for an account
// ─────────────────────────────────────────────
func (s *accountService) GetTransactions(
	accountID, userID uint,
	page, limit int,
	isAdmin bool,
) ([]models.Transaction, int64, int, error) {

	account, err := s.repo.FindByID(accountID)
	if err != nil {
		return nil, 0, 0, errors.New("failed to fetch account")
	}
	if account == nil {
		return nil, 0, 0, errors.New("account not found")
	}
	if !isAdmin && account.UserID != userID {
		return nil, 0, 0, errors.New("access denied")
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	transactions, total, err := s.repo.GetTransactions(accountID, page, limit)
	if err != nil {
		return nil, 0, 0, errors.New("failed to fetch transactions")
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	return transactions, total, totalPages, nil
}

// ─────────────────────────────────────────────
// DeleteAccount removes an account
// ─────────────────────────────────────────────
func (s *accountService) DeleteAccount(id, userID uint, isAdmin bool) error {
	account, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("failed to fetch account")
	}
	if account == nil {
		return errors.New("account not found")
	}
	if !isAdmin && account.UserID != userID {
		return errors.New("access denied")
	}
	if account.Balance > 0 {
		return errors.New("cannot delete account with remaining balance")
	}

	return s.repo.Delete(id)
}

// ─────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────

// generateAccountNumber creates a unique 16-digit account number
func generateAccountNumber() string {
	src := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("%016d", src.Int63n(9_999_999_999_999_999))
}

// generateReferenceNumber creates a unique transaction reference number
func generateReferenceNumber() string {
	src := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("TXN%d%06d", time.Now().Unix(), src.Intn(999_999))
}
