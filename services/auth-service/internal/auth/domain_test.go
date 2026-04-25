package auth

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"cinematique/shared/pkg/models"
)

// TestUserEntity_Creation тестирует создание User entity
func TestUserEntity_Creation(t *testing.T) {
	tests := []struct {
		name    string
		user    models.User
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid user creation",
			user: models.User{
				ID:           123,
				Username:     "testuser",
				Email:        "test@example.com",
				PasswordHash: "hashed_password",
				Role:         models.RoleUser,
			},
			wantErr: false,
		},
		{
			name: "user with admin role",
			user: models.User{
				ID:           456,
				Username:     "adminuser",
				Email:        "admin@example.com",
				PasswordHash: "hashed_password",
				Role:         models.RoleAdmin,
			},
			wantErr: false,
		},
		{
			name: "user with empty username should be invalid",
			user: models.User{
				ID:           123,
				Username:     "",
				Email:        "test@example.com",
				PasswordHash: "hashed_password",
				Role:         models.RoleUser,
			},
			wantErr: true,
			errMsg:  "username cannot be empty",
		},
		{
			name: "user with empty email should be invalid",
			user: models.User{
				ID:           123,
				Username:     "testuser",
				Email:        "",
				PasswordHash: "hashed_password",
				Role:         models.RoleUser,
			},
			wantErr: true,
			errMsg:  "email cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateUser(tt.user)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestEmailValueObject тестирует валидацию email
func TestEmailValueObject(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		wantErr bool
	}{
		{
			name:    "valid email",
			email:   "test@example.com",
			wantErr: false,
		},
		{
			name:    "valid email with subdomain",
			email:   "user@mail.example.com",
			wantErr: false,
		},
		{
			name:    "valid email with plus",
			email:   "user+tag@example.com",
			wantErr: false,
		},
		{
			name:    "invalid email without @",
			email:   "testexample.com",
			wantErr: true,
		},
		{
			name:    "invalid email without domain",
			email:   "test@",
			wantErr: true,
		},
		{
			name:    "invalid email without local part",
			email:   "@example.com",
			wantErr: true,
		},
		{
			name:    "empty email",
			email:   "",
			wantErr: true,
		},
		{
			name:    "email too long",
			email:   "verylongemailaddressthatexceedsthemaximumlengthallowedforemailaddressesverylongemailaddressthatexceedsthemaximumlengthallowedforemailaddressesverylongemailaddressthatexceedsthemaximumlengthallowedforemailaddresses@verylongdomainnamethatexceedsthemaximumlengthallowedfordomainnames.com",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateEmail(tt.email)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestPasswordValueObject тестирует валидацию пароля
func TestPasswordValueObject(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
		errMsg   string
	}{
		{
			name:     "valid password",
			password: "password123",
			wantErr:  false,
		},
		{
			name:     "valid strong password",
			password: "StrongP@ssw0rd!",
			wantErr:  false,
		},
		{
			name:     "password too short",
			password: "12345",
			wantErr:  true,
			errMsg:   "password must be at least 6 characters",
		},
		{
			name:     "empty password",
			password: "",
			wantErr:  true,
			errMsg:   "password cannot be empty",
		},
		{
			name:     "password too long",
			password: "verylongpasswordthatexceedsthemaximumlengthallowedforpasswords1234567890",
			wantErr:  true,
			errMsg:   "password must not exceed 64 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePassword(tt.password)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestPasswordHashing тестирует хеширование пароля
func TestPasswordHashing(t *testing.T) {
	service := &AuthService{}

	t.Run("hash password successfully", func(t *testing.T) {
		password := "testpassword123"

		hash, err := service.hashPassword(password)
		require.NoError(t, err)
		assert.NotEmpty(t, hash)
		assert.NotEqual(t, password, hash)
		assert.True(t, len(hash) > 50) // bcrypt hashes are typically 60 characters
	})

	t.Run("hash different passwords produce different hashes", func(t *testing.T) {
		password1 := "password1"
		password2 := "password2"

		hash1, err := service.hashPassword(password1)
		require.NoError(t, err)

		hash2, err := service.hashPassword(password2)
		require.NoError(t, err)

		assert.NotEqual(t, hash1, hash2)
	})

	t.Run("same password produces different hashes due to salt", func(t *testing.T) {
		password := "samepassword"

		hash1, err := service.hashPassword(password)
		require.NoError(t, err)

		hash2, err := service.hashPassword(password)
		require.NoError(t, err)

		assert.NotEqual(t, hash1, hash2) // bcrypt uses random salt
	})
}

// TestPasswordVerification тестирует проверку пароля
func TestPasswordVerification(t *testing.T) {
	service := &AuthService{}

	t.Run("verify correct password", func(t *testing.T) {
		password := "testpassword123"

		hash, err := service.hashPassword(password)
		require.NoError(t, err)

		err = service.checkPassword(hash, password)
		assert.NoError(t, err)
	})

	t.Run("verify incorrect password", func(t *testing.T) {
		password := "testpassword123"
		wrongPassword := "wrongpassword"

		hash, err := service.hashPassword(password)
		require.NoError(t, err)

		err = service.checkPassword(hash, wrongPassword)
		assert.Error(t, err)
	})

	t.Run("verify with empty password", func(t *testing.T) {
		password := "testpassword123"

		hash, err := service.hashPassword(password)
		require.NoError(t, err)

		err = service.checkPassword(hash, "")
		assert.Error(t, err)
	})

	t.Run("verify with invalid hash", func(t *testing.T) {
		password := "testpassword123"
		invalidHash := "invalid_hash"

		err := service.checkPassword(invalidHash, password)
		assert.Error(t, err)
	})
}

// TestUserRoles тестирует роли пользователей
func TestUserRoles(t *testing.T) {
	tests := []struct {
		name    string
		role    string
		isValid bool
	}{
		{
			name:    "user role",
			role:    models.RoleUser,
			isValid: true,
		},
		{
			name:    "admin role",
			role:    models.RoleAdmin,
			isValid: true,
		},
		{
			name:    "invalid role",
			role:    "invalid_role",
			isValid: false,
		},
		{
			name:    "empty role defaults to user",
			role:    "",
			isValid: true, // Should default to user role
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := models.User{
				ID:           123,
				Username:     "testuser",
				Email:        "test@example.com",
				PasswordHash: "hashed_password",
				Role:         tt.role,
			}

			err := validateUserRole(user.Role)

			if tt.isValid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

// Helper functions for validation (these would be implemented in the actual domain layer)

func validateUser(user models.User) error {
	if user.Username == "" {
		return fmt.Errorf("username cannot be empty")
	}
	if user.Email == "" {
		return fmt.Errorf("email cannot be empty")
	}
	return nil
}

func validateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email cannot be empty")
	}

	// Basic email validation
	if len(email) > 254 {
		return fmt.Errorf("email too long")
	}

	// Simple regex-like validation
	atCount := 0
	for _, char := range email {
		if char == '@' {
			atCount++
		}
	}

	if atCount != 1 {
		return fmt.Errorf("invalid email format")
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return fmt.Errorf("invalid email format")
	}

	return nil
}

func validatePassword(password string) error {
	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}
	if len(password) < 6 {
		return fmt.Errorf("password must be at least 6 characters")
	}
	if len(password) > 64 {
		return fmt.Errorf("password must not exceed 64 characters")
	}
	return nil
}

func validateUserRole(role string) error {
	validRoles := []string{models.RoleUser, models.RoleAdmin, ""}

	for _, validRole := range validRoles {
		if role == validRole {
			return nil
		}
	}

	return fmt.Errorf("invalid user role: %s", role)
}
