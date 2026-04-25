package keycloak

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"go.uber.org/zap"

	"cinematique/shared/pkg/logger"
)

// Client представляет клиент для работы с Keycloak
type Client struct {
	config     Config
	keySet     jwk.Set
	httpClient *http.Client
	logger     *zap.Logger
}

// NewClient создает новый клиент Keycloak
func NewClient(config Config) *Client {
	return &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger.GetLogger(),
	}
}

// Initialize инициализирует клиент, получая публичные ключи от Keycloak
func (c *Client) Initialize() error {
	if !c.config.Enabled {
		c.logger.Info("Keycloak client is disabled")
		return nil
	}

	if err := c.validateConfig(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	return c.fetchJWKS()
}

// validateConfig проверяет конфигурацию
func (c *Client) validateConfig() error {
	if c.config.ServerURL == "" {
		return fmt.Errorf("%w: server URL is required", ErrInvalidConfig)
	}
	if c.config.Realm == "" {
		return fmt.Errorf("%w: realm is required", ErrInvalidConfig)
	}
	if c.config.ClientID == "" {
		return fmt.Errorf("%w: client ID is required", ErrInvalidConfig)
	}
	return nil
}

// fetchJWKS получает JWKS от Keycloak
func (c *Client) fetchJWKS() error {
	jwksURL := fmt.Sprintf("%s/realms/%s/protocol/openid_connect/certs",
		c.config.ServerURL, c.config.Realm)

	c.logger.Info("Fetching JWKS from Keycloak",
		zap.String("url", jwksURL),
		zap.String("realm", c.config.Realm),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	keySet, err := jwk.Fetch(ctx, jwksURL)
	if err != nil {
		c.logger.Error("Failed to fetch JWKS", zap.Error(err))
		return fmt.Errorf("failed to fetch JWKS: %w", err)
	}

	c.keySet = keySet
	c.logger.Info("JWKS fetched successfully")
	return nil
}

// ValidateToken проверяет Keycloak JWT токен с стандартными опциями
func (c *Client) ValidateToken(tokenString string) (*KeycloakClaims, error) {
	if !c.config.Enabled {
		return nil, ErrClientNotEnabled
	}

	claims, _, err := c.ValidateTokenWithClaims(tokenString, DefaultValidationOptions())
	return claims, err
}

// IsKeycloakToken проверяет, является ли токен токеном Keycloak
func (c *Client) IsKeycloakToken(tokenString string) bool {
	if tokenString == "" {
		return false
	}

	// Простая проверка - пытаемся декодировать header
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return false
	}

	// Парсим токен без проверки подписи для получения issuer
	token, err := jwt.Parse([]byte(tokenString), jwt.WithVerify(false))
	if err != nil {
		return false
	}

	// Проверяем issuer
	expectedIssuer := fmt.Sprintf("%s/realms/%s", c.config.ServerURL, c.config.Realm)
	return token.Issuer() == expectedIssuer
}

// GetUserRoles извлекает роли пользователя из claims
func (c *Client) GetUserRoles(claims *KeycloakClaims) []string {
	if claims == nil {
		return []string{}
	}

	var roles []string

	// Добавляем роли из realm_access
	roles = append(roles, claims.RealmAccess.Roles...)

	// Добавляем роли из resource_access для нашего клиента
	if clientRoles, exists := claims.ResourceAccess[c.config.ClientID]; exists {
		roles = append(roles, clientRoles.Roles...)
	}

	return roles
}

// HasRole проверяет, есть ли у пользователя определенная роль
func (c *Client) HasRole(claims *KeycloakClaims, role string) bool {
	if claims == nil || role == "" {
		return false
	}

	roles := c.GetUserRoles(claims)
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

// MapKeycloakRoleToLocal маппит роли Keycloak на локальные роли
func (c *Client) MapKeycloakRoleToLocal(claims *KeycloakClaims) string {
	if claims == nil {
		return "user"
	}

	roles := c.GetUserRoles(claims)

	// Проверяем все роли и выбираем с наивысшим приоритетом
	hasAdmin := false
	hasModerator := false
	hasUser := false

	for _, role := range roles {
		switch role {
		case "admin", "administrator", "cinematique-admin":
			hasAdmin = true
		case "moderator", "cinematique-moderator":
			hasModerator = true
		case "user", "cinematique-user":
			hasUser = true
		}
	}

	// Возвращаем роль с наивысшим приоритетом
	if hasAdmin {
		return "admin"
	}
	if hasModerator {
		return "moderator"
	}
	if hasUser {
		return "user"
	}

	// По умолчанию возвращаем роль пользователя
	return "user"
}

// GetUserID возвращает ID пользователя из claims
func (c *Client) GetUserID(claims *KeycloakClaims) string {
	if claims == nil {
		return ""
	}
	return claims.Sub
}

// GetUsername возвращает имя пользователя из claims
func (c *Client) GetUsername(claims *KeycloakClaims) string {
	if claims == nil {
		return ""
	}

	if claims.PreferredUsername != "" {
		return claims.PreferredUsername
	}
	return claims.Email
}

// Убеждаемся, что Client реализует интерфейс
var _ KeycloakClient = (*Client)(nil)
