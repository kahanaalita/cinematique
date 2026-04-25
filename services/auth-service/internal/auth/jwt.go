package auth

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"cinematique/shared/pkg/models"
)

// JWTService - сервис для работы с JWT токенами
type JWTService struct {
	secretKey  []byte
	expiration time.Duration
}

// NewJWTService - создает новый JWT сервис
func NewJWTService(secretKey string, expiration time.Duration) *JWTService {
	return &JWTService{
		secretKey:  []byte(secretKey),
		expiration: expiration,
	}
}

// GenerateToken - генерирует JWT токен для пользователя
func (j *JWTService) GenerateToken(user models.User) (string, error) {
	now := time.Now()
	userID := strconv.Itoa(user.ID)
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": user.Username,
		"email":    user.Email,
		"role":     user.Role,
		"roles":    []string{string(user.Role)},
		"scope":    []string{"read", "write"},
		"jti":      fmt.Sprintf("tok_%d", now.UnixNano()),
		"iss":      "cinematique",
		"sub":      userID,
		"aud":      []string{"cinematique-api"},
		"exp":      now.Add(j.expiration).Unix(),
		"nbf":      now.Unix(),
		"iat":      now.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secretKey)
}

// ValidateToken - валидирует JWT токен и возвращает информацию о пользователе
func (j *JWTService) ValidateToken(token string) (*models.User, error) {
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if !parsedToken.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid claims")
	}

	userID, err := parseUserIDClaim(claims["user_id"])
	if err != nil {
		return nil, fmt.Errorf("invalid user_id in claims")
	}

	username, ok := claims["username"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid username in claims")
	}

	email, ok := claims["email"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid email in claims")
	}

	role, ok := claims["role"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid role in claims")
	}

	user := &models.User{
		ID:       userID,
		Username: username,
		Email:    email,
		Role:     role,
	}

	return user, nil
}

// GenerateTokenWithExpiration - генерирует JWT токен с кастомным сроком действия
func (j *JWTService) GenerateTokenWithExpiration(user models.User, expiration time.Duration) (string, error) {
	now := time.Now()
	userID := strconv.Itoa(user.ID)
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": user.Username,
		"email":    user.Email,
		"role":     user.Role,
		"roles":    []string{string(user.Role)},
		"scope":    []string{"refresh"},
		"jti":      fmt.Sprintf("tok_%d", now.UnixNano()),
		"iss":      "cinematique",
		"sub":      userID,
		"aud":      []string{"cinematique-api"},
		"exp":      now.Add(expiration).Unix(),
		"nbf":      now.Unix(),
		"iat":      now.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secretKey)
}

func parseUserIDClaim(value interface{}) (int, error) {
	switch v := value.(type) {
	case float64:
		return int(v), nil
	case string:
		userID, err := strconv.Atoi(v)
		if err != nil {
			return 0, err
		}
		return userID, nil
	default:
		return 0, fmt.Errorf("unsupported user_id claim type %T", value)
	}
}

// RefreshToken - обновляет JWT токен
func (j *JWTService) RefreshToken(token string) (string, error) {
	user, err := j.ValidateToken(token)
	if err != nil {
		return "", err
	}

	return j.GenerateToken(*user)
}

// ParseClaims parses token claims without converting them to a user model.
func (j *JWTService) ParseClaims(token string) (jwt.MapClaims, error) {
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secretKey, nil
	})
	if err != nil {
		return nil, err
	}
	if !parsedToken.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid claims")
	}

	return claims, nil
}
