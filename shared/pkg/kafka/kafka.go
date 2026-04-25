package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/segmentio/kafka-go"
)

// Config - конфигурация Kafka
type Config struct {
	Brokers []string `json:"brokers"`
	GroupID string   `json:"group_id"`
	Topic   string   `json:"topic"`
}

// Producer - интерфейс для Kafka продюсера
type Producer interface {
	SendMessage(ctx context.Context, topic string, key string, value interface{}) error
	Close() error
}

// Consumer - интерфейс для Kafka консьюмера
type Consumer interface {
	ConsumeMessages(ctx context.Context, handler MessageHandler) error
	Close() error
}

// MessageHandler - обработчик сообщений
type MessageHandler func(topic string, key string, value []byte) error

// KafkaProducer - реализация продюсера
type KafkaProducer struct {
	writer *kafka.Writer
}

// NewKafkaProducer - создает новый Kafka продюсер
func NewKafkaProducer(brokers []string) *KafkaProducer {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Balancer: &kafka.LeastBytes{},
	}

	return &KafkaProducer{writer: writer}
}

// SendMessage - отправляет сообщение в Kafka
func (p *KafkaProducer) SendMessage(ctx context.Context, topic string, key string, value interface{}) error {
	var valueBytes []byte
	var err error

	if str, ok := value.(string); ok {
		valueBytes = []byte(str)
	} else {
		valueBytes, err = json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal value: %w", err)
		}
	}

	msg := kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: valueBytes,
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	log.Printf("Message sent to topic %s with key %s", topic, key)
	return nil
}

// Close - закрывает продюсер
func (p *KafkaProducer) Close() error {
	return p.writer.Close()
}

// KafkaConsumer - реализация консьюмера
type KafkaConsumer struct {
	reader *kafka.Reader
}

// NewKafkaConsumer - создает новый Kafka консьюмер
func NewKafkaConsumer(cfg Config) *KafkaConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		GroupID:  cfg.GroupID,
		Topic:    cfg.Topic,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	return &KafkaConsumer{reader: reader}
}

// ConsumeMessages - потребляет сообщения из Kafka
func (c *KafkaConsumer) ConsumeMessages(ctx context.Context, handler MessageHandler) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				log.Printf("Error reading message: %v", err)
				continue
			}

			if err := handler(msg.Topic, string(msg.Key), msg.Value); err != nil {
				log.Printf("Error handling message: %v", err)
			}
		}
	}
}

// Close - закрывает консьюмер
func (c *KafkaConsumer) Close() error {
	return c.reader.Close()
}

// Константы для топиков
const (
	TopicUserRegistration = "user-registration"
	TopicMovieViews       = "movie-views"
	TopicMovieSearches    = "movie-searches"
	TopicMovieUpdates     = "movie-updates"
	TopicActorUpdates     = "actor-updates"
)
