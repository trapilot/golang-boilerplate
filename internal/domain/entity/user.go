package entity

import (
	"time"
)

// User represents a system user entity
type User struct {
	ID              int        `json:"id" db:"id"`
	Type            *string    `json:"type,omitempty" db:"type"`
	Level           *int       `json:"level,omitempty" db:"level"`
	Email           *string    `json:"email,omitempty" db:"email"`
	Phone           *string    `json:"phone,omitempty" db:"phone"`
	Name            *string    `json:"name,omitempty" db:"name"`
	Avatar          *string    `json:"avatar,omitempty" db:"avatar"`
	Address         *string    `json:"address,omitempty" db:"address"`
	PhoneCountry    *string    `json:"phone_country,omitempty" db:"phone_country"`
	PhoneNumber     *string    `json:"phone_number,omitempty" db:"phone_number"`
	LoginToken      *string    `json:"login_token,omitempty" db:"login_token"`
	LoginDate       *time.Time `json:"login_date,omitempty" db:"login_date"`
	Password        string     `json:"-" db:"password"`
	PasswordConfirm *string    `json:"-" db:"password_confirm"`
	PasswordAttempt *int       `json:"password_attempt,omitempty" db:"password_attempt"`
	PasswordExpired *time.Time `json:"password_expired,omitempty" db:"password_expired"`
	SignUpFrom      *string    `json:"sign_up_from,omitempty" db:"sign_up_from"`
	IsActive        *bool      `json:"is_active,omitempty" db:"is_active"`
	IsDeleted       *bool      `json:"is_deleted,omitempty" db:"is_deleted"`
	IsEmailVerified *bool      `json:"is_email_verified,omitempty" db:"is_email_verified"`
	IsPhoneVerified *bool      `json:"is_phone_verified,omitempty" db:"is_phone_verified"`
	CreatedAt       *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy       *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy       *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// Role represents a user role entity
type Role struct {
	ID          int        `json:"id" db:"id"`
	Level       *int       `json:"level,omitempty" db:"level"`
	Title       *string    `json:"title,omitempty" db:"title"`
	Description *string    `json:"description,omitempty" db:"description"`
	IsActive    *bool      `json:"is_active,omitempty" db:"is_active"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	CreatedAt   *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy   *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy   *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// Permission represents a system permission entity
type Permission struct {
	ID        int        `json:"id" db:"id"`
	Subject   string     `json:"subject" db:"subject"`
	Context   *string    `json:"context,omitempty" db:"context"`
	Title     *string    `json:"title,omitempty" db:"title"`
	Bitwise   *int       `json:"bitwise,omitempty" db:"bitwise"`
	Sorting   *int       `json:"sorting,omitempty" db:"sorting"`
	IsVisible *bool      `json:"is_visible,omitempty" db:"is_visible"`
	IsActive  *bool      `json:"is_active,omitempty" db:"is_active"`
	CreatedAt *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// UserRole represents the many-to-many relationship between users and roles
type UserRole struct {
	UserID     int        `json:"user_id" db:"user_id"`
	RoleID     int        `json:"role_id" db:"role_id"`
	AssignedBy *int       `json:"assigned_by,omitempty" db:"assigned_by"`
	AssignedAt *time.Time `json:"assigned_at,omitempty" db:"assigned_at"`
}

// RolePermission represents the many-to-many relationship between roles and permissions
type RolePermission struct {
	PermissionID int        `json:"permission_id" db:"permission_id"`
	RoleID       int        `json:"role_id" db:"role_id"`
	Bitwise      *int       `json:"bitwise,omitempty" db:"bitwise"`
	AssignedBy   *int       `json:"assigned_by,omitempty" db:"assigned_by"`
	AssignedAt   *time.Time `json:"assigned_at,omitempty" db:"assigned_at"`
}

// UserTokenHistory represents user token history
type UserTokenHistory struct {
	ID             int        `json:"id" db:"id"`
	UserID         int        `json:"user_id" db:"user_id"`
	UserToken      string     `json:"user_token" db:"user_token"`
	RefreshToken   string     `json:"refresh_token" db:"refresh_token"`
	RefreshAttempt *int       `json:"refresh_attempt,omitempty" db:"refresh_attempt"`
	RefreshExpired *time.Time `json:"refresh_expired,omitempty" db:"refresh_expired"`
	IsActive       *bool      `json:"is_active,omitempty" db:"is_active"`
	CreatedAt      *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// UserLoginHistory represents user login history
type UserLoginHistory struct {
	ID              int        `json:"id" db:"id"`
	UserID          int        `json:"user_id" db:"user_id"`
	IP              *string    `json:"ip,omitempty" db:"ip"`
	Hostname        *string    `json:"hostname,omitempty" db:"hostname"`
	Protocol        *string    `json:"protocol,omitempty" db:"protocol"`
	OriginalURL     *string    `json:"original_url,omitempty" db:"original_url"`
	Method          *string    `json:"method,omitempty" db:"method"`
	UserAgent       *string    `json:"user_agent,omitempty" db:"user_agent"`
	XForwardedFor   *string    `json:"x_forwarded_for,omitempty" db:"x_forwarded_for"`
	XForwardedHost  *string    `json:"x_forwarded_host,omitempty" db:"x_forwarded_host"`
	XForwardedPorto *string    `json:"x_forwarded_porto,omitempty" db:"x_forwarded_porto"`
	LoginDate       *time.Time `json:"login_date,omitempty" db:"login_date"`
	CreatedAt       *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// UserVerifyHistory represents user verification history
type UserVerifyHistory struct {
	ID         int        `json:"id" db:"id"`
	Channel    string     `json:"channel" db:"channel"` // SMS, EMAIL
	Type       string     `json:"type" db:"type"`       // SIGN_UP, RESET_PASSWORD, etc.
	Code       string     `json:"code" db:"code"`
	UserID     *int       `json:"user_id,omitempty" db:"user_id"`
	Phone      *string    `json:"phone,omitempty" db:"phone"`
	Email      *string    `json:"email,omitempty" db:"email"`
	Attempts   *int       `json:"attempts,omitempty" db:"attempts"`
	IsActive   *bool      `json:"is_active,omitempty" db:"is_active"`
	IsVerified *bool      `json:"is_verified,omitempty" db:"is_verified"`
	VerifiedAt *time.Time `json:"verified_at,omitempty" db:"verified_at"`
	IsExpired  bool       `json:"is_expired" db:"is_expired"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt  *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}