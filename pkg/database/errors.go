package database

import (
	"errors"
	"fmt"
)

// ErrorType represents the type of infrastructure error
type ErrorType string

// Common infrastructure errors
var (
	ErrNotFound          = errors.New("record not found")
	ErrNotConnected      = errors.New("not connected")
	ErrUnsupportedDriver = errors.New("unsupported database driver")
)

const (
	ErrorTypeDatabase    ErrorType = "database"
	ErrorTypePool        ErrorType = "pool"
	ErrorTypeTransaction ErrorType = "transaction"
	ErrorTypeConnection  ErrorType = "connection"
	ErrorTypeValidation  ErrorType = "validation"
)

type DatabaseError struct {
	Type      ErrorType              `json:"type"`
	Operation string                 `json:"operation"`
	Component string                 `json:"component,omitempty"`
	Message   string                 `json:"message"`
	Err       error                  `json:"-"`
	Code      string                 `json:"code,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

func (e *DatabaseError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s error in %s: %s", e.Type, e.Operation, e.Message)
	}
	if e.Err != nil {
		return fmt.Sprintf("%s error in %s: %v", e.Type, e.Operation, e.Err)
	}
	return fmt.Sprintf("%s error in %s", e.Type, e.Operation)
}

// NewPoolError creates a new pool error
func NewPoolError(operation string, err error) *DatabaseError {
	return &DatabaseError{
		Type:      ErrorTypePool,
		Operation: operation,
		Err:       err,
	}
}

// NewTransactionError creates a new transaction error
func NewTransactionError(operation string, err error) *DatabaseError {
	return &DatabaseError{
		Type:      ErrorTypeTransaction,
		Operation: operation,
		Err:       err,
	}
}

// NewConnectionError creates a new connection error
func NewConnectionError(operation string, err error) *DatabaseError {
	return &DatabaseError{
		Type:      ErrorTypeConnection,
		Operation: operation,
		Err:       err,
	}
}

// NewDatabaseError creates a new database error
func NewDatabaseError(operation string, err error) *DatabaseError {
	return &DatabaseError{
		Type:      ErrorTypeDatabase,
		Operation: operation,
		Err:       err,
	}
}

// NewValidationError creates a new validation error
func NewValidationError(operation string, err error) *DatabaseError {
	return &DatabaseError{
		Type:      ErrorTypeValidation,
		Operation: operation,
		Err:       err,
	}
}
