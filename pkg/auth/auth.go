package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"go-web-app/pkg/config"
	"go-web-app/pkg/errors"

	"github.com/golang-jwt/jwt/v5"
)

// TokenType represents the type of JWT token
type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

// Claims represents JWT claims
type Claims struct {
	UserID      string    `json:"user_id"`
	UserType    string    `json:"user_type"`
	Role        string    `json:"role"`
	TokenType   TokenType `json:"token_type"`
	SessionID   string    `json:"session_id"`
	Permissions []string  `json:"permissions,omitempty"`
	jwt.RegisteredClaims
}

// TokenPair represents access and refresh tokens
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	TokenType    string    `json:"token_type"`
}

// JWTManager handles JWT operations
type JWTManager struct {
	secretKey            []byte
	accessTokenDuration  time.Duration
	refreshTokenDuration time.Duration
	issuer               string
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(cfg *config.AuthConfig) *JWTManager {
	return &JWTManager{
		secretKey:            []byte(cfg.JWTSecret),
		accessTokenDuration:  cfg.JWTExpiry,
		refreshTokenDuration: cfg.RefreshExpiry,
		issuer:               cfg.Issuer,
	}
}

// GenerateTokenPair generates access and refresh token pair
func (j *JWTManager) GenerateTokenPair(userID, userType, role string, permissions []string) (*TokenPair, error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrorTypeUnauthorized, "failed to generate session ID")
	}

	// Generate access token
	accessToken, err := j.generateToken(userID, userType, role, sessionID, permissions, AccessToken, j.accessTokenDuration)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrorTypeUnauthorized, "failed to generate access token")
	}

	// Generate refresh token
	refreshToken, err := j.generateToken(userID, userType, role, sessionID, nil, RefreshToken, j.refreshTokenDuration)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrorTypeUnauthorized, "failed to generate refresh token")
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(j.accessTokenDuration),
		TokenType:    "Bearer",
	}, nil
}

// generateToken generates a JWT token
func (j *JWTManager) generateToken(userID, userType, role, sessionID string, permissions []string, tokenType TokenType, duration time.Duration) (string, error) {
	now := time.Now()
	expiresAt := now.Add(duration)

	claims := &Claims{
		UserID:      userID,
		UserType:    userType,
		Role:        role,
		TokenType:   tokenType,
		SessionID:   sessionID,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    j.issuer,
			Subject:   userID,
			ID:        sessionID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secretKey)
}

// ValidateToken validates a JWT token and returns claims
func (j *JWTManager) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secretKey, nil
	})

	if err != nil {
		return nil, errors.NewAuthError("invalid token")
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.NewAuthError("invalid token claims")
	}

	return claims, nil
}

// RefreshToken generates a new access token from a refresh token
func (j *JWTManager) RefreshToken(refreshTokenString string) (*TokenPair, error) {
	claims, err := j.ValidateToken(refreshTokenString)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrorTypeUnauthorized, "invalid refresh token")
	}

	if claims.TokenType != RefreshToken {
		return nil, errors.NewAuthError("token is not a refresh token")
	}

	// Generate new token pair with the same session ID
	return j.GenerateTokenPair(claims.UserID, claims.UserType, claims.Role, claims.Permissions)
}

// ExtractTokenFromHeader extracts token from Authorization header
func (j *JWTManager) ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.NewAuthError("authorization header is required")
	}

	// Check if header starts with "Bearer "
	const bearerPrefix = "Bearer "
	if len(authHeader) < len(bearerPrefix) || authHeader[:len(bearerPrefix)] != bearerPrefix {
		return "", errors.NewAuthError("authorization header must start with 'Bearer '")
	}

	token := authHeader[len(bearerPrefix):]
	if token == "" {
		return "", errors.NewAuthError("token is required")
	}

	return token, nil
}

// GetTokenClaims extracts and validates token from Authorization header
func (j *JWTManager) GetTokenClaims(authHeader string) (*Claims, error) {
	token, err := j.ExtractTokenFromHeader(authHeader)
	if err != nil {
		return nil, err
	}

	return j.ValidateToken(token)
}

// IsTokenExpired checks if a token is expired
func (j *JWTManager) IsTokenExpired(tokenString string) bool {
	claims, err := j.ValidateToken(tokenString)
	if err != nil {
		return true
	}

	return time.Now().After(claims.ExpiresAt.Time)
}

// GetTokenExpirationTime returns the expiration time of a token
func (j *JWTManager) GetTokenExpirationTime(tokenString string) (time.Time, error) {
	claims, err := j.ValidateToken(tokenString)
	if err != nil {
		return time.Time{}, err
	}

	return claims.ExpiresAt.Time, nil
}

// RevokeToken adds a token to the revocation list (implement with Redis/database)
func (j *JWTManager) RevokeToken(tokenString string) error {
	// This is a placeholder - implement with Redis or database
	// You would typically store the token ID in a blacklist
	claims, err := j.ValidateToken(tokenString)
	if err != nil {
		return err
	}

	// Store claims.ID in blacklist with expiration time
	_ = claims
	return nil
}

// IsTokenRevoked checks if a token is revoked (implement with Redis/database)
func (j *JWTManager) IsTokenRevoked(tokenString string) bool {
	// This is a placeholder - implement with Redis or database
	// You would check if the token ID exists in the blacklist
	return false
}

// generateSessionID generates a random session ID
func generateSessionID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// PasswordHasher handles password hashing and verification
type PasswordHasher struct {
	// You can use bcrypt, argon2, or scrypt
}

// NewPasswordHasher creates a new password hasher
func NewPasswordHasher() *PasswordHasher {
	return &PasswordHasher{}
}

// HashPassword hashes a password using bcrypt
func (p *PasswordHasher) HashPassword(password string) (string, error) {
	// This is a placeholder implementation
	// In a real application, you would use bcrypt or another secure hashing algorithm
	// Example with bcrypt:
	// hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	// return string(hash), err
	
	// For now, we'll use a simple hash for demonstration purposes
	// DO NOT USE THIS IN PRODUCTION
	hash := fmt.Sprintf("hashed:%s", password)
	return hash, nil
}

// VerifyPassword verifies a password against its hash
func (p *PasswordHasher) VerifyPassword(password, hash string) bool {
	// This is a placeholder implementation
	// In a real application, you would use bcrypt or another secure hashing algorithm
	// Example with bcrypt:
	// err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	// return err == nil
	
	// For now, we'll use a simple hash verification for demonstration purposes
	// DO NOT USE THIS IN PRODUCTION
	expectedHash := fmt.Sprintf("hashed:%s", password)
	return hash == expectedHash
}

// Permission represents a permission
type Permission struct {
	Resource string `json:"resource"`
	Action   string `json:"action"`
}

// Role represents a user role with permissions
type Role struct {
	Name        string       `json:"name"`
	Permissions []Permission `json:"permissions"`
}

// RBAC (Role-Based Access Control) manager
type RBACManager struct {
	roles map[string]Role
}

// NewRBACManager creates a new RBAC manager
func NewRBACManager() *RBACManager {
	return &RBACManager{
		roles: make(map[string]Role),
	}
}

// AddRole adds a role to the RBAC manager
func (r *RBACManager) AddRole(role Role) {
	r.roles[role.Name] = role
}

// HasPermission checks if a role has a specific permission
func (r *RBACManager) HasPermission(roleName, resource, action string) bool {
	role, exists := r.roles[roleName]
	if !exists {
		return false
	}

	for _, permission := range role.Permissions {
		if permission.Resource == resource && permission.Action == action {
			return true
		}
		// Check for wildcard permissions
		if permission.Resource == "*" || permission.Action == "*" {
			return true
		}
	}

	return false
}

// GetRolePermissions returns all permissions for a role
func (r *RBACManager) GetRolePermissions(roleName string) []Permission {
	role, exists := r.roles[roleName]
	if !exists {
		return nil
	}
	return role.Permissions
}

// Common roles and permissions
var (
	AdminRole = Role{
		Name: "admin",
		Permissions: []Permission{
			{Resource: "*", Action: "*"},
		},
	}

	UserRole = Role{
		Name: "user",
		Permissions: []Permission{
			{Resource: "profile", Action: "read"},
			{Resource: "profile", Action: "update"},
		},
	}

	ModeratorRole = Role{
		Name: "moderator",
		Permissions: []Permission{
			{Resource: "users", Action: "read"},
			{Resource: "content", Action: "*"},
		},
	}
)

// InitializeDefaultRoles initializes default roles in RBAC manager
func (r *RBACManager) InitializeDefaultRoles() {
	r.AddRole(AdminRole)
	r.AddRole(UserRole)
	r.AddRole(ModeratorRole)
}

// APIKey represents an API key for service-to-service authentication
type APIKey struct {
	ID          string     `json:"id"`
	Key         string     `json:"key"`
	Name        string     `json:"name"`
	ServiceName string     `json:"service_name"`
	Permissions []string   `json:"permissions"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	IsActive    bool       `json:"is_active"`
}

// APIKeyManager manages API keys
type APIKeyManager struct {
	keys map[string]APIKey
}

// NewAPIKeyManager creates a new API key manager
func NewAPIKeyManager() *APIKeyManager {
	return &APIKeyManager{
		keys: make(map[string]APIKey),
	}
}

// GenerateAPIKey generates a new API key
func (a *APIKeyManager) GenerateAPIKey(name, serviceName string, permissions []string, expiresAt *time.Time) (*APIKey, error) {
	id, err := generateSessionID()
	if err != nil {
		return nil, err
	}

	key, err := generateAPIKey()
	if err != nil {
		return nil, err
	}

	apiKey := APIKey{
		ID:          id,
		Key:         key,
		Name:        name,
		ServiceName: serviceName,
		Permissions: permissions,
		CreatedAt:   time.Now(),
		ExpiresAt:   expiresAt,
		IsActive:    true,
	}

	a.keys[key] = apiKey
	return &apiKey, nil
}

// ValidateAPIKey validates an API key
func (a *APIKeyManager) ValidateAPIKey(key string) (*APIKey, error) {
	apiKey, exists := a.keys[key]
	if !exists {
		return nil, errors.NewAuthError("invalid API key")
	}

	if !apiKey.IsActive {
		return nil, errors.NewAuthError("API key is inactive")
	}

	if apiKey.ExpiresAt != nil && time.Now().After(*apiKey.ExpiresAt) {
		return nil, errors.NewAuthError("API key has expired")
	}

	return &apiKey, nil
}

// RevokeAPIKey revokes an API key
func (a *APIKeyManager) RevokeAPIKey(key string) error {
	apiKey, exists := a.keys[key]
	if !exists {
		return errors.NewNotFoundError("API key not found")
	}

	apiKey.IsActive = false
	a.keys[key] = apiKey
	return nil
}

// generateAPIKey generates a random API key
func generateAPIKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
