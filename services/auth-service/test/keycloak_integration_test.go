package test

import (
	"testing"

	"cinematique/services/auth-service/internal/auth"
	"cinematique/shared/pkg/keycloak"
)

// TestKeycloakIntegration проверяет интеграцию с Keycloak
func TestKeycloakIntegration(t *testing.T) {
	t.Skip("Integration test - requires Keycloak instance")

	config := keycloak.Config{
		ServerURL: "http://localhost:8080",
		Realm:     "cinematique",
		ClientID:  "cinematique-api",
		Enabled:   true,
	}

	client := keycloak.NewClient(config)
	if err := client.Initialize(); err != nil {
		t.Fatalf("Failed to initialize Keycloak client: %v", err)
	}

	// Тест валидации Keycloak токена
	t.Run("Validate Keycloak Token", func(t *testing.T) {
		// Требуется валидный токен от Keycloak
		token := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."

		userInfo, err := client.ValidateTokenWithOptions(token, keycloak.DefaultValidationOptions())
		if err != nil {
			t.Fatalf("Failed to validate token: %v", err)
		}

		if userInfo == nil {
			t.Fatal("Expected user info, got nil")
		}
	})
}

// TestAuthServiceWithKeycloak проверяет auth service с Keycloak
func TestAuthServiceWithKeycloak(t *testing.T) {
	t.Skip("Integration test - requires full setup")

	// Создаем auth service с Keycloak
	keycloakConfig := keycloak.Config{
		ServerURL: "http://localhost:8080",
		Realm:     "cinematique",
		ClientID:  "cinematique-api",
		Enabled:   true,
	}

	keycloakClient := keycloak.NewClient(keycloakConfig)
	if err := keycloakClient.Initialize(); err != nil {
		t.Fatalf("Failed to initialize: %v", err)
	}

	// TODO: Создать auth service с Keycloak клиентом
	_ = keycloakClient
}

// TestKeycloakVsLocalAuth проверяет выбор между Keycloak и локальной аутентификацией
func TestKeycloakVsLocalAuth(t *testing.T) {
	tests := []struct {
		name            string
		token           string
		keycloakEnabled bool
		expectKeycloak  bool
	}{
		{
			name:            "Keycloak token with Keycloak enabled",
			token:           "keycloak-token",
			keycloakEnabled: true,
			expectKeycloak:  true,
		},
		{
			name:            "Local token with Keycloak enabled",
			token:           "local-token",
			keycloakEnabled: true,
			expectKeycloak:  false,
		},
		{
			name:            "Any token with Keycloak disabled",
			token:           "any-token",
			keycloakEnabled: false,
			expectKeycloak:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Skip("Требуется поднятый Keycloak и полноценный auth flow для проверки маршрутизации токенов")
			// TODO: Реализовать логику выбора
		})
	}
}

// TestKeycloakFallback проверяет fallback на локальную аутентификацию
func TestKeycloakFallback(t *testing.T) {
	t.Skip("Требуется полноценный auth service с fallback-сценарием и поднятым Keycloak")

	// Сценарий: Keycloak недоступен, должен использоваться fallback
	config := keycloak.Config{
		ServerURL: "http://invalid-keycloak:8080",
		Realm:     "cinematique",
		ClientID:  "cinematique-api",
		Enabled:   true,
	}

	client := keycloak.NewClient(config)
	err := client.Initialize()

	// Ожидаем ошибку инициализации
	if err == nil {
		t.Error("Expected initialization error with invalid server")
	}

	// TODO: Проверить что auth service использует локальную аутентификацию
}

// TestKeycloakRoleMapping проверяет маппинг ролей
func TestKeycloakRoleMapping(t *testing.T) {
	config := keycloak.Config{
		ServerURL: "http://localhost:8080",
		Realm:     "cinematique",
		ClientID:  "cinematique-api",
		Enabled:   true,
	}

	client := keycloak.NewClient(config)

	tests := []struct {
		name          string
		keycloakRoles []string
		expectedRole  string
	}{
		{
			name:          "Admin role",
			keycloakRoles: []string{"cinematique-admin"},
			expectedRole:  "admin",
		},
		{
			name:          "User role",
			keycloakRoles: []string{"cinematique-user"},
			expectedRole:  "user",
		},
		{
			name:          "Multiple roles - admin priority",
			keycloakRoles: []string{"cinematique-user", "cinematique-admin"},
			expectedRole:  "admin",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := &keycloak.KeycloakClaims{
				RealmAccess: struct {
					Roles []string `json:"roles"`
				}{
					Roles: tt.keycloakRoles,
				},
			}

			role := client.MapKeycloakRoleToLocal(claims)
			if role != tt.expectedRole {
				t.Errorf("Expected role %s, got %s", tt.expectedRole, role)
			}
		})
	}
}

// TestValidateKeycloakToken проверяет новый метод в AuthService
func TestValidateKeycloakToken(t *testing.T) {
	t.Skip("Требуется полноценная интеграционная конфигурация AuthService с Keycloak")

	// TODO: Тест нового метода ValidateKeycloakToken в AuthService
	var authService *auth.AuthService
	_ = authService

	token := "keycloak-token"
	_, err := authService.ValidateKeycloakToken(token)
	if err != nil {
		t.Errorf("Failed to validate Keycloak token: %v", err)
	}
}
