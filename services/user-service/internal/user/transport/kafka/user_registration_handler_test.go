package kafka

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"cinematique/services/user-service/internal/user/domain"
	"cinematique/services/user-service/internal/user/service"
	"cinematique/shared/pkg/messaging"
)

type mockRegistrationRepo struct {
	mock.Mock
}

func (m *mockRegistrationRepo) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *mockRegistrationRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockRegistrationRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockRegistrationRepo) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockRegistrationRepo) Update(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *mockRegistrationRepo) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockRegistrationRepo) List(ctx context.Context, req *domain.UserListRequest) (*domain.UserListResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.UserListResponse), args.Error(1)
}

func (m *mockRegistrationRepo) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockRegistrationRepo) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	args := m.Called(ctx, id, passwordHash)
	return args.Error(0)
}

func (m *mockRegistrationRepo) UpdateRoles(ctx context.Context, id uuid.UUID, roles []string) error {
	args := m.Called(ctx, id, roles)
	return args.Error(0)
}

func (m *mockRegistrationRepo) GetStats(ctx context.Context) (*domain.UserStats, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.UserStats), args.Error(1)
}

func (m *mockRegistrationRepo) CreateActivity(ctx context.Context, activity *domain.UserActivity) error {
	args := m.Called(ctx, activity)
	return args.Error(0)
}

func (m *mockRegistrationRepo) GetActivities(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.UserActivity, error) {
	args := m.Called(ctx, userID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.UserActivity), args.Error(1)
}

func TestUserEventHandler_HandleUserRegistrationEvent(t *testing.T) {
	ctx := context.Background()
	repo := new(mockRegistrationRepo)
	userService := service.NewUserService(repo, nil, nil, nil, nil)
	handler := NewUserEventHandler(userService)

	repo.On("GetByEmail", ctx, "newuser@example.com").Return(nil, assert.AnError).Once()
	repo.On("GetByUsername", ctx, "newuser").Return(nil, assert.AnError).Once()
	repo.On("Create", ctx, mock.MatchedBy(func(user *domain.User) bool {
		return user.Email == "newuser@example.com" &&
			user.Username == "newuser" &&
			len(user.Roles) == 1 &&
			user.Roles[0] == domain.RoleUser &&
			user.ID != uuid.Nil
	})).Return(nil).Once()

	err := handler.handleUserRegistrationEvent(ctx, &messaging.Message{
		Topic: "user-registration",
		Key:   "1",
		Value: []byte(`{"event_type":"user_registered","email":"newuser@example.com","username":"newuser","role":"user"}`),
	})

	require.NoError(t, err)
	repo.AssertExpectations(t)
}
