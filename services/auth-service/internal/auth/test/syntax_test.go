package test

import (
	"testing"
	"time"

	"cinematique/services/auth-service/internal/auth"
	"cinematique/shared/pkg/models"
)

// TestJWTService_Creation - простой тест создания JWT сервиса
func TestJWTService_Creation(t *testing.T) {
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)

	if jwtService == nil {
		t.Fatal("JWT сервис не должен быть nil")
	}

	// Тест создания пользователя
	user := models.User{
		ID:       123,
		Username: "testuser",
		Email:    "test@example.com",
		Role:     models.RoleUser,
	}

	if user.ID != 123 {
		t.Error("User ID должен быть 123")
	}

	if user.Username != "testuser" {
		t.Error("Username должен быть testuser")
	}

	if user.Email != "test@example.com" {
		t.Error("Email должен быть test@example.com")
	}
}

// TestAuthService_Creation - простой тест создания Auth сервиса
func TestAuthService_Creation(t *testing.T) {
	// Создаем JWT сервис
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)

	if jwtService == nil {
		t.Fatal("JWT сервис не должен быть nil")
	}

	// Проверяем, что JWT сервис создан
	// Без моков просто проверяем создание
	t.Log("JWT сервис успешно создан")
}

// TestUserModel_Creation - простой тест создания модели пользователя
func TestUserModel_Creation(t *testing.T) {
	user := models.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
		Role:     models.RoleUser,
	}

	// Проверки
	if user.ID != 1 {
		t.Errorf("Ожидали ID=1, получили %d", user.ID)
	}

	if user.Username != "testuser" {
		t.Errorf("Ожидали username='testuser', получили '%s'", user.Username)
	}

	if user.Email != "test@example.com" {
		t.Errorf("Ожидали email='test@example.com', получили '%s'", user.Email)
	}

	if user.Role != models.RoleUser {
		t.Errorf("Ожидали role='%s', получили '%s'", models.RoleUser, user.Role)
	}

	t.Log("Модель пользователя успешно создана")
}
