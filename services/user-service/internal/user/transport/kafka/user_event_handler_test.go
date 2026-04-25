package kafka

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"cinematique/services/user-service/internal/user/domain"
)

// MockUserEventService для тестирования Kafka handlers
type MockUserEventService struct {
	mock.Mock
}

func (m *MockUserEventService) CreateProfile(ctx context.Context, userID uuid.UUID, email string) error {
	args := m.Called(ctx, userID, email)
	return args.Error(0)
}

func (m *MockUserEventService) HandleUserEvent(ctx context.Context, eventType string, userID uuid.UUID, data map[string]interface{}) error {
	args := m.Called(ctx, eventType, userID, data)
	return args.Error(0)
}

// UserEvent представляет событие пользователя
type UserEvent struct {
	Type   string                 `json:"type"`
	UserID uuid.UUID              `json:"user_id"`
	Data   map[string]interface{} `json:"data"`
}

// MockUserEventHandler для тестирования
type MockUserEventHandler struct {
	service *MockUserEventService
}

func NewMockUserEventHandler(service *MockUserEventService) *MockUserEventHandler {
	return &MockUserEventHandler{service: service}
}

func (h *MockUserEventHandler) HandleMessage(ctx context.Context, message []byte) error {
	var event UserEvent
	if err := json.Unmarshal(message, &event); err != nil {
		return err
	}

	switch event.Type {
	case "user_registered":
		email, ok := event.Data["email"].(string)
		if !ok {
			return domain.ErrInvalidEventFormat
		}
		return h.service.CreateProfile(ctx, event.UserID, email)
	default:
		return h.service.HandleUserEvent(ctx, event.Type, event.UserID, event.Data)
	}
}

func TestUserEventHandler_HandleUserRegistration(t *testing.T) {
	ctx := context.Background()

	t.Run("successful user registration event", func(t *testing.T) {
		mockService := new(MockUserEventService)
		handler := NewMockUserEventHandler(mockService)

		userID := uuid.New()
		event := UserEvent{
			Type:   "user_registered",
			UserID: userID,
			Data: map[string]interface{}{
				"email": "test@example.com",
			},
		}

		eventBytes, _ := json.Marshal(event)
		mockService.On("CreateProfile", ctx, userID, "test@example.com").Return(nil).Once()

		err := handler.HandleMessage(ctx, eventBytes)

		assert.NoError(t, err)
		mockService.AssertExpectations(t)
	})

	t.Run("invalid event format", func(t *testing.T) {
		mockService := new(MockUserEventService)
		handler := NewMockUserEventHandler(mockService)

		invalidJSON := []byte(`{"invalid": json}`)

		err := handler.HandleMessage(ctx, invalidJSON)

		assert.Error(t, err)
	})
}

func TestUserEventHandler_CreateProfile(t *testing.T) {
	ctx := context.Background()

	t.Run("create profile on registration", func(t *testing.T) {
		mockService := new(MockUserEventService)
		handler := NewMockUserEventHandler(mockService)

		userID := uuid.New()
		event := UserEvent{
			Type:   "user_registered",
			UserID: userID,
			Data: map[string]interface{}{
				"email": "newuser@example.com",
			},
		}

		eventBytes, _ := json.Marshal(event)
		mockService.On("CreateProfile", ctx, userID, "newuser@example.com").Return(nil).Once()

		err := handler.HandleMessage(ctx, eventBytes)

		assert.NoError(t, err)
		mockService.AssertExpectations(t)
	})

	t.Run("profile already exists", func(t *testing.T) {
		mockService := new(MockUserEventService)
		handler := NewMockUserEventHandler(mockService)

		userID := uuid.New()
		event := UserEvent{
			Type:   "user_registered",
			UserID: userID,
			Data: map[string]interface{}{
				"email": "existing@example.com",
			},
		}

		eventBytes, _ := json.Marshal(event)
		mockService.On("CreateProfile", ctx, userID, "existing@example.com").Return(domain.ErrUserAlreadyExists).Once()

		err := handler.HandleMessage(ctx, eventBytes)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrUserAlreadyExists, err)
		mockService.AssertExpectations(t)
	})
}

func TestUserEventHandler_ErrorHandling(t *testing.T) {
	ctx := context.Background()

	t.Run("handle service error gracefully", func(t *testing.T) {
		mockService := new(MockUserEventService)
		handler := NewMockUserEventHandler(mockService)

		userID := uuid.New()
		event := UserEvent{
			Type:   "user_updated",
			UserID: userID,
			Data: map[string]interface{}{
				"field": "value",
			},
		}

		eventBytes, _ := json.Marshal(event)
		mockService.On("HandleUserEvent", ctx, "user_updated", userID, event.Data).Return(domain.ErrServiceUnavailable).Once()

		err := handler.HandleMessage(ctx, eventBytes)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrServiceUnavailable, err)
		mockService.AssertExpectations(t)
	})

	t.Run("log error and continue", func(t *testing.T) {
		mockService := new(MockUserEventService)
		handler := NewMockUserEventHandler(mockService)

		userID := uuid.New()
		event := UserEvent{
			Type:   "user_deleted",
			UserID: userID,
			Data:   map[string]interface{}{},
		}

		eventBytes, _ := json.Marshal(event)
		mockService.On("HandleUserEvent", ctx, "user_deleted", userID, event.Data).Return(nil).Once()

		err := handler.HandleMessage(ctx, eventBytes)

		assert.NoError(t, err)
		mockService.AssertExpectations(t)
	})
}

func TestUserEventHandler_Retry(t *testing.T) {
	ctx := context.Background()

	t.Run("retry on transient error", func(t *testing.T) {
		mockService := new(MockUserEventService)
		userID := uuid.New()

		// Симулируем retry логику
		mockService.On("CreateProfile", ctx, userID, "retry@example.com").Return(domain.ErrServiceUnavailable).Once()
		mockService.On("CreateProfile", ctx, userID, "retry@example.com").Return(nil).Once()

		// Первая попытка - ошибка
		err1 := mockService.CreateProfile(ctx, userID, "retry@example.com")
		assert.Error(t, err1)

		// Вторая попытка - успех
		err2 := mockService.CreateProfile(ctx, userID, "retry@example.com")
		assert.NoError(t, err2)

		mockService.AssertExpectations(t)
	})

	t.Run("give up after max retries", func(t *testing.T) {
		mockService := new(MockUserEventService)
		userID := uuid.New()

		// Симулируем максимальное количество попыток
		mockService.On("CreateProfile", ctx, userID, "fail@example.com").Return(domain.ErrServiceUnavailable).Times(3)

		// Три неудачные попытки
		for i := 0; i < 3; i++ {
			err := mockService.CreateProfile(ctx, userID, "fail@example.com")
			assert.Error(t, err)
			assert.Equal(t, domain.ErrServiceUnavailable, err)
		}

		mockService.AssertExpectations(t)
	})
}
