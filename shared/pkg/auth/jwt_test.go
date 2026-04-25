package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"cinematique/shared/pkg/config"
)

func TestNewJWTManager(t *testing.T) {
	cfg := config.JWTConfig{
		Secret:     "test-secret-key",
		Expiration: 24 * time.Hour,
	}

	manager := NewJWTManager(cfg)
	require.NotNil(t, manager)
	assert.Equal(t, cfg.Secret, manager.secretKey)
	assert.Equal(t, cfg.Expiration, manager.expiration)
	assert.Equal(t, cfg.Expiration*7, manager.refreshExpiry)
	assert.Equal(t, "cinematique", manager.issuer)
}

func TestGenerateTokenPair(t *testing.T) {
	cfg := config.JWTConfig{
		Secret:     "test-secret-key",
		Expiration: time.Hour,
	}

	manager := NewJWTManager(cfg)
	userID := "user123"
	email := "test@example.com"
	roles := []string{"user", "admin"}

	tokenPair, err := manager.GenerateTokenPair(userID, email, roles)
	require.NoError(t, err)
	require.NotNil(t, tokenPair)

	assert.NotEmpty(t, tokenPair.AccessToken)
	assert.NotEmpty(t, tokenPair.RefreshToken)
	assert.Equal(t, "Bearer", tokenPair.TokenType)
	assert.True(t, tokenPair.ExpiresAt.After(time.Now()))
	assert.True(t, tokenPair.ExpiresAt.Before(time.Now().Add(time.Hour+time.Minute)))
}

func TestValidateToken(t *testing.T) {
	cfg := config.JWTConfig{
		Secret:     "test-secret-key",
		Expiration: time.Hour,
	}

	manager := NewJWTManager(cfg)
	userID := "user123"
	email := "test@example.com"
	roles := []string{"user", "admin"}

	// Generate token
	tokenPair, err := manager.GenerateTokenPair(userID, email, roles)
	require.NoError(t, err)

	// Validate access token
	claims, err := manager.ValidateToken(tokenPair.AccessToken)
	require.NoError(t, err)
	require.NotNil(t, claims)

	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, roles, claims.Roles)
	assert.Contains(t, claims.Scope, "read")
	assert.Contains(t, claims.Scope, "write")
	assert.Equal(t, "cinematique", claims.Issuer)
	assert.Contains(t, claims.Audience, "cinematique-api")

	// Validate refresh token
	refreshClaims, err := manager.ValidateToken(tokenPair.RefreshToken)
	require.NoError(t, err)
	require.NotNil(t, refreshClaims)

	assert.Equal(t, userID, refreshClaims.UserID)
	assert.Equal(t, email, refreshClaims.Email)
	assert.Contains(t, refreshClaims.Scope, "refresh")
}

func TestValidateTokenWithBearerPrefix(t *testing.T) {
	cfg := config.JWTConfig{
		Secret:     "test-secret-key",
		Expiration: time.Hour,
	}

	manager := NewJWTManager(cfg)
	tokenPair, err := manager.GenerateTokenPair("user123", "test@example.com", []string{"user"})
	require.NoError(t, err)

	// Тест with Bearer prefix
	bearerToken := "Bearer " + tokenPair.AccessToken
	claims, err := manager.ValidateToken(bearerToken)
	require.NoError(t, err)
	require.NotNil(t, claims)

	assert.Equal(t, "user123", claims.UserID)
}

func TestValidateInvalidToken(t *testing.T) {
	cfg := config.JWTConfig{
		Secret:     "test-secret-key",
		Expiration: time.Hour,
	}

	manager := NewJWTManager(cfg)

	tests := []struct {
		name        string
		tokenString string
		wantErr     bool
		errMsg      string
	}{
		{
			name:        "empty token",
			tokenString: "",
			wantErr:     true,
			errMsg:      "failed to parse token",
		},
		{
			name:        "invalid token format",
			tokenString: "invalid.token.format",
			wantErr:     true,
			errMsg:      "failed to parse token",
		},
		{
			name:        "token with wrong signature",
			tokenString: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
			wantErr:     true,
			errMsg:      "failed to parse token",
		},
		{
			name:        "expired token",
			tokenString: createExpiredToken(t),
			wantErr:     true,
			errMsg:      "token is expired",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := manager.ValidateToken(tt.tokenString)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, claims)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, claims)
			}
		})
	}
}

func TestRefreshAccessToken(t *testing.T) {
	cfg := config.JWTConfig{
		Secret:     "test-secret-key",
		Expiration: time.Hour,
	}

	manager := NewJWTManager(cfg)
	userID := "user123"
	email := "test@example.com"
	roles := []string{"user", "admin"}

	// Generate initial token pair
	tokenPair, err := manager.GenerateTokenPair(userID, email, roles)
	require.NoError(t, err)

	// Refresh using refresh token
	newTokenPair, err := manager.RefreshAccessToken(tokenPair.RefreshToken)
	require.NoError(t, err)
	require.NotNil(t, newTokenPair)

	assert.NotEmpty(t, newTokenPair.AccessToken)
	assert.NotEmpty(t, newTokenPair.RefreshToken)
	assert.NotEqual(t, tokenPair.AccessToken, newTokenPair.AccessToken)
	assert.NotEqual(t, tokenPair.RefreshToken, newTokenPair.RefreshToken)

	// Validate new access token
	claims, err := manager.ValidateToken(newTokenPair.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, roles, claims.Roles)
}

func TestRefreshAccessTokenWithInvalidToken(t *testing.T) {
	cfg := config.JWTConfig{
		Secret:     "test-secret-key",
		Expiration: time.Hour,
	}

	manager := NewJWTManager(cfg)

	tests := []struct {
		name        string
		tokenString string
		wantErr     bool
	}{
		{
			name:        "invalid refresh token",
			tokenString: "invalid.refresh.token",
			wantErr:     true,
		},
		{
			name:        "access token instead of refresh token",
			tokenString: createAccessTokenWithoutRefreshScope(t),
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenPair, err := manager.RefreshAccessToken(tt.tokenString)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, tokenPair)
				assert.Contains(t, err.Error(), "refresh")
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, tokenPair)
			}
		})
	}
}

func TestClaimsMethods(t *testing.T) {
	claims := &Claims{
		UserID: "user123",
		Email:  "test@example.com",
		Roles:  []string{"user", "admin"},
		Scope:  []string{"read", "write"},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	t.Run("HasRole", func(t *testing.T) {
		assert.True(t, claims.HasRole("user"))
		assert.True(t, claims.HasRole("admin"))
		assert.False(t, claims.HasRole("superuser"))
	})

	t.Run("HasScope", func(t *testing.T) {
		assert.True(t, claims.HasScope("read"))
		assert.True(t, claims.HasScope("write"))
		assert.False(t, claims.HasScope("delete"))
	})

	t.Run("IsExpired", func(t *testing.T) {
		assert.False(t, claims.IsExpired())

		// Тест with expired token
		claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))
		assert.True(t, claims.IsExpired())
	})

	t.Run("TimeUntilExpiry", func(t *testing.T) {
		claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(time.Hour))
		duration := claims.TimeUntilExpiry()
		assert.Greater(t, duration, time.Duration(0))
		assert.Less(t, duration, time.Hour+time.Minute)
	})
}

func TestTokenValidator(t *testing.T) {
	cfg := config.JWTConfig{
		Secret:     "test-secret-key",
		Expiration: time.Hour,
	}

	manager := NewJWTManager(cfg)
	validator := NewTokenValidator(manager, "/health", "/ready", "/metrics")

	t.Run("ShouldSkipPath", func(t *testing.T) {
		assert.True(t, validator.ShouldSkipPath("/health"))
		assert.True(t, validator.ShouldSkipPath("/ready"))
		assert.True(t, validator.ShouldSkipPath("/metrics"))
		assert.True(t, validator.ShouldSkipPath("/health/detailed"))
		assert.False(t, validator.ShouldSkipPath("/api/users"))
		assert.True(t, validator.ShouldSkipPath("/healthcheck")) // Should skip health-related paths
	})

	t.Run("ValidateToken", func(t *testing.T) {
		tokenPair, err := manager.GenerateTokenPair("user123", "test@example.com", []string{"user"})
		require.NoError(t, err)

		claims, err := validator.ValidateToken(tokenPair.AccessToken)
		require.NoError(t, err)
		assert.Equal(t, "user123", claims.UserID)
	})
}

func TestInMemoryTokenBlacklist(t *testing.T) {
	blacklist := NewInMemoryTokenBlacklist()

	t.Run("Add and IsBlacklisted", func(t *testing.T) {
		tokenID := "token123"
		expiry := time.Now().Add(time.Hour)

		err := blacklist.Add(nil, tokenID, expiry)
		assert.NoError(t, err)

		isBlacklisted, err := blacklist.IsBlacklisted(nil, tokenID)
		assert.NoError(t, err)
		assert.True(t, isBlacklisted)

		// Тест non-existent token
		isBlacklisted, err = blacklist.IsBlacklisted(nil, "nonexistent")
		assert.NoError(t, err)
		assert.False(t, isBlacklisted)
	})

	t.Run("Remove", func(t *testing.T) {
		tokenID := "token456"
		expiry := time.Now().Add(time.Hour)

		err := blacklist.Add(nil, tokenID, expiry)
		assert.NoError(t, err)

		// Verify it's blacklisted
		isBlacklisted, err := blacklist.IsBlacklisted(nil, tokenID)
		assert.NoError(t, err)
		assert.True(t, isBlacklisted)

		// Remove from blacklist
		err = blacklist.Remove(nil, tokenID)
		assert.NoError(t, err)

		// Verify it's no longer blacklisted
		isBlacklisted, err = blacklist.IsBlacklisted(nil, tokenID)
		assert.NoError(t, err)
		assert.False(t, isBlacklisted)
	})

	t.Run("CleanupExpiredTokens", func(t *testing.T) {
		// Add expired token
		expiredTokenID := "expired123"
		expiredExpiry := time.Now().Add(-time.Hour)
		err := blacklist.Add(nil, expiredTokenID, expiredExpiry)
		assert.NoError(t, err)

		// Add valid token
		validTokenID := "valid123"
		validExpiry := time.Now().Add(24 * time.Hour) // Дальше в будущем
		err = blacklist.Add(nil, validTokenID, validExpiry)
		assert.NoError(t, err)

		// Valid token should be blacklisted initially
		isBlacklisted, err := blacklist.IsBlacklisted(nil, validTokenID)
		assert.NoError(t, err)
		assert.True(t, isBlacklisted)

		// Cleanup expired tokens
		blacklist.CleanupExpiredTokens()

		// Expired token should no longer be blacklisted (was cleaned up)
		isBlacklisted, err = blacklist.IsBlacklisted(nil, expiredTokenID)
		assert.NoError(t, err)
		assert.False(t, isBlacklisted)

		// Valid token should still be blacklisted
		isBlacklisted, err = blacklist.IsBlacklisted(nil, validTokenID)
		assert.NoError(t, err)
		assert.True(t, isBlacklisted)
	})
}

// Helper functions for testing

func createExpiredToken(t *testing.T) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "user123",
		"email":   "test@example.com",
		"exp":     time.Now().Add(-time.Hour).Unix(),
		"iat":     time.Now().Add(-2 * time.Hour).Unix(),
		"iss":     "cinematique",
		"aud":     []string{"cinematique-api"},
	})

	tokenString, err := token.SignedString([]byte("test-secret-key"))
	require.NoError(t, err)
	return tokenString
}

func createAccessTokenWithoutRefreshScope(t *testing.T) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "user123",
		"email":   "test@example.com",
		"roles":   []string{"user"},
		"scope":   []string{"read", "write"}, // No refresh scope
		"exp":     time.Now().Add(time.Hour).Unix(),
		"iat":     time.Now().Unix(),
		"iss":     "cinematique",
		"aud":     []string{"cinematique-api"},
	})

	tokenString, err := token.SignedString([]byte("test-secret-key"))
	require.NoError(t, err)
	return tokenString
}
