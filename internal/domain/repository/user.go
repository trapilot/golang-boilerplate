package repository

import (
	"context"
	"go-web-app/internal/domain/entity"
	"go-web-app/pkg/repository"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id int) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	GetByPhone(ctx context.Context, phone string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id int) error

	// Query operations
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.User, error)
	Count(ctx context.Context, conditions map[string]interface{}) (int64, error)
	Exists(ctx context.Context, conditions map[string]interface{}) (bool, error)

	// User-specific operations
	GetActiveUsers(ctx context.Context, limit, offset int) ([]*entity.User, error)
	GetUsersByRole(ctx context.Context, roleID int) ([]*entity.User, error)
	UpdateLastLogin(ctx context.Context, userID int) error
	IncrementPasswordAttempt(ctx context.Context, userID int) error
	ResetPasswordAttempt(ctx context.Context, userID int) error
}

// RoleRepository defines the interface for role data operations
type RoleRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, role *entity.Role) error
	GetByID(ctx context.Context, id int) (*entity.Role, error)
	Update(ctx context.Context, role *entity.Role) error
	Delete(ctx context.Context, id int) error

	// Query operations
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Role, error)
	Count(ctx context.Context, conditions map[string]interface{}) (int64, error)

	// Role-specific operations
	GetActiveRoles(ctx context.Context) ([]*entity.Role, error)
	GetRolesByUser(ctx context.Context, userID int) ([]*entity.Role, error)
}

// PermissionRepository defines the interface for permission data operations
type PermissionRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, permission *entity.Permission) error
	GetByID(ctx context.Context, id int) (*entity.Permission, error)
	Update(ctx context.Context, permission *entity.Permission) error
	Delete(ctx context.Context, id int) error

	// Query operations
	List(ctx context.Context, options *repository.QueryOptions) ([]*entity.Permission, error)
	Count(ctx context.Context, conditions map[string]interface{}) (int64, error)

	// Permission-specific operations
	GetBySubject(ctx context.Context, subject string) ([]*entity.Permission, error)
	GetPermissionsByRole(ctx context.Context, roleID int) ([]*entity.Permission, error)
	GetPermissionsByUser(ctx context.Context, userID int) ([]*entity.Permission, error)
}

// UserRoleRepository defines the interface for user-role relationship operations
type UserRoleRepository interface {
	AssignRole(ctx context.Context, userRole *entity.UserRole) error
	RemoveRole(ctx context.Context, userID, roleID int) error
	GetUserRoles(ctx context.Context, userID int) ([]*entity.UserRole, error)
	GetRoleUsers(ctx context.Context, roleID int) ([]*entity.UserRole, error)
	HasRole(ctx context.Context, userID, roleID int) (bool, error)
}

// RolePermissionRepository defines the interface for role-permission relationship operations
type RolePermissionRepository interface {
	AssignPermission(ctx context.Context, rolePermission *entity.RolePermission) error
	RemovePermission(ctx context.Context, roleID, permissionID int) error
	GetRolePermissions(ctx context.Context, roleID int) ([]*entity.RolePermission, error)
	GetPermissionRoles(ctx context.Context, permissionID int) ([]*entity.RolePermission, error)
	HasPermission(ctx context.Context, roleID, permissionID int) (bool, error)
}

// UserTokenHistoryRepository defines the interface for user token history operations
type UserTokenHistoryRepository interface {
	Create(ctx context.Context, tokenHistory *entity.UserTokenHistory) error
	GetByUserID(ctx context.Context, userID int) ([]*entity.UserTokenHistory, error)
	GetActiveTokens(ctx context.Context, userID int) ([]*entity.UserTokenHistory, error)
	DeactivateToken(ctx context.Context, userToken string) error
	DeactivateAllUserTokens(ctx context.Context, userID int) error
	CleanupExpiredTokens(ctx context.Context) error
}

// UserLoginHistoryRepository defines the interface for user login history operations
type UserLoginHistoryRepository interface {
	Create(ctx context.Context, loginHistory *entity.UserLoginHistory) error
	GetByUserID(ctx context.Context, userID int, limit, offset int) ([]*entity.UserLoginHistory, error)
	GetRecentLogins(ctx context.Context, userID int, limit int) ([]*entity.UserLoginHistory, error)
	CleanupOldHistory(ctx context.Context, daysToKeep int) error
}

// UserVerifyHistoryRepository defines the interface for user verification history operations
type UserVerifyHistoryRepository interface {
	Create(ctx context.Context, verifyHistory *entity.UserVerifyHistory) error
	GetByCode(ctx context.Context, code string) (*entity.UserVerifyHistory, error)
	GetActiveVerification(ctx context.Context, userID int, channel, verifyType string) (*entity.UserVerifyHistory, error)
	MarkAsVerified(ctx context.Context, code string) error
	IncrementAttempts(ctx context.Context, code string) error
	ExpireVerification(ctx context.Context, code string) error
	CleanupExpiredVerifications(ctx context.Context) error
}
