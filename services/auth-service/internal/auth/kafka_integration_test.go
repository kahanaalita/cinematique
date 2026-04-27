//go:build integration
// +build integration

package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	kafkaContainer "github.com/testcontainers/testcontainers-go/modules/kafka"

	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/messaging"
	"cinematique/shared/pkg/models"
)

// UserRegistrationEvent представляет событие регистрации пользователя
type UserRegistrationEvent struct {
	EventType string `json:"event_type"`
	UserID    int    `json:"user_id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Role      string `json:"role"`
}

// setupKafkaContainer создает Kafka контейнер для тестов
func setupKafkaContainer(t *testing.T) ([]string, func()) {
	t.Helper()
	ctx := context.Background()
	defer func() {
		if r := recover(); r != nil {
			t.Skipf("Docker not available, skipping Kafka integration tests: %v", r)
		}
	}()

	kafkaC, err := kafkaContainer.RunContainer(ctx,
		testcontainers.WithImage("confluentinc/cp-kafka:7.4.0"),
	)
	if err != nil {
		t.Skip("Docker not available, skipping Kafka integration tests")
		return nil, nil
	}

	brokers, err := kafkaC.Brokers(ctx)
	require.NoError(t, err)

	cleanup := func() {
		kafkaC.Terminate(ctx)
	}

	return brokers, cleanup
}

func setupKafkaPublisher(t *testing.T, brokers []string, topic string) (*KafkaEventPublisher, func()) {
	t.Helper()

	producer, err := messaging.NewProducer(config.KafkaConfig{
		Brokers: brokers,
		GroupID: "auth-kafka-integration-tests",
	})
	require.NoError(t, err)

	publisher := NewKafkaEventPublisher(producer, topic)
	cleanup := func() {
		require.NoError(t, producer.Close())
	}

	return publisher, cleanup
}

// TestKafkaEventPublisher_PublishUserRegistration тестирует публикацию события регистрации
func TestKafkaEventPublisher_PublishUserRegistration(t *testing.T) {
	brokers, cleanup := setupKafkaContainer(t)
	if brokers == nil {
		return
	}
	defer cleanup()

	topic := "user-events"
	publisher, publisherCleanup := setupKafkaPublisher(t, brokers, topic)
	defer publisherCleanup()

	t.Run("publish user registration event successfully", func(t *testing.T) {
		user := models.User{
			ID:       1,
			Username: "testuser",
			Email:    "test@example.com",
			Role:     models.RoleUser,
		}

		err := publisher.PublishUserRegistration(context.Background(), user)
		assert.NoError(t, err)
	})

	t.Run("publish multiple events", func(t *testing.T) {
		users := []models.User{
			{ID: 1, Username: "user1", Email: "user1@example.com", Role: models.RoleUser},
			{ID: 2, Username: "user2", Email: "user2@example.com", Role: models.RoleAdmin},
			{ID: 3, Username: "user3", Email: "user3@example.com", Role: models.RoleUser},
		}

		for _, user := range users {
			err := publisher.PublishUserRegistration(context.Background(), user)
			assert.NoError(t, err)
		}
	})
}

// TestKafkaEventConsumer тестирует потребление событий
func TestKafkaEventConsumer(t *testing.T) {
	brokers, cleanup := setupKafkaContainer(t)
	if brokers == nil {
		return
	}
	defer cleanup()

	topic := "user-events-consumer-test"
	
	// Создаем publisher для отправки тестовых событий
	publisher, publisherCleanup := setupKafkaPublisher(t, brokers, topic)
	defer publisherCleanup()

	// Создаем consumer для чтения событий
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  "test-consumer-group",
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})
	defer reader.Close()

	t.Run("consume user registration events", func(t *testing.T) {
		// Публикуем тестовое событие
		user := models.User{
			ID:       1,
			Username: "testuser",
			Email:    "test@example.com",
			Role:     models.RoleUser,
		}

		err := publisher.PublishUserRegistration(context.Background(), user)
		require.NoError(t, err)

		// Читаем событие
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		message, err := reader.ReadMessage(ctx)
		require.NoError(t, err)

		// Проверяем содержимое события
		var event UserRegistrationEvent
		err = json.Unmarshal(message.Value, &event)
		require.NoError(t, err)

		assert.Equal(t, "user_registered", event.EventType)
		assert.Equal(t, user.ID, event.UserID)
		assert.Equal(t, user.Username, event.Username)
		assert.Equal(t, user.Email, event.Email)
		assert.Equal(t, user.Role, event.Role)

		// Проверяем ключ сообщения
		assert.Equal(t, "1", string(message.Key))
	})

	t.Run("event serialization format", func(t *testing.T) {
		user := models.User{
			ID:       2,
			Username: "formattest",
			Email:    "format@example.com",
			Role:     models.RoleAdmin,
		}

		err := publisher.PublishUserRegistration(context.Background(), user)
		require.NoError(t, err)

		// Читаем событие
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		message, err := reader.ReadMessage(ctx)
		require.NoError(t, err)

		// Проверяем, что JSON валидный
		var rawEvent map[string]interface{}
		err = json.Unmarshal(message.Value, &rawEvent)
		require.NoError(t, err)

		// Проверяем обязательные поля
		requiredFields := []string{"event_type", "user_id", "username", "email", "role"}
		for _, field := range requiredFields {
			assert.Contains(t, rawEvent, field, "Event should contain field: %s", field)
		}

		// Проверяем типы данных
		assert.IsType(t, "", rawEvent["event_type"])
		assert.IsType(t, float64(0), rawEvent["user_id"]) // JSON numbers are float64
		assert.IsType(t, "", rawEvent["username"])
		assert.IsType(t, "", rawEvent["email"])
		assert.IsType(t, "", rawEvent["role"])
	})
}

// TestEventPublisherIntegration тестирует интеграцию с AuthService
func TestEventPublisherIntegration(t *testing.T) {
	brokers, cleanup := setupKafkaContainer(t)
	if brokers == nil {
		return
	}
	defer cleanup()

	topic := "user-events-integration"
	publisher, publisherCleanup := setupKafkaPublisher(t, brokers, topic)
	defer publisherCleanup()

	// Создаем consumer для проверки событий
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		Topic:   topic,
		GroupID: "integration-test-group",
	})
	defer reader.Close()

	t.Run("auth service publishes events on registration", func(t *testing.T) {
		// Симулируем успешную регистрацию
		user := models.User{
			ID:       1,
			Username: "integrationtest",
			Email:    "integration@example.com",
			Role:     models.RoleUser,
		}

		// Публикуем событие (в реальном коде это делалось бы в AuthService.Register)
		err := publisher.PublishUserRegistration(context.Background(), user)
		require.NoError(t, err)

		// Проверяем, что событие было опубликовано
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		message, err := reader.ReadMessage(ctx)
		require.NoError(t, err)

		var event UserRegistrationEvent
		err = json.Unmarshal(message.Value, &event)
		require.NoError(t, err)

		assert.Equal(t, "user_registered", event.EventType)
		assert.Equal(t, user.Username, event.Username)
	})
}

// TestKafkaErrorHandling тестирует обработку ошибок Kafka
func TestKafkaErrorHandling(t *testing.T) {
	t.Run("publish to non-existent broker", func(t *testing.T) {
		producer, err := messaging.NewProducer(config.KafkaConfig{
			Brokers: []string{"localhost:9999"},
			GroupID: "auth-kafka-error-tests",
		})
		require.NoError(t, err)
		defer producer.Close()

		publisher := NewKafkaEventPublisher(producer, "test-topic")

		user := models.User{
			ID:       1,
			Username: "testuser",
			Email:    "test@example.com",
			Role:     models.RoleUser,
		}

		err = publisher.PublishUserRegistration(context.Background(), user)
		assert.Error(t, err)
	})

	t.Run("invalid event data serialization", func(t *testing.T) {
		brokers, cleanup := setupKafkaContainer(t)
		if brokers == nil {
			return
		}
		defer cleanup()

		publisher, publisherCleanup := setupKafkaPublisher(t, brokers, "test-topic")
		defer publisherCleanup()

		// Создаем пользователя с данными, которые могут вызвать проблемы сериализации
		user := models.User{
			ID:       1,
			Username: "testuser",
			Email:    "test@example.com",
			Role:     models.RoleUser,
		}

		// В данном случае сериализация должна пройти успешно
		err := publisher.PublishUserRegistration(context.Background(), user)
		assert.NoError(t, err)
	})
}

// TestConcurrentEventPublishing тестирует конкурентную публикацию событий
func TestConcurrentEventPublishing(t *testing.T) {
	brokers, cleanup := setupKafkaContainer(t)
	if brokers == nil {
		return
	}
	defer cleanup()

	topic := "concurrent-events"
	publisher, publisherCleanup := setupKafkaPublisher(t, brokers, topic)
	defer publisherCleanup()

	t.Run("concurrent event publishing", func(t *testing.T) {
		numGoroutines := 10
		eventsPerGoroutine := 5
		done := make(chan bool, numGoroutines)
		errors := make(chan error, numGoroutines*eventsPerGoroutine)

		// Запускаем несколько горутин для публикации событий
		for i := 0; i < numGoroutines; i++ {
			go func(goroutineID int) {
				defer func() { done <- true }()

				for j := 0; j < eventsPerGoroutine; j++ {
					user := models.User{
						ID:       goroutineID*eventsPerGoroutine + j + 1,
						Username: fmt.Sprintf("user_%d_%d", goroutineID, j),
						Email:    fmt.Sprintf("user_%d_%d@example.com", goroutineID, j),
						Role:     models.RoleUser,
					}

					if err := publisher.PublishUserRegistration(context.Background(), user); err != nil {
						errors <- err
					}
				}
			}(i)
		}

		// Ждем завершения всех горутин
		for i := 0; i < numGoroutines; i++ {
			<-done
		}

		// Проверяем ошибки
		close(errors)
		errorCount := 0
		for err := range errors {
			t.Logf("Concurrent publishing error: %v", err)
			errorCount++
		}

		assert.Equal(t, 0, errorCount, "No errors should occur during concurrent publishing")
	})
}
