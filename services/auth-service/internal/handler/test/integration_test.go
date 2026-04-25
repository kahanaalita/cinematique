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

// MockUserRepository - мок для репозитория пользователей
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
