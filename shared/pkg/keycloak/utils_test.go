package keycloak

import (
	"testing"
)

// TestMapKeycloakRoleToLocal проверяет маппинг ролей Keycloak на локальные
func TestMapKeycloakRoleToLocal(t *testing.T) {
	config := Config{
		ServerURL: "http://localhost:8080",
		Realm:     "test-realm",
		ClientID:  "test-client",
		Enabled:   true,
	}

	client := NewClient(config)

	tests := []struct {
		name         string
		claims       *KeycloakClaims
		expectedRole string
	}{
		{
			name: "Admin role",
			claims: &KeycloakClaims{
				RealmAccess: struct {
					Roles []string `json:"roles"`
				}{
					Roles: []string{"admin"},
				},
			},
			expectedRole: "admin",
		},
		{
			name: "User role",
			claims: &KeycloakClaims{
				RealmAccess: struct {
					Roles []string `json:"roles"`
				}{
					Roles: []string{"user"},
				},
			},
			expectedRole: "user",
		},
		{
			name: "Multiple roles - should return highest",
			claims: &KeycloakClaims{
				RealmAccess: struct {
					Roles []string `json:"roles"`
				}{
					Roles: []string{"user", "admin"},
				},
			},
			expectedRole: "admin",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			role := client.MapKeycloakRoleToLocal(tt.claims)
			if role != tt.expectedRole {
				t.Errorf("Expected role '%s', got '%s'", tt.expectedRole, role)
			}
		})
	}
}

// TestExtractTokenFromHeader проверяет извлечение токена из заголовка
func TestExtractTokenFromHeader(t *testing.T) {
	tests := []struct {
		name          string
		header        string
		expectedToken string
		expectError   bool
	}{
		{
			name:          "Valid Bearer token",
			header:        "Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...",
			expectedToken: "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...",
			expectError:   false,
		},
		{
			name:          "Empty header",
			header:        "",
			expectedToken: "",
			expectError:   true,
		},
		{
			name:          "Invalid format",
			header:        "InvalidFormat",
			expectedToken: "",
			expectError:   true,
		},
		{
			name:          "Missing token",
			header:        "Bearer ",
			expectedToken: "",
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := ExtractTokenFromHeader(tt.header)

			if tt.expectError && err == nil {
				t.Error("Expected error, got nil")
			}

			if !tt.expectError && err != nil {
				t.Errorf("Expected no error, got %v", err)
			}

			if token != tt.expectedToken {
				t.Errorf("Expected token '%s', got '%s'", tt.expectedToken, token)
			}
		})
	}
}

// TestParseToken проверяет парсинг JWT токена
func TestParseToken(t *testing.T) {
	t.Skip("Requires valid JWT token")

	// Тестовый JWT токен (нужен валидный)
	token := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."

	claims, err := ParseToken(token)
	if err != nil {
		t.Fatalf("Failed to parse token: %v", err)
	}

	if claims == nil {
		t.Fatal("Expected claims, got nil")
	}
}
