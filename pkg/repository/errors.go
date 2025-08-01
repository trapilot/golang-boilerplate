package repository

import (
	"errors"
	"fmt"
)

// Common infrastructure errors
var (
	ErrInvalidQuery = errors.New("invalid query")
	ErrNotFound     = errors.New("record not found")
)

// ErrorType represents the type of infrastructure error
type ErrorType string

const (
	ErrorTypeQuery      ErrorType = "query"
	ErrorTypeConnection ErrorType = "connection"
)

// RepositoryError represents an infrastructure-specific error
type RepositoryError struct {
	Type      ErrorType              `json:"type"`
	Operation string                 `json:"operation"`
	Component string                 `json:"component,omitempty"`
	Message   string                 `json:"message"`
	Err       error                  `json:"-"`
	Code      string                 `json:"code,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

func (e *RepositoryError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s error in %s: %s", e.Type, e.Operation, e.Message)
	}
	if e.Err != nil {
		return fmt.Sprintf("%s error in %s: %v", e.Type, e.Operation, e.Err)
	}
	return fmt.Sprintf("%s error in %s", e.Type, e.Operation)
}

// NewQueryError creates a new query error
func NewQueryError(operation string, err error) *RepositoryError {
	return &RepositoryError{
		Type:      ErrorTypeQuery,
		Operation: operation,
		Err:       err,
	}
}

// NewRepositoryError creates a new connection error
func NewRepositoryError(operation string, err error) *RepositoryError {
	return &RepositoryError{
		Type:      ErrorTypeConnection,
		Operation: operation,
		Err:       err,
	}
}
