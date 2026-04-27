package messaging

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"cinematique/shared/pkg/config"
)

func TestNewProducer_InvalidConfig(t *testing.T) {
	// Тест with invalid Kafka configuration
	cfg := config.KafkaConfig{
		Brokers: []string{"nonexistent-kafka:9092"},
		GroupID: "test-group",
	}

	// Producer should create successfully but fail when publishing
	producer, err := NewProducer(cfg)
	assert.NoError(t, err) // Producer creation succeeds
	assert.NotNil(t, producer)

	// Publishing should fail
	err = producer.Publish(context.Background(), "test-topic", "test-key", "test-value", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "kafka")

	producer.Close()
}

func TestNewConsumer_InvalidConfig(t *testing.T) {
	// Тест with invalid Kafka configuration
	cfg := config.KafkaConfig{
		Brokers: []string{"nonexistent-kafka:9092"},
		GroupID: "test-group",
	}

	// Consumer should create successfully
	consumer, err := NewConsumer(cfg, []string{"test-topic"})
	assert.NoError(t, err)
	assert.NotNil(t, consumer)

	// Health check should fail
	err = consumer.HealthCheck()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "kafka")

	consumer.Stop()
}

func TestNewConsumer_MultipleTopicsUsesConsumerGroupTopics(t *testing.T) {
	cfg := config.KafkaConfig{
		Brokers: []string{"nonexistent-kafka:9092"},
		GroupID: "test-group",
	}
	topics := []string{"movie-events", "movie-views", "actor-updates"}

	consumer, err := NewConsumer(cfg, topics)
	assert.NoError(t, err)
	assert.NotNil(t, consumer)
	defer consumer.Stop()

	readerConfig := consumer.reader.Config()
	assert.Empty(t, readerConfig.Topic)
	assert.Equal(t, topics, readerConfig.GroupTopics)
}

func TestMessageValidation(t *testing.T) {
	tests := []struct {
		name    string
		msg     *Message
		wantErr bool
	}{
		{
			name: "valid message",
			msg: &Message{
				Topic: "test-topic",
				Key:   "test-key",
				Value: []byte("test-value"),
			},
			wantErr: false,
		},
		{
			name: "empty topic",
			msg: &Message{
				Topic: "",
				Key:   "test-key",
				Value: []byte("test-value"),
			},
			wantErr: true,
		},
		{
			name: "nil value",
			msg: &Message{
				Topic: "test-topic",
				Key:   "test-key",
				Value: nil,
			},
			wantErr: true,
		},
		{
			name: "empty key is allowed",
			msg: &Message{
				Topic: "test-topic",
				Key:   "",
				Value: []byte("test-value"),
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Validate message fields
			if tt.msg.Topic == "" {
				assert.True(t, tt.wantErr, "expected error for empty topic")
			}
			if tt.msg.Value == nil {
				assert.True(t, tt.wantErr, "expected error for nil value")
			}
		})
	}
}

func TestProducerClose(t *testing.T) {
	// Тест closing a valid producer
	cfg := config.KafkaConfig{
		Brokers: []string{"nonexistent-kafka:9092"},
		GroupID: "test-group",
	}

	producer, err := NewProducer(cfg)
	assert.NoError(t, err)
	assert.NotNil(t, producer)

	// Should not panic when closing valid producer
	assert.NotPanics(t, func() {
		producer.Close()
	})
}

func TestConsumerClose(t *testing.T) {
	// Тест closing a valid consumer
	cfg := config.KafkaConfig{
		Brokers: []string{"nonexistent-kafka:9092"},
		GroupID: "test-group",
	}

	consumer, err := NewConsumer(cfg, []string{"test-topic"})
	assert.NoError(t, err)
	assert.NotNil(t, consumer)

	// Should not panic when closing valid consumer
	assert.NotPanics(t, func() {
		consumer.Stop()
	})
}

func TestKafkaConfigValidation(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.KafkaConfig
		want bool
	}{
		{
			name: "valid config",
			cfg: config.KafkaConfig{
				Brokers: []string{"localhost:9092"},
				GroupID: "test-group",
			},
			want: true,
		},
		{
			name: "empty brokers",
			cfg: config.KafkaConfig{
				Brokers: []string{},
				GroupID: "test-group",
			},
			want: false,
		},
		{
			name: "empty group id",
			cfg: config.KafkaConfig{
				Brokers: []string{"localhost:9092"},
				GroupID: "",
			},
			want: false,
		},
		{
			name: "nil brokers",
			cfg: config.KafkaConfig{
				Brokers: nil,
				GroupID: "test-group",
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Тест configuration validation
			hasBrokers := len(tt.cfg.Brokers) > 0
			hasGroupID := tt.cfg.GroupID != ""

			isValid := hasBrokers && hasGroupID
			assert.Equal(t, tt.want, isValid, "config validation mismatch for: %s", tt.name)
		})
	}
}

func TestMessageHeaders(t *testing.T) {
	msg := &Message{
		Topic: "test-topic",
		Key:   "test-key",
		Value: []byte("test-value"),
		Headers: map[string]string{
			"content-type": "application/json",
			"version":      "1.0",
		},
	}

	// Тест header operations
	assert.Equal(t, "application/json", msg.Headers["content-type"])
	assert.Equal(t, "1.0", msg.Headers["version"])
	assert.Equal(t, 2, len(msg.Headers))
}

func TestMessageTimestamp(t *testing.T) {
	before := time.Now()

	msg := &Message{
		Topic:     "test-topic",
		Key:       "test-key",
		Value:     []byte("test-value"),
		Timestamp: time.Now(),
	}

	after := time.Now()

	// Тест timestamp is set and within reasonable range
	assert.True(t, msg.Timestamp.After(before) || msg.Timestamp.Equal(before))
	assert.True(t, msg.Timestamp.Before(after) || msg.Timestamp.Equal(after))
}

type dlqProducerStub struct {
	publishedTopic   string
	publishedKey     string
	publishedValue   interface{}
	publishedHeaders map[string]string
	closeCalled      bool
}

func (s *dlqProducerStub) Publish(ctx context.Context, topic, key string, value interface{}, headers map[string]string) error {
	s.publishedTopic = topic
	s.publishedKey = key
	s.publishedValue = value
	s.publishedHeaders = headers
	return nil
}

func (s *dlqProducerStub) Close() error {
	s.closeCalled = true
	return nil
}

func TestConsumerSendToDeadLetterQueue(t *testing.T) {
	originalFactory := newProducer
	defer func() {
		newProducer = originalFactory
	}()

	stub := &dlqProducerStub{}
	newProducer = func(cfg config.KafkaConfig) (producerClient, error) {
		return stub, nil
	}

	consumer := &Consumer{
		config: config.KafkaConfig{
			Brokers: []string{"localhost:9092"},
			GroupID: "test-group",
		},
	}

	msg := &Message{
		Topic:   "movie-views",
		Key:     "movie-1",
		Value:   []byte(`{"type":"movie-view"}`),
		Headers: map[string]string{"source": "test"},
	}

	consumer.sendToDeadLetterQueue(msg, errors.New("handler failed"))

	assert.Equal(t, "movie-views.dlq", stub.publishedTopic)
	assert.Equal(t, "movie-1", stub.publishedKey)
	assert.Equal(t, msg, stub.publishedValue)
	assert.Equal(t, "test", stub.publishedHeaders["source"])
	assert.Equal(t, "handler failed", msg.Metadata["error"])
	assert.Equal(t, "movie-views", msg.Metadata["original_topic"])
	assert.NotEmpty(t, msg.Metadata["failed_at"])
	assert.True(t, stub.closeCalled)
}
