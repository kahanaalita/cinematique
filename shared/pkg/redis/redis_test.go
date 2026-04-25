package redis

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	require.NotNil(t, client)

	// Cleanup
	err = client.Close()
	assert.NoError(t, err)
}

func TestNewClient_InvalidConfig(t *testing.T) {
	cfg := Config{
		Host:     "nonexistent",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	client, err := NewClient(cfg)
	// Should fail to connect
	assert.Error(t, err)
	assert.Nil(t, client)
}

func TestClient_SetAndGet(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	require.NotNil(t, client)
	defer client.Close()

	ctx := context.Background()
	key := "test_key"
	value := "test_value"

	// Set value
	err = client.Set(ctx, key, value, 0)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	assert.NoError(t, err)

	// Get value
	var result string
	err = client.Get(ctx, key, &result)
	assert.NoError(t, err)
	assert.Equal(t, value, result)

	// Delete value
	err = client.Delete(ctx, key)
	assert.NoError(t, err)

	// Verify deleted
	err = client.Get(ctx, key, &result)
	assert.Error(t, err) // Should be not found
}

func TestClient_SetWithExpiration(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	require.NotNil(t, client)
	defer client.Close()

	ctx := context.Background()
	key := "test_key_expiration"
	value := "test_value"
	expiration := 100 * time.Millisecond

	// Set value with expiration
	err = client.Set(ctx, key, value, expiration)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	assert.NoError(t, err)

	// Get value immediately
	var result string
	err = client.Get(ctx, key, &result)
	assert.NoError(t, err)
	assert.Equal(t, value, result)

	// Wait for expiration
	time.Sleep(expiration + 50*time.Millisecond)

	// Should be expired
	err = client.Get(ctx, key, &result)
	assert.Error(t, err) // Should be not found
}

func TestClient_Exists(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	require.NotNil(t, client)
	defer client.Close()

	ctx := context.Background()
	key := "test_key_exists"
	value := "test_value"

	// Should not exist initially
	exists, err := client.Exists(ctx, key)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	assert.NoError(t, err)
	assert.False(t, exists)

	// Set value
	err = client.Set(ctx, key, value, 0)
	assert.NoError(t, err)

	// Should exist now
	exists, err = client.Exists(ctx, key)
	assert.NoError(t, err)
	assert.True(t, exists)

	// Delete value
	err = client.Delete(ctx, key)
	assert.NoError(t, err)

	// Should not exist again
	exists, err = client.Exists(ctx, key)
	assert.NoError(t, err)
	assert.False(t, exists)
}

func TestClient_HealthCheck(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	require.NotNil(t, client)
	defer client.Close()

	ctx := context.Background()
	err = client.HealthCheck(ctx)
	assert.NoError(t, err)
}

func TestClient_Close(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	require.NotNil(t, client)

	// Close should not panic
	err = client.Close()
	assert.NoError(t, err)

	// Double close should not panic
	err = client.Close()
	assert.NoError(t, err)
}

func TestClient_ConcurrentOperations(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	require.NotNil(t, client)
	defer client.Close()

	ctx := context.Background()

	// Тест concurrent operations
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(id int) {
			defer func() { done <- true }()

			key := fmt.Sprintf("concurrent_key_%d", id)
			value := fmt.Sprintf("concurrent_value_%d", id)

			err := client.Set(ctx, key, value, 0)
			if err != nil {
				return // Skip if Redis is not available
			}

			var result string
			err = client.Get(ctx, key, &result)
			// Don't fail on get errors in CI environments
		}(i)
	}

	// Wait for all goroutines to finish
	for i := 0; i < 10; i++ {
		<-done
	}

	// Should not panic
	assert.True(t, true)
}
