package messaging

import (
	"context"
	"errors"
	"sync"

	"go.uber.org/zap"

	"cinematique/shared/pkg/logger"
)

var ErrBufferFull = errors.New("producer pool buffer is full")

// ProducerInterface описывает методы для отправки сообщений
type ProducerInterface interface {
	Publish(ctx context.Context, topic, key string, value interface{}, headers map[string]string) error
	Close() error
}

// KafkaEvent описывает событие для отправки в Kafka
type KafkaEvent struct {
	Topic   string
	Key     string
	Value   interface{}
	Headers map[string]string
}

// ProducerPool управляет пулом воркеров для асинхронной отправки сообщений
type ProducerPool struct {
	producer ProducerInterface
	events   chan KafkaEvent
	wg       sync.WaitGroup
	ctx      context.Context
	cancel   context.CancelFunc
}

// NewProducerPool создает новый пул продюсеров
// workers - количество воркеров для обработки событий
// bufSize - размер буфера канала событий
func NewProducerPool(producer ProducerInterface, workers, bufSize int) *ProducerPool {
	ctx, cancel := context.WithCancel(context.Background())

	pool := &ProducerPool{
		producer: producer,
		events:   make(chan KafkaEvent, bufSize),
		ctx:      ctx,
		cancel:   cancel,
	}

	pool.wg.Add(workers)
	for i := 0; i < workers; i++ {
		go pool.worker(i)
	}

	logger.GetLogger().Info("Producer pool created",
		zap.Int("workers", workers),
		zap.Int("buffer_size", bufSize),
	)

	return pool
}

// worker обрабатывает события из канала
func (p *ProducerPool) worker(id int) {
	defer p.wg.Done()

	logger.GetLogger().Debug("Producer pool worker started", zap.Int("worker_id", id))

	for {
		select {
		case <-p.ctx.Done():
			logger.GetLogger().Debug("Producer pool worker stopped", zap.Int("worker_id", id))
			return
		case event, ok := <-p.events:
			if !ok {
				logger.GetLogger().Debug("Producer pool worker channel closed", zap.Int("worker_id", id))
				return
			}

			if err := p.producer.Publish(context.Background(), event.Topic, event.Key, event.Value, event.Headers); err != nil {
				logger.GetLogger().Error("Failed to produce message",
					zap.Int("worker_id", id),
					zap.String("topic", event.Topic),
					zap.String("key", event.Key),
					zap.Error(err),
				)
			} else {
				logger.GetLogger().Debug("Message produced successfully",
					zap.Int("worker_id", id),
					zap.String("topic", event.Topic),
					zap.String("key", event.Key),
				)
			}
		}
	}
}

// Produce добавляет событие в очередь для асинхронной отправки
func (p *ProducerPool) Produce(topic string, key string, value interface{}) error {
	return p.ProduceWithHeaders(topic, key, value, nil)
}

// ProduceWithHeaders добавляет событие с заголовками в очередь
func (p *ProducerPool) ProduceWithHeaders(topic string, key string, value interface{}, headers map[string]string) error {
	select {
	case p.events <- KafkaEvent{Topic: topic, Key: key, Value: value, Headers: headers}:
		return nil
	default:
		logger.GetLogger().Warn("Producer pool buffer is full, message dropped",
			zap.String("topic", topic),
			zap.String("key", key),
		)
		return ErrBufferFull
	}
}

// Close корректно завершает работу пула
func (p *ProducerPool) Close() error {
	logger.GetLogger().Info("Closing producer pool...")

	// Отменяем контекст для остановки воркеров
	p.cancel()

	// Закрываем канал событий
	close(p.events)

	// Ждем завершения всех воркеров
	p.wg.Wait()

	// Закрываем продюсер
	if err := p.producer.Close(); err != nil {
		logger.GetLogger().Error("Error closing producer", zap.Error(err))
		return err
	}

	logger.GetLogger().Info("Producer pool closed successfully")
	return nil
}

// GetQueueSize возвращает текущий размер очереди событий
func (p *ProducerPool) GetQueueSize() int {
	return len(p.events)
}
