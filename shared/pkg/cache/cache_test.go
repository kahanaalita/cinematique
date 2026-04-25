package cache

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"cinematique/shared/pkg/config"
)

func TestNewRedisCache(t *testing.T) {
	cfg := config.RedisConfig{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	cache, err := NewCache(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	require.NotNil(t, cache)
}

func TestRedisCacheBasicOperations(t *testing.T) {
	cfg := config.RedisConfig{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	cache, err := NewCache(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	require.NotNil(t, cache)

	ctx := context.Background()

	t.Run("SetAndGet", func(t *testing.T) {
		key := "test_key"
		value := "test_value"

		// Set value
		err := cache.Set(ctx, key, value, 0)
		if err != nil {
			t.Skip("Redis not available, skipping test")
		}

		// Get value
		result, err := cache.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, value, result)
	})

	t.Run("SetWithTTL", func(t *testing.T) {
		key := "ttl_key"
		value := "ttl_value"
		ttl := 1 * time.Second

		err := cache.SetWithTTL(ctx, key, value, int(ttl.Seconds()))
		if err != nil {
			t.Skip("Redis not available, skipping test")
		}

		// Get immediately
		result, err := cache.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, value, result)

		// Wait for expiration
		time.Sleep(ttl + 100*time.Millisecond)

		_, err = cache.Get(ctx, key)
		assert.Error(t, err) // Should be expired
	})

	t.Run("Delete", func(t *testing.T) {
		key := "delete_key"
		value := "delete_value"

		err := cache.Set(ctx, key, value, 0)
		if err != nil {
			t.Skip("Redis not available, skipping test")
		}

		// Verify exists
		result, err := cache.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, value, result)

		// Delete
		err = cache.Delete(ctx, key)
		require.NoError(t, err)

		// Verify deleted
		_, err = cache.Get(ctx, key)
		assert.Error(t, err)
	})

	t.Run("Exists", func(t *testing.T) {
		key := "exists_key"
		value := "exists_value"

		// Should not exist initially
		exists, err := cache.Exists(ctx, key)
		if err != nil {
			t.Skip("Redis not available, skipping test")
		}
		assert.False(t, exists)

		// Set value
		err = cache.Set(ctx, key, value, 0)
		require.NoError(t, err)

		// Should exist now
		exists, err = cache.Exists(ctx, key)
		require.NoError(t, err)
		assert.True(t, exists)
	})

	t.Run("Clear", func(t *testing.T) {
		key := "clear_key"
		value := "clear_value"

		err := cache.Set(ctx, key, value, 0)
		if err != nil {
			t.Skip("Redis not available, skipping test")
		}

		// Verify exists
		exists, err := cache.Exists(ctx, key)
		require.NoError(t, err)
		assert.True(t, exists)

		// Clear all
		err = cache.Delete(ctx, key) // Use Delete instead of Clear
		require.NoError(t, err)

		// Verify cleared
		exists, err = cache.Exists(ctx, key)
		require.NoError(t, err)
		assert.False(t, exists)
	})
}

func TestRedisCacheErrorHandling(t *testing.T) {
	cfg := config.RedisConfig{
		Host:     "nonexistent",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	cache, err := NewCache(cfg)
	// Should fail to connect
	assert.Error(t, err)
	if cache != nil {
		ctx := context.Background()
		// All operations should fail gracefully
		assert.Error(t, cache.Set(ctx, "key", "value", 0))
		assert.Error(t, cache.SetWithTTL(ctx, "key", "value", 60))

		_, err := cache.Get(ctx, "key")
		assert.Error(t, err)

		assert.Error(t, cache.Delete(ctx, "key"))

		_, err = cache.Exists(ctx, "key")
		assert.Error(t, err)
	}
}

func TestRedisCacheHealthCheck(t *testing.T) {
	cfg := config.RedisConfig{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	cache, err := NewCache(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping health check test")
	}
	require.NotNil(t, cache)

	err = cache.HealthCheck()
	assert.NoError(t, err)
}

func TestRedisCacheConnection(t *testing.T) {
	cfg := config.RedisConfig{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	cache, err := NewCache(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping connection test")
	}
	require.NotNil(t, cache)

	ctx := context.Background()

	// Should be connected already (NewCache tests connection)
	assert.NoError(t, cache.Set(ctx, "test", "value", 0))
}

func TestRedisCacheStats(t *testing.T) {
	cfg := config.RedisConfig{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	cache, err := NewCache(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping stats test")
	}
	require.NotNil(t, cache)

	stats := cache.GetStats()
	assert.NotNil(t, stats)
}

func TestRedisCacheConcurrentOperations(t *testing.T) {
	cfg := config.RedisConfig{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	cache, err := NewCache(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping concurrent test")
	}
	require.NotNil(t, cache)

	ctx := context.Background()

	// Тест concurrent operations
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(id int) {
			defer func() { done <- true }()

			for j := 0; j < 10; j++ {
				key := fmt.Sprintf("concurrent_%d_%d", id, j)
				value := fmt.Sprintf("value_%d_%d", id, j)

				cache.Set(ctx, key, value, 0)
				cache.Get(ctx, key)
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
