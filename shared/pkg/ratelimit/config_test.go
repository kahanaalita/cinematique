package ratelimit

import (
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestConfig проверяет структуру конфигурации
func TestConfig(t *testing.T) {
	t.Run("создание конфигурации с включенным rate limiting", func(t *testing.T) {
		config := Config{
			Enabled:             true,
			RestrictedEndpoints: []string{"/api/v1"},
			GetUserID: func(c *gin.Context) string {
				return "test-user"
			},
		}

		assert.True(t, config.Enabled)
		assert.Len(t, config.RestrictedEndpoints, 1)
		assert.NotNil(t, config.GetUserID)
	})

	t.Run("создание конфигурации с отключенным rate limiting", func(t *testing.T) {
		config := Config{
			Enabled: false,
		}

		assert.False(t, config.Enabled)
		assert.Nil(t, config.RestrictedEndpoints)
		assert.Nil(t, config.GetUserID)
	})

	t.Run("конфигурация с множественными endpoints", func(t *testing.T) {
		endpoints := []string{"/api/v1/movies", "/api/v1/actors", "/api/v1/users"}
		config := Config{
			Enabled:             true,
			RestrictedEndpoints: endpoints,
		}

		assert.Len(t, config.RestrictedEndpoints, 3)
		assert.Equal(t, endpoints, config.RestrictedEndpoints)
	})
}

// TestRedisRateLimiterConfig проверяет конфигурацию Redis rate limiter
func TestRedisRateLimiterConfig(t *testing.T) {
	t.Run("стандартная конфигурация", func(t *testing.T) {
		mockClient := new(MockRedisClient)
		limiter := NewRedisRateLimiter(mockClient, 100, time.Minute)

		assert.Equal(t, 100, limiter.GetLimit())
		assert.Equal(t, time.Minute, limiter.GetWindow())
	})

	t.Run("конфигурация для строгого лимита", func(t *testing.T) {
		mockClient := new(MockRedisClient)
		limiter := NewRedisRateLimiter(mockClient, 10, 10*time.Second)

		assert.Equal(t, 10, limiter.GetLimit())
		assert.Equal(t, 10*time.Second, limiter.GetWindow())
	})

	t.Run("конфигурация для мягкого лимита", func(t *testing.T) {
		mockClient := new(MockRedisClient)
		limiter := NewRedisRateLimiter(mockClient, 1000, time.Hour)

		assert.Equal(t, 1000, limiter.GetLimit())
		assert.Equal(t, time.Hour, limiter.GetWindow())
	})
}
