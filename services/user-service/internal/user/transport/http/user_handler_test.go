package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"cinematique/services/user-service/internal/user/domain"
	"cinematique/shared/pkg/auth"
)

type stubUserService struct {
	getUserByEmailFn func(ctx context.Context, email string) (*domain.UserProfile, error)
	createProfileFn  func(ctx context.Context, email, username string, roles []string) (*domain.UserProfile, error)
}

func (s *stubUserService) CreateUser(ctx context.Context, req *domain.UserCreateRequest) (*domain.UserProfile, error) {
	panic("unexpected call to CreateUser")
}

func (s *stubUserService) CreateProfile(ctx context.Context, email, username string, roles []string) (*domain.UserProfile, error) {
	if s.createProfileFn == nil {
		panic("unexpected call to CreateProfile")
	}
	return s.createProfileFn(ctx, email, username, roles)
}

func (s *stubUserService) GetUser(ctx context.Context, id uuid.UUID) (*domain.UserProfile, error) {
	panic("unexpected call to GetUser")
}

func (s *stubUserService) GetUserByEmail(ctx context.Context, email string) (*domain.UserProfile, error) {
	if s.getUserByEmailFn == nil {
		panic("unexpected call to GetUserByEmail")
	}
	return s.getUserByEmailFn(ctx, email)
}

func (s *stubUserService) UpdateUser(ctx context.Context, id uuid.UUID, req *domain.UserUpdateRequest) (*domain.UserProfile, error) {
	panic("unexpected call to UpdateUser")
}

func (s *stubUserService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	panic("unexpected call to DeleteUser")
}

func (s *stubUserService) ListUsers(ctx context.Context, req *domain.UserListRequest) (*domain.UserListResponse, error) {
	panic("unexpected call to ListUsers")
}

func (s *stubUserService) Login(ctx context.Context, req *domain.UserLoginRequest) (*domain.UserLoginResponse, error) {
	panic("unexpected call to Login")
}

func (s *stubUserService) RefreshToken(ctx context.Context, req *domain.UserRefreshTokenRequest) (*domain.UserLoginResponse, error) {
	panic("unexpected call to RefreshToken")
}

func (s *stubUserService) Logout(ctx context.Context, userID uuid.UUID, tokenID string) error {
	panic("unexpected call to Logout")
}

func (s *stubUserService) ChangePassword(ctx context.Context, userID uuid.UUID, req *domain.UserChangePasswordRequest) error {
	panic("unexpected call to ChangePassword")
}

func (s *stubUserService) ForgotPassword(ctx context.Context, req *domain.UserForgotPasswordRequest) error {
	panic("unexpected call to ForgotPassword")
}

func (s *stubUserService) ResetPassword(ctx context.Context, req *domain.UserResetPasswordRequest) error {
	panic("unexpected call to ResetPassword")
}

func (s *stubUserService) VerifyEmail(ctx context.Context, req *domain.UserVerifyEmailRequest) error {
	panic("unexpected call to VerifyEmail")
}

func (s *stubUserService) GetUserStats(ctx context.Context) (*domain.UserStats, error) {
	panic("unexpected call to GetUserStats")
}

func (s *stubUserService) GetUserActivities(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.UserActivity, error) {
	panic("unexpected call to GetUserActivities")
}

func (s *stubUserService) ActivateUser(ctx context.Context, id uuid.UUID) error {
	panic("unexpected call to ActivateUser")
}

func (s *stubUserService) DeactivateUser(ctx context.Context, id uuid.UUID) error {
	panic("unexpected call to DeactivateUser")
}

func (s *stubUserService) UpdateUserRoles(ctx context.Context, id uuid.UUID, roles []string) error {
	panic("unexpected call to UpdateUserRoles")
}

func TestUserHandler_ResolveCurrentUserIDByEmail(t *testing.T) {
	gin.SetMode(gin.TestMode)

	expectedID := uuid.New()
	handler := &UserHandler{
		userService: &stubUserService{
			getUserByEmailFn: func(ctx context.Context, email string) (*domain.UserProfile, error) {
				assert.Equal(t, "user@example.com", email)
				return &domain.UserProfile{
					ID:        expectedID,
					Email:     email,
					Username:  "user",
					Roles:     []string{domain.RoleUser},
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}, nil
			},
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	c.Set("user_id", "42")
	c.Set("user_email", "user@example.com")
	c.Set("user_roles", []string{domain.RoleUser})
	c.Set("token_claims", &auth.Claims{
		UserID: "42",
		Email:  "user@example.com",
		Roles:  []string{domain.RoleUser},
	})

	userID, ok := handler.resolveCurrentUserID(c)

	require.True(t, ok)
	assert.Equal(t, expectedID, userID)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestUserHandler_ResolveCurrentUserIDCreatesMissingProfileByEmail(t *testing.T) {
	gin.SetMode(gin.TestMode)

	expectedID := uuid.New()
	handler := &UserHandler{
		userService: &stubUserService{
			getUserByEmailFn: func(ctx context.Context, email string) (*domain.UserProfile, error) {
				assert.Equal(t, "user@example.com", email)
				return nil, domain.ErrUserNotFound
			},
			createProfileFn: func(ctx context.Context, email, username string, roles []string) (*domain.UserProfile, error) {
				assert.Equal(t, "user@example.com", email)
				assert.Empty(t, username)
				assert.Equal(t, []string{domain.RoleUser}, roles)
				return &domain.UserProfile{
					ID:        expectedID,
					Email:     email,
					Username:  "user",
					Roles:     roles,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}, nil
			},
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	c.Set("user_id", "42")
	c.Set("user_email", "user@example.com")
	c.Set("user_roles", []string{domain.RoleUser})
	c.Set("token_claims", &auth.Claims{
		UserID: "42",
		Email:  "user@example.com",
		Roles:  []string{domain.RoleUser},
	})

	userID, ok := handler.resolveCurrentUserID(c)

	require.True(t, ok)
	assert.Equal(t, expectedID, userID)
	assert.Equal(t, http.StatusOK, w.Code)
}
