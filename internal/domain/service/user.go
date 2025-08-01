package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-web-app/internal/domain/entity"
	"go-web-app/pkg/auth"
	"go-web-app/pkg/cache"
	"go-web-app/pkg/database"
	"go-web-app/pkg/repository"
	"go-web-app/pkg/utils"
)

var (
	ErrUserNotFound            = errors.New("user not found")
	ErrUserAlreadyExists       = errors.New("user already exists")
	ErrUserInvalidCredentials  = errors.New("invalid credentials")
	ErrUserInactive            = errors.New("user is inactive")
	ErrUserDeleted             = errors.New("user is deleted")
	ErrTooManyAttempts         = errors.New("too many password attempts")
	ErrRoleNotFound            = errors.New("role not found")
	ErrPermissionNotFound      = errors.New("permission not found")
	ErrInsufficientPermissions = errors.New("insufficient permissions")
)

// UserService provides business logic for user operations
type UserService struct {
	userRepo            *repository.BaseRepository[entity.User]
	roleRepo            *repository.BaseRepository[entity.Role]
	permissionRepo      *repository.BaseRepository[entity.Permission]
	userRoleRepo        *repository.BaseRepository[entity.UserRole]
	rolePermissionRepo  *repository.BaseRepository[entity.RolePermission]
	tokenHistoryRepo    *repository.BaseRepository[entity.UserTokenHistory]
	loginHistoryRepo    *repository.BaseRepository[entity.UserLoginHistory]
	verifyHistoryRepo   *repository.BaseRepository[entity.UserVerifyHistory]
	authService         auth.Service
	maxPasswordAttempts int
}

// NewUserService creates a new user service instance
func NewUserService(
	db database.Client,
	cache cache.Cache,
	authService auth.Service,
) *UserService {
	return &UserService{
		userRepo:            repository.NewBaseRepository[entity.User](db, "users", "id"),
		roleRepo:            repository.NewBaseRepository[entity.Role](db, "roles", "id"),
		permissionRepo:      repository.NewBaseRepository[entity.Permission](db, "permissions", "id"),
		userRoleRepo:        repository.NewBaseRepository[entity.UserRole](db, "user_roles", "id"),
		rolePermissionRepo:  repository.NewBaseRepository[entity.RolePermission](db, "role_permissions", "id"),
		tokenHistoryRepo:    repository.NewBaseRepository[entity.UserTokenHistory](db, "user_token_histories", "id"),
		loginHistoryRepo:    repository.NewBaseRepository[entity.UserLoginHistory](db, "user_login_histories", "id"),
		verifyHistoryRepo:   repository.NewBaseRepository[entity.UserVerifyHistory](db, "user_verify_histories", "id"),
		authService:         authService,
		maxPasswordAttempts: 5,
	}
}

// CreateUser creates a new user with validation
func (s *UserService) CreateUser(ctx context.Context, user *entity.User) error {
	// Validate required fields
	if user.Email == nil && user.Phone == nil {
		return errors.New("either email or phone is required")
	}

	// Check if user already exists
	if user.Email != nil {
		existing, _ := s.userRepo.GetByField(ctx, "email", *user.Email)
		if existing != nil {
			return ErrUserAlreadyExists
		}
	}

	if user.Phone != nil {
		existing, _ := s.userRepo.GetByField(ctx, "phone", *user.Phone)
		if existing != nil {
			return ErrUserAlreadyExists
		}
	}

	// Hash password
	if user.Password != "" {
		hashedPassword, err := s.authService.HashPassword(user.Password)
		if err != nil {
			return fmt.Errorf("failed to hash password: %w", err)
		}
		user.Password = hashedPassword
	}

	// Set default values
	now := time.Now()
	user.CreatedAt = &now
	user.UpdatedAt = &now
	if user.IsActive == nil {
		active := true
		user.IsActive = &active
	}
	if user.IsDeleted == nil {
		deleted := false
		user.IsDeleted = &deleted
	}

	return s.userRepo.Create(ctx, user)
}

// AuthenticateUser authenticates a user with email/phone and password
func (s *UserService) AuthenticateUser(ctx context.Context, identifier, password string) (*entity.User, string, error) {
	var user *entity.User
	var err error

	// Try to find user by email or phone
	if utils.IsEmail(identifier) {
		user, err = s.userRepo.GetByField(ctx, "email", identifier)
	} else {
		user, err = s.userRepo.GetByField(ctx, "phone", identifier)
	}

	if err != nil || user == nil {
		return nil, "", ErrUserNotFound
	}

	// Check if user is active
	if user.IsActive != nil && !*user.IsActive {
		return nil, "", ErrUserInactive
	}

	if user.IsDeleted != nil && *user.IsDeleted {
		return nil, "", ErrUserDeleted
	}

	// Check password attempts
	if user.PasswordAttempt != nil && *user.PasswordAttempt >= s.maxPasswordAttempts {
		return nil, "", ErrTooManyAttempts
	}

	// Verify password
	if !s.authService.VerifyPassword(password, user.Password) {
		// Increment password attempt
		s.userRepo.Increment(ctx, user.ID, map[string]int64{"password_attempt": 1})
		return nil, "", ErrUserInvalidCredentials
	}

	// Reset password attempts on successful login
	s.userRepo.Increment(ctx, user.ID, map[string]int64{"password_attempt": -int64(s.maxPasswordAttempts)})

	// Update last login
	user.LoginDate = utils.TimePtr(time.Now())
	s.userRepo.Update(ctx, user.ID, user)

	// Generate token
	token, err := s.authService.GenerateToken(user.ID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token: %w", err)
	}

	// Save token history
	now := time.Now()
	tokenHistory := &entity.UserTokenHistory{
		UserID:       user.ID,
		UserToken:    token,
		RefreshToken: utils.GenerateRandomString(32),
		IsActive:     &[]bool{true}[0],
		CreatedAt:    &now,
	}
	s.tokenHistoryRepo.Create(ctx, tokenHistory)

	return user, token, nil
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(ctx context.Context, id int) (*entity.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// UpdateUser updates user information
func (s *UserService) UpdateUser(ctx context.Context, user *entity.User) error {
	existing, err := s.userRepo.GetByID(ctx, user.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrUserNotFound
	}

	// Update timestamp
	now := time.Now()
	user.UpdatedAt = &now

	return s.userRepo.Update(ctx, user.ID, user)
}

// DeleteUser soft deletes a user
func (s *UserService) DeleteUser(ctx context.Context, id int) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}

	// Soft delete
	now := time.Now()
	deleted := true
	user.IsDeleted = &deleted
	user.UpdatedAt = &now

	return s.userRepo.Update(ctx, user.ID, user)
}
