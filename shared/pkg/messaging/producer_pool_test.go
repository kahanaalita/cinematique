package messaging

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockProducer для тестирования
type MockProducer struct {
	mock.Mock
	mu       sync.Mutex
	messages []KafkaEvent
}

func (m *MockProducer) Publish(ctx context.Context, topic, key string, value interface{}, headers map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	args := m.Called(ctx, topic, key, value, headers)

	// Сохраняем сообщение для проверки
	m.messages = append(m.messages, KafkaEvent{
		Topic:   topic,
		Key:     key,
		Value:   value,
		Headers: headers,
	})

	return args.Error(0)
}

func (m *MockProducer) Close() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockProducer) GetMessages() []KafkaEvent {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]KafkaEvent{}, m.messages...)
}

func TestNewProducerPool(t *testing.T) {
	mockProducer := new(MockProducer)
	mockProducer.On("Close").Return(nil)

	pool := NewProducerPool(mockProducer, 2, 10)
	assert.NotNil(t, pool)
	assert.NotNil(t, pool.producer)
	assert.NotNil(t, pool.events)

	// Cleanup
	pool.Close()
}

func TestProducerPool_Produce_Success(t *testing.T) {
	mockProducer := new(MockProducer)
	mockProducer.On("Publish", mock.Anything, "test-topic", "test-key", "test-value", mock.Anything).Return(nil)
	mockProducer.On("Close").Return(nil)

	pool := NewProducerPool(mockProducer, 2, 10)
	defer pool.Close()

	err := pool.Produce("test-topic", "test-key", "test-value")
	assert.NoError(t, err)

	// Даем время воркерам обработать сообщение
	time.Sleep(100 * time.Millisecond)

	messages := mockProducer.GetMessages()
	assert.Len(t, messages, 1)
	assert.Equal(t, "test-topic", messages[0].Topic)
	assert.Equal(t, "test-key", messages[0].Key)
	assert.Equal(t, "test-value", messages[0].Value)
}

func TestProducerPool_Produce_WithHeaders(t *testing.T) {
	mockProducer := new(MockProducer)
	headers := map[string]string{"correlation-id": "123"}
	mockProducer.On("Publish", mock.Anything, "test-topic", "test-key", "test-value", headers).Return(nil)
	mockProducer.On("Close").Return(nil)

	pool := NewProducerPool(mockProducer, 2, 10)
	defer pool.Close()

	err := pool.ProduceWithHeaders("test-topic", "test-key", "test-value", headers)
	assert.NoError(t, err)

	// Даем время воркерам обработать сообщение
	time.Sleep(100 * time.Millisecond)

	messages := mockProducer.GetMessages()
	assert.Len(t, messages, 1)
	assert.Equal(t, headers, messages[0].Headers)
}

func TestProducerPool_Produce_BufferFull(t *testing.T) {
	mockProducer := new(MockProducer)
	// Медленный продюсер для заполнения буфера
	mockProducer.On("Publish", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil).
		Run(func(args mock.Arguments) {
			time.Sleep(100 * time.Millisecond)
		})
	mockProducer.On("Close").Return(nil)

	// Маленький буфер для теста
	pool := NewProducerPool(mockProducer, 1, 2)
	defer pool.Close()

	// Заполняем буфер
	err1 := pool.Produce("topic1", "key1", "value1")
	assert.NoError(t, err1)

	err2 := pool.Produce("topic2", "key2", "value2")
	assert.NoError(t, err2)

	// Следующее сообщение должно вернуть ошибку
	err3 := pool.Produce("topic3", "key3", "value3")
	assert.Error(t, err3)
	assert.Equal(t, ErrBufferFull, err3)
}

func TestProducerPool_Produce_ProducerError(t *testing.T) {
	mockProducer := new(MockProducer)
	expectedErr := errors.New("kafka connection error")
	mockProducer.On("Publish", mock.Anything, "test-topic", "test-key", "test-value", mock.Anything).Return(expectedErr)
	mockProducer.On("Close").Return(nil)

	pool := NewProducerPool(mockProducer, 2, 10)
	defer pool.Close()

	err := pool.Produce("test-topic", "test-key", "test-value")
	assert.NoError(t, err) // Produce не возвращает ошибку продюсера, только ErrBufferFull

	// Даем время воркерам обработать сообщение
	time.Sleep(100 * time.Millisecond)

	// Проверяем что продюсер был вызван
	mockProducer.AssertCalled(t, "Publish", mock.Anything, "test-topic", "test-key", "test-value", mock.Anything)
}

func TestProducerPool_MultipleWorkers(t *testing.T) {
	mockProducer := new(MockProducer)
	mockProducer.On("Publish", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	mockProducer.On("Close").Return(nil)

	pool := NewProducerPool(mockProducer, 5, 100)
	defer pool.Close()

	// Отправляем много сообщений
	messageCount := 50
	for i := 0; i < messageCount; i++ {
		err := pool.Produce("test-topic", "key", i)
		assert.NoError(t, err)
	}

	// Даем время воркерам обработать все сообщения
	time.Sleep(500 * time.Millisecond)

	messages := mockProducer.GetMessages()
	assert.Len(t, messages, messageCount)
}

func TestProducerPool_Close(t *testing.T) {
	mockProducer := new(MockProducer)
	mockProducer.On("Publish", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	mockProducer.On("Close").Return(nil)

	pool := NewProducerPool(mockProducer, 2, 10)

	// Отправляем несколько сообщений
	pool.Produce("topic1", "key1", "value1")
	pool.Produce("topic2", "key2", "value2")

	// Закрываем пул
	err := pool.Close()
	assert.NoError(t, err)

	// Проверяем что Close был вызван на продюсере
	mockProducer.AssertCalled(t, "Close")
}

func TestProducerPool_GetQueueSize(t *testing.T) {
	mockProducer := new(MockProducer)
	// Медленный продюсер
	mockProducer.On("Publish", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil).
		Run(func(args mock.Arguments) {
			time.Sleep(200 * time.Millisecond)
		})
	mockProducer.On("Close").Return(nil)

	pool := NewProducerPool(mockProducer, 1, 10)
	defer pool.Close()

	// Отправляем несколько сообщений
	pool.Produce("topic1", "key1", "value1")
	pool.Produce("topic2", "key2", "value2")
	pool.Produce("topic3", "key3", "value3")

	// Проверяем размер очереди
	queueSize := pool.GetQueueSize()
	assert.True(t, queueSize >= 0 && queueSize <= 3)
}
