package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"cinematique/services/user-service/internal/user/domain"
	"cinematique/services/user-service/internal/user/repository"
	"cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/cache"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"
)

// UserService интерфейс определяет операции пользовательского сервиса
type UserService interface {
	CreateUser(ctx context.Context, req *domain.UserCreateRequest) (*domain.UserProfile, error)
	CreateProfile(ctx context.Context, email, username string, roles []string) (*domain.UserProfile, error)
	GetUser(ctx context.Context, id uuid.UUID) (*domain.UserProfile, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.UserProfile, error)
	UpdateUser(ctx context.Context, id uuid.UUID, req *domain.UserUpdateRequest) (*domain.UserProfile, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
	ListUsers(ctx context.Context, req *domain.UserListRequest) (*domain.UserListResponse, error)
	Login(ctx context.Context, req *domain.UserLoginRequest) (*domain.UserLoginResponse, error)
	RefreshToken(ctx context.Context, req *domain.UserRefreshTokenRequest) (*domain.UserLoginResponse, error)
	Logout(ctx context.Context, userID uuid.UUID, tokenID string) error
	ChangePassword(ctx context.Context, userID uuid.UUID, req *domain.UserChangePasswordRequest) error
	ForgotPassword(ctx context.Context, req *domain.UserForgotPasswordRequest) error
	ResetPassword(ctx context.Context, req *domain.UserResetPasswordRequest) error
	VerifyEmail(ctx context.Context, req *domain.UserVerifyEmailRequest) error
	GetUserStats(ctx context.Context) (*domain.UserStats, error)
	GetUserActivities(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.UserActivity, error)
	ActivateUser(ctx context.Context, id uuid.UUID) error
	DeactivateUser(ctx context.Context, id uuid.UUID) error
	UpdateUserRoles(ctx context.Context, id uuid.UUID, roles []string) error
}

// userService реализует UserService
type userService struct {
	repo           repository.UserRepository
	kafkaProducer  *messaging.Producer
	cache          *cache.Cache
	jwtManager     *auth.JWTManager
	tokenBlacklist auth.TokenBlacklist
}

// NewUserService создает новый пользовательский сервис
func NewUserService(
	repo repository.UserRepository,
	kafkaProducer *messaging.Producer,
	cache *cache.Cache,
	jwtManager *auth.JWTManager,
	tokenBlacklist auth.TokenBlacklist,
) UserService {
	return &userService{
		repo:           repo,
		kafkaProducer:  kafkaProducer,
		cache:          cache,
		jwtManager:     jwtManager,
		tokenBlacklist: tokenBlacklist,
	}
}

// CreateUser создает нового пользователя
func (s *userService) CreateUser(ctx context.Context, req *domain.UserCreateRequest) (*domain.UserProfile, error) {
	// Validate input
	if err := s.validateCreateRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Check if user already exists
	if existingUser, err := s.repo.GetByEmail(ctx, req.Email); err == nil && existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	if existingUser, err := s.repo.GetByUsername(ctx, req.Username); err == nil && existingUser != nil {
		return nil, fmt.Errorf("user with username %s already exists", req.Username)
	}

	// Hash password
	passwordHash, err := s.hashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	now := time.Now()
	user := &domain.User{
		ID:         uuid.New(),
		Email:      strings.ToLower(strings.TrimSpace(req.Email)),
		Username:   strings.ToLower(strings.TrimSpace(req.Username)),
		FirstName:  strings.TrimSpace(req.FirstName),
		LastName:   strings.TrimSpace(req.LastName),
		Password:   passwordHash,
		IsActive:   true,
		IsVerified: false, // Требуется верификация email
		Roles:      []string{domain.RoleUser},
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Send user created event
	s.sendUserEvent(ctx, domain.UserEventCreated, user.ID, map[string]interface{}{
		"email":    user.Email,
		"username": user.Username,
		"roles":    user.Roles,
	})

	// Generate email verification token
	verificationToken := s.generateToken()
	if s.cache != nil {
		if err := s.cache.Set(ctx, fmt.Sprintf("email_verification:%s", verificationToken), user.ID.String(), 24*time.Hour); err != nil {
			logger.GetLogger().Error("Failed to store email verification token", zap.Error(err))
		}
	}

	// TODO: Отправить верификационное письмо (реализовать email сервис)

	logger.GetLogger().Info("User created successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
	)

	return user.ToProfile(), nil
}

// CreateProfile создает локальный профиль пользователя по межсервисному событию регистрации.
func (s *userService) CreateProfile(ctx context.Context, email, username string, roles []string) (*domain.UserProfile, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return nil, domain.ErrEmptyEmail
	}

	if existingUser, err := s.repo.GetByEmail(ctx, email); err == nil && existingUser != nil {
		return nil, domain.ErrUserAlreadyExists
	}

	username = strings.ToLower(strings.TrimSpace(username))
	if username == "" {
		username = deriveUsernameFromEmail(email)
	}

	if existingUser, err := s.repo.GetByUsername(ctx, username); err == nil && existingUser != nil {
		return nil, domain.ErrUserAlreadyExists
	}

	now := time.Now()
	user := &domain.User{
		ID:         uuid.New(),
		Email:      email,
		Username:   username,
		IsActive:   true,
		IsVerified: true,
		Roles:      normalizeRoles(roles),
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create profile: %w", err)
	}

	logger.GetLogger().Info("User profile created from registration event",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
	)

	return user.ToProfile(), nil
}

// GetUser получает пользователя по ID
func (s *userService) GetUser(ctx context.Context, id uuid.UUID) (*domain.UserProfile, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user.ToProfile(), nil
}

func deriveUsernameFromEmail(email string) string {
	parts := strings.SplitN(email, "@", 2)
	if len(parts) == 0 {
		return email
	}
	if strings.TrimSpace(parts[0]) == "" {
		return email
	}
	return parts[0]
}

func normalizeRoles(roles []string) []string {
	if len(roles) == 0 {
		return []string{domain.RoleUser}
	}

	normalized := make([]string, 0, len(roles))
	for _, role := range roles {
		role = strings.TrimSpace(strings.ToLower(role))
		if role == "" || !domain.IsValidRole(role) {
			continue
		}
		normalized = append(normalized, role)
	}

	if len(normalized) == 0 {
		return []string{domain.RoleUser}
	}

	return normalized
}

// GetUserByEmail получает пользователя по email
func (s *userService) GetUserByEmail(ctx context.Context, email string) (*domain.UserProfile, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user.ToProfile(), nil
}

// UpdateUser обновляет пользователя
func (s *userService) UpdateUser(ctx context.Context, id uuid.UUID, req *domain.UserUpdateRequest) (*domain.UserProfile, error) {
	// Get existing user
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Update fields
	if req.FirstName != nil {
		user.FirstName = strings.TrimSpace(*req.FirstName)
	}
	if req.LastName != nil {
		user.LastName = strings.TrimSpace(*req.LastName)
	}
	if req.AvatarURL != nil {
		user.AvatarURL = strings.TrimSpace(*req.AvatarURL)
	}
	user.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Send user updated event
	s.sendUserEvent(ctx, domain.UserEventUpdated, user.ID, map[string]interface{}{
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"avatar_url": user.AvatarURL,
	})

	logger.GetLogger().Info("User updated successfully",
		zap.String("user_id", user.ID.String()),
	)

	return user.ToProfile(), nil
}

// DeleteUser удаляет пользователя
func (s *userService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	// Get user for event data
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	// Send user deleted event
	s.sendUserEvent(ctx, domain.UserEventDeleted, id, map[string]interface{}{
		"email":    user.Email,
		"username": user.Username,
	})

	// Invalidate all user tokens
	s.invalidateUserTokens(ctx, id)

	logger.GetLogger().Info("User deleted successfully",
		zap.String("user_id", id.String()),
	)

	return nil
}

// ListUsers получает пагинированный список пользователей
func (s *userService) ListUsers(ctx context.Context, req *domain.UserListRequest) (*domain.UserListResponse, error) {
	// Set defaults
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 20
	}

	result, err := s.repo.List(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return &domain.UserListResponse{
		Users:      result.Users,
		Total:      result.Total,
		Page:       result.Page,
		PageSize:   result.PageSize,
		TotalPages: result.TotalPages,
	}, nil
}

// Login аутентифицирует пользователя и возвращает токены
func (s *userService) Login(ctx context.Context, req *domain.UserLoginRequest) (*domain.UserLoginResponse, error) {
	// Get user
	user, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	// Verify password
	if err := s.verifyPassword(req.Password, user.Password); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Update last login
	if err := s.repo.UpdateLastLogin(ctx, user.ID); err != nil {
		logger.GetLogger().Error("Failed to update last login", zap.Error(err))
	}

	// Create activity record
	s.createUserActivity(ctx, user.ID, domain.ActivityLogin, map[string]interface{}{
		"success": true,
	})

	// Generate tokens
	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID.String(), user.Email, user.Roles)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Send login event
	s.sendUserEvent(ctx, domain.UserEventLoggedIn, user.ID, map[string]interface{}{
		"email":     user.Email,
		"timestamp": time.Now(),
	})

	logger.GetLogger().Info("User logged in successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
	)

	return &domain.UserLoginResponse{
		User:         user.ToProfile(),
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresAt:    tokenPair.ExpiresAt,
		TokenType:    tokenPair.TokenType,
	}, nil
}

// RefreshToken обновляет access токен с помощью refresh токена
func (s *userService) RefreshToken(ctx context.Context, req *domain.UserRefreshTokenRequest) (*domain.UserLoginResponse, error) {
	// Validate refresh token
	claims, err := s.jwtManager.ValidateToken(req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Check if token has refresh scope
	if !claims.HasScope("refresh") {
		return nil, fmt.Errorf("token does not have refresh scope")
	}

	// Get user
	user, err := s.repo.GetByID(ctx, uuid.MustParse(claims.UserID))
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Check if user is still active
	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	// Generate new tokens
	newTokenPair, err := s.jwtManager.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	logger.GetLogger().Info("Token refreshed successfully",
		zap.String("user_id", user.ID.String()),
	)

	return &domain.UserLoginResponse{
		User:         user.ToProfile(),
		AccessToken:  newTokenPair.AccessToken,
		RefreshToken: newTokenPair.RefreshToken,
		ExpiresAt:    newTokenPair.ExpiresAt,
		TokenType:    newTokenPair.TokenType,
	}, nil
}

// Logout выполняет выход пользователя путем аннулирования токена
func (s *userService) Logout(ctx context.Context, userID uuid.UUID, tokenID string) error {
	// Add token to blacklist
	if tokenID != "" && s.tokenBlacklist != nil {
		if err := s.tokenBlacklist.Add(ctx, tokenID, time.Now().Add(24*time.Hour)); err != nil {
			logger.GetLogger().Error("Failed to add token to blacklist", zap.Error(err))
		}
	}

	// Create activity record
	s.createUserActivity(ctx, userID, domain.ActivityLogout, map[string]interface{}{
		"token_id": tokenID,
	})

	// Send logout event
	s.sendUserEvent(ctx, domain.UserEventLoggedOut, userID, map[string]interface{}{
		"timestamp": time.Now(),
	})

	logger.GetLogger().Info("User logged out successfully",
		zap.String("user_id", userID.String()),
	)

	return nil
}

// ChangePassword изменяет пароль пользователя
func (s *userService) ChangePassword(ctx context.Context, userID uuid.UUID, req *domain.UserChangePasswordRequest) error {
	// Get user
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Verify current password
	if err := s.verifyPassword(req.CurrentPassword, user.Password); err != nil {
		return fmt.Errorf("current password is incorrect")
	}

	// Hash new password
	newPasswordHash, err := s.hashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	// Update password
	if err := s.repo.UpdatePassword(ctx, userID, newPasswordHash); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Invalidate all user tokens
	s.invalidateUserTokens(ctx, userID)

	// Create activity record
	s.createUserActivity(ctx, userID, domain.ActivityPasswordChange, map[string]interface{}{
		"success": true,
	})

	// Send password changed event
	s.sendUserEvent(ctx, domain.UserEventPasswordChanged, userID, map[string]interface{}{
		"timestamp": time.Now(),
	})

	logger.GetLogger().Info("Password changed successfully",
		zap.String("user_id", userID.String()),
	)

	return nil
}

// ForgotPassword инициирует процесс сброса пароля
func (s *userService) ForgotPassword(ctx context.Context, req *domain.UserForgotPasswordRequest) error {
	// Get user
	user, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		// Don't reveal if user exists or not
		return nil
	}

	if s.cache == nil {
		logger.GetLogger().Warn("Password reset requested without cache backend",
			zap.String("user_id", user.ID.String()),
		)
		return nil
	}

	// Generate reset token
	resetToken := s.generateToken()
	if err := s.cache.Set(ctx, fmt.Sprintf("password_reset:%s", resetToken), user.ID.String(), 1*time.Hour); err != nil {
		logger.GetLogger().Error("Failed to store password reset token", zap.Error(err))
		return fmt.Errorf("failed to process password reset request")
	}

	// TODO: Отправить письмо для сброса пароля (реализовать email сервис)

	logger.GetLogger().Info("Password reset initiated",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
	)

	return nil
}

// ResetPassword сбрасывает пароль пользователя с помощью токена сброса
func (s *userService) ResetPassword(ctx context.Context, req *domain.UserResetPasswordRequest) error {
	if s.cache == nil {
		return fmt.Errorf("password reset is unavailable")
	}

	// Validate reset token
	userIDStr, err := s.cache.Get(ctx, fmt.Sprintf("password_reset:%s", req.Token))
	if err != nil {
		return fmt.Errorf("invalid or expired reset token")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return fmt.Errorf("invalid reset token")
	}

	// Hash new password
	passwordHash, err := s.hashPassword(req.Password)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	if err := s.repo.UpdatePassword(ctx, userID, passwordHash); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Delete reset token
	s.cache.Delete(ctx, fmt.Sprintf("password_reset:%s", req.Token))

	// Invalidate all user tokens
	s.invalidateUserTokens(ctx, userID)

	// Get user for event
	user, err := s.repo.GetByID(ctx, userID)
	if err == nil {
		// Send password reset event
		s.sendUserEvent(ctx, domain.UserEventPasswordReset, userID, map[string]interface{}{
			"timestamp": time.Now(),
		})

		logger.GetLogger().Info("Password reset successfully",
			zap.String("user_id", userID.String()),
			zap.String("email", user.Email),
		)
	}

	return nil
}

// VerifyEmail верифицирует email пользователя с помощью токена верификации
func (s *userService) VerifyEmail(ctx context.Context, req *domain.UserVerifyEmailRequest) error {
	if s.cache == nil {
		return fmt.Errorf("email verification is unavailable")
	}

	// Validate verification token
	userIDStr, err := s.cache.Get(ctx, fmt.Sprintf("email_verification:%s", req.Token))
	if err != nil {
		return fmt.Errorf("invalid or expired verification token")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return fmt.Errorf("invalid verification token")
	}

	// Get user
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Mark email as verified
	user.IsVerified = true
	user.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to verify email: %w", err)
	}

	// Delete verification token
	s.cache.Delete(ctx, fmt.Sprintf("email_verification:%s", req.Token))

	// Create activity record
	s.createUserActivity(ctx, userID, domain.ActivityEmailVerify, map[string]interface{}{
		"success": true,
	})

	// Send email verified event
	s.sendUserEvent(ctx, domain.UserEventEmailVerified, userID, map[string]interface{}{
		"timestamp": time.Now(),
	})

	logger.GetLogger().Info("Email verified successfully",
		zap.String("user_id", userID.String()),
		zap.String("email", user.Email),
	)

	return nil
}

// GetUserStats retrieves user statistics
func (s *userService) GetUserStats(ctx context.Context) (*domain.UserStats, error) {
	return s.repo.GetStats(ctx)
}

// GetUserActivities retrieves user activities
func (s *userService) GetUserActivities(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.UserActivity, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	return s.repo.GetActivities(ctx, userID, limit)
}

// ActivateUser activates a user account
func (s *userService) ActivateUser(ctx context.Context, id uuid.UUID) error {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	user.IsActive = true
	user.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to activate user: %w", err)
	}

	// Send account activated event
	s.sendUserEvent(ctx, domain.UserEventAccountActivated, id, map[string]interface{}{
		"timestamp": time.Now(),
	})

	logger.GetLogger().Info("User account activated",
		zap.String("user_id", id.String()),
	)

	return nil
}

// DeactivateUser deactivates a user account
func (s *userService) DeactivateUser(ctx context.Context, id uuid.UUID) error {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	user.IsActive = false
	user.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to deactivate user: %w", err)
	}

	// Invalidate all user tokens
	s.invalidateUserTokens(ctx, id)

	// Send account suspended event
	s.sendUserEvent(ctx, domain.UserEventAccountSuspended, id, map[string]interface{}{
		"timestamp": time.Now(),
	})

	logger.GetLogger().Info("User account deactivated",
		zap.String("user_id", id.String()),
	)

	return nil
}

// UpdateUserRoles updates user roles
func (s *userService) UpdateUserRoles(ctx context.Context, id uuid.UUID, roles []string) error {
	// Validate roles
	for _, role := range roles {
		if !domain.IsValidRole(role) {
			return fmt.Errorf("invalid role: %s", role)
		}
	}

	if err := s.repo.UpdateRoles(ctx, id, roles); err != nil {
		return fmt.Errorf("failed to update user roles: %w", err)
	}

	// Send user updated event
	s.sendUserEvent(ctx, domain.UserEventUpdated, id, map[string]interface{}{
		"roles":     roles,
		"timestamp": time.Now(),
	})

	logger.GetLogger().Info("User roles updated",
		zap.String("user_id", id.String()),
		zap.Strings("roles", roles),
	)

	return nil
}

// Helper methods

func (s *userService) validateCreateRequest(req *domain.UserCreateRequest) error {
	if req.Email == "" {
		return fmt.Errorf("email is required")
	}
	if !s.isValidEmail(req.Email) {
		return fmt.Errorf("invalid email format")
	}
	if req.Username == "" {
		return fmt.Errorf("username is required")
	}
	if len(req.Username) < 3 || len(req.Username) > 50 {
		return fmt.Errorf("username must be between 3 and 50 characters")
	}
	if !s.isValidUsername(req.Username) {
		return fmt.Errorf("username can only contain letters, numbers, and underscores")
	}
	if req.FirstName == "" {
		return fmt.Errorf("first name is required")
	}
	if req.LastName == "" {
		return fmt.Errorf("last name is required")
	}
	if req.Password == "" {
		return fmt.Errorf("password is required")
	}
	if len(req.Password) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}
	return nil
}

func (s *userService) isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func (s *userService) isValidUsername(username string) bool {
	usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
	return usernameRegex.MatchString(username)
}

func (s *userService) hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (s *userService) verifyPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func (s *userService) generateToken() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func (s *userService) sendUserEvent(ctx context.Context, eventType string, userID uuid.UUID, data interface{}) {
	event := &domain.UserEvent{
		EventID:   uuid.New().String(),
		UserID:    userID,
		EventType: eventType,
		Data:      data,
		Timestamp: time.Now(),
	}

	// Send to Kafka
	if s.kafkaProducer != nil {
		if err := s.kafkaProducer.Publish(ctx, "user-events", userID.String(), event, nil); err != nil {
			logger.GetLogger().Error("Failed to send user event",
				zap.Error(err),
				zap.String("event_type", eventType),
				zap.String("user_id", userID.String()),
			)
		}
	}
}

func (s *userService) createUserActivity(ctx context.Context, userID uuid.UUID, action string, metadata map[string]interface{}) {
	activity := &domain.UserActivity{
		ID:        uuid.New(),
		UserID:    userID,
		Action:    action,
		Timestamp: time.Now(),
		Metadata:  metadata,
	}

	if err := s.repo.CreateActivity(ctx, activity); err != nil {
		logger.GetLogger().Error("Failed to create user activity",
			zap.Error(err),
			zap.String("user_id", userID.String()),
			zap.String("action", action),
		)
	}
}

func (s *userService) invalidateUserTokens(ctx context.Context, userID uuid.UUID) {
	// In a production system, you would maintain a list of active tokens per user
	// and invalidate them all. For now, we'll rely on the token blacklist.
	logger.GetLogger().Info("Invalidating all tokens for user",
		zap.String("user_id", userID.String()),
	)
}
