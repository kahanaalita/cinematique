package kafka

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"cinematique/services/user-service/internal/user/domain"
	"cinematique/services/user-service/internal/user/service"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"
)

// UserEventHandler handles user-related Kafka events
type UserEventHandler struct {
	userService service.UserService
}

// NewUserEventHandler создает новый обработчик событий пользователя
func NewUserEventHandler(userService service.UserService) *UserEventHandler {
	return &UserEventHandler{
		userService: userService,
	}
}

// RegisterHandlers регистрирует обработчики событий для Kafka топиков
func (h *UserEventHandler) RegisterHandlers(consumer *messaging.Consumer) {
	// Handle user events from other services
	consumer.RegisterHandler("auth-events", h.handleAuthEvent)
	consumer.RegisterHandler("user-registration", h.handleUserRegistrationEvent)
	consumer.RegisterHandler("notification-events", h.handleNotificationEvent)
	consumer.RegisterHandler("user-events", h.handleUserEvent)
}

type userRegistrationEvent struct {
	EventType string `json:"event_type"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	Role      string `json:"role"`
}

func (h *UserEventHandler) handleUserRegistrationEvent(ctx context.Context, msg *messaging.Message) error {
	logger.GetLogger().Info("Processing user registration event",
		zap.String("topic", msg.Topic),
		zap.String("key", msg.Key),
	)

	var event userRegistrationEvent
	if err := json.Unmarshal(messageBytes(msg), &event); err != nil {
		logger.GetLogger().Error("Failed to unmarshal user registration event",
			zap.Error(err),
			zap.String("message_key", msg.Key),
		)
		return nil
	}

	if event.EventType != "user_registered" {
		logger.GetLogger().Debug("Unknown user registration event type",
			zap.String("event_type", event.EventType),
		)
		return nil
	}

	_, err := h.userService.CreateProfile(ctx, event.Email, event.Username, []string{event.Role})
	if err != nil {
		if err == domain.ErrUserAlreadyExists {
			logger.GetLogger().Info("User profile already exists for registration event",
				zap.String("email", event.Email),
			)
			return nil
		}

		logger.GetLogger().Error("Failed to create profile from registration event",
			zap.Error(err),
			zap.String("email", event.Email),
		)
		return err
	}

	return nil
}

// handleAuthEvent обрабатывает события, связанные с аутентификацией
func (h *UserEventHandler) handleAuthEvent(ctx context.Context, msg *messaging.Message) error {
	logger.GetLogger().Info("Processing auth event",
		zap.String("topic", msg.Topic),
		zap.String("key", msg.Key),
	)

	var event struct {
		EventType string                 `json:"event_type"`
		UserID    uuid.UUID              `json:"user_id"`
		Data      map[string]interface{} `json:"data"`
		Timestamp string                 `json:"timestamp"`
	}

	if err := json.Unmarshal([]byte(msg.Value.(string)), &event); err != nil {
		logger.GetLogger().Error("Failed to unmarshal auth event",
			zap.Error(err),
			zap.String("message_key", msg.Key),
		)
		return nil // Не прерывать обработку сообщений
	}

	switch event.EventType {
	case "auth.login_failed":
		return h.handleLoginFailedEvent(ctx, event.UserID, event.Data)
	case "auth.suspicious_activity":
		return h.handleSuspiciousActivityEvent(ctx, event.UserID, event.Data)
	case "auth.account_locked":
		return h.handleAccountLockedEvent(ctx, event.UserID, event.Data)
	case "auth.account_unlocked":
		return h.handleAccountUnlockedEvent(ctx, event.UserID, event.Data)
	default:
		logger.GetLogger().Debug("Unknown auth event type",
			zap.String("event_type", event.EventType),
		)
	}

	return nil
}

// handleNotificationEvent обрабатывает события, связанные с уведомлениями
func (h *UserEventHandler) handleNotificationEvent(ctx context.Context, msg *messaging.Message) error {
	logger.GetLogger().Info("Processing notification event",
		zap.String("topic", msg.Topic),
		zap.String("key", msg.Key),
	)

	var event struct {
		EventType string                 `json:"event_type"`
		UserID    uuid.UUID              `json:"user_id"`
		Data      map[string]interface{} `json:"data"`
		Timestamp string                 `json:"timestamp"`
	}

	if err := json.Unmarshal([]byte(msg.Value.(string)), &event); err != nil {
		logger.GetLogger().Error("Failed to unmarshal notification event",
			zap.Error(err),
			zap.String("message_key", msg.Key),
		)
		return nil
	}

	switch event.EventType {
	case "notification.email_sent":
		return h.handleEmailSentEvent(ctx, event.UserID, event.Data)
	case "notification.email_failed":
		return h.handleEmailFailedEvent(ctx, event.UserID, event.Data)
	case "notification.sms_sent":
		return h.handleSMSSentEvent(ctx, event.UserID, event.Data)
	case "notification.sms_failed":
		return h.handleSMSFailedEvent(ctx, event.UserID, event.Data)
	default:
		logger.GetLogger().Debug("Unknown notification event type",
			zap.String("event_type", event.EventType),
		)
	}

	return nil
}

// handleUserEvent обрабатывает события пользователя (для межсервисного взаимодействия)
func (h *UserEventHandler) handleUserEvent(ctx context.Context, msg *messaging.Message) error {
	logger.GetLogger().Info("Processing user event",
		zap.String("topic", msg.Topic),
		zap.String("key", msg.Key),
	)

	var event domain.UserEvent
	if err := json.Unmarshal([]byte(msg.Value.(string)), &event); err != nil {
		logger.GetLogger().Error("Failed to unmarshal user event",
			zap.Error(err),
			zap.String("message_key", msg.Key),
		)
		return nil
	}

	// Handle events that might require action from other user service instances
	switch event.EventType {
	case domain.UserEventCreated:
		return h.handleUserCreatedEvent(ctx, event)
	case domain.UserEventUpdated:
		return h.handleUserUpdatedEvent(ctx, event)
	case domain.UserEventDeleted:
		return h.handleUserDeletedEvent(ctx, event)
	case domain.UserEventAccountSuspended:
		return h.handleAccountSuspendedEvent(ctx, event)
	case domain.UserEventAccountActivated:
		return h.handleAccountActivatedEvent(ctx, event)
	default:
		logger.GetLogger().Debug("Unknown user event type",
			zap.String("event_type", event.EventType),
		)
	}

	return nil
}

// Event handlers for auth events

func (h *UserEventHandler) handleLoginFailedEvent(ctx context.Context, userID uuid.UUID, data map[string]interface{}) error {
	logger.GetLogger().Info("Handling login failed event",
		zap.String("user_id", userID.String()),
		zap.Any("data", data),
	)

	// Could implement logic like:
	// - Отслеживать неудачные попытки входа
	// - Блокировать аккаунт после множества неудач
	// - Отправлять оповещения безопасности

	return nil
}

func (h *UserEventHandler) handleSuspiciousActivityEvent(ctx context.Context, userID uuid.UUID, data map[string]interface{}) error {
	logger.GetLogger().Info("Handling suspicious activity event",
		zap.String("user_id", userID.String()),
		zap.Any("data", data),
	)

	// Could implement logic like:
	// - Временно заблокировать аккаунт
	// - Отправить оповещения безопасности
	// - Требовать дополнительную верификацию

	return nil
}

func (h *UserEventHandler) handleAccountLockedEvent(ctx context.Context, userID uuid.UUID, data map[string]interface{}) error {
	logger.GetLogger().Info("Handling account locked event",
		zap.String("user_id", userID.String()),
		zap.Any("data", data),
	)

	// Деактивировать аккаунт пользователя
	err := h.userService.DeactivateUser(ctx, userID)
	if err != nil {
		logger.GetLogger().Error("Failed to deactivate user account",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return err
	}

	return nil
}

func (h *UserEventHandler) handleAccountUnlockedEvent(ctx context.Context, userID uuid.UUID, data map[string]interface{}) error {
	logger.GetLogger().Info("Handling account unlocked event",
		zap.String("user_id", userID.String()),
		zap.Any("data", data),
	)

	// Реактивировать аккаунт пользователя
	err := h.userService.ActivateUser(ctx, userID)
	if err != nil {
		logger.GetLogger().Error("Failed to activate user account",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return err
	}

	return nil
}

// Event handlers for notification events

func (h *UserEventHandler) handleEmailSentEvent(ctx context.Context, userID uuid.UUID, data map[string]interface{}) error {
	logger.GetLogger().Info("Handling email sent event",
		zap.String("user_id", userID.String()),
		zap.Any("data", data),
	)

	// Could implement logic like:
	// - Отслеживать статус доставки email
	// - Обновить предпочтения коммуникации пользователя
	// - Логировать для аудита

	return nil
}

func (h *UserEventHandler) handleEmailFailedEvent(ctx context.Context, userID uuid.UUID, data map[string]interface{}) error {
	logger.GetLogger().Warn("Handling email failed event",
		zap.String("user_id", userID.String()),
		zap.Any("data", data),
	)

	// Could implement logic like:
	// - Повторить неудачные email
	// - Обновить статус email пользователя
	// - Пометить для ручного рассмотрения

	return nil
}

func (h *UserEventHandler) handleSMSSentEvent(ctx context.Context, userID uuid.UUID, data map[string]interface{}) error {
	logger.GetLogger().Info("Handling SMS sent event",
		zap.String("user_id", userID.String()),
		zap.Any("data", data),
	)

	return nil
}

func (h *UserEventHandler) handleSMSFailedEvent(ctx context.Context, userID uuid.UUID, data map[string]interface{}) error {
	logger.GetLogger().Warn("Handling SMS failed event",
		zap.String("user_id", userID.String()),
		zap.Any("data", data),
	)

	return nil
}

func messageBytes(msg *messaging.Message) []byte {
	switch v := msg.Value.(type) {
	case []byte:
		return v
	case string:
		return []byte(v)
	default:
		payload, _ := json.Marshal(v)
		return payload
	}
}

// Event handlers for user events

func (h *UserEventHandler) handleUserCreatedEvent(ctx context.Context, event domain.UserEvent) error {
	logger.GetLogger().Info("Handling user created event",
		zap.String("user_id", event.UserID.String()),
		zap.String("event_id", event.EventID),
	)

	// Could implement logic like:
	// - Обновить поисковые индексы
	// - Инициализировать предпочтения пользователя
	// - Отправить приветственные уведомления
	// - Обновить аналитику

	return nil
}

func (h *UserEventHandler) handleUserUpdatedEvent(ctx context.Context, event domain.UserEvent) error {
	logger.GetLogger().Info("Handling user updated event",
		zap.String("user_id", event.UserID.String()),
		zap.String("event_id", event.EventID),
	)

	// Could implement logic like:
	// - Обновить поисковые индексы
	// - Инвалидировать кэши
	// - Обновить аналитику

	return nil
}

func (h *UserEventHandler) handleUserDeletedEvent(ctx context.Context, event domain.UserEvent) error {
	logger.GetLogger().Info("Handling user deleted event",
		zap.String("user_id", event.UserID.String()),
		zap.String("event_id", event.EventID),
	)

	// Could implement logic like:
	// - Удалить из поисковых индексов
	// - Очистить связанные данные
	// - Обновить аналитику

	return nil
}

func (h *UserEventHandler) handleAccountSuspendedEvent(ctx context.Context, event domain.UserEvent) error {
	logger.GetLogger().Info("Handling account suspended event",
		zap.String("user_id", event.UserID.String()),
		zap.String("event_id", event.EventID),
	)

	// Could implement logic like:
	// - Уведомить другие сервисы
	// - Обновить статус пользователя во внешних системах
	// - Отправить уведомления

	return nil
}

func (h *UserEventHandler) handleAccountActivatedEvent(ctx context.Context, event domain.UserEvent) error {
	logger.GetLogger().Info("Handling account activated event",
		zap.String("user_id", event.UserID.String()),
		zap.String("event_id", event.EventID),
	)

	// Could implement logic like:
	// - Уведомить другие сервисы
	// - Обновить статус пользователя во внешних системах
	// - Отправить приветственные уведомления

	return nil
}
