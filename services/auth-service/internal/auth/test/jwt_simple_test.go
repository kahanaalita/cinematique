package test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Simple JWT сервис без внешних зависимостей
type SimpleJWTService struct {
	secretKey  []byte
	expiration time.Duration
}

func NewSimpleJWTService(secret string, expiration time.Duration) *SimpleJWTService {
	return &SimpleJWTService{
		secretKey:  []byte(secret),
		expiration: expiration,
	}
}

func (j *SimpleJWTService) GenerateToken(userID int, username string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(j.expiration).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secretKey)
}

func (j *SimpleJWTService) ValidateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return j.secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrInvalidKey
}

// TestSimpleJWTService_GenerateToken - тест генерации JWT
func TestSimpleJWTService_GenerateToken(t *testing.T) {
	jwtService := NewSimpleJWTService("test-secret", 24*time.Hour)

	token, err := jwtService.GenerateToken(123, "testuser")

	require.NoError(t, err, "Генерация JWT не должна возвращать ошибку")
	assert.NotEmpty(t, token, "JWT токен не должен быть пустым")
}

// TestSimpleJWTService_ValidateToken - тест валидации JWT
func TestSimpleJWTService_ValidateToken(t *testing.T) {
	jwtService := NewSimpleJWTService("test-secret", 24*time.Hour)

	// Генерируем токен
	token, err := jwtService.GenerateToken(456, "validuser")
	require.NoError(t, err)

	// Валидируем токен
	claims, err := jwtService.ValidateToken(token)

	require.NoError(t, err, "Валидация JWT не должна возвращать ошибку")
	require.NotNil(t, claims, "Claims не должны быть nil")

	assert.Equal(t, float64(456), claims["user_id"], "User ID должен совпадать")
	assert.Equal(t, "validuser", claims["username"], "Username должен совпадать")
}

// TestSimpleJWTService_ValidateInvalidToken - тест валидации невалидного токена
func TestSimpleJWTService_ValidateInvalidToken(t *testing.T) {
	jwtService := NewSimpleJWTService("test-secret", 24*time.Hour)

	invalidTokens := []string{
		"invalid-token",
		"bearer.invalid.token",
		"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.invalid.signature",
		"",
	}

	for _, token := range invalidTokens {
		t.Run("Invalid token: "+token, func(t *testing.T) {
			claims, err := jwtService.ValidateToken(token)

			assert.Error(t, err, "Валидация невалидного токена должна вернуть ошибку")
			assert.Nil(t, claims, "Claims должны быть nil для невалидного токена")
		})
	}
}
