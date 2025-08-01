package cache

import (
	"errors"
	"fmt"
)

// Common cache errors
var (
	ErrNotFound = errors.New("cache: key not found")
	ErrExpired  = errors.New("cache: key expired")
)

// CacheError represents a cache operation error
type CacheError struct {
	Operation string
	Err       error
}

func (e *CacheError) Error() string {
	return fmt.Sprintf("cache %s error: %v", e.Operation, e.Err)
}

func (e *CacheError) Unwrap() error {
	return e.Err
}

// NewCacheError creates a new cache error
func NewCacheError(operation string, err error) *CacheError {
	return &CacheError{
		Operation: operation,
		Err:       err,
	}
}