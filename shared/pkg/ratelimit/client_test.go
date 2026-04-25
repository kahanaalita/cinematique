package ratelimit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestParseRedisConfig проверяет парсинг конфигурации Redis
func TestParseRedisConfig(t *testing.T) {
	t.Run("все параметры заданы", func(t *testing.T) {
		host, port, password, db, err := ParseRedisConfig("redis-host", "6380", "secret", "5")

		assert.NoError(t, err)
		assert.Equal(t, "redis-host", host)
		assert.Equal(t, "6380", port)
		assert.Equal(t, "secret", password)
		assert.Equal(t, 5, db)
	})

	t.Run("значения по умолчанию", func(t *testing.T) {
		host, port, password, db, err := ParseRedisConfig("", "", "", "")

		assert.NoError(t, err)
		assert.Equal(t, "localhost", host)
		assert.Equal(t, "6379", port)
		assert.Equal(t, "", password)
		assert.Equal(t, 0, db)
	})

	t.Run("невалидный номер БД", func(t *testing.T) {
		_, _, _, _, err := ParseRedisConfig("localhost", "6379", "", "invalid")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid Redis DB number")
	})

	t.Run("отрицательный номер БД", func(t *testing.T) {
		host, port, password, db, err := ParseRedisConfig("localhost", "6379", "", "-1")

		assert.NoError(t, err)
		assert.Equal(t, -1, db)
		assert.Equal(t, "localhost", host)
		assert.Equal(t, "6379", port)
		assert.Equal(t, "", password)
	})

	t.Run("большой номер БД", func(t *testing.T) {
		_, _, _, db, err := ParseRedisConfig("localhost", "6379", "", "15")

		assert.NoError(t, err)
		assert.Equal(t, 15, db)
	})
}

// TestNewRedisRateLimiter проверяет создание rate limiter
func TestNewRedisRateLimiter(t *testing.T) {
	mockClient := new(MockRedisClient)

	t.Run("создание с валидными параметрами", func(t *testing.T) {
		limiter := NewRedisRateLimiter(mockClient, 100, 60)

		assert.NotNil(t, limiter)
		assert.Equal(t, 100, limiter.GetLimit())
		assert.Equal(t, time.Duration(60), limiter.GetWindow())
	})

	t.Run("создание с нулевым лимитом", func(t *testing.T) {
		limiter := NewRedisRateLimiter(mockClient, 0, 60)

		assert.NotNil(t, limiter)
		assert.Equal(t, 0, limiter.GetLimit())
	})

	t.Run("создание с нулевым окном", func(t *testing.T) {
		limiter := NewRedisRateLimiter(mockClient, 100, 0)

		assert.NotNil(t, limiter)
		assert.Equal(t, time.Duration(0), limiter.GetWindow())
	})
}
