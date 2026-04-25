package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"cinematique/services/auth-service/internal/auth"
	"cinematique/shared/pkg/errors"
	"cinematique/shared/pkg/models"
)

// MockAuthService мок для AuthService
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Register(req auth.RegisterRequest) (*auth.AuthResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*auth.AuthResponse), args.Error(1)
}

func (m *MockAuthService) Login(req auth.LoginRequest) (*auth.AuthResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*auth.AuthResponse), args.Error(1)
}

func (m *MockAuthService) Logout(token string) error {
	args := m.Called(token)
	return args.Error(0)
}

func (m *MockAuthService) ValidateToken(token string) (*models.User, error) {
	args := m.Called(token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockAuthService) RefreshToken(refreshToken string) (*auth.AuthResponse, error) {
	args := m.Called(refreshToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*auth.AuthResponse), args.Error(1)
}

func (m *MockAuthService) ValidateKeycloakToken(token string) (*models.User, error) {
	args := m.Called(token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockAuthService) ValidateTokenUniversal(token string) (*models.User, error) {
	args := m.Called(token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockAuthService) IsKeycloakEnabled() bool {
	args := m.Called()
	return args.Bool(0)
}

// setupTestRouter создает тестовый роутер с обработчиками
func setupTestRouter(authService *MockAuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	handler := NewAuthHandler(authService)

	v1 := router.Group("/api/v1/auth")
	{
		v1.POST("/register", handler.Register)
		v1.POST("/login", handler.Login)
		v1.POST("/logout", handler.Logout)
		v1.POST("/validate", handler.ValidateToken)
		v1.POST("/refresh", handler.RefreshToken)
		v1.POST("/validate-keycloak", handler.ValidateKeycloakToken)
		v1.POST("/validate-universal", handler.ValidateTokenUniversal)
	}

	router.GET("/health", handler.HealthCheck)
	router.GET("/ready", handler.ReadyCheck)

	return router
}

// TestAuthHandler_Register тестирует POST /api/v1/auth/register
func TestAuthHandler_Register(t *testing.T) {
	t.Run("successful registration", func(t *testing.T) {
		mockService := new(MockAuthService)
		router := setupTestRouter(mockService)

		reqBody := auth.RegisterRequest{
			Username: "testuser",
			Email:    "test@example.com",
			Password: "password123",
			Role:     models.RoleUser,
		}

		expectedResponse := &auth.AuthResponse{
			AccessToken:  "access_token",
			RefreshToken: "refresh_token",
			ExpiresIn:    86400,
			User: models.User{
				ID:       1,
				Username: "testuser",
				Email:    "test@example.com",
				Role:     models.RoleUser,
			},
		}

		// Mock expectations
		mockService.On("Register", reqBody).Return(expectedResponse, nil)

		// Prepare request
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Execute
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusCreated, w.Code)

		var response auth.AuthResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(t, expectedResponse.AccessToken, response.AccessToken)
		assert.Equal(t, expectedResponse.RefreshToken, response.RefreshToken)
		assert.Equal(t, expectedResponse.User.Username, response.User.Username)

		mockService.AssertExpectations(t)
	})

	t.Run("registration with duplicate user", func(t *testing.T) {
		mockService := new(MockAuthService)
		router := setupTestRouter(mockService)

		reqBody := auth.RegisterRequest{
			Username: "existinguser",
			Email:    "existing@example.com",
			Password: "password123",
		}

		// Mock expectations
		mockService.On("Register", reqBody).Return(nil, errors.ErrDuplicateKey)

		// Prepare request
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Execute
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusConflict, w.Code)

		var response map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "user already exists", response["error"])

		mockService.AssertExpectations(t)
	})

	t.Run("registration with weak password", func(t *testing.T) {
		mockService := new(MockAuthService)
		router := setupTestRouter(mockService)

		reqBody := auth.RegisterRequest{
			Username: "testuser",
			Email:    "test@example.com",
			Password: "123",
		}

		// Не устанавливаем mock expectations, так как валидация Gin отклонит запрос до вызова сервиса

		// Prepare request
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Execute
		router.ServeHTTP(w, req)

		// Assert - ожидаем ошибку валидации
		assert.Equal(t, http.StatusBadRequest, w.Code)

		var response map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response["error"], "Password")
	})

	t.Run("registration with invalid JSON", func(t *testing.T) {
		mockService := new(MockAuthService)
		router := setupTestRouter(mockService)

		// Invalid JSON
		req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Execute
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// TestAuthHandler_Login тестирует POST /api/v1/auth/login
func TestAuthHandler_Login(t *testing.T) {
	t.Run("successful login", func(t *testing.T) {
		mockService := new(MockAuthService)
		router := setupTestRouter(mockService)

		reqBody := auth.LoginRequest{
			Username: "testuser",
			Password: "password123",
		}

		expectedResponse := &auth.AuthResponse{
			AccessToken:  "access_token",
			RefreshToken: "refresh_token",
			ExpiresIn:    86400,
			User: models.User{
				ID:       1,
				Username: "testuser",
				Email:    "test@example.com",
				Role:     models.RoleUser,
			},
		}

		// Mock expectations
		mockService.On("Login", reqBody).Return(expectedResponse, nil)

		// Prepare request
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Execute
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)

		var response auth.AuthResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(t, expectedResponse.AccessToken, response.AccessToken)
		assert.Equal(t, expectedResponse.User.Username, response.User.Username)

		mockService.AssertExpectations(t)
	})

	t.Run("login with invalid credentials", func(t *testing.T) {
		mockService := new(MockAuthService)
		router := setupTestRouter(mockService)

		reqBody := auth.LoginRequest{
			Username: "testuser",
			Password: "wrongpassword",
		}

		// Mock expectations
		mockService.On("Login", reqBody).Return(nil, errors.ErrInvalidCredentials)

		// Prepare request
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Execute
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "invalid credentials", response["error"])

		mockService.AssertExpectations(t)
	})
}

// TestAuthHandler_ValidateToken тестирует POST /api/v1/auth/validate
func TestAuthHandler_ValidateToken(t *testing.T) {
	t.Run("validate valid token", func(t *testing.T) {
		mockService := new(MockAuthService)
		router := setupTestRouter(mockService)

		reqBody := map[string]string{
			"token": "valid_token",
		}

		expectedUser := &models.User{
			ID:       1,
			Username: "testuser",
			Email:    "test@example.com",
			Role:     models.RoleUser,
		}

		// Mock expectations
		mockService.On("ValidateToken", "valid_token").Return(expectedUser, nil)

		// Prepare request
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/validate", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Execute
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.True(t, response["valid"].(bool))
		assert.NotNil(t, response["user"])

		mockService.AssertExpectations(t)
	})

	t.Run("validate invalid token", func(t *testing.T) {
		mockService := new(MockAuthService)
		router := setupTestRouter(mockService)

		reqBody := map[string]string{
			"token": "invalid_token",
		}

		// Mock expectations
		mockService.On("ValidateToken", "invalid_token").Return(nil, errors.ErrInvalidToken)

		// Prepare request
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/validate", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Execute
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "invalid token", response["error"])

		mockService.AssertExpectations(t)
	})
}

// TestAuthHandler_RefreshToken тестирует POST /api/v1/auth/refresh
func TestAuthHandler_RefreshToken(t *testing.T) {
	t.Run("refresh valid token", func(t *testing.T) {
		mockService := new(MockAuthService)
		router := setupTestRouter(mockService)

		reqBody := map[string]string{
			"refresh_token": "valid_refresh_token",
		}

		expectedResponse := &auth.AuthResponse{
			AccessToken:  "new_access_token",
			RefreshToken: "new_refresh_token",
			ExpiresIn:    86400,
			User: models.User{
				ID:       1,
				Username: "testuser",
				Email:    "test@example.com",
				Role:     models.RoleUser,
			},
		}

		// Mock expectations
		mockService.On("RefreshToken", "valid_refresh_token").Return(expectedResponse, nil)

		// Prepare request
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/refresh", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Execute
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)

		var response auth.AuthResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(t, expectedResponse.AccessToken, response.AccessToken)
		assert.Equal(t, expectedResponse.RefreshToken, response.RefreshToken)

		mockService.AssertExpectations(t)
	})

	t.Run("refresh invalid token", func(t *testing.T) {
		mockService := new(MockAuthService)
		router := setupTestRouter(mockService)

		reqBody := map[string]string{
			"refresh_token": "invalid_refresh_token",
		}

		// Mock expectations
		mockService.On("RefreshToken", "invalid_refresh_token").Return(nil, errors.ErrInvalidToken)

		// Prepare request
		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/refresh", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Execute
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "invalid refresh token", response["error"])

		mockService.AssertExpectations(t)
	})
}

func TestAuthHandler_Logout(t *testing.T) {
	t.Run("logout valid token", func(t *testing.T) {
		mockService := new(MockAuthService)
		router := setupTestRouter(mockService)

		reqBody := map[string]string{"token": "valid_token"}
		mockService.On("Logout", "valid_token").Return(nil)

		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/logout", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "logged_out", response["status"])

		mockService.AssertExpectations(t)
	})

	t.Run("logout invalid token", func(t *testing.T) {
		mockService := new(MockAuthService)
		router := setupTestRouter(mockService)

		reqBody := map[string]string{"token": "invalid_token"}
		mockService.On("Logout", "invalid_token").Return(errors.ErrInvalidToken)

		jsonBody, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/logout", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		mockService.AssertExpectations(t)
	})
}

// TestAuthHandler_HealthCheck тестирует GET /health
func TestAuthHandler_HealthCheck(t *testing.T) {
	mockService := new(MockAuthService)
	router := setupTestRouter(mockService)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	// Execute
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "healthy", response["status"])
	assert.Equal(t, "auth-service", response["service"])
}

func TestAuthHandler_ReadyCheck(t *testing.T) {
	mockService := new(MockAuthService)
	router := setupTestRouter(mockService)

	req := httptest.NewRequest("GET", "/ready", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "ready", response["status"])
	assert.Equal(t, "auth-service", response["service"])
}

// TestAuthHandler_ValidationErrors тестирует ошибки валидации
func TestAuthHandler_ValidationErrors(t *testing.T) {
	mockService := new(MockAuthService)
	router := setupTestRouter(mockService)

	tests := []struct {
		name     string
		endpoint string
		method   string
		body     interface{}
		wantCode int
	}{
		{
			name:     "register with missing required fields",
			endpoint: "/api/v1/auth/register",
			method:   "POST",
			body:     map[string]string{"username": "test"}, // Missing email and password
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "login with missing required fields",
			endpoint: "/api/v1/auth/login",
			method:   "POST",
			body:     map[string]string{"username": "test"}, // Missing password
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "validate with missing token",
			endpoint: "/api/v1/auth/validate",
			method:   "POST",
			body:     map[string]string{}, // Missing token
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "logout with missing token",
			endpoint: "/api/v1/auth/logout",
			method:   "POST",
			body:     map[string]string{},
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "refresh with missing refresh_token",
			endpoint: "/api/v1/auth/refresh",
			method:   "POST",
			body:     map[string]string{}, // Missing refresh_token
			wantCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonBody, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(tt.method, tt.endpoint, bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantCode, w.Code)
		})
	}
}
