package keycloak

import (
	"testing"
)

// TestNewClient проверяет создание нового клиента
func TestNewClient(t *testing.T) {
	config := Config{
		ServerURL: "http://localhost:8080",
		Realm:     "test-realm",
		ClientID:  "test-client",
		Enabled:   true,
	}

	client := NewClient(config)
	if client == nil {
		t.Fatal("Expected client to be created, got nil")
	}
}

// TestClientInitialize проверяет инициализацию клиента
func TestClientInitialize(t *testing.T) {
	t.Skip("Requires running Keycloak instance")

	config := Config{
		ServerURL: "http://localhost:8080",
		Realm:     "test-realm",
		ClientID:  "test-client",
		Enabled:   true,
	}

	client := NewClient(config)
	err := client.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize client: %v", err)
	}
}

// TestValidateToken проверяет валидацию токена
func TestValidateToken(t *testing.T) {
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

	// Тестовый токен (в реальности нужен валидный токен от Keycloak)
	token := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."

	claims, err := client.ValidateToken(token)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}

	if claims == nil {
		t.Fatal("Expected claims, got nil")
	}
}

// TestIsKeycloakToken проверяет определение Keycloak токена
func TestIsKeycloakToken(t *testing.T) {
	config := Config{
		ServerURL: "http://localhost:8080",
		Realm:     "test-realm",
		ClientID:  "test-client",
		Enabled:   true,
	}

	client := NewClient(config)

	tests := []struct {
		name     string
		token    string
		expected bool
	}{
		{
			name:     "Empty token",
			token:    "",
			expected: false,
		},
		{
			name:     "Invalid token",
			token:    "invalid",
			expected: false,
		},
		{
			name:     "JWT token without Keycloak issuer",
			token:    "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.IsKeycloakToken(tt.token)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestGetUserRoles проверяет получение ролей пользователя
func TestGetUserRoles(t *testing.T) {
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
			Roles: []string{"admin", "user"},
		},
	}

	roles := client.GetUserRoles(claims)
	if len(roles) != 2 {
		t.Errorf("Expected 2 roles, got %d", len(roles))
	}

	if roles[0] != "admin" || roles[1] != "user" {
		t.Errorf("Expected roles [admin, user], got %v", roles)
	}
}

// TestHasRole проверяет наличие роли у пользователя
func TestHasRole(t *testing.T) {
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
			Roles: []string{"admin", "user"},
		},
	}

	if !client.HasRole(claims, "admin") {
		t.Error("Expected user to have admin role")
	}

	if client.HasRole(claims, "superadmin") {
		t.Error("Expected user not to have superadmin role")
	}
}

// TestGetUserID проверяет получение ID пользователя
func TestGetUserID(t *testing.T) {
	config := Config{
		ServerURL: "http://localhost:8080",
		Realm:     "test-realm",
		ClientID:  "test-client",
		Enabled:   true,
	}

	client := NewClient(config)

	claims := &KeycloakClaims{
		Sub: "user-123",
	}

	userID := client.GetUserID(claims)
	if userID != "user-123" {
		t.Errorf("Expected user ID 'user-123', got '%s'", userID)
	}
}

// TestGetUsername проверяет получение username пользователя
func TestGetUsername(t *testing.T) {
	config := Config{
		ServerURL: "http://localhost:8080",
		Realm:     "test-realm",
		ClientID:  "test-client",
		Enabled:   true,
	}

	client := NewClient(config)

	claims := &KeycloakClaims{
		PreferredUsername: "testuser",
	}

	username := client.GetUsername(claims)
	if username != "testuser" {
		t.Errorf("Expected username 'testuser', got '%s'", username)
	}
}

// TestClientNotEnabled проверяет поведение когда клиент отключен
func TestClientNotEnabled(t *testing.T) {
	config := Config{
		ServerURL: "http://localhost:8080",
		Realm:     "test-realm",
		ClientID:  "test-client",
		Enabled:   false,
	}

	client := NewClient(config)

	_, err := client.ValidateToken("some-token")
	if err != ErrClientNotEnabled {
		t.Errorf("Expected ErrClientNotEnabled, got %v", err)
	}
}
