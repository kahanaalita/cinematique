package test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"cinematique/services/auth-service/internal/auth"
	sharedauth "cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/models"
)

// TestJWTService_GenerateToken - unit тест для генерации JWT
func TestJWTService_GenerateToken(t *testing.T) {
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)

	user := models.User{
		ID:       123,
		Username: "testuser",
		Email:    "test@example.com",
		Role:     models.RoleUser,
	}

	token, err := jwtService.GenerateToken(user)

	// Тест должен проходить
	require.NoError(t, err, "Генерация JWT не должна возвращать ошибку")
	assert.NotEmpty(t, token, "JWT токен не должен быть пустым")
}

// TestJWTService_ValidateToken - unit тест для валидации JWT
func TestJWTService_ValidateToken(t *testing.T) {
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)

	user := models.User{
		ID:       456,
		Username: "validuser",
		Email:    "valid@example.com",
		Role:     models.RoleAdmin,
	}

	// Генерируем токен
	token, err := jwtService.GenerateToken(user)
	require.NoError(t, err)

	// Валидируем токен
	validatedUser, err := jwtService.ValidateToken(token)

	// Тест должен проходить
	require.NoError(t, err, "Валидация JWT не должна возвращать ошибку")
	require.NotNil(t, validatedUser, "User не должен быть nil")

	assert.Equal(t, user.ID, validatedUser.ID, "User ID должен совпадать")
	assert.Equal(t, user.Username, validatedUser.Username, "Username должен совпадать")
	assert.Equal(t, user.Email, validatedUser.Email, "Email должен совпадать")
	assert.Equal(t, user.Role, validatedUser.Role, "Role должна совпадать")
}

func TestJWTService_GeneratedTokenMatchesSharedJWTContract(t *testing.T) {
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)
	sharedManager := sharedauth.NewJWTManager(config.JWTConfig{
		Secret:     "test-secret",
		Expiration: 24 * time.Hour,
	})

	user := models.User{
		ID:       456,
		Username: "validuser",
		Email:    "valid@example.com",
		Role:     models.RoleUser,
	}

	token, err := jwtService.GenerateToken(user)
	require.NoError(t, err)

	claims, err := sharedManager.ValidateToken(token)
	require.NoError(t, err)
	assert.Equal(t, "456", claims.UserID)
	assert.Equal(t, user.Email, claims.Email)
	assert.Contains(t, claims.Roles, string(user.Role))
}

// TestJWTService_ValidateInvalidToken - unit тест для валидации невалидного токена
func TestJWTService_ValidateInvalidToken(t *testing.T) {
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)

	invalidTokens := []string{
		"invalid-token",
		"bearer.invalid.token",
		"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.invalid.signature",
		"",
	}

	for _, token := range invalidTokens {
		t.Run("Invalid token: "+token, func(t *testing.T) {
			user, err := jwtService.ValidateToken(token)

			// Тест должен проходить - ожидаем ошибку
			assert.Error(t, err, "Валидация невалидного токена должна вернуть ошибку")
			assert.Nil(t, user, "User должен быть nil для невалидного токена")
		})
	}
}

// TestJWTService_GenerateTokenWithExpiration - unit тест для генерации токена с кастомным сроком
func TestJWTService_GenerateTokenWithExpiration(t *testing.T) {
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)

	user := models.User{
		ID:       789,
		Username: "expireuser",
		Email:    "expire@example.com",
		Role:     models.RoleUser,
	}

	token, err := jwtService.GenerateTokenWithExpiration(user, 1*time.Second)

	// Тест должен проходить
	require.NoError(t, err, "Генерация JWT с кастомным сроком не должна возвращать ошибку")
	assert.NotEmpty(t, token, "JWT токен не должен быть пустым")

	// Проверяем, что токен валиден сразу после генерации
	validatedUser, err := jwtService.ValidateToken(token)
	require.NoError(t, err)
	assert.Equal(t, user.ID, validatedUser.ID)
}

// TestJWTService_RefreshToken - unit тест для обновления токена
func TestJWTService_RefreshToken(t *testing.T) {
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)

	user := models.User{
		ID:       999,
		Username: "refreshuser",
		Email:    "refresh@example.com",
		Role:     models.RoleUser,
	}

	// Генерируем исходный токен
	originalToken, err := jwtService.GenerateToken(user)
	require.NoError(t, err)

	// Обновляем токен
	refreshedToken, err := jwtService.RefreshToken(originalToken)

	// Тест должен проходить
	require.NoError(t, err, "Обновление JWT не должно возвращать ошибку")
	assert.NotEmpty(t, refreshedToken, "Обновленный JWT токен не должен быть пустым")

	// Проверяем, что обновленный токен валиден
	validatedUser, err := jwtService.ValidateToken(refreshedToken)
	require.NoError(t, err)
	assert.Equal(t, user.ID, validatedUser.ID)
	assert.Equal(t, user.Username, validatedUser.Username)
}
