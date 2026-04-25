package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	sharedErrors "cinematique/shared/pkg/errors"
	"cinematique/shared/pkg/models"
)

// MockUserRepository мок для UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(user models.User) (int, error) {
	args := m.Called(user)
	return args.Int(0), args.Error(1)
}

func (m *MockUserRepository) GetByUsername(username string) (*models.User, error) {
	args := m.Called(username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(email string) (*models.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetByID(id int) (*models.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) Update(user models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(id int) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockUserRepository) ExistsByUsername(username string) (bool, error) {
	args := m.Called(username)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepository) ExistsByEmail(email string) (bool, error) {
	args := m.Called(email)
	return args.Bool(0), args.Error(1)
}

// MockJWTService мок для JWTService
type MockJWTService struct {
	mock.Mock
}

func (m *MockJWTService) GenerateToken(user models.User) (string, error) {
	args := m.Called(user)
	return args.String(0), args.Error(1)
}

func (m *MockJWTService) GenerateTokenWithExpiration(user models.User, expiration time.Duration) (string, error) {
	args := m.Called(user, expiration)
	return args.String(0), args.Error(1)
}

func (m *MockJWTService) ValidateToken(token string) (*models.User, error) {
	args := m.Called(token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockJWTService) RefreshToken(token string) (string, error) {
	args := m.Called(token)
	return args.String(0), args.Error(1)
}

func (m *MockJWTService) ParseClaims(token string) (jwt.MapClaims, error) {
	args := m.Called(token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(jwt.MapClaims), args.Error(1)
}

type MockEventPublisher struct {
	mock.Mock
}

func (m *MockEventPublisher) PublishUserRegistration(ctx context.Context, user models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

// MockKeycloakClient мок для KeycloakClient
type MockKeycloakClient struct {
	mock.Mock
}

func (m *MockKeycloakClient) ValidateToken(tokenString string) (interface{}, error) {
	args := m.Called(tokenString)
	return args.Get(0), args.Error(1)
}

func (m *MockKeycloakClient) ValidateTokenWithOptions(tokenString string, options interface{}) (interface{}, error) {
	args := m.Called(tokenString, options)
	return args.Get(0), args.Error(1)
}

func (m *MockKeycloakClient) IsKeycloakToken(tokenString string) bool {
	args := m.Called(tokenString)
	return args.Bool(0)
}

func (m *MockKeycloakClient) GetUserID(claims interface{}) string {
	args := m.Called(claims)
	return args.String(0)
}

func (m *MockKeycloakClient) GetUsername(claims interface{}) string {
	args := m.Called(claims)
	return args.String(0)
}

func (m *MockKeycloakClient) MapKeycloakRoleToLocal(claims interface{}) string {
	args := m.Called(claims)
	return args.String(0)
}

// TestAuthService_Register тестирует регистрацию нового пользователя
func TestAuthService_Register(t *testing.T) {
	t.Run("successful registration", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)
		mockPublisher := new(MockEventPublisher)

		service := NewAuthService(mockRepo, mockJWT).WithEventPublisher(mockPublisher)

		req := RegisterRequest{
			Username: "testuser",
			Email:    "test@example.com",
			Password: "password123",
			Role:     models.RoleUser,
		}

		// Mock expectations
		mockRepo.On("ExistsByEmail", req.Email).Return(false, nil)
		mockRepo.On("ExistsByUsername", req.Username).Return(false, nil)
		mockRepo.On("Create", mock.AnythingOfType("models.User")).Return(1, nil)
		mockPublisher.On("PublishUserRegistration", mock.Anything, mock.MatchedBy(func(user models.User) bool {
			return user.ID == 1 && user.Username == req.Username && user.Email == req.Email && user.PasswordHash == ""
		})).Return(nil)
		mockJWT.On("GenerateToken", mock.AnythingOfType("models.User")).Return("access_token", nil)
		mockJWT.On("GenerateTokenWithExpiration", mock.AnythingOfType("models.User"), 7*24*time.Hour).Return("refresh_token", nil)

		// Execute
		response, err := service.Register(req)

		// Assert
		require.NoError(t, err)
		require.NotNil(t, response)
		assert.Equal(t, "access_token", response.AccessToken)
		assert.Equal(t, "refresh_token", response.RefreshToken)
		assert.Equal(t, int64(24*60*60), response.ExpiresIn)
		assert.Equal(t, req.Username, response.User.Username)
		assert.Equal(t, req.Email, response.User.Email)
		assert.Equal(t, req.Role, response.User.Role)
		assert.Empty(t, response.User.PasswordHash) // Should be cleared

		mockRepo.AssertExpectations(t)
		mockPublisher.AssertExpectations(t)
		mockJWT.AssertExpectations(t)
	})

	t.Run("registration with existing email should fail", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		req := RegisterRequest{
			Username: "testuser",
			Email:    "existing@example.com",
			Password: "password123",
		}

		// Mock expectations
		mockRepo.On("ExistsByEmail", req.Email).Return(true, nil)

		// Execute
		response, err := service.Register(req)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, response)
		assert.Equal(t, sharedErrors.ErrDuplicateKey, err)

		mockRepo.AssertExpectations(t)
	})

	t.Run("registration with existing username should fail", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		req := RegisterRequest{
			Username: "existinguser",
			Email:    "test@example.com",
			Password: "password123",
		}

		// Mock expectations
		mockRepo.On("ExistsByEmail", req.Email).Return(false, nil)
		mockRepo.On("ExistsByUsername", req.Username).Return(true, nil)

		// Execute
		response, err := service.Register(req)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, response)
		assert.Equal(t, sharedErrors.ErrDuplicateKey, err)

		mockRepo.AssertExpectations(t)
	})

	t.Run("registration with weak password should fail", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		req := RegisterRequest{
			Username: "testuser",
			Email:    "test@example.com",
			Password: "123", // Too short
		}

		// Execute
		response, err := service.Register(req)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, response)
		assert.Equal(t, sharedErrors.ErrWeakPassword, err)
	})

	t.Run("registration with empty required fields should fail", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		tests := []RegisterRequest{
			{Username: "", Email: "test@example.com", Password: "password123"},
			{Username: "testuser", Email: "", Password: "password123"},
			{Username: "testuser", Email: "test@example.com", Password: ""},
		}

		for _, req := range tests {
			response, err := service.Register(req)
			assert.Error(t, err)
			assert.Nil(t, response)
			assert.Equal(t, sharedErrors.ErrEmptyRequiredField, err)
		}
	})

	t.Run("registration defaults to user role when role is empty", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		req := RegisterRequest{
			Username: "testuser",
			Email:    "test@example.com",
			Password: "password123",
			// Role is empty
		}

		// Mock expectations
		mockRepo.On("ExistsByEmail", req.Email).Return(false, nil)
		mockRepo.On("ExistsByUsername", req.Username).Return(false, nil)
		mockRepo.On("Create", mock.MatchedBy(func(user models.User) bool {
			return user.Role == models.RoleUser
		})).Return(1, nil)
		mockJWT.On("GenerateToken", mock.AnythingOfType("models.User")).Return("access_token", nil)
		mockJWT.On("GenerateTokenWithExpiration", mock.AnythingOfType("models.User"), 7*24*time.Hour).Return("refresh_token", nil)

		// Execute
		response, err := service.Register(req)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, models.RoleUser, response.User.Role)

		mockRepo.AssertExpectations(t)
		mockJWT.AssertExpectations(t)
	})
}

func TestAuthService_Logout(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := new(MockJWTService)
	service := NewAuthService(mockRepo, mockJWT)

	expiry := time.Now().Add(time.Hour).Unix()
	mockJWT.On("ParseClaims", "valid_token").Return(jwt.MapClaims{
		"jti": "tok_1",
		"exp": float64(expiry),
	}, nil)

	err := service.Logout("valid_token")

	require.NoError(t, err)
	mockJWT.AssertExpectations(t)
}

func TestAuthService_ValidateToken_Blacklisted(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := new(MockJWTService)
	service := NewAuthService(mockRepo, mockJWT)

	expiry := time.Now().Add(time.Hour).Unix()
	mockJWT.On("ParseClaims", "token").Return(jwt.MapClaims{
		"jti": "tok_2",
		"exp": float64(expiry),
	}, nil).Once()
	require.NoError(t, service.Logout("token"))

	mockJWT.On("ParseClaims", "token").Return(jwt.MapClaims{
		"jti": "tok_2",
		"exp": float64(expiry),
	}, nil).Once()

	user, err := service.ValidateToken("token")

	require.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, sharedErrors.ErrInvalidToken, err)
	mockJWT.AssertExpectations(t)
}

// TestAuthService_Login тестирует логин пользователя
func TestAuthService_Login(t *testing.T) {
	t.Run("successful login with correct credentials", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		req := LoginRequest{
			Username: "testuser",
			Password: "password123",
		}

		// Create a user with hashed password
		hashedPassword, _ := service.hashPassword("password123")
		user := &models.User{
			ID:           1,
			Username:     "testuser",
			Email:        "test@example.com",
			PasswordHash: hashedPassword,
			Role:         models.RoleUser,
		}

		// Mock expectations
		mockRepo.On("GetByUsername", req.Username).Return(user, nil)
		mockJWT.On("GenerateToken", mock.AnythingOfType("models.User")).Return("access_token", nil)
		mockJWT.On("GenerateTokenWithExpiration", mock.AnythingOfType("models.User"), 7*24*time.Hour).Return("refresh_token", nil)

		// Execute
		response, err := service.Login(req)

		// Assert
		require.NoError(t, err)
		require.NotNil(t, response)
		assert.Equal(t, "access_token", response.AccessToken)
		assert.Equal(t, "refresh_token", response.RefreshToken)
		assert.Equal(t, user.Username, response.User.Username)
		assert.Equal(t, user.Email, response.User.Email)
		assert.Empty(t, response.User.PasswordHash) // Should be cleared

		mockRepo.AssertExpectations(t)
		mockJWT.AssertExpectations(t)
	})

	t.Run("login with incorrect password should fail", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		req := LoginRequest{
			Username: "testuser",
			Password: "wrongpassword",
		}

		// Create a user with different hashed password
		hashedPassword, _ := service.hashPassword("correctpassword")
		user := &models.User{
			ID:           1,
			Username:     "testuser",
			Email:        "test@example.com",
			PasswordHash: hashedPassword,
			Role:         models.RoleUser,
		}

		// Mock expectations
		mockRepo.On("GetByUsername", req.Username).Return(user, nil)

		// Execute
		response, err := service.Login(req)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, response)
		assert.Equal(t, sharedErrors.ErrInvalidCredentials, err)

		mockRepo.AssertExpectations(t)
	})

	t.Run("login with non-existent user should fail", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		req := LoginRequest{
			Username: "nonexistent",
			Password: "password123",
		}

		// Mock expectations
		mockRepo.On("GetByUsername", req.Username).Return(nil, errors.New("user not found"))

		// Execute
		response, err := service.Login(req)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, response)
		assert.Equal(t, sharedErrors.ErrInvalidCredentials, err)

		mockRepo.AssertExpectations(t)
	})

	t.Run("login with empty credentials should fail", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		tests := []LoginRequest{
			{Username: "", Password: "password123"},
			{Username: "testuser", Password: ""},
		}

		for _, req := range tests {
			response, err := service.Login(req)
			assert.Error(t, err)
			assert.Nil(t, response)
			assert.Equal(t, sharedErrors.ErrEmptyRequiredField, err)
		}
	})
}

// TestAuthService_ValidateToken тестирует валидацию JWT токена
func TestAuthService_ValidateToken(t *testing.T) {
	t.Run("validate valid token", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		token := "valid_token"
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Email:    "test@example.com",
			Role:     models.RoleUser,
		}

		// Mock expectations
		mockJWT.On("ParseClaims", token).Return(jwt.MapClaims{
			"jti": "tok_valid",
			"exp": float64(time.Now().Add(time.Hour).Unix()),
		}, nil)
		mockJWT.On("ValidateToken", token).Return(user, nil)

		// Execute
		result, err := service.ValidateToken(token)

		// Assert
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, user.ID, result.ID)
		assert.Equal(t, user.Username, result.Username)

		mockJWT.AssertExpectations(t)
	})

	t.Run("validate invalid token", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		token := "invalid_token"

		// Mock expectations
		mockJWT.On("ParseClaims", token).Return(nil, errors.New("invalid token"))

		// Execute
		result, err := service.ValidateToken(token)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, result)

		mockJWT.AssertExpectations(t)
	})
}

// TestAuthService_RefreshToken тестирует обновление JWT токена
func TestAuthService_RefreshToken(t *testing.T) {
	t.Run("refresh valid token", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		refreshToken := "valid_refresh_token"
		user := &models.User{
			ID:       1,
			Username: "testuser",
			Email:    "test@example.com",
			Role:     models.RoleUser,
		}

		// Mock expectations
		mockJWT.On("ParseClaims", refreshToken).Return(jwt.MapClaims{
			"jti": "tok_refresh",
			"exp": float64(time.Now().Add(time.Hour).Unix()),
		}, nil)
		mockJWT.On("ValidateToken", refreshToken).Return(user, nil)
		mockJWT.On("GenerateToken", *user).Return("new_access_token", nil)
		mockJWT.On("GenerateTokenWithExpiration", *user, 7*24*time.Hour).Return("new_refresh_token", nil)

		// Execute
		response, err := service.RefreshToken(refreshToken)

		// Assert
		require.NoError(t, err)
		require.NotNil(t, response)
		assert.Equal(t, "new_access_token", response.AccessToken)
		assert.Equal(t, "new_refresh_token", response.RefreshToken)
		assert.Equal(t, user.Username, response.User.Username)

		mockJWT.AssertExpectations(t)
	})

	t.Run("refresh invalid token", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		refreshToken := "invalid_refresh_token"

		// Mock expectations
		mockJWT.On("ParseClaims", refreshToken).Return(nil, errors.New("invalid token"))

		// Execute
		response, err := service.RefreshToken(refreshToken)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, response)
		assert.Equal(t, sharedErrors.ErrInvalidToken, err)

		mockJWT.AssertExpectations(t)
	})
}

// TestAuthService_Keycloak тестирует интеграцию с Keycloak
func TestAuthService_Keycloak(t *testing.T) {
	t.Run("keycloak integration enabled", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)
		mockKeycloak := new(MockKeycloakClient)

		service := NewAuthServiceWithKeycloak(mockRepo, mockJWT, mockKeycloak, true, true)

		assert.True(t, service.IsKeycloakEnabled())
	})

	t.Run("keycloak integration disabled", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockJWT := new(MockJWTService)

		service := NewAuthService(mockRepo, mockJWT)

		assert.False(t, service.IsKeycloakEnabled())
	})
}
