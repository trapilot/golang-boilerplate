package auth

import (
	"fmt"
)

// Service defines the authentication service interface
type Service interface {
	// HashPassword hashes a password
	HashPassword(password string) (string, error)
	
	// VerifyPassword verifies a password against its hash
	VerifyPassword(password, hash string) bool
	
	// GenerateToken generates a token for a user
	GenerateToken(userID int) (string, error)
}

// Ensure JWTManager implements Service
var _ Service = (*JWTManager)(nil)

// HashPassword implements the Service interface
func (j *JWTManager) HashPassword(password string) (string, error) {
	// Create a password hasher
	hasher := NewPasswordHasher()
	return hasher.HashPassword(password)
}

// VerifyPassword implements the Service interface
func (j *JWTManager) VerifyPassword(password, hash string) bool {
	// Create a password hasher
	hasher := NewPasswordHasher()
	return hasher.VerifyPassword(password, hash)
}

// GenerateToken implements the Service interface
func (j *JWTManager) GenerateToken(userID int) (string, error) {
	// Convert userID to string
	userIDStr := fmt.Sprintf("%d", userID)
	
	// Generate token pair
	tokenPair, err := j.GenerateTokenPair(userIDStr, "user", "user", nil)
	if err != nil {
		return "", err
	}
	
	return tokenPair.AccessToken, nil
}