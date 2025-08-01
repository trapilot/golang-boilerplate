package entity

import (
	"time"
)

// Notification represents a notification entity
type Notification struct {
	ID              int        `json:"id" db:"id"`
	Type            *string    `json:"type,omitempty" db:"type"`
	Channel         *string    `json:"channel,omitempty" db:"channel"` // EMAIL, SMS, PUSH, IN_APP
	Title           *string    `json:"title,omitempty" db:"title"`
	Message         *string    `json:"message,omitempty" db:"message"`
	Data            *string    `json:"data,omitempty" db:"data"`
	Recipients      *string    `json:"recipients,omitempty" db:"recipients"`
	ScheduledAt     *time.Time `json:"scheduled_at,omitempty" db:"scheduled_at"`
	SentAt          *time.Time `json:"sent_at,omitempty" db:"sent_at"`
	Status          *string    `json:"status,omitempty" db:"status"` // DRAFT, SCHEDULED, SENDING, SENT, FAILED
	IsRead          *bool      `json:"is_read,omitempty" db:"is_read"`
	IsActive        *bool      `json:"is_active,omitempty" db:"is_active"`
	TotalRecipients *int       `json:"total_recipients,omitempty" db:"total_recipients"`
	SuccessCount    *int       `json:"success_count,omitempty" db:"success_count"`
	FailureCount    *int       `json:"failure_count,omitempty" db:"failure_count"`
	OpenCount       *int       `json:"open_count,omitempty" db:"open_count"`
	ClickCount      *int       `json:"click_count,omitempty" db:"click_count"`
	CreatedAt       *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy       *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy       *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// Push represents push notification entity
type Push struct {
	ID               int        `json:"id" db:"id"`
	MemberID         *int       `json:"member_id" db:"member_id"`
	GroupID          *int       `json:"group_id" db:"group_id"`
	Type             string     `json:"type" db:"type"` // BROADCAST, TARGETED, SCHEDULED
	Title            *string    `json:"title,omitempty" db:"title"`
	Message          *string    `json:"message,omitempty" db:"message"`
	Image            *string    `json:"image,omitempty" db:"image"`
	Icon             *string    `json:"icon,omitempty" db:"icon"`
	Sound            *string    `json:"sound,omitempty" db:"sound"`
	Badge            *int       `json:"badge,omitempty" db:"badge"`
	Data             *string    `json:"data,omitempty" db:"data"`
	ActionURL        *string    `json:"action_url,omitempty" db:"action_url"`
	ActionType       *string    `json:"action_type,omitempty" db:"action_type"`
	TargetAudience   *string    `json:"target_audience,omitempty" db:"target_audience"`
	TargetConditions *string    `json:"target_conditions,omitempty" db:"target_conditions"`
	ScheduledAt      *time.Time `json:"scheduled_at,omitempty" db:"scheduled_at"`
	SentAt           *time.Time `json:"sent_at,omitempty" db:"sent_at"`
	Status           *string    `json:"status,omitempty" db:"status"` // DRAFT, SCHEDULED, SENDING, SENT, FAILED
	TotalRecipients  *int       `json:"total_recipients,omitempty" db:"total_recipients"`
	SuccessCount     *int       `json:"success_count,omitempty" db:"success_count"`
	FailureCount     *int       `json:"failure_count,omitempty" db:"failure_count"`
	OpenCount        *int       `json:"open_count,omitempty" db:"open_count"`
	ClickCount       *int       `json:"click_count,omitempty" db:"click_count"`
	IsSent           *bool      `json:"is_sent,omitempty" db:"is_sent"`
	IsActive         *bool      `json:"is_active,omitempty" db:"is_active"`
	CreatedAt        *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt        *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy        *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy        *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// PushGroup represents push notification groups
type PushGroup struct {
	ID          int        `json:"id" db:"id"`
	Name        *string    `json:"name,omitempty" db:"name"`
	Description *string    `json:"description,omitempty" db:"description"`
	Conditions  *string    `json:"conditions,omitempty" db:"conditions"`
	MemberCount *int       `json:"member_count,omitempty" db:"member_count"`
	IsActive    *bool      `json:"is_active,omitempty" db:"is_active"`
	CreatedAt   *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy   *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy   *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// PushGroupNotificationMixins represents the relationship between push groups and notifications
type PushGroupNotificationMixins struct {
	ID             int        `json:"id" db:"id"`
	PushGroupID    int        `json:"push_group_id" db:"push_group_id"`
	NotificationID int        `json:"notification_id" db:"notification_id"`
	CreatedAt      *time.Time `json:"created_at,omitempty" db:"created_at"`
}

// PushHistory represents push notification delivery history
type PushHistory struct {
	ID           int        `json:"id" db:"id"`
	PushID       int        `json:"push_id" db:"push_id"`
	MemberID     *int       `json:"member_id,omitempty" db:"member_id"`
	DeviceToken  *string    `json:"device_token,omitempty" db:"device_token"`
	Status       *string    `json:"status,omitempty" db:"status"` // SENT, DELIVERED, FAILED, OPENED, CLICKED
	ErrorMessage *string    `json:"error_message,omitempty" db:"error_message"`
	RetryCount   int        `json:"retry_count,omitempty" db:"retry_count"`
	SentAt       *time.Time `json:"sent_at,omitempty" db:"sent_at"`
	FailedAt     *time.Time `json:"failed_at,omitempty" db:"failed_at"`
	DeliveredAt  *time.Time `json:"delivered_at,omitempty" db:"delivered_at"`
	OpenedAt     *time.Time `json:"opened_at,omitempty" db:"opened_at"`
	ClickedAt    *time.Time `json:"clicked_at,omitempty" db:"clicked_at"`
	CreatedAt    *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}
