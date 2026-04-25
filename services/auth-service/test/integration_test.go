package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"cinematique/services/auth-service/internal/auth"
	"cinematique/services/auth-service/internal/handler"
	"cinematique/shared/pkg/models"
)

// setupTestRouter - создает тестовый роутер с моками
func setupTestRouter() (*gin.Engine, *MockUserRepository) {
	gin.SetMode(gin.TestMode)

	// Создаем моки
	mockRepo := new(MockUserRepository)
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)
	authService := auth.NewAuthService(mockRepo, jwtService)
	authHandler := handler.NewAuthHandler(authService)

	// Настраиваем роутер
	router := gin.New()
	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/validate", authHandler.ValidateToken)
			auth.POST("/refresh", authHandler.RefreshToken)
		}
		api.GET("/health", authHandler.HealthCheck)
	}

	return router, mockRepo
}

// TestAuthHandler_Register_Success - интеграционный тест регистрации
func TestAuthHandler_Register_Success(t *testing.T) {
	router, mockRepo := setupTestRouter()

	reqBody := auth.RegisterRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		Role:     models.RoleUser,
	}

	// Настройка мока
	mockRepo.On("ExistsByEmail", reqBody.Email).Return(false, nil)
	mockRepo.On("ExistsByUsername", reqBody.Username).Return(false, nil)
	mockRepo.On("Create", mock.AnythingOfType("models.User")).Return(1, nil)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Проверки
	assert.Equal(t, http.StatusCreated, w.Code, "Регистрация должна вернуть 201")

	var response auth.AuthResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.NotEmpty(t, response.AccessToken, "Access token не должен быть пустым")
	assert.NotEmpty(t, response.RefreshToken, "Refresh token не должен быть пустым")
	assert.Equal(t, reqBody.Username, response.User.Username, "Username должен совпадать")
	assert.Equal(t, reqBody.Email, response.User.Email, "Email должен совпадать")
	assert.Empty(t, response.User.PasswordHash, "Password hash не должен возвращаться")

	mockRepo.AssertExpectations(t)
}

// TestAuthHandler_Register_DuplicateEmail - интеграционный тест регистрации с дублирующим email
func TestAuthHandler_Register_DuplicateEmail(t *testing.T) {
	router, mockRepo := setupTestRouter()

	reqBody := auth.RegisterRequest{
		Username: "testuser",
		Email:    "duplicate@example.com",
		Password: "password123",
	}

	// Настройка мока - email уже существует
	mockRepo.On("ExistsByEmail", reqBody.Email).Return(true, nil)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Проверки
	assert.Equal(t, http.StatusConflict, w.Code, "Дублирующий email должен вернуть 409")

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "user already exists", response["error"], "Ошибка должна быть о дублирующем пользователе")

	mockRepo.AssertExpectations(t)
}

// TestAuthHandler_Register_InvalidData - интеграционный тест регистрации с невалидными данными
func TestAuthHandler_Register_InvalidData(t *testing.T) {
	router, _ := setupTestRouter()

	testCases := []struct {
		name     string
		reqBody  map[string]interface{}
		expected int
	}{
		{
			name: "Отсутствует username",
			reqBody: map[string]interface{}{
				"email":    "test@example.com",
				"password": "password123",
			},
			expected: http.StatusBadRequest,
		},
		{
			name: "Слишком короткий пароль",
			reqBody: map[string]interface{}{
				"username": "testuser",
				"email":    "test@example.com",
				"password": "123",
			},
			expected: http.StatusBadRequest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(tc.reqBody)
			req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.expected, w.Code, tc.name)
		})
	}
}

// TestAuthHandler_Login_Success - интеграционный тест успешного логина
func TestAuthHandler_Login_Success(t *testing.T) {
	router, mockRepo := setupTestRouter()

	reqBody := auth.LoginRequest{
		Username: "testuser",
		Password: "password123",
	}

	// Создаем пользователя с реальным хешированным паролем
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(reqBody.Password), bcrypt.DefaultCost)
	user := models.User{
		ID:           1,
		Username:     reqBody.Username,
		Email:        "test@example.com",
		PasswordHash: string(hashedPassword),
		Role:         models.RoleUser,
	}

	// Настройка мока
	mockRepo.On("GetByUsername", reqBody.Username).Return(&user, nil)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Проверки
	assert.Equal(t, http.StatusOK, w.Code, "Логин должен вернуть 200")

	var response auth.AuthResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.NotEmpty(t, response.AccessToken, "Access token не должен быть пустым")
	assert.NotEmpty(t, response.RefreshToken, "Refresh token не должен быть пустым")
	assert.Equal(t, user.Username, response.User.Username, "Username должен совпадать")
	assert.Empty(t, response.User.PasswordHash, "Password hash не должен возвращаться")

	mockRepo.AssertExpectations(t)
}

// TestAuthHandler_Login_InvalidCredentials - интеграционный тест логина с неверными учетными данными
func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	router, mockRepo := setupTestRouter()

	reqBody := auth.LoginRequest{
		Username: "nonexistent",
		Password: "password123",
	}

	// Настройка мока - пользователь не найден
	mockRepo.On("GetByUsername", reqBody.Username).Return(nil, assert.AnError)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Проверки
	assert.Equal(t, http.StatusUnauthorized, w.Code, "Неверные учетные данные должны вернуть 401")

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "invalid credentials", response["error"], "Ошибка должна быть о неверных учетных данных")

	mockRepo.AssertExpectations(t)
}

// TestAuthHandler_ValidateToken_Success - интеграционный тест валидации токена
func TestAuthHandler_ValidateToken_Success(t *testing.T) {
	router, _ := setupTestRouter()

	user := models.User{
		ID:       123,
		Username: "testuser",
		Email:    "test@example.com",
		Role:     models.RoleUser,
	}

	// Генерируем токен
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)
	token, err := jwtService.GenerateToken(user)
	require.NoError(t, err)

	reqBody := map[string]interface{}{
		"token": token,
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/auth/validate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Проверки
	assert.Equal(t, http.StatusOK, w.Code, "Валидация токена должна вернуть 200")

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, true, response["valid"], "Токен должен быть валидным")
	assert.NotNil(t, response["user"], "User не должен быть nil")

	userData := response["user"].(map[string]interface{})
	assert.Equal(t, user.Username, userData["username"], "Username должен совпадать")
	assert.Equal(t, user.Email, userData["email"], "Email должен совпадать")
}

// TestAuthHandler_HealthCheck - интеграционный тест проверки здоровья
func TestAuthHandler_HealthCheck(t *testing.T) {
	router, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/api/v1/health", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Проверки
	assert.Equal(t, http.StatusOK, w.Code, "Health check должен вернуть 200")

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "healthy", response["status"], "Статус должен быть healthy")
	assert.Equal(t, "auth-service", response["service"], "Сервис должен быть auth-service")
}
