package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"

	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/logger"
)

// Claims represents JWT claims
type Claims struct {
	UserID string   `json:"user_id"`
	Email  string   `json:"email"`
	Roles  []string `json:"roles"`
	Scope  []string `json:"scope"`
	jwt.RegisteredClaims
}

// TokenPair represents access and refresh tokens
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	TokenType    string    `json:"token_type"`
}

// JWTManager handles JWT token operations
type JWTManager struct {
	secretKey     string
	expiration    time.Duration
	refreshExpiry time.Duration
	issuer        string
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(cfg config.JWTConfig) *JWTManager {
	refreshExpiry := cfg.Expiration * 7 // Refresh tokens last 7x longer

	return &JWTManager{
		secretKey:     cfg.Secret,
		expiration:    cfg.Expiration,
		refreshExpiry: refreshExpiry,
		issuer:        "cinematique",
	}
}

// GenerateTokenPair creates access and refresh tokens
func (j *JWTManager) GenerateTokenPair(userID, email string, roles []string) (*TokenPair, error) {
	now := time.Now()
	expiresAt := now.Add(j.expiration)

	// Create access token
	accessClaims := &Claims{
		UserID: userID,
		Email:  email,
		Roles:  roles,
		Scope:  []string{"read", "write"},
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        generateTokenID(),
			Issuer:    j.issuer,
			Subject:   userID,
			Audience:  []string{"cinematique-api"},
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(j.secretKey))
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Create refresh token
	refreshClaims := &Claims{
		UserID: userID,
		Email:  email,
		Roles:  roles,
		Scope:  []string{"refresh"},
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        generateTokenID(),
			Issuer:    j.issuer,
			Subject:   userID,
			Audience:  []string{"cinematique-api"},
			ExpiresAt: jwt.NewNumericDate(now.Add(j.refreshExpiry)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(j.secretKey))
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	logger.GetLogger().Info("Token pair generated",
		zap.String("user_id", userID),
		zap.String("token_id", accessClaims.ID),
		zap.Time("expires_at", expiresAt),
	)

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
		TokenType:    "Bearer",
	}, nil
}

// ValidateToken validates and parses a JWT token
func (j *JWTManager) ValidateToken(tokenString string) (*Claims, error) {
	// Remove "Bearer " prefix if present
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(j.secretKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	// Additional validation
	if err := j.validateClaims(claims); err != nil {
		return nil, err
	}

	logger.GetLogger().Debug("Token validated successfully",
		zap.String("user_id", claims.UserID),
		zap.String("token_id", claims.ID),
		zap.Strings("roles", claims.Roles),
	)

	return claims, nil
}

// RefreshAccessToken generates a new access token from a refresh token
func (j *JWTManager) RefreshAccessToken(refreshTokenString string) (*TokenPair, error) {
	// Validate refresh token
	claims, err := j.ValidateToken(refreshTokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Check if token has refresh scope
	if !contains(claims.Scope, "refresh") {
		return nil, fmt.Errorf("token does not have refresh scope")
	}

	// Generate new token pair
	return j.GenerateTokenPair(claims.UserID, claims.Email, claims.Roles)
}

// validateClaims performs additional validation on token claims
func (j *JWTManager) validateClaims(claims *Claims) error {
	// Check issuer
	if claims.Issuer != j.issuer {
		return fmt.Errorf("invalid token issuer: expected %s, got %s", j.issuer, claims.Issuer)
	}

	// Check audience
	if !contains(claims.Audience, "cinematique-api") {
		return fmt.Errorf("invalid token audience")
	}

	// Check expiration
	if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now()) {
		return fmt.Errorf("token has expired")
	}

	// Check not before
	if claims.NotBefore != nil && claims.NotBefore.Time.After(time.Now()) {
		return fmt.Errorf("token is not yet valid")
	}

	// Validate required fields
	if claims.UserID == "" {
		return fmt.Errorf("user_id claim is required")
	}

	if claims.Email == "" {
		return fmt.Errorf("email claim is required")
	}

	return nil
}

// HasRole checks if the user has the specified role
func (c *Claims) HasRole(role string) bool {
	return contains(c.Roles, role)
}

// HasScope checks if the token has the specified scope
func (c *Claims) HasScope(scope string) bool {
	return contains(c.Scope, scope)
}

// IsExpired checks if the token has expired
func (c *Claims) IsExpired() bool {
	if c.ExpiresAt == nil {
		return false
	}
	return c.ExpiresAt.Time.Before(time.Now())
}

// TimeUntilExpiry returns the duration until token expiration
func (c *Claims) TimeUntilExpiry() time.Duration {
	if c.ExpiresAt == nil {
		return 0
	}
	return time.Until(c.ExpiresAt.Time)
}

// TokenValidator provides token validation middleware
type TokenValidator struct {
	jwtManager *JWTManager
	skipPaths  []string
}

// NewTokenValidator creates a new token validator
func NewTokenValidator(jwtManager *JWTManager, skipPaths ...string) *TokenValidator {
	return &TokenValidator{
		jwtManager: jwtManager,
		skipPaths:  skipPaths,
	}
}

// ValidateToken validates a token and returns claims
func (tv *TokenValidator) ValidateToken(tokenString string) (*Claims, error) {
	return tv.jwtManager.ValidateToken(tokenString)
}

// ShouldSkipPath checks if the path should be skipped from authentication
func (tv *TokenValidator) ShouldSkipPath(path string) bool {
	for _, skipPath := range tv.skipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

// generateTokenID generates a unique token ID
func generateTokenID() string {
	return fmt.Sprintf("tok_%d", time.Now().UnixNano())
}

// contains checks if a string slice contains a specific string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// TokenBlacklist interface for token revocation
type TokenBlacklist interface {
	Add(ctx context.Context, tokenID string, expiry time.Time) error
	Remove(ctx context.Context, tokenID string) error
	IsBlacklisted(ctx context.Context, tokenID string) (bool, error)
}

// InMemoryTokenBlacklist is a simple in-memory token blacklist
type InMemoryTokenBlacklist struct {
	tokens map[string]time.Time
}

// NewInMemoryTokenBlacklist creates a new in-memory token blacklist
func NewInMemoryTokenBlacklist() *InMemoryTokenBlacklist {
	return &InMemoryTokenBlacklist{
		tokens: make(map[string]time.Time),
	}
}

// Add adds a token to the blacklist
func (b *InMemoryTokenBlacklist) Add(ctx context.Context, tokenID string, expiry time.Time) error {
	b.tokens[tokenID] = expiry
	return nil
}

// Remove removes a token from the blacklist
func (b *InMemoryTokenBlacklist) Remove(ctx context.Context, tokenID string) error {
	delete(b.tokens, tokenID)
	return nil
}

// IsBlacklisted checks if a token is blacklisted
func (b *InMemoryTokenBlacklist) IsBlacklisted(ctx context.Context, tokenID string) (bool, error) {
	expiry, exists := b.tokens[tokenID]
	if !exists {
		return false, nil
	}

	// Remove expired tokens
	if time.Now().After(expiry) {
		delete(b.tokens, tokenID)
		return false, nil
	}

	return true, nil
}

// CleanupExpiredTokens removes expired tokens from the blacklist
func (b *InMemoryTokenBlacklist) CleanupExpiredTokens() {
	now := time.Now()
	for tokenID, expiry := range b.tokens {
		if now.After(expiry) {
			delete(b.tokens, tokenID)
		}
	}
}
