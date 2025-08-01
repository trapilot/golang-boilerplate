package entity

import (
	"time"
)

// Member represents a member entity
type Member struct {
	ID                  int        `json:"id" db:"id"`
	Type                *string    `json:"type,omitempty" db:"type"`
	Code                *string    `json:"code,omitempty" db:"code"`
	Email               *string    `json:"email,omitempty" db:"email"`
	Phone               *string    `json:"phone,omitempty" db:"phone"`
	Name                *string    `json:"name,omitempty" db:"name"`
	Avatar              *string    `json:"avatar,omitempty" db:"avatar"`
	Gender              *string    `json:"gender,omitempty" db:"gender"`
	BirthDate           *time.Time `json:"birth_date,omitempty" db:"birth_date"`
	Address             *string    `json:"address,omitempty" db:"address"`
	PhoneCountry        *string    `json:"phone_country,omitempty" db:"phone_country"`
	PhoneNumber         *string    `json:"phone_number,omitempty" db:"phone_number"`
	LoginToken          *string    `json:"login_token,omitempty" db:"login_token"`
	LoginDate           *time.Time `json:"login_date,omitempty" db:"login_date"`
	Password            string     `json:"-" db:"password"`
	PasswordConfirm     *string    `json:"-" db:"password_confirm"`
	PasswordAttempt     *int       `json:"password_attempt,omitempty" db:"password_attempt"`
	PasswordExpired     *time.Time `json:"password_expired,omitempty" db:"password_expired"`
	SignUpFrom          *string    `json:"sign_up_from,omitempty" db:"sign_up_from"`
	IsActive            *bool      `json:"is_active,omitempty" db:"is_active"`
	IsDeleted           *bool      `json:"is_deleted,omitempty" db:"is_deleted"`
	IsEmailVerified     *bool      `json:"is_email_verified,omitempty" db:"is_email_verified"`
	IsPhoneVerified     *bool      `json:"is_phone_verified,omitempty" db:"is_phone_verified"`
	IsNotifyEmail       *bool      `json:"is_notify_email,omitempty" db:"is_notify_email"`
	IsNotifyPush        *bool      `json:"is_notify_push,omitempty" db:"is_notify_push"`
	IsNotifySms         *bool      `json:"is_notify_sms,omitempty" db:"is_notify_sms"`
	IsNotifyLine        *bool      `json:"is_notify_line,omitempty" db:"is_notify_line"`
	IsNotifyPromotion   *bool      `json:"is_notify_promotion,omitempty" db:"is_notify_promotion"`
	IsNotifyTransaction *bool      `json:"is_notify_transaction,omitempty" db:"is_notify_transaction"`
	IsNotifyNews        *bool      `json:"is_notify_news,omitempty" db:"is_notify_news"`
	TierID              *int       `json:"tier_id,omitempty" db:"tier_id"`
	Point               *int       `json:"point,omitempty" db:"point"`
	PointLifetime       *int       `json:"point_lifetime,omitempty" db:"point_lifetime"`
	CreatedAt           *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt           *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy           *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy           *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// Tier represents a member tier entity
type Tier struct {
	ID                int        `json:"id" db:"id"`
	Code              *string    `json:"code,omitempty" db:"code"`
	Name              *string    `json:"name,omitempty" db:"name"`
	Description       *string    `json:"description,omitempty" db:"description"`
	Color             *string    `json:"color,omitempty" db:"color"`
	Icon              *string    `json:"icon,omitempty" db:"icon"`
	Image             *string    `json:"image,omitempty" db:"image"`
	MinPoint          *int       `json:"min_point,omitempty" db:"min_point"`
	MaxPoint          *int       `json:"max_point,omitempty" db:"max_point"`
	DiscountPercent   *float64   `json:"discount_percent,omitempty" db:"discount_percent"`
	PointMultiplier   *float64   `json:"point_multiplier,omitempty" db:"point_multiplier"`
	IsActive          *bool      `json:"is_active,omitempty" db:"is_active"`
	Sorting           *int       `json:"sorting,omitempty" db:"sorting"`
	CreatedAt         *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt         *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy         *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy         *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// TierLanguage represents tier translations
type TierLanguage struct {
	ID          int     `json:"id" db:"id"`
	TierID      int     `json:"tier_id" db:"tier_id"`
	Language    string  `json:"language" db:"language"`
	Name        *string `json:"name,omitempty" db:"name"`
	Description *string `json:"description,omitempty" db:"description"`
}

// TierChart represents tier progression chart
type TierChart struct {
	ID        int        `json:"id" db:"id"`
	TierID    int        `json:"tier_id" db:"tier_id"`
	Point     int        `json:"point" db:"point"`
	CreatedAt *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// MemberDeleteReason represents reasons for member deletion
type MemberDeleteReason struct {
	ID        int        `json:"id" db:"id"`
	MemberID  int        `json:"member_id" db:"member_id"`
	Reason    *string    `json:"reason,omitempty" db:"reason"`
	Note      *string    `json:"note,omitempty" db:"note"`
	DeletedBy *int       `json:"deleted_by,omitempty" db:"deleted_by"`
	CreatedAt *time.Time `json:"created_at,omitempty" db:"created_at"`
}

// MemberTokenHistory represents member token history
type MemberTokenHistory struct {
	ID             int        `json:"id" db:"id"`
	MemberID       int        `json:"member_id" db:"member_id"`
	MemberToken    string     `json:"member_token" db:"member_token"`
	RefreshToken   string     `json:"refresh_token" db:"refresh_token"`
	RefreshAttempt *int       `json:"refresh_attempt,omitempty" db:"refresh_attempt"`
	RefreshExpired *time.Time `json:"refresh_expired,omitempty" db:"refresh_expired"`
	IsActive       *bool      `json:"is_active,omitempty" db:"is_active"`
	CreatedAt      *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// MemberDeviceHistory represents member device history
type MemberDeviceHistory struct {
	ID           int        `json:"id" db:"id"`
	MemberID     int        `json:"member_id" db:"member_id"`
	DeviceID     *string    `json:"device_id,omitempty" db:"device_id"`
	DeviceToken  *string    `json:"device_token,omitempty" db:"device_token"`
	DeviceType   *string    `json:"device_type,omitempty" db:"device_type"`
	DeviceName   *string    `json:"device_name,omitempty" db:"device_name"`
	DeviceModel  *string    `json:"device_model,omitempty" db:"device_model"`
	DeviceOS     *string    `json:"device_os,omitempty" db:"device_os"`
	DeviceOSVersion *string `json:"device_os_version,omitempty" db:"device_os_version"`
	AppVersion   *string    `json:"app_version,omitempty" db:"app_version"`
	IsActive     *bool      `json:"is_active,omitempty" db:"is_active"`
	CreatedAt    *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// MemberVerifyHistory represents member verification history
type MemberVerifyHistory struct {
	ID         int        `json:"id" db:"id"`
	Channel    string     `json:"channel" db:"channel"` // SMS, EMAIL
	Type       string     `json:"type" db:"type"`       // SIGN_UP, RESET_PASSWORD, etc.
	Code       string     `json:"code" db:"code"`
	MemberID   *int       `json:"member_id,omitempty" db:"member_id"`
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

// MemberNotifyHistory represents member notification history
type MemberNotifyHistory struct {
	ID           int        `json:"id" db:"id"`
	MemberID     int        `json:"member_id" db:"member_id"`
	Type         *string    `json:"type,omitempty" db:"type"`
	Channel      *string    `json:"channel,omitempty" db:"channel"`
	Title        *string    `json:"title,omitempty" db:"title"`
	Message      *string    `json:"message,omitempty" db:"message"`
	Data         *string    `json:"data,omitempty" db:"data"`
	IsRead       *bool      `json:"is_read,omitempty" db:"is_read"`
	ReadAt       *time.Time `json:"read_at,omitempty" db:"read_at"`
	IsSent       *bool      `json:"is_sent,omitempty" db:"is_sent"`
	SentAt       *time.Time `json:"sent_at,omitempty" db:"sent_at"`
	FailedReason *string    `json:"failed_reason,omitempty" db:"failed_reason"`
	CreatedAt    *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// MemberTierHistory represents member tier change history
type MemberTierHistory struct {
	ID         int        `json:"id" db:"id"`
	MemberID   int        `json:"member_id" db:"member_id"`
	FromTierID *int       `json:"from_tier_id,omitempty" db:"from_tier_id"`
	ToTierID   int        `json:"to_tier_id" db:"to_tier_id"`
	Point      *int       `json:"point,omitempty" db:"point"`
	Reason     *string    `json:"reason,omitempty" db:"reason"`
	Note       *string    `json:"note,omitempty" db:"note"`
	ChangedBy  *int       `json:"changed_by,omitempty" db:"changed_by"`
	CreatedAt  *time.Time `json:"created_at,omitempty" db:"created_at"`
}

// MemberPointHistory represents member point transaction history
type MemberPointHistory struct {
	ID              int        `json:"id" db:"id"`
	MemberID        int        `json:"member_id" db:"member_id"`
	Type            string     `json:"type" db:"type"` // EARN, REDEEM, EXPIRE, ADJUST
	Source          *string    `json:"source,omitempty" db:"source"`
	SourceID        *int       `json:"source_id,omitempty" db:"source_id"`
	Point           int        `json:"point" db:"point"`
	PointBefore     *int       `json:"point_before,omitempty" db:"point_before"`
	PointAfter      *int       `json:"point_after,omitempty" db:"point_after"`
	Description     *string    `json:"description,omitempty" db:"description"`
	Note            *string    `json:"note,omitempty" db:"note"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	IsExpired       *bool      `json:"is_expired,omitempty" db:"is_expired"`
	ProcessedBy     *int       `json:"processed_by,omitempty" db:"processed_by"`
	CreatedAt       *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// MemberProductHistory represents member product interaction history
type MemberProductHistory struct {
	ID        int        `json:"id" db:"id"`
	MemberID  int        `json:"member_id" db:"member_id"`
	ProductID int        `json:"product_id" db:"product_id"`
	Action    string     `json:"action" db:"action"` // VIEW, LIKE, PURCHASE, REVIEW
	Data      *string    `json:"data,omitempty" db:"data"`
	CreatedAt *time.Time `json:"created_at,omitempty" db:"created_at"`
}