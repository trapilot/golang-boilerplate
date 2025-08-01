package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// Common error types
var (
	// Domain errors
	ErrNotFound           = errors.New("resource not found")
	ErrAlreadyExists      = errors.New("resource already exists")
	ErrInvalidInput       = errors.New("invalid input")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrConflict           = errors.New("conflict")
	ErrInternalError      = errors.New("internal server error")
	ErrServiceUnavailable = errors.New("service unavailable")

	// Database errors
	ErrDatabaseConnection  = errors.New("database connection failed")
	ErrDatabaseQuery       = errors.New("database query failed")
	ErrDatabaseTransaction = errors.New("database transaction failed")
	ErrRecordNotFound      = errors.New("record not found")
	ErrDuplicateKey        = errors.New("duplicate key violation")

	// Cache errors
	ErrCacheConnection = errors.New("cache connection failed")
	ErrCacheOperation  = errors.New("cache operation failed")

	// Event errors
	ErrEventPublish   = errors.New("failed to publish event")
	ErrEventSubscribe = errors.New("failed to subscribe to event")

	// Auth errors
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenExpired       = errors.New("token expired")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// ErrorType represents the type of error
type ErrorType string

const (
	ErrorTypeValidation      ErrorType = "validation"
	ErrorTypeDatabase        ErrorType = "database"
	ErrorTypeCache           ErrorType = "cache"
	ErrorTypeAuth            ErrorType = "auth"
	ErrorTypeExternal        ErrorType = "external"
	ErrorTypeInternal        ErrorType = "internal"
	ErrorTypeNotFound        ErrorType = "not_found"
	ErrorTypeBadRequest      ErrorType = "bad_request"
	ErrorTypeConflict        ErrorType = "conflict"
	ErrorTypeUnauthorized    ErrorType = "unauthorized"
	ErrorTypeForbidden       ErrorType = "forbidden"
	ErrorTypeTooManyRequests ErrorType = "too_many_requests"
	ErrorTypeGatewayTimeout  ErrorType = "gateway_timeout"
)

// AppError represents an application error with additional context
type AppError struct {
	Type       ErrorType              `json:"type"`
	Message    string                 `json:"message"`
	Code       string                 `json:"code,omitempty"`
	Details    map[string]interface{} `json:"details,omitempty"`
	Cause      error                  `json:"-"`
	StatusCode int                    `json:"-"`
}

// func FormatValidationErrors(err error) []ValidationError {
// 	var validationErrors []ValidationError

// 	if validationErr, ok := err.(validator.ValidationErrors); ok {
// 		for _, fieldErr := range validationErr {
// 			validationErrors = append(validationErrors, ValidationError{
// 				Field:   getJSONFieldName(fieldErr),
// 				Tag:     fieldErr.Tag(),
// 				Value:   fieldErr.Param(),
// 				Message: getValidationMessage(fieldErr),
// 			})
// 		}
// 	}

// 	return validationErrors
// }

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

// Unwrap returns the underlying error
func (e *AppError) Unwrap() error {
	return e.Cause
}

// WithDetails adds details to the error
func (e *AppError) WithDetails(details map[string]interface{}) *AppError {
	e.Details = details
	return e
}

// WithDetail adds a single detail to the error
func (e *AppError) WithDetail(key string, value interface{}) *AppError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

// WithCode sets the error code
func (e *AppError) WithCode(code string) *AppError {
	e.Code = code
	return e
}

// New creates a new AppError
func NewError(errorType ErrorType, message string) *AppError {
	return &AppError{
		Type:       errorType,
		Message:    message,
		StatusCode: getDefaultStatusCode(errorType),
	}
}

// Wrap wraps an existing error with additional context
func Wrap(err error, errorType ErrorType, message string) *AppError {
	return &AppError{
		Type:       errorType,
		Message:    message,
		Cause:      err,
		StatusCode: getDefaultStatusCode(errorType),
	}
}

// Wrapf wraps an existing error with formatted message
func Wrapf(err error, errorType ErrorType, format string, args ...interface{}) *AppError {
	return Wrap(err, errorType, fmt.Sprintf(format, args...))
}

// NewValidationError creates a validation error
func NewValidationError(message string) *AppError {
	return NewError(ErrorTypeValidation, message).WithCode("VALIDATION_ERROR")
}

// NewNotFoundError creates a not found error
func NewNotFoundError(resource string) *AppError {
	return NewError(ErrorTypeNotFound, fmt.Sprintf("%s not found", resource)).WithCode("NOT_FOUND")
}

// NewConflictError creates a conflict error
func NewConflictError(message string) *AppError {
	return NewError(ErrorTypeConflict, message).WithCode("CONFLICT")
}

// NewUnauthorizedError creates an unauthorized error
func NewUnauthorizedError(message string) *AppError {
	return NewError(ErrorTypeUnauthorized, message).WithCode("UNAUTHORIZED")
}

// NewUnauthorizedError creates an unauthorized error
func NewBadRequestError(message string) *AppError {
	return NewError(ErrorTypeBadRequest, message).WithCode("BAD_REQUEST")
}

// NewForbiddenError creates a forbidden error
func NewForbiddenError(message string) *AppError {
	return NewError(ErrorTypeForbidden, message).WithCode("FORBIDDEN")
}

// NewTooManyRequestsError creates a too many requests error
func NewTooManyRequestsError(message string) *AppError {
	return NewError(ErrorTypeTooManyRequests, message).WithCode("TOO_MANY_REQUESTS")
}

// ErrorTypeGatewayTimeout creates a gatewat timeout error
func NewGatewayTimeoutError(message string) *AppError {
	return NewError(ErrorTypeGatewayTimeout, message).WithCode("GATEWAY_TIMEOUT")
}

// NewInternalError creates an internal server error
func NewInternalError(message string) *AppError {
	return NewError(ErrorTypeInternal, message).WithCode("INTERNAL_ERROR")
}

// NewDatabaseError creates a database error
func NewDatabaseError(message string) *AppError {
	return NewError(ErrorTypeDatabase, message).WithCode("DATABASE_ERROR")
}

// NewCacheError creates a cache error
func NewCacheError(message string) *AppError {
	return NewError(ErrorTypeCache, message).WithCode("CACHE_ERROR")
}

// NewAuthError creates an authentication error
func NewAuthError(message string) *AppError {
	return NewError(ErrorTypeAuth, message).WithCode("AUTH_ERROR")
}

// NewExternalError creates an external service error
func NewExternalError(service, message string) *AppError {
	return NewError(ErrorTypeExternal, message).
		WithCode("EXTERNAL_ERROR").
		WithDetail("service", service)
}

// getDefaultStatusCode returns the default HTTP status code for an error type
func getDefaultStatusCode(errorType ErrorType) int {
	switch errorType {
	case ErrorTypeValidation:
		return http.StatusBadRequest
	case ErrorTypeNotFound:
		return http.StatusNotFound
	case ErrorTypeConflict:
		return http.StatusConflict
	case ErrorTypeTooManyRequests:
		return http.StatusTooManyRequests
	case ErrorTypeGatewayTimeout:
		return http.StatusGatewayTimeout
	case ErrorTypeUnauthorized:
		return http.StatusUnauthorized
	case ErrorTypeForbidden:
		return http.StatusForbidden
	case ErrorTypeDatabase, ErrorTypeCache, ErrorTypeInternal:
		return http.StatusInternalServerError
	case ErrorTypeExternal:
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}

// IsType checks if an error is of a specific type
func IsType(err error, errorType ErrorType) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Type == errorType
	}
	return false
}

// IsAppError checks if an error is an AppError and returns it.
func IsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}

// IsValidationError checks if an error is an ValidationError and returns it.
func IsValidationError(err error) (*ValidationErrors, bool) {
	var ve *ValidationErrors
	if errors.As(err, &ve) {
		return ve, true
	}
	return nil, false
}

// GetStatusCode returns the HTTP status code for an error
func GetStatusCode(err error) int {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.StatusCode
	}
	return http.StatusInternalServerError
}

// GetErrorResponse creates an error response for HTTP APIs
func GetErrorResponse(err error) map[string]interface{} {
	var appErr *AppError
	if errors.As(err, &appErr) {
		response := map[string]interface{}{
			"error": map[string]interface{}{
				"type":    appErr.Type,
				"message": appErr.Message,
			},
		}

		if appErr.Code != "" {
			response["error"].(map[string]interface{})["code"] = appErr.Code
		}

		if appErr.Details != nil {
			response["error"].(map[string]interface{})["details"] = appErr.Details
		}

		return response
	}

	// Fallback for non-AppError errors
	return map[string]interface{}{
		"error": map[string]interface{}{
			"type":    ErrorTypeInternal,
			"message": err.Error(),
			"code":    "INTERNAL_ERROR",
		},
	}
}

// ValidationError represents a field validation error
type ValidationError struct {
	Field   string      `json:"field"`
	Message string      `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

// ValidationErrors represents multiple validation errors
type ValidationErrors []ValidationError

// Error implements the error interface
func (ve ValidationErrors) Error() string {
	if len(ve) == 0 {
		return "validation failed"
	}
	return fmt.Sprintf("validation failed: %s", ve[0].Message)
}

// NewValidationErrors creates a new validation errors collection
func NewValidationErrors(errors ...ValidationError) *AppError {
	return NewValidationError("validation failed").
		WithDetails(map[string]interface{}{
			"fields": errors,
		})
}

// AddValidationError adds a validation error to an existing AppError
func AddValidationError(appErr *AppError, field, message string, value interface{}) *AppError {
	if appErr.Details == nil {
		appErr.Details = make(map[string]interface{})
	}

	var fields []ValidationError
	if existing, ok := appErr.Details["fields"].([]ValidationError); ok {
		fields = existing
	}

	fields = append(fields, ValidationError{
		Field:   field,
		Message: message,
		Value:   value,
	})

	appErr.Details["fields"] = fields
	return appErr
}

// CustomError represents a custom application error.
type CustomError struct {
	Code    string
	Message string
	Err     error
}

// Error returns the error message.
func (e *CustomError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// NewCustomError creates a new CustomError.
func NewCustomError(code, message string, err error) *CustomError {
	return &CustomError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// IsCustomError checks if an error is a CustomError with a specific code.
func IsCustomError(err error, code string) bool {
	if ce, ok := err.(*CustomError); ok {
		return ce.Code == code
	}
	return false
}
