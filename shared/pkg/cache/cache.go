package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/logger"
)

// Cache - обертка над Redis клиентом
type Cache struct {
	client *redis.Client
}

// NewCache создает новый кэш-клиент Redis
func NewCache(cfg config.RedisConfig) (*Cache, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// Тест соединения
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("не удалось подключиться к Redis: %w", err)
	}

	logger.GetLogger().Info("Successfully connected to Redis",
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
		zap.Int("db", cfg.DB),
	)

	return &Cache{client: rdb}, nil
}

// Close закрывает Redis соединение
func (c *Cache) Close() error {
	if c.client != nil {
		err := c.client.Close()
		if err == nil {
			logger.GetLogger().Info("Redis connection closed")
		}
		return err
	}
	return nil
}

// Set сохраняет пару ключ-значение с временем истечения
func (c *Cache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	start := time.Now()
	defer func() {
		logger.LogCacheOperation("set", key, true)
		logger.LogDatabaseQuery("SET "+key, time.Since(start).Seconds()*1000, nil)
	}()

	err := c.client.Set(ctx, key, value, expiration).Err()
	if err != nil {
		logger.LogCacheOperation("set", key, false)
		return fmt.Errorf("failed to set cache key %s: %w", key, err)
	}

	return nil
}

// Get получает значение по ключу
func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	start := time.Now()
	defer func() {
		hit := true
		logger.LogCacheOperation("get", key, hit)
		logger.LogDatabaseQuery("GET "+key, time.Since(start).Seconds()*1000, nil)
	}()

	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			logger.LogCacheOperation("get", key, false)
			return "", ErrNotFound
		}
		logger.LogCacheOperation("get", key, false)
		return "", fmt.Errorf("failed to get cache key %s: %w", key, err)
	}

	return val, nil
}

// Delete удаляет ключ
func (c *Cache) Delete(ctx context.Context, key string) error {
	start := time.Now()
	defer func() {
		logger.LogCacheOperation("delete", key, true)
		logger.LogDatabaseQuery("DEL "+key, time.Since(start).Seconds()*1000, nil)
	}()

	err := c.client.Del(ctx, key).Err()
	if err != nil {
		logger.LogCacheOperation("delete", key, false)
		return fmt.Errorf("failed to delete cache key %s: %w", key, err)
	}

	return nil
}

// Существует проверяет существование ключа
func (c *Cache) Exists(ctx context.Context, key string) (bool, error) {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("EXISTS "+key, time.Since(start).Seconds()*1000, nil)
	}()

	result, err := c.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check existence of cache key %s: %w", key, err)
	}

	return result > 0, nil
}

// SetJSON сохраняет структуру в формате JSON
func (c *Cache) SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value for cache key %s: %w", key, err)
	}

	return c.Set(ctx, key, data, expiration)
}

// GetJSON получает и преобразует JSON значение
func (c *Cache) GetJSON(ctx context.Context, key string, dest interface{}) error {
	val, err := c.Get(ctx, key)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(val), dest); err != nil {
		return fmt.Errorf("failed to unmarshal value for cache key %s: %w", key, err)
	}

	return nil
}

// SetMultiple сохраняет несколько пар ключ-значение
func (c *Cache) SetMultiple(ctx context.Context, pairs map[string]interface{}, expiration time.Duration) error {
	if len(pairs) == 0 {
		return nil
	}

	pipe := c.client.Pipeline()
	for key, value := range pairs {
		pipe.Set(ctx, key, value, expiration)
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to set multiple cache keys: %w", err)
	}

	for key := range pairs {
		logger.LogCacheOperation("set", key, true)
	}

	return nil
}

// GetMultiple получает несколько значений
func (c *Cache) GetMultiple(ctx context.Context, keys []string) (map[string]string, error) {
	if len(keys) == 0 {
		return make(map[string]string), nil
	}

	pipe := c.client.Pipeline()
	cmds := make([]*redis.StringCmd, len(keys))
	for i, key := range keys {
		cmds[i] = pipe.Get(ctx, key)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("failed to get multiple cache keys: %w", err)
	}

	result := make(map[string]string)
	for i, key := range keys {
		val, err := cmds[i].Result()
		if err == nil {
			result[key] = val
			logger.LogCacheOperation("get", key, true)
		} else if err != redis.Nil {
			logger.LogCacheOperation("get", key, false)
		}
	}

	return result, nil
}

// Increment увеличивает числовое значение на 1
func (c *Cache) Increment(ctx context.Context, key string) (int64, error) {
	start := time.Now()
	defer func() {
		logger.LogCacheOperation("increment", key, true)
		logger.LogDatabaseQuery("INCR "+key, time.Since(start).Seconds()*1000, nil)
	}()

	result, err := c.client.Incr(ctx, key).Result()
	if err != nil {
		logger.LogCacheOperation("increment", key, false)
		return 0, fmt.Errorf("failed to increment cache key %s: %w", key, err)
	}

	return result, nil
}

// IncrementBy увеличивает числовое значение на указанную величину
func (c *Cache) IncrementBy(ctx context.Context, key string, value int64) (int64, error) {
	start := time.Now()
	defer func() {
		logger.LogCacheOperation("increment", key, true)
		logger.LogDatabaseQuery("INCRBY "+key, time.Since(start).Seconds()*1000, nil)
	}()

	result, err := c.client.IncrBy(ctx, key, value).Result()
	if err != nil {
		logger.LogCacheOperation("increment", key, false)
		return 0, fmt.Errorf("failed to increment cache key %s by %d: %w", key, value, err)
	}

	return result, nil
}

// SetWithTTL устанавливает ключ с временем жизни в секундах
func (c *Cache) SetWithTTL(ctx context.Context, key string, value interface{}, ttlSeconds int) error {
	expiration := time.Duration(ttlSeconds) * time.Second
	return c.Set(ctx, key, value, expiration)
}

// GetTTL возвращает оставшееся время жизни ключа
func (c *Cache) GetTTL(ctx context.Context, key string) (time.Duration, error) {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("TTL "+key, time.Since(start).Seconds()*1000, nil)
	}()

	ttl, err := c.client.TTL(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get TTL for cache key %s: %w", key, err)
	}

	return ttl, nil
}

// HealthCheck проверяет подключение к Redis
func (c *Cache) HealthCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return c.client.Ping(ctx).Err()
}

// GetStats возвращает статистику клиента Redis
func (c *Cache) GetStats() *redis.PoolStats {
	return c.client.PoolStats()
}

// Пользовательские ошибки
var (
	ErrNotFound = fmt.Errorf("cache key not found")
)
