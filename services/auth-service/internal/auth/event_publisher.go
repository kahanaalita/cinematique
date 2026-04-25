package auth

import (
	"context"
	"strconv"

	"cinematique/shared/pkg/messaging"
	"cinematique/shared/pkg/models"
)

// KafkaEventPublisher publishes auth events to Kafka.
type KafkaEventPublisher struct {
	producer *messaging.Producer
	topic    string
}

// NewKafkaEventPublisher creates a Kafka-backed event publisher.
func NewKafkaEventPublisher(producer *messaging.Producer, topic string) *KafkaEventPublisher {
	return &KafkaEventPublisher{
		producer: producer,
		topic:    topic,
	}
}

// PublishUserRegistration sends a user registration event.
func (p *KafkaEventPublisher) PublishUserRegistration(ctx context.Context, user models.User) error {
	if p == nil || p.producer == nil || p.topic == "" {
		return nil
	}

	payload := map[string]interface{}{
		"event_type": "user_registered",
		"user_id":    user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"role":       user.Role,
	}

	return p.producer.Publish(ctx, p.topic, strconv.Itoa(user.ID), payload, nil)
}
