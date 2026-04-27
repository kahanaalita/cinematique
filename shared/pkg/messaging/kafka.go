package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"

	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/logger"
)

// Message represents a Kafka message
type Message struct {
	Topic     string                 `json:"topic"`
	Key       string                 `json:"key"`
	Value     interface{}            `json:"value"`
	Headers   map[string]string      `json:"headers,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// Producer handles publishing messages to Kafka
type Producer struct {
	writer *kafka.Writer
	config config.KafkaConfig
}

type producerClient interface {
	Publish(ctx context.Context, topic, key string, value interface{}, headers map[string]string) error
	Close() error
}

var newProducer = func(cfg config.KafkaConfig) (producerClient, error) {
	return NewProducer(cfg)
}

// Consumer handles consuming messages from Kafka
type Consumer struct {
	reader   *kafka.Reader
	handlers map[string]MessageHandler
	config   config.KafkaConfig
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	mu       sync.RWMutex
	running  bool
}

// MessageHandler processes incoming messages
type MessageHandler func(ctx context.Context, msg *Message) error

// DeadLetterHandler handles messages that failed processing
type DeadLetterHandler func(ctx context.Context, msg *Message, err error) error

// NewProducer creates a new Kafka producer
func NewProducer(cfg config.KafkaConfig) (*Producer, error) {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Balancer:     &kafka.LeastBytes{},
		Compression:  kafka.Snappy,
		BatchSize:    100,
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafka.RequireOne,
		Async:        false,
	}

	logger.GetLogger().Info("Kafka producer created",
		zap.Strings("brokers", cfg.Brokers),
	)

	return &Producer{
		writer: writer,
		config: cfg,
	}, nil
}

// Publish sends a message to Kafka
func (p *Producer) Publish(ctx context.Context, topic, key string, value interface{}, headers map[string]string) error {
	start := time.Now()
	defer func() {
		logger.LogKafkaMessage(topic, key, nil)
		logger.LogDatabaseQuery("PUBLISH "+topic, time.Since(start).Seconds()*1000, nil)
	}()

	// Serialize value
	var data []byte
	var err error

	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		data, err = json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal message value: %w", err)
		}
	}

	// Create Kafka message
	msg := kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: data,
		Time:  time.Now(),
	}

	// Add headers
	if headers != nil {
		for k, v := range headers {
			msg.Headers = append(msg.Headers, kafka.Header{
				Key:   k,
				Value: []byte(v),
			})
		}
	}

	// Add standard headers
	msg.Headers = append(msg.Headers,
		kafka.Header{Key: "timestamp", Value: []byte(time.Now().Format(time.RFC3339))},
		kafka.Header{Key: "producer_id", Value: []byte(p.config.GroupID)},
	)

	// Send message
	err = p.writer.WriteMessages(ctx, msg)
	if err != nil {
		logger.LogKafkaMessage(topic, key, err)
		return fmt.Errorf("failed to publish message to topic %s: %w", topic, err)
	}

	logger.GetLogger().Debug("Message published successfully",
		zap.String("topic", topic),
		zap.String("key", key),
	)

	return nil
}

// PublishBatch sends multiple messages in a batch
func (p *Producer) PublishBatch(ctx context.Context, messages []*Message) error {
	if len(messages) == 0 {
		return nil
	}

	kafkaMessages := make([]kafka.Message, len(messages))
	for i, msg := range messages {
		var data []byte
		var err error

		switch v := msg.Value.(type) {
		case []byte:
			data = v
		case string:
			data = []byte(v)
		default:
			data, err = json.Marshal(msg.Value)
			if err != nil {
				return fmt.Errorf("failed to marshal message at index %d: %w", i, err)
			}
		}

		kafkaMsg := kafka.Message{
			Topic: msg.Topic,
			Key:   []byte(msg.Key),
			Value: data,
			Time:  msg.Timestamp,
		}

		// Add headers
		if msg.Headers != nil {
			for k, v := range msg.Headers {
				kafkaMsg.Headers = append(kafkaMsg.Headers, kafka.Header{
					Key:   k,
					Value: []byte(v),
				})
			}
		}

		kafkaMessages[i] = kafkaMsg
	}

	start := time.Now()
	err := p.writer.WriteMessages(ctx, kafkaMessages...)
	defer func() {
		for _, msg := range messages {
			logger.LogKafkaMessage(msg.Topic, msg.Key, err)
		}
		logger.LogDatabaseQuery("PUBLISH_BATCH", time.Since(start).Seconds()*1000, err)
	}()

	if err != nil {
		return fmt.Errorf("failed to publish batch messages: %w", err)
	}

	logger.GetLogger().Debug("Batch published successfully",
		zap.Int("message_count", len(messages)),
	)

	return nil
}

// Close закрывает the producer
func (p *Producer) Close() error {
	if p.writer != nil {
		err := p.writer.Close()
		if err == nil {
			logger.GetLogger().Info("Kafka producer closed")
		}
		return err
	}
	return nil
}

// NewConsumer creates a new Kafka consumer
func NewConsumer(cfg config.KafkaConfig, topics []string) (*Consumer, error) {
	ctx, cancel := context.WithCancel(context.Background())

	readerConfig := kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        cfg.GroupID,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		CommitInterval: time.Second,
		StartOffset:    kafka.LastOffset,
	}
	if len(topics) == 1 {
		readerConfig.Topic = topics[0]
	} else {
		readerConfig.GroupTopics = topics
	}

	reader := kafka.NewReader(readerConfig)

	consumer := &Consumer{
		reader:   reader,
		handlers: make(map[string]MessageHandler),
		config:   cfg,
		ctx:      ctx,
		cancel:   cancel,
	}

	logger.GetLogger().Info("Kafka consumer created",
		zap.Strings("topics", topics),
		zap.String("group_id", cfg.GroupID),
		zap.Strings("brokers", cfg.Brokers),
	)

	return consumer, nil
}

// RegisterHandler registers a message handler for a specific topic
func (c *Consumer) RegisterHandler(topic string, handler MessageHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[topic] = handler

	logger.GetLogger().Debug("Handler registered for topic",
		zap.String("topic", topic),
	)
}

// Start begins consuming messages
func (c *Consumer) Start() {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return
	}
	c.running = true
	c.mu.Unlock()

	c.wg.Add(1)
	go c.consumeLoop()

	logger.GetLogger().Info("Kafka consumer started")
}

// Stop gracefully stops the consumer
func (c *Consumer) Stop() {
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return
	}
	c.running = false
	c.mu.Unlock()

	c.cancel()
	c.wg.Wait()

	if c.reader != nil {
		err := c.reader.Close()
		if err == nil {
			logger.GetLogger().Info("Kafka consumer stopped")
		} else {
			logger.GetLogger().Error("Error closing Kafka reader", zap.Error(err))
		}
	}
}

// consumeLoop is the main message consumption loop
func (c *Consumer) consumeLoop() {
	defer c.wg.Done()

	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			msg, err := c.reader.ReadMessage(c.ctx)
			if err != nil {
				if c.ctx.Err() != nil {
					// Context cancelled, expected error
					return
				}

				logger.GetLogger().Error("Error reading message", zap.Error(err))
				time.Sleep(time.Second) // Backoff on error
				continue
			}

			c.wg.Add(1)
			go c.processMessage(msg)
		}
	}
}

// processMessage processes a single message
func (c *Consumer) processMessage(kafkaMsg kafka.Message) {
	defer c.wg.Done()

	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("PROCESS "+kafkaMsg.Topic, time.Since(start).Seconds()*1000, nil)
	}()

	// Парсинг заголовков
	headers := make(map[string]string)
	for _, header := range kafkaMsg.Headers {
		headers[header.Key] = string(header.Value)
	}

	// Create message object
	msg := &Message{
		Topic:     kafkaMsg.Topic,
		Key:       string(kafkaMsg.Key),
		Value:     kafkaMsg.Value,
		Headers:   headers,
		Timestamp: kafkaMsg.Time,
		Metadata:  make(map[string]interface{}),
	}

	// Get handler for topic
	c.mu.RLock()
	handler, exists := c.handlers[kafkaMsg.Topic]
	c.mu.RUnlock()

	if !exists {
		logger.GetLogger().Warn("No handler registered for topic",
			zap.String("topic", kafkaMsg.Topic),
		)
		return
	}

	// Process message with retry logic
	const maxRetries = 3
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := time.Duration(attempt*attempt) * time.Second
			logger.GetLogger().Warn("Retrying message processing",
				zap.String("topic", kafkaMsg.Topic),
				zap.String("key", string(kafkaMsg.Key)),
				zap.Int("attempt", attempt+1),
				zap.Duration("backoff", backoff),
			)
			time.Sleep(backoff)
		}

		err := handler(c.ctx, msg)
		if err == nil {
			// Success
			logger.LogKafkaMessage(kafkaMsg.Topic, string(kafkaMsg.Key), nil)
			return
		}

		lastErr = err
		logger.GetLogger().Error("Message processing failed",
			zap.String("topic", kafkaMsg.Topic),
			zap.String("key", string(kafkaMsg.Key)),
			zap.Int("attempt", attempt+1),
			zap.Error(err),
		)
	}

	// All retries failed - send to dead letter queue
	logger.GetLogger().Error("Message processing failed after all retries",
		zap.String("topic", kafkaMsg.Topic),
		zap.String("key", string(kafkaMsg.Key)),
		zap.Error(lastErr),
	)

	c.sendToDeadLetterQueue(msg, lastErr)
}

// sendToDeadLetterQueue sends failed messages to dead letter queue
func (c *Consumer) sendToDeadLetterQueue(msg *Message, processingErr error) {
	dlqTopic := fmt.Sprintf("%s.dlq", msg.Topic)

	// Add error information to metadata
	if msg.Metadata == nil {
		msg.Metadata = make(map[string]interface{})
	}
	msg.Metadata["error"] = processingErr.Error()
	msg.Metadata["failed_at"] = time.Now().Format(time.RFC3339)
	msg.Metadata["original_topic"] = msg.Topic

	// Create a temporary producer to send to DLQ
	producer, err := newProducer(c.config)
	if err != nil {
		logger.GetLogger().Error("Failed to create DLQ producer",
			zap.Error(err),
			zap.String("topic", dlqTopic),
		)
		return
	}
	defer producer.Close()

	err = producer.Publish(context.Background(), dlqTopic, msg.Key, msg, msg.Headers)
	if err != nil {
		logger.GetLogger().Error("Failed to send message to DLQ",
			zap.Error(err),
			zap.String("topic", dlqTopic),
			zap.String("original_topic", msg.Topic),
		)
	} else {
		logger.GetLogger().Info("Message sent to DLQ",
			zap.String("topic", dlqTopic),
			zap.String("original_topic", msg.Topic),
		)
	}
}

// GetStats returns consumer statistics
func (c *Consumer) GetStats() kafka.ReaderStats {
	return c.reader.Stats()
}

// HealthCheck checks Kafka connectivity
func (c *Consumer) HealthCheck() error {
	// Try to fetch broker info
	conn, err := kafka.Dial("tcp", c.config.Brokers[0])
	if err != nil {
		return fmt.Errorf("failed to connect to Kafka broker: %w", err)
	}
	defer conn.Close()

	return nil
}
