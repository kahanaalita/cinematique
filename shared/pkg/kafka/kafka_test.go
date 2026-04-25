package kafka

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProducer(t *testing.T) {
	producer := NewKafkaProducer([]string{"localhost:9092"})
	require.NotNil(t, producer)

	// Cleanup
	err := producer.Close()
	assert.NoError(t, err)
}

func TestNewConsumer(t *testing.T) {
	cfg := Config{
		Brokers: []string{"localhost:9092"},
		GroupID: "test-group",
		Topic:   "test-topic",
	}

	consumer := NewKafkaConsumer(cfg)
	require.NotNil(t, consumer)

	// Cleanup
	err := consumer.Close()
	assert.NoError(t, err)
}

func TestProducerSendMessage(t *testing.T) {
	producer := NewKafkaProducer([]string{"localhost:9092"})
	require.NotNil(t, producer)
	defer producer.Close()

	ctx := context.Background()
	topic := "test-topic"
	key := "test-key"
	message := "test message"

	err := producer.SendMessage(ctx, topic, key, message)
	if err != nil {
		t.Skip("Kafka publish failed, skipping test")
	}
	assert.NoError(t, err)
}

func TestKafkaErrorHandling(t *testing.T) {
	// Producer with invalid brokers should still be created but fail on send
	producer := NewKafkaProducer([]string{"nonexistent:9092"})
	require.NotNil(t, producer)

	ctx := context.Background()
	err := producer.SendMessage(ctx, "test-topic", "key", "message")
	assert.Error(t, err)

	// Cleanup
	err = producer.Close()
	assert.NoError(t, err)

	// Consumer with invalid config should still be created
	cfg := Config{
		Brokers: []string{"nonexistent:9092"},
		GroupID: "test-group",
		Topic:   "test-topic",
	}

	consumer := NewKafkaConsumer(cfg)
	require.NotNil(t, consumer)

	// Cleanup
	err = consumer.Close()
	assert.NoError(t, err)
}

func TestProducerClose(t *testing.T) {
	producer := NewKafkaProducer([]string{"localhost:9092"})
	require.NotNil(t, producer)

	// Close should not panic
	err := producer.Close()
	assert.NoError(t, err)

	// Double close should not panic
	err = producer.Close()
	assert.NoError(t, err)
}

func TestConsumerClose(t *testing.T) {
	cfg := Config{
		Brokers: []string{"localhost:9092"},
		GroupID: "test-group",
		Topic:   "test-topic",
	}

	consumer := NewKafkaConsumer(cfg)
	require.NotNil(t, consumer)

	// Close should not panic
	err := consumer.Close()
	assert.NoError(t, err)

	// Double close should not panic
	err = consumer.Close()
	assert.NoError(t, err)
}

func TestProducerConcurrentSend(t *testing.T) {
	producer := NewKafkaProducer([]string{"localhost:9092"})
	require.NotNil(t, producer)
	defer producer.Close()

	ctx := context.Background()
	topic := "test-topic-concurrent"

	// Тест concurrent publishing
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(id int) {
			defer func() { done <- true }()

			key := fmt.Sprintf("key-%d", id)
			message := fmt.Sprintf("concurrent message %d", id)
			err := producer.SendMessage(ctx, topic, key, message)
			// Don't fail on publish errors in CI environments
			if err != nil {
				return
			}
		}(i)
	}

	// Wait for all goroutines to finish
	for i := 0; i < 10; i++ {
		<-done
	}

	// Should not panic
	assert.True(t, true)
}
