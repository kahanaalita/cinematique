package test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"cinematique/services/auth-service/internal/auth"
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

// TestAuthService_Register_Success - тест успешной регистрации
func TestAuthService_Register_Success(t *testing.T) {
	// Создаем моки
	mockRepo := new(MockUserRepository)
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)
	authService := auth.NewAuthService(mockRepo, jwtService)

	// Тестовые данные
	req := auth.RegisterRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		Role:     models.RoleUser,
	}

	// Настройка мока
	mockRepo.On("ExistsByEmail", req.Email).Return(false, nil)
	mockRepo.On("ExistsByUsername", req.Username).Return(false, nil)
	mockRepo.On("Create", mock.AnythingOfType("models.User")).Return(1, nil)

	// Выполняем тест
	response, err := authService.Register(req)

	// Проверки
	require.NoError(t, err, "Регистрация не должна возвращать ошибку")
	require.NotNil(t, response, "Response не должен быть nil")
	assert.NotEmpty(t, response.AccessToken, "Access token не должен быть пустым")
	assert.NotEmpty(t, response.RefreshToken, "Refresh token не должен быть пустым")
	assert.Greater(t, response.ExpiresIn, int64(0), "ExpiresIn должен быть положительным")
	assert.Equal(t, req.Username, response.User.Username, "Username должен совпадать")
	assert.Equal(t, req.Email, response.User.Email, "Email должен совпадать")
	assert.Equal(t, req.Role, response.User.Role, "Role должна совпадать")
	assert.Empty(t, response.User.PasswordHash, "Password hash не должен возвращаться")

	// Проверяем, что все моки были вызваны
	mockRepo.AssertExpectations(t)
}

// TestAuthService_Register_DuplicateEmail - тест регистрации с дублирующим email
func TestAuthService_Register_DuplicateEmail(t *testing.T) {
	mockRepo := new(MockUserRepository)
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)
	authService := auth.NewAuthService(mockRepo, jwtService)

	req := auth.RegisterRequest{
		Username: "testuser",
		Email:    "duplicate@example.com",
		Password: "password123",
	}

	// Настройка мока - email уже существует
	mockRepo.On("ExistsByEmail", req.Email).Return(true, nil)

	// Выполняем тест
	response, err := authService.Register(req)

	// Проверки
	assert.Error(t, err, "Регистрация с дублирующим email должна вернуть ошибку")
	assert.Nil(t, response, "Response должен быть nil при ошибке")

	// Проверяем, что мок был вызван
	mockRepo.AssertExpectations(t)
}

// TestAuthService_Register_WeakPassword - тест регистрации со слабым паролем
func TestAuthService_Register_WeakPassword(t *testing.T) {
	mockRepo := new(MockUserRepository)
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)
	authService := auth.NewAuthService(mockRepo, jwtService)

	req := auth.RegisterRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "123", // Слишком короткий
	}

	// Выполняем тест
	response, err := authService.Register(req)

	// Проверки
	assert.Error(t, err, "Регистрация со слабым паролем должна вернуть ошибку")
	assert.Nil(t, response, "Response должен быть nil при ошибке")

	// Проверяем, что моки не были вызваны (валидация происходит раньше)
	mockRepo.AssertNotCalled(t, "ExistsByEmail")
	mockRepo.AssertNotCalled(t, "ExistsByUsername")
}

// TestAuthService_Login_Success - тест успешного логина
func TestAuthService_Login_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)
	authService := auth.NewAuthService(mockRepo, jwtService)

	req := auth.LoginRequest{
		Username: "testuser",
		Password: "password123",
	}

	// Создаем пользователя с реальным хешированным паролем
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	user := models.User{
		ID:           1,
		Username:     req.Username,
		Email:        "test@example.com",
		PasswordHash: string(hashedPassword),
		Role:         models.RoleUser,
	}

	// Настройка мока
	mockRepo.On("GetByUsername", req.Username).Return(&user, nil)

	// Выполняем тест
	response, err := authService.Login(req)

	// Проверки
	require.NoError(t, err, "Логин не должен возвращать ошибку")
	require.NotNil(t, response, "Response не должен быть nil")
	assert.NotEmpty(t, response.AccessToken, "Access token не должен быть пустым")
	assert.NotEmpty(t, response.RefreshToken, "Refresh token не должен быть пустым")
	assert.Equal(t, user.Username, response.User.Username, "Username должен совпадать")
	assert.Empty(t, response.User.PasswordHash, "Password hash не должен возвращаться")

	// Проверяем, что мок был вызван
	mockRepo.AssertExpectations(t)
}

// TestAuthService_Login_InvalidCredentials - тест логина с неверными учетными данными
func TestAuthService_Login_InvalidCredentials(t *testing.T) {
	mockRepo := new(MockUserRepository)
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)
	authService := auth.NewAuthService(mockRepo, jwtService)

	req := auth.LoginRequest{
		Username: "nonexistent",
		Password: "password123",
	}

	// Настройка мока - пользователь не найден
	mockRepo.On("GetByUsername", req.Username).Return(nil, assert.AnError)

	// Выполняем тест
	response, err := authService.Login(req)

	// Проверки
	assert.Error(t, err, "Логин с неверными учетными данными должен вернуть ошибку")
	assert.Nil(t, response, "Response должен быть nil при ошибке")

	// Проверяем, что мок был вызван
	mockRepo.AssertExpectations(t)
}

// TestAuthService_ValidateToken_Success - тест успешной валидации токена
func TestAuthService_ValidateToken_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	jwtService := auth.NewJWTService("test-secret", 24*time.Hour)
	authService := auth.NewAuthService(mockRepo, jwtService)

	user := models.User{
		ID:       123,
		Username: "testuser",
		Email:    "test@example.com",
		Role:     models.RoleUser,
	}

	// Генерируем токен
	token, err := jwtService.GenerateToken(user)
	require.NoError(t, err)

	// Валидируем токен
	validatedUser, err := authService.ValidateToken(token)

	// Проверки
	require.NoError(t, err, "Валидация токена не должна возвращать ошибку")
	require.NotNil(t, validatedUser, "User не должен быть nil")
	assert.Equal(t, user.ID, validatedUser.ID, "User ID должен совпадать")
	assert.Equal(t, user.Username, validatedUser.Username, "Username должен совпадать")
	assert.Equal(t, user.Email, validatedUser.Email, "Email должен совпадать")
	assert.Equal(t, user.Role, validatedUser.Role, "Role должна совпадать")

	// Проверяем, что моки не были вызваны (валидация токена не требует БД)
	mockRepo.AssertNotCalled(t, "GetByUsername")
}
