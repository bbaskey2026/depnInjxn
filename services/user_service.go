package services

import (
	"bank-api/dto"
	"bank-api/models"
	"bank-api/repositories"
	"bank-api/utils"
	"errors"
	"math"
)

// UserService defines the interface for user business logic
type UserService interface {
	Register(req *dto.CreateUserRequest) (*models.User, error)
	Login(req *dto.LoginRequest) (*dto.LoginResponse, error)
	GetByID(id uint) (*models.User, error)
	GetAll(page, limit int) ([]models.User, int64, int, error)
	Update(id uint, req *dto.UpdateUserRequest) (*models.User, error)
	Delete(id uint) error
}

// userService implements UserService
type userService struct {
	repo repositories.UserRepository
}

// NewUserService creates a new UserService instance
func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{repo: repo}
}

// Register creates a new user account
func (s *userService) Register(req *dto.CreateUserRequest) (*models.User, error) {
	// Check if email already exists
	if s.repo.ExistsByEmail(req.Email) {
		return nil, errors.New("email already registered")
	}

	// Check if phone already exists
	if s.repo.ExistsByPhone(req.Phone) {
		return nil, errors.New("phone number already registered")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("failed to process password")
	}

	user := &models.User{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Phone:     req.Phone,
		Password:  hashedPassword,
		Role:      models.RoleCustomer,
		IsActive:  true,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, errors.New("failed to create user")
	}

	return user, nil
}

// Login authenticates a user and returns a JWT token
func (s *userService) Login(req *dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("failed to process login")
	}
	if user == nil {
		return nil, errors.New("invalid email or password")
	}

	if !user.IsActive {
		return nil, errors.New("account is disabled")
	}

	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("invalid email or password")
	}

	token, expiresAt, err := utils.GenerateToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	expirySeconds := int(expiresAt - (expiresAt - 24*3600))

	return &dto.LoginResponse{
		Token:     token,
		TokenType: "Bearer",
		ExpiresIn: expirySeconds,
		User: dto.UserInfo{
			ID:        user.ID,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Email:     user.Email,
			Role:      string(user.Role),
		},
	}, nil
}

// GetByID retrieves a user by ID
func (s *userService) GetByID(id uint) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("failed to fetch user")
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

// GetAll retrieves all users with pagination, returns users, total, totalPages, error
func (s *userService) GetAll(page, limit int) ([]models.User, int64, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	users, total, err := s.repo.FindAll(page, limit)
	if err != nil {
		return nil, 0, 0, errors.New("failed to fetch users")
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	return users, total, totalPages, nil
}

// Update modifies an existing user's information
func (s *userService) Update(id uint, req *dto.UpdateUserRequest) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("failed to fetch user")
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	// Check phone uniqueness if changed
	if req.Phone != "" && req.Phone != user.Phone {
		if s.repo.ExistsByPhone(req.Phone) {
			return nil, errors.New("phone number already in use")
		}
		user.Phone = req.Phone
	}

	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}

	if err := s.repo.Update(user); err != nil {
		return nil, errors.New("failed to update user")
	}

	return user, nil
}

// Delete removes a user by ID
func (s *userService) Delete(id uint) error {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("failed to fetch user")
	}
	if user == nil {
		return errors.New("user not found")
	}
	return s.repo.Delete(id)
}
