package ratelimit

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RedisClient интерфейс для работы с Redis
type RedisClient interface {
	Incr(ctx context.Context, key string) *redis.IntCmd
	Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd
	Get(ctx context.Context, key string) *redis.StringCmd
	Close() error
}

// RateLimiter интерфейс для rate limiting
type RateLimiter interface {
	IsAllowed(ctx context.Context, userID, ip, endpoint string) (bool, error)
	GetCurrentCount(ctx context.Context, userID, ip, endpoint string) (int, error)
	GetLimit() int
	GetWindow() time.Duration
}

// Config конфигурация для rate limiter middleware
type Config struct {
	Enabled bool
	// Endpoints которые нужно ограничивать (если пусто - все endpoints)
	RestrictedEndpoints []string
	// Функция для извлечения user_id из контекста
	GetUserID func(c *gin.Context) string
}
