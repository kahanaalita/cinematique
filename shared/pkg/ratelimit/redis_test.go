package ratelimit

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRedisClient мок для Redis клиента
type MockRedisClient struct {
	mock.Mock
}

func (m *MockRedisClient) Incr(ctx context.Context, key string) *redis.IntCmd {
	args := m.Called(ctx, key)
	return args.Get(0).(*redis.IntCmd)
}

func (m *MockRedisClient) Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd {
	args := m.Called(ctx, key, expiration)
	return args.Get(0).(*redis.BoolCmd)
}

func (m *MockRedisClient) Get(ctx context.Context, key string) *redis.StringCmd {
	args := m.Called(ctx, key)
	return args.Get(0).(*redis.StringCmd)
}

func (m *MockRedisClient) Close() error {
	args := m.Called()
	return args.Error(0)
}

// TestRedisRateLimiter_IsAllowed проверяет логику rate limiting
func TestRedisRateLimiter_IsAllowed(t *testing.T) {
	ctx := context.Background()

	t.Run("первый запрос должен быть разрешен", func(t *testing.T) {
		mockClient := new(MockRedisClient)
		limiter := NewRedisRateLimiter(mockClient, 10, time.Minute)

		incrCmd := redis.NewIntCmd(ctx)
		incrCmd.SetVal(1)
		mockClient.On("Incr", ctx, mock.AnythingOfType("string")).Return(incrCmd).Once()

		expireCmd := redis.NewBoolCmd(ctx)
		expireCmd.SetVal(true)
		mockClient.On("Expire", ctx, mock.AnythingOfType("string"), time.Minute).Return(expireCmd).Once()

		allowed, err := limiter.IsAllowed(ctx, "user123", "192.168.1.1", "/api/movies")

		assert.NoError(t, err)
		assert.True(t, allowed)
		mockClient.AssertExpectations(t)
	})

	t.Run("запрос в пределах лимита должен быть разрешен", func(t *testing.T) {
		mockClient := new(MockRedisClient)
		limiter := NewRedisRateLimiter(mockClient, 10, time.Minute)

		incrCmd := redis.NewIntCmd(ctx)
		incrCmd.SetVal(5)
		mockClient.On("Incr", ctx, mock.AnythingOfType("string")).Return(incrCmd).Once()

		allowed, err := limiter.IsAllowed(ctx, "user123", "192.168.1.1", "/api/movies")

		assert.NoError(t, err)
		assert.True(t, allowed)
		mockClient.AssertExpectations(t)
	})

	t.Run("запрос превышающий лимит должен быть отклонен", func(t *testing.T) {
		mockClient := new(MockRedisClient)
		limiter := NewRedisRateLimiter(mockClient, 10, time.Minute)

		incrCmd := redis.NewIntCmd(ctx)
		incrCmd.SetVal(11)
		mockClient.On("Incr", ctx, mock.AnythingOfType("string")).Return(incrCmd).Once()

		allowed, err := limiter.IsAllowed(ctx, "user123", "192.168.1.1", "/api/movies")

		assert.NoError(t, err)
		assert.False(t, allowed)
		mockClient.AssertExpectations(t)
	})

	t.Run("запрос на границе лимита должен быть разрешен", func(t *testing.T) {
		mockClient := new(MockRedisClient)
		limiter := NewRedisRateLimiter(mockClient, 10, time.Minute)

		incrCmd := redis.NewIntCmd(ctx)
		incrCmd.SetVal(10)
		mockClient.On("Incr", ctx, mock.AnythingOfType("string")).Return(incrCmd).Once()

		allowed, err := limiter.IsAllowed(ctx, "user123", "192.168.1.1", "/api/movies")

		assert.NoError(t, err)
		assert.True(t, allowed)
		mockClient.AssertExpectations(t)
	})
}

// TestRedisRateLimiter_GetCurrentCount проверяет получение текущего счетчика
func TestRedisRateLimiter_GetCurrentCount(t *testing.T) {
	ctx := context.Background()

	t.Run("должен вернуть текущий счетчик", func(t *testing.T) {
		mockClient := new(MockRedisClient)
		limiter := NewRedisRateLimiter(mockClient, 10, time.Minute)

		getCmd := redis.NewStringCmd(ctx)
		getCmd.SetVal("5")
		mockClient.On("Get", ctx, mock.AnythingOfType("string")).Return(getCmd).Once()

		count, err := limiter.GetCurrentCount(ctx, "user123", "192.168.1.1", "/api/movies")

		assert.NoError(t, err)
		assert.Equal(t, 5, count)
		mockClient.AssertExpectations(t)
	})

	t.Run("должен вернуть 0 когда ключ не существует", func(t *testing.T) {
		mockClient := new(MockRedisClient)
		limiter := NewRedisRateLimiter(mockClient, 10, time.Minute)

		getCmd := redis.NewStringCmd(ctx)
		getCmd.SetErr(redis.Nil)
		mockClient.On("Get", ctx, mock.AnythingOfType("string")).Return(getCmd).Once()

		count, err := limiter.GetCurrentCount(ctx, "user123", "192.168.1.1", "/api/movies")

		assert.NoError(t, err)
		assert.Equal(t, 0, count)
		mockClient.AssertExpectations(t)
	})
}

// TestRedisRateLimiter_GetLimit проверяет получение лимита
func TestRedisRateLimiter_GetLimit(t *testing.T) {
	mockClient := new(MockRedisClient)
	limiter := NewRedisRateLimiter(mockClient, 100, time.Minute)

	assert.Equal(t, 100, limiter.GetLimit())
}

// TestRedisRateLimiter_GetWindow проверяет получение временного окна
func TestRedisRateLimiter_GetWindow(t *testing.T) {
	mockClient := new(MockRedisClient)
	limiter := NewRedisRateLimiter(mockClient, 10, 5*time.Minute)

	assert.Equal(t, 5*time.Minute, limiter.GetWindow())
}
