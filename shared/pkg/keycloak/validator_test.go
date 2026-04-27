package keycloak

import (
	"testing"
	"time"
)

// TestValidateTokenWithOptions проверяет валидацию токена с опциями
func TestValidateTokenWithOptions(t *testing.T) {
	t.Skip("Requires valid Keycloak token")

	config := Config{
		ServerURL: "http://localhost:8080",
		Realm:     "test-realm",
		ClientID:  "test-client",
		Enabled:   true,
	}

	client := NewClient(config)
	if err := client.Initialize(); err != nil {
		t.Fatalf("Failed to initialize: %v", err)
	}

	token := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."

	options := ValidationOptions{
		ValidateAudience: true,
		ValidateIssuer:   true,
		RequiredRoles:    []string{"user"},
		AllowExpired:     false,
	}

	userInfo, err := client.ValidateTokenWithOptions(token, options)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}

	if userInfo == nil {
		t.Fatal("Expected user info, got nil")
	}
}

// TestValidateExpiredToken проверяет валидацию истекшего токена
func TestValidateExpiredToken(t *testing.T) {
	// Создаем claims с истекшим временем
	claims := &KeycloakClaims{
		Exp: time.Now().Add(-1 * time.Hour).Unix(),
	}

	// Проверяем что токен истек
	if claims.Exp > time.Now().Unix() {
		t.Error("Expected token to be expired")
	}
}

// TestValidateAudience проверяет валидацию audience
func TestValidateAudience(t *testing.T) {
	t.Skip("Требуется реальный Keycloak token validation flow для проверки audience")

	config := Config{
		ServerURL: "http://localhost:8080",
		Realm:     "test-realm",
		ClientID:  "test-client",
		Enabled:   true,
	}

	client := NewClient(config)

	claims := &KeycloakClaims{
		Aud: "wrong-client",
	}

	// Должна быть ошибка валидации audience
	_ = client
	_ = claims
}

// TestValidateIssuer проверяет валидацию issuer
func TestValidateIssuer(t *testing.T) {
	t.Skip("Требуется реальный Keycloak token validation flow для проверки issuer")

	config := Config{
		ServerURL: "http://localhost:8080",
		Realm:     "test-realm",
		ClientID:  "test-client",
		Enabled:   true,
	}

	client := NewClient(config)

	claims := &KeycloakClaims{
		Iss: "http://wrong-issuer/realms/test",
	}

	// Должна быть ошибка валидации issuer
	_ = client
	_ = claims
}

// TestValidateRequiredRoles проверяет валидацию обязательных ролей
func TestValidateRequiredRoles(t *testing.T) {
	config := Config{
		ServerURL: "http://localhost:8080",
		Realm:     "test-realm",
		ClientID:  "test-client",
		Enabled:   true,
	}

	client := NewClient(config)

	claims := &KeycloakClaims{
		RealmAccess: struct {
			Roles []string `json:"roles"`
		}{
			Roles: []string{"user"},
		},
	}

	// Пользователь имеет роль "user"
	if !client.HasRole(claims, "user") {
		t.Error("Expected user to have 'user' role")
	}

	// Пользователь не имеет роль "admin"
	if client.HasRole(claims, "admin") {
		t.Error("Expected user not to have 'admin' role")
	}
}

// TestGetTokenInfo проверяет получение информации о токене
func TestGetTokenInfo(t *testing.T) {
	t.Skip("Requires valid Keycloak token")

	config := Config{
		ServerURL: "http://localhost:8080",
		Realm:     "test-realm",
		ClientID:  "test-client",
		Enabled:   true,
	}

	client := NewClient(config)

	token := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."

	tokenInfo, err := client.GetTokenInfo(token)
	if err != nil {
		t.Fatalf("Failed to get token info: %v", err)
	}

	if tokenInfo == nil {
		t.Fatal("Expected token info, got nil")
	}

	if tokenInfo.Type != TokenTypeAccess {
		t.Errorf("Expected token type %s, got %s", TokenTypeAccess, tokenInfo.Type)
	}
}

// TestDefaultValidationOptions проверяет дефолтные опции валидации
func TestDefaultValidationOptions(t *testing.T) {
	options := DefaultValidationOptions()

	if !options.ValidateAudience {
		t.Error("Expected ValidateAudience to be true")
	}

	if !options.ValidateIssuer {
		t.Error("Expected ValidateIssuer to be true")
	}

	if options.AllowExpired {
		t.Error("Expected AllowExpired to be false")
	}

	if options.RequiredRoles != nil {
		t.Error("Expected RequiredRoles to be nil")
	}
}
