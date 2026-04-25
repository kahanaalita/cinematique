package test

import (
	"testing"
	"time"
)

// TestPureTime - простой тест без внешних зависимостей
func TestPureTime(t *testing.T) {
	duration := 24 * time.Hour

	if duration != 24*time.Hour {
		t.Errorf("Ожидали 24 часа, получили %v", duration)
	}

	t.Log("Time тест пройден")
}

// TestPureString - простой тест строк
func TestPureString(t *testing.T) {
	secret := "test-secret"

	if len(secret) == 0 {
		t.Error("Secret не должен быть пустым")
	}

	if secret != "test-secret" {
		t.Errorf("Ожидали 'test-secret', получили '%s'", secret)
	}

	t.Log("String тест пройден")
}

// TestPureInt - простой тест чисел
func TestPureInt(t *testing.T) {
	userID := 123

	if userID <= 0 {
		t.Error("User ID должен быть положительным")
	}

	if userID != 123 {
		t.Errorf("Ожидали 123, получили %d", userID)
	}

	t.Log("Int тест пройден")
}

// TestPureStruct - простой тест структуры
func TestPureStruct(t *testing.T) {
	type User struct {
		ID       int
		Username string
		Email    string
	}

	user := User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
	}

	if user.ID != 1 {
		t.Errorf("Ожидали ID=1, получили %d", user.ID)
	}

	if user.Username != "testuser" {
		t.Errorf("Ожидали username='testuser', получили '%s'", user.Username)
	}

	if user.Email != "test@example.com" {
		t.Errorf("Ожидали email='test@example.com', получили '%s'", user.Email)
	}

	t.Log("Struct тест пройден")
}
