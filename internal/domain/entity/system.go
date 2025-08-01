package entity

import (
	"time"
)

// Setting represents system settings
type Setting struct {
	ID          int        `json:"id" db:"id"`
	Category    *string    `json:"category,omitempty" db:"category"`
	Key         string     `json:"key" db:"key"`
	Value       *string    `json:"value,omitempty" db:"value"`
	Type        *string    `json:"type,omitempty" db:"type"` // STRING, INTEGER, BOOLEAN, JSON, etc.
	Description *string    `json:"description,omitempty" db:"description"`
	IsPublic    *bool      `json:"is_public,omitempty" db:"is_public"`
	IsEditable  *bool      `json:"is_editable,omitempty" db:"is_editable"`
	Validation  *string    `json:"validation,omitempty" db:"validation"`
	Options     *string    `json:"options,omitempty" db:"options"`
	Sorting     *int       `json:"sorting,omitempty" db:"sorting"`
	CreatedAt   *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy   *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy   *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// Media represents media files
type Media struct {
	ID           int        `json:"id" db:"id"`
	Type         string     `json:"type" db:"type"` // IMAGE, VIDEO, AUDIO, DOCUMENT
	Name         *string    `json:"name,omitempty" db:"name"`
	OriginalName *string    `json:"original_name,omitempty" db:"original_name"`
	Path         *string    `json:"path,omitempty" db:"path"`
	URL          *string    `json:"url,omitempty" db:"url"`
	MimeType     *string    `json:"mime_type,omitempty" db:"mime_type"`
	Size         *int64     `json:"size,omitempty" db:"size"`
	Width        *int       `json:"width,omitempty" db:"width"`
	Height       *int       `json:"height,omitempty" db:"height"`
	Duration     *int       `json:"duration,omitempty" db:"duration"`
	Alt          *string    `json:"alt,omitempty" db:"alt"`
	Caption      *string    `json:"caption,omitempty" db:"caption"`
	Description  *string    `json:"description,omitempty" db:"description"`
	Tags         *string    `json:"tags,omitempty" db:"tags"`
	Metadata     *string    `json:"metadata,omitempty" db:"metadata"`
	IsActive     *bool      `json:"is_active,omitempty" db:"is_active"`
	IsPublic     *bool      `json:"is_public,omitempty" db:"is_public"`
	UploadedBy   *int       `json:"uploaded_by,omitempty" db:"uploaded_by"`
	CreatedAt    *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// ApiKey represents API keys
type ApiKey struct {
	ID          int        `json:"id" db:"id"`
	Name        *string    `json:"name,omitempty" db:"name"`
	Key         string     `json:"key" db:"key"`
	Secret      *string    `json:"secret,omitempty" db:"secret"`
	Type        *string    `json:"type,omitempty" db:"type"`
	Permissions *string    `json:"permissions,omitempty" db:"permissions"`
	RateLimit   *int       `json:"rate_limit,omitempty" db:"rate_limit"`
	IsActive    *bool      `json:"is_active,omitempty" db:"is_active"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty" db:"last_used_at"`
	UsageCount  *int       `json:"usage_count,omitempty" db:"usage_count"`
	CreatedAt   *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy   *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy   *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// ApiVersion represents API versions
type ApiVersion struct {
	ID           int        `json:"id" db:"id"`
	Version      string     `json:"version" db:"version"`
	Name         *string    `json:"name,omitempty" db:"name"`
	Description  *string    `json:"description,omitempty" db:"description"`
	IsActive     *bool      `json:"is_active,omitempty" db:"is_active"`
	IsDefault    *bool      `json:"is_default,omitempty" db:"is_default"`
	IsDeprecated *bool      `json:"is_deprecated,omitempty" db:"is_deprecated"`
	DeprecatedAt *time.Time `json:"deprecated_at,omitempty" db:"deprecated_at"`
	SunsetAt     *time.Time `json:"sunset_at,omitempty" db:"sunset_at"`
	CreatedAt    *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	CreatedBy    *int       `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy    *int       `json:"updated_by,omitempty" db:"updated_by"`
}

// Country represents countries
type Country struct {
	ID             int     `json:"id" db:"id"`
	Code           string  `json:"code" db:"code"`
	Name           *string `json:"name,omitempty" db:"name"`
	NativeName     *string `json:"native_name,omitempty" db:"native_name"`
	PhoneCode      *string `json:"phone_code,omitempty" db:"phone_code"`
	Currency       *string `json:"currency,omitempty" db:"currency"`
	CurrencyName   *string `json:"currency_name,omitempty" db:"currency_name"`
	CurrencySymbol *string `json:"currency_symbol,omitempty" db:"currency_symbol"`
	Flag           *string `json:"flag,omitempty" db:"flag"`
	IsActive       *bool   `json:"is_active,omitempty" db:"is_active"`
	Sorting        *int    `json:"sorting,omitempty" db:"sorting"`
}

// District represents districts/states/provinces
type District struct {
	ID        int     `json:"id" db:"id"`
	CountryID int     `json:"country_id" db:"country_id"`
	Code      *string `json:"code,omitempty" db:"code"`
	Name      *string `json:"name,omitempty" db:"name"`
	Type      *string `json:"type,omitempty" db:"type"` // STATE, PROVINCE, REGION, etc.
	IsActive  *bool   `json:"is_active,omitempty" db:"is_active"`
	Sorting   *int    `json:"sorting,omitempty" db:"sorting"`
}

// Fact represents business facts/analytics
type Fact struct {
	ID           int        `json:"id" db:"id"`
	Type         *string    `json:"type,omitempty" db:"type"`
	Category     *string    `json:"category,omitempty" db:"category"`
	Key          string     `json:"key" db:"key"`
	Value        *string    `json:"value,omitempty" db:"value"`
	NumericValue *float64   `json:"numeric_value,omitempty" db:"numeric_value"`
	Date         *time.Time `json:"date,omitempty" db:"date"`
	Period       *string    `json:"period,omitempty" db:"period"` // DAILY, WEEKLY, MONTHLY, YEARLY
	Metadata     *string    `json:"metadata,omitempty" db:"metadata"`
	CreatedAt    *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// SlipCounter represents slip/document counters
type SlipCounter struct {
	ID        int        `json:"id" db:"id"`
	Type      string     `json:"type" db:"type"` // ORDER, INVOICE, RECEIPT, etc.
	Prefix    *string    `json:"prefix,omitempty" db:"prefix"`
	Counter   int        `json:"counter" db:"counter"`
	Length    *int       `json:"length,omitempty" db:"length"`
	Year      *int       `json:"year,omitempty" db:"year"`
	Month     *int       `json:"month,omitempty" db:"month"`
	CreatedAt *time.Time `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty" db:"updated_at"`
}

// AuditLogHttp represents HTTP audit logs
type AuditLogHttp struct {
	ID              int        `json:"id" db:"id"`
	UserID          *int       `json:"user_id,omitempty" db:"user_id"`
	MemberID        *int       `json:"member_id,omitempty" db:"member_id"`
	IP              *string    `json:"ip,omitempty" db:"ip"`
	Method          *string    `json:"method,omitempty" db:"method"`
	URL             *string    `json:"url,omitempty" db:"url"`
	UserAgent       *string    `json:"user_agent,omitempty" db:"user_agent"`
	RequestHeaders  *string    `json:"request_headers,omitempty" db:"request_headers"`
	RequestBody     *string    `json:"request_body,omitempty" db:"request_body"`
	ResponseStatus  *int       `json:"response_status,omitempty" db:"response_status"`
	ResponseHeaders *string    `json:"response_headers,omitempty" db:"response_headers"`
	ResponseBody    *string    `json:"response_body,omitempty" db:"response_body"`
	Duration        *int       `json:"duration,omitempty" db:"duration"`
	CreatedAt       *time.Time `json:"created_at,omitempty" db:"created_at"`
}

// AuditLogMysql represents MySQL audit logs
type AuditLogMysql struct {
	ID        int        `json:"id" db:"id"`
	UserID    *int       `json:"user_id,omitempty" db:"user_id"`
	Table     *string    `json:"table,omitempty" db:"table"`
	Action    *string    `json:"action,omitempty" db:"action"` // INSERT, UPDATE, DELETE
	RecordID  *string    `json:"record_id,omitempty" db:"record_id"`
	OldValues *string    `json:"old_values,omitempty" db:"old_values"`
	NewValues *string    `json:"new_values,omitempty" db:"new_values"`
	Query     *string    `json:"query,omitempty" db:"query"`
	CreatedAt *time.Time `json:"created_at,omitempty" db:"created_at"`
}
