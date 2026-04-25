package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	sharedAuth "cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/errors"
	"cinematique/shared/pkg/keycloak"
	"cinematique/shared/pkg/models"
)

// UserRepositoryInterface определяет методы для работы с пользователями
type UserRepositoryInterface interface {
	Create(user models.User) (int, error)
	GetByUsername(username string) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	GetByID(id int) (*models.User, error)
	Update(user models.User) error
	Delete(id int) error
	ExistsByUsername(username string) (bool, error)
	ExistsByEmail(email string) (bool, error)
}

// JWTServiceInterface определяет методы для работы с JWT
type JWTServiceInterface interface {
	GenerateToken(user models.User) (string, error)
	ValidateToken(token string) (*models.User, error)
	GenerateTokenWithExpiration(user models.User, expiration time.Duration) (string, error)
	RefreshToken(token string) (string, error)
	ParseClaims(token string) (jwt.MapClaims, error)
}

// AuthService - сервис аутентификации
type AuthService struct {
	repo            UserRepositoryInterface
	jwtService      JWTServiceInterface
	tokenBlacklist  sharedAuth.TokenBlacklist
	eventPublisher  EventPublisher
	keycloakClient  KeycloakClient
	keycloakEnabled bool
	fallbackToLocal bool
}

// EventPublisher publishes auth-related events.
type EventPublisher interface {
	PublishUserRegistration(ctx context.Context, user models.User) error
}

// KeycloakClient интерфейс для работы с Keycloak
type KeycloakClient interface {
	ValidateToken(tokenString string) (interface{}, error)
	ValidateTokenWithOptions(tokenString string, options interface{}) (interface{}, error)
	IsKeycloakToken(tokenString string) bool
	GetUserID(claims interface{}) string
	GetUsername(claims interface{}) string
	MapKeycloakRoleToLocal(claims interface{}) string
}

// AuthServiceInterface определяет методы сервиса аутентификации
type AuthServiceInterface interface {
	Register(req RegisterRequest) (*AuthResponse, error)
	Login(req LoginRequest) (*AuthResponse, error)
	Logout(token string) error
	ValidateToken(token string) (*models.User, error)
	RefreshToken(refreshToken string) (*AuthResponse, error)
	ValidateKeycloakToken(token string) (*models.User, error)
	ValidateTokenUniversal(token string) (*models.User, error)
	IsKeycloakEnabled() bool
}

// NewAuthService - создает новый сервис аутентификации
func NewAuthService(repo UserRepositoryInterface, jwtService JWTServiceInterface) *AuthService {
	return &AuthService{
		repo:            repo,
		jwtService:      jwtService,
		tokenBlacklist:  sharedAuth.NewInMemoryTokenBlacklist(),
		keycloakEnabled: false,
		fallbackToLocal: true,
	}
}

// WithEventPublisher configures optional event publishing.
func (s *AuthService) WithEventPublisher(publisher EventPublisher) *AuthService {
	s.eventPublisher = publisher
	return s
}

// NewAuthServiceWithKeycloak - создает сервис с поддержкой Keycloak
func NewAuthServiceWithKeycloak(
	repo UserRepositoryInterface,
	jwtService JWTServiceInterface,
	keycloakClient KeycloakClient,
	keycloakEnabled bool,
	fallbackToLocal bool,
) *AuthService {
	return &AuthService{
		repo:            repo,
		jwtService:      jwtService,
		keycloakClient:  keycloakClient,
		keycloakEnabled: keycloakEnabled,
		fallbackToLocal: fallbackToLocal,
	}
}

// RegisterRequest - запрос на регистрацию
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=64"`
	Role     string `json:"role,omitempty"`
}

// LoginRequest - запрос на логин
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse - ответ аутентификации
type AuthResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    int64       `json:"expires_in"`
	User         models.User `json:"user"`
}

// Register - регистрирует нового пользователя
func (s *AuthService) Register(req RegisterRequest) (*AuthResponse, error) {
	// Валидация входных данных
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return nil, errors.ErrEmptyRequiredField
	}

	if len(req.Password) < 6 {
		return nil, errors.ErrWeakPassword
	}

	// Проверка существования пользователя
	exists, err := s.repo.ExistsByEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check user existence: %w", err)
	}
	if exists {
		return nil, errors.ErrDuplicateKey
	}

	exists, err = s.repo.ExistsByUsername(req.Username)
	if err != nil {
		return nil, fmt.Errorf("failed to check username existence: %w", err)
	}
	if exists {
		return nil, errors.ErrDuplicateKey
	}

	// Хеширование пароля
	hashedPassword, err := s.hashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Установка роли по умолчанию
	role := req.Role
	if role == "" {
		role = models.RoleUser
	}

	// Создание пользователя
	user := models.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Role:         role,
	}

	userID, err := s.repo.Create(user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	user.ID = userID

	if s.eventPublisher != nil {
		publishUser := user
		publishUser.PasswordHash = ""
		if err := s.eventPublisher.PublishUserRegistration(context.Background(), publishUser); err != nil {
			return nil, fmt.Errorf("failed to publish user registration event: %w", err)
		}
	}

	// Генерация JWT токенов
	accessToken, err := s.jwtService.GenerateToken(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := s.jwtService.GenerateTokenWithExpiration(user, 7*24*time.Hour) // 7 дней
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Очищаем пароль хеш перед возвратом
	user.PasswordHash = ""

	return &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(24 * 60 * 60), // 24 часа в секундах
		User:         user,
	}, nil
}

// Login - выполняет логин пользователя
func (s *AuthService) Login(req LoginRequest) (*AuthResponse, error) {
	// Валидация входных данных
	if req.Username == "" || req.Password == "" {
		return nil, errors.ErrEmptyRequiredField
	}

	// Получение пользователя из базы данных
	user, err := s.repo.GetByUsername(req.Username)
	if err != nil {
		return nil, errors.ErrInvalidCredentials
	}

	// Проверка пароля
	err = s.checkPassword(user.PasswordHash, req.Password)
	if err != nil {
		return nil, errors.ErrInvalidCredentials
	}

	// Генерация JWT токенов
	accessToken, err := s.jwtService.GenerateToken(*user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := s.jwtService.GenerateTokenWithExpiration(*user, 7*24*time.Hour) // 7 дней
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Очищаем пароль хеш перед возвратом
	user.PasswordHash = ""

	return &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(24 * 60 * 60), // 24 часа в секундах
		User:         *user,
	}, nil
}

// ValidateToken - валидирует JWT токен
func (s *AuthService) ValidateToken(token string) (*models.User, error) {
	if err := s.ensureTokenNotBlacklisted(token); err != nil {
		return nil, err
	}
	return s.jwtService.ValidateToken(token)
}

// Logout revokes a token until it expires.
func (s *AuthService) Logout(token string) error {
	claims, err := s.jwtService.ParseClaims(token)
	if err != nil {
		return errors.ErrInvalidToken
	}

	tokenID, ok := claims["jti"].(string)
	if !ok || tokenID == "" {
		return errors.ErrInvalidToken
	}

	expRaw, ok := claims["exp"].(float64)
	if !ok {
		return errors.ErrInvalidToken
	}

	if s.tokenBlacklist == nil {
		return nil
	}

	return s.tokenBlacklist.Add(context.Background(), tokenID, time.Unix(int64(expRaw), 0))
}

// RefreshToken - обновляет JWT токен
func (s *AuthService) RefreshToken(refreshToken string) (*AuthResponse, error) {
	if err := s.ensureTokenNotBlacklisted(refreshToken); err != nil {
		return nil, err
	}

	user, err := s.jwtService.ValidateToken(refreshToken)
	if err != nil {
		return nil, errors.ErrInvalidToken
	}

	// Генерация новых токенов
	accessToken, err := s.jwtService.GenerateToken(*user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	newRefreshToken, err := s.jwtService.GenerateTokenWithExpiration(*user, 7*24*time.Hour) // 7 дней
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Очищаем пароль хеш перед возвратом
	user.PasswordHash = ""

	return &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int64(24 * 60 * 60), // 24 часа в секундах
		User:         *user,
	}, nil
}

func (s *AuthService) ensureTokenNotBlacklisted(token string) error {
	if s.tokenBlacklist == nil {
		return nil
	}

	claims, err := s.jwtService.ParseClaims(token)
	if err != nil {
		return errors.ErrInvalidToken
	}

	tokenID, ok := claims["jti"].(string)
	if !ok || tokenID == "" {
		return errors.ErrInvalidToken
	}

	blacklisted, err := s.tokenBlacklist.IsBlacklisted(context.Background(), tokenID)
	if err != nil {
		return fmt.Errorf("failed to check token blacklist: %w", err)
	}
	if blacklisted {
		return errors.ErrInvalidToken
	}

	return nil
}

// hashPassword - хеширует пароль
func (s *AuthService) hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to generate password hash: %w", err)
	}
	return string(hash), nil
}

// checkPassword - проверяет пароль
func (s *AuthService) checkPassword(hashedPassword, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return fmt.Errorf("password comparison failed: %w", err)
	}
	return nil
}

// ValidateKeycloakToken валидирует Keycloak токен и синхронизирует пользователя
func (s *AuthService) ValidateKeycloakToken(token string) (*models.User, error) {
	if !s.keycloakEnabled || s.keycloakClient == nil {
		return nil, errors.ErrInvalidToken
	}

	// Валидация через Keycloak
	userInfoRaw, err := s.keycloakClient.ValidateTokenWithOptions(token, nil)
	if err != nil {
		return nil, fmt.Errorf("keycloak validation failed: %w", err)
	}

	// Преобразуем interface{} в конкретный тип
	userInfo, ok := userInfoRaw.(*keycloak.UserInfo)
	if !ok {
		return nil, fmt.Errorf("invalid user info type from keycloak")
	}

	// Проверяем существование пользователя в локальной БД
	existingUser, err := s.repo.GetByUsername(userInfo.Username)
	if err == nil {
		// Пользователь существует - обновляем данные из Keycloak
		existingUser.Email = userInfo.Email
		existingUser.Role = userInfo.LocalRole
		if existingUser.Role == "" {
			existingUser.Role = models.RoleUser
		}
		existingUser.PasswordHash = "" // Очищаем перед возвратом
		return existingUser, nil
	}

	// Пользователь не существует - создаем нового
	newUser := models.User{
		Username: userInfo.Username,
		Email:    userInfo.Email,
		Role:     userInfo.LocalRole,
		// PasswordHash остается пустым для Keycloak пользователей
	}

	if newUser.Role == "" {
		newUser.Role = models.RoleUser
	}

	// Создаем пользователя в локальной БД
	userID, err := s.repo.Create(newUser)
	if err != nil {
		return nil, fmt.Errorf("failed to create keycloak user in local db: %w", err)
	}

	newUser.ID = userID
	newUser.PasswordHash = "" // Очищаем перед возвратом

	return &newUser, nil
}

// ValidateTokenUniversal валидирует токен (Keycloak или локальный)
func (s *AuthService) ValidateTokenUniversal(token string) (*models.User, error) {
	// Если Keycloak включен, проверяем тип токена
	if s.keycloakEnabled && s.keycloakClient != nil {
		if s.keycloakClient.IsKeycloakToken(token) {
			// Пытаемся валидировать через Keycloak
			user, err := s.ValidateKeycloakToken(token)
			if err == nil {
				return user, nil
			}

			// Если fallback отключен, возвращаем ошибку
			if !s.fallbackToLocal {
				return nil, err
			}
		}
	}

	// Валидация локального токена
	return s.ValidateToken(token)
}

// IsKeycloakEnabled возвращает статус Keycloak
func (s *AuthService) IsKeycloakEnabled() bool {
	return s.keycloakEnabled && s.keycloakClient != nil
}
