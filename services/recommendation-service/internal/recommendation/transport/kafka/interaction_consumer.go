package kafka

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"cinematique/services/recommendation-service/internal/recommendation/domain"
	"cinematique/services/recommendation-service/internal/recommendation/service"
	"cinematique/shared/pkg/messaging"
)

// InteractionConsumer handles Kafka events for user interactions
type InteractionConsumer struct {
	engine service.RecommendationEngine
	logger *zap.Logger
}

// NewInteractionConsumer creates a new interaction consumer
func NewInteractionConsumer(engine service.RecommendationEngine, logger *zap.Logger) *InteractionConsumer {
	return &InteractionConsumer{
		engine: engine,
		logger: logger,
	}
}

// RegisterHandlers registers Kafka message handlers
func (c *InteractionConsumer) RegisterHandlers(consumer *messaging.Consumer) {
	consumer.RegisterHandler("user-interactions", c.handleUserInteraction)

}

// handleUserInteraction processes user interaction events
func (c *InteractionConsumer) handleUserInteraction(ctx context.Context, msg *messaging.Message) error {
	var event struct {
		UserID    string    `json:"user_id"`
		MovieID   string    `json:"movie_id"`
		Type      string    `json:"type"`
		Value     float64   `json:"value"`
		Timestamp time.Time `json:"timestamp"`
	}

	// Extract message value as bytes
	var messageBytes []byte
	switch v := msg.Value.(type) {
	case []byte:
		messageBytes = v
	case string:
		messageBytes = []byte(v)
	default:
		messageBytes, _ = json.Marshal(v)
	}

	if err := json.Unmarshal(messageBytes, &event); err != nil {
		c.logger.Error("Failed to unmarshal user interaction event",
			zap.Error(err),
			zap.String("message", string(messageBytes)),
		)
		return err
	}

	// Парсинг user ID
	userID, err := uuid.Parse(event.UserID)
	if err != nil {
		c.logger.Error("Invalid user ID in interaction event",
			zap.Error(err),
			zap.String("user_id", event.UserID),
		)
		return err
	}

	// Create interaction
	interaction := &domain.UserInteraction{
		UserID:    userID,
		MovieID:   event.MovieID,
		Type:      event.Type,
		Value:     event.Value,
		Timestamp: event.Timestamp,
	}

	// Process interaction
	if err := c.engine.ProcessInteraction(ctx, interaction); err != nil {
		c.logger.Error("Failed to process interaction",
			zap.Error(err),
			zap.String("user_id", userID.String()),
			zap.String("movie_id", event.MovieID),
		)
		return err
	}

	c.logger.Info("Processed user interaction",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", event.MovieID),
		zap.String("type", event.Type),
	)

	return nil
}
