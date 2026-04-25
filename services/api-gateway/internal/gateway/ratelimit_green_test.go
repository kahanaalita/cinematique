package gateway

import (
	"context"
	"testing"
	"time"
)

func TestRateLimiting_GreenPhase(t *testing.T) {
	t.Run("Green_Phase_-_Token_Bucket_Basic_Configuration", func(t *testing.T) {
		// Green Phase: Test token bucket rate limiter configuration
		limiter := NewTokenBucketRateLimiter()

		config := &RateLimitConfig{
			Rate:    100,
			Burst:   200,
			KeyType: "IP",
			Window:  time.Second,
		}

		err := limiter.Configure(context.Background(), config)

		// Should succeed with working implementation
		if err != nil {
			t.Errorf("Expected successful rate limiter configuration, got error: %v", err)
		}

		t.Log("✅ Green Phase: Token bucket configuration works")
	})

	t.Run("Green_Phase_-_Token_Bucket_IP_Based_Limiting", func(t *testing.T) {
		// Green Phase: Test IP-based rate limiting with token bucket
		limiter := NewTokenBucketRateLimiter()

		config := &RateLimitConfig{
			Rate:    10, // 10 requests per second
			Burst:   5,  // Burst of 5
			KeyType: "IP",
			Window:  time.Second,
		}

		err := limiter.Configure(context.Background(), config)
		if err != nil {
			t.Errorf("Expected successful configuration, got error: %v", err)
		}

		request := &RateLimitRequest{
			Key:    "192.168.1.100",
			Weight: 1,
			Headers: map[string]string{
				"X-Forwarded-For": "192.168.1.100",
			},
		}

		// First few requests should be allowed (burst capacity)
		for i := 0; i < 5; i++ {
			allowed, err := limiter.Allow(context.Background(), request)
			if err != nil {
				t.Errorf("Expected no error for request %d, got: %v", i, err)
			}
			if !allowed {
				t.Errorf("Expected request %d to be allowed (burst)", i)
			}
		}

		// Next request should be denied (bucket empty)
		allowed, err := limiter.Allow(context.Background(), request)
		if err != nil {
			t.Errorf("Expected no error for request 5, got: %v", err)
		}
		if allowed {
			t.Error("Expected request 5 to be denied (bucket empty)")
		}

		t.Log("✅ Green Phase: IP-based token bucket limiting works")
	})

	t.Run("Green_Phase_-_Token_Bucket_User_Based_Limiting", func(t *testing.T) {
		// Green Phase: Test user-based rate limiting with token bucket
		limiter := NewTokenBucketRateLimiter()

		config := &RateLimitConfig{
			Rate:    5, // 5 requests per second
			Burst:   3, // Burst of 3
			KeyType: "User",
			Window:  time.Second,
		}

		err := limiter.Configure(context.Background(), config)
		if err != nil {
			t.Errorf("Expected successful configuration, got error: %v", err)
		}

		request := &RateLimitRequest{
			Key:    "user-12345",
			Weight: 1,
			Headers: map[string]string{
				"X-User-ID": "user-12345",
			},
		}

		// First few requests should be allowed
		for i := 0; i < 3; i++ {
			allowed, err := limiter.Allow(context.Background(), request)
			if err != nil {
				t.Errorf("Expected no error for request %d, got: %v", i, err)
			}
			if !allowed {
				t.Errorf("Expected request %d to be allowed", i)
			}
		}

		// Next request should be denied
		allowed, err := limiter.Allow(context.Background(), request)
		if err != nil {
			t.Errorf("Expected no error for request 3, got: %v", err)
		}
		if allowed {
			t.Error("Expected request 3 to be denied")
		}

		t.Log("✅ Green Phase: User-based token bucket limiting works")
	})

	t.Run("Green_Phase_-_Token_Bucket_Header_Based_Limiting", func(t *testing.T) {
		// Green Phase: Test header-based rate limiting with token bucket
		limiter := NewTokenBucketRateLimiter()

		config := &RateLimitConfig{
			Rate:    8, // 8 requests per second
			Burst:   4, // Burst of 4
			KeyType: "Header",
			KeyName: "X-API-Key",
			Window:  time.Second,
		}

		err := limiter.Configure(context.Background(), config)
		if err != nil {
			t.Errorf("Expected successful configuration, got error: %v", err)
		}

		request := &RateLimitRequest{
			Key:    "api-key-abc123",
			Weight: 1,
			Headers: map[string]string{
				"X-API-Key": "api-key-abc123",
			},
		}

		// First few requests should be allowed
		for i := 0; i < 4; i++ {
			allowed, err := limiter.Allow(context.Background(), request)
			if err != nil {
				t.Errorf("Expected no error for request %d, got: %v", i, err)
			}
			if !allowed {
				t.Errorf("Expected request %d to be allowed", i)
			}
		}

		// Next request should be denied
		allowed, err := limiter.Allow(context.Background(), request)
		if err != nil {
			t.Errorf("Expected no error for request 4, got: %v", err)
		}
		if allowed {
			t.Error("Expected request 4 to be denied")
		}

		t.Log("✅ Green Phase: Header-based token bucket limiting works")
	})

	t.Run("Green_Phase_-_Token_Bucket_Different_Weights", func(t *testing.T) {
		// Green Phase: Test token bucket with different weights
		limiter := NewTokenBucketRateLimiter()

		config := &RateLimitConfig{
			Rate:    10, // 10 requests per second
			Burst:   10, // Burst of 10
			KeyType: "IP",
			Window:  time.Second,
		}

		err := limiter.Configure(context.Background(), config)
		if err != nil {
			t.Errorf("Expected successful configuration, got error: %v", err)
		}

		// Light request (weight 1)
		lightRequest := &RateLimitRequest{
			Key:     "192.168.1.100",
			Weight:  1,
			Headers: map[string]string{},
		}

		allowed, err := limiter.Allow(context.Background(), lightRequest)
		if err != nil {
			t.Errorf("Expected no error for light request, got: %v", err)
		}
		if !allowed {
			t.Error("Expected light request to be allowed")
		}

		// Heavy request (weight 5)
		heavyRequest := &RateLimitRequest{
			Key:     "192.168.1.100",
			Weight:  5,
			Headers: map[string]string{},
		}

		allowed, err = limiter.Allow(context.Background(), heavyRequest)
		if err != nil {
			t.Errorf("Expected no error for heavy request, got: %v", err)
		}
		if !allowed {
			t.Error("Expected heavy request to be allowed")
		}

		// Another heavy request should be denied (not enough tokens)
		allowed, err = limiter.Allow(context.Background(), heavyRequest)
		if err != nil {
			t.Errorf("Expected no error for second heavy request, got: %v", err)
		}
		if allowed {
			t.Error("Expected second heavy request to be denied")
		}

		t.Log("✅ Green Phase: Token bucket weight handling works")
	})

	t.Run("Green_Phase_-_Sliding_Window_Basic_Configuration", func(t *testing.T) {
		// Green Phase: Test sliding window rate limiter configuration
		limiter := NewSlidingWindowRateLimiter()

		config := &RateLimitConfig{
			Rate:    100,
			Burst:   200,
			KeyType: "IP",
			Window:  time.Second,
		}

		err := limiter.Configure(context.Background(), config)

		// Should succeed with working implementation
		if err != nil {
			t.Errorf("Expected successful sliding window configuration, got error: %v", err)
		}

		t.Log("✅ Green Phase: Sliding window configuration works")
	})

	t.Run("Green_Phase_-_Sliding_Window_IP_Based_Limiting", func(t *testing.T) {
		// Green Phase: Test IP-based rate limiting with sliding window
		limiter := NewSlidingWindowRateLimiter()

		config := &RateLimitConfig{
			Rate:    5, // 5 requests per second
			Burst:   5, // Not used in sliding window
			KeyType: "IP",
			Window:  time.Second,
		}

		err := limiter.Configure(context.Background(), config)
		if err != nil {
			t.Errorf("Expected successful configuration, got error: %v", err)
		}

		request := &RateLimitRequest{
			Key:    "192.168.1.200",
			Weight: 1,
			Headers: map[string]string{
				"X-Forwarded-For": "192.168.1.200",
			},
		}

		// First 5 requests should be allowed
		for i := 0; i < 5; i++ {
			allowed, err := limiter.Allow(context.Background(), request)
			if err != nil {
				t.Errorf("Expected no error for request %d, got: %v", i, err)
			}
			if !allowed {
				t.Errorf("Expected request %d to be allowed", i)
			}
		}

		// 6th request should be denied
		allowed, err := limiter.Allow(context.Background(), request)
		if err != nil {
			t.Errorf("Expected no error for request 5, got: %v", err)
		}
		if allowed {
			t.Error("Expected request 5 to be denied")
		}

		t.Log("✅ Green Phase: IP-based sliding window limiting works")
	})

	t.Run("Green_Phase_-_Rate_Limiter_Metrics", func(t *testing.T) {
		// Green Phase: Test rate limiter metrics
		limiter := NewTokenBucketRateLimiter()

		config := &RateLimitConfig{
			Rate:    10,
			Burst:   5,
			KeyType: "IP",
			Window:  time.Second,
		}

		err := limiter.Configure(context.Background(), config)
		if err != nil {
			t.Errorf("Expected successful configuration, got error: %v", err)
		}

		request := &RateLimitRequest{
			Key:     "192.168.1.100",
			Weight:  1,
			Headers: map[string]string{},
		}

		// Make some requests
		for i := 0; i < 3; i++ {
			_, err := limiter.Allow(context.Background(), request)
			if err != nil {
				t.Errorf("Expected no error for request %d, got: %v", i, err)
			}
		}

		// Get metrics
		metrics, err := limiter.GetMetrics(context.Background())
		if err != nil {
			t.Errorf("Expected no error getting metrics, got: %v", err)
		}

		if metrics == nil {
			t.Error("Expected metrics, got nil")
		}

		if metrics.TotalRequests != 3 {
			t.Errorf("Expected 3 total requests, got %d", metrics.TotalRequests)
		}

		if metrics.AllowedRequests != 3 {
			t.Errorf("Expected 3 allowed requests, got %d", metrics.AllowedRequests)
		}

		if metrics.ActiveKeys != 1 {
			t.Errorf("Expected 1 active key, got %d", metrics.ActiveKeys)
		}

		t.Log("✅ Green Phase: Rate limiter metrics work")
	})

	t.Run("Green_Phase_-_Rate_Limiter_Reset", func(t *testing.T) {
		// Green Phase: Test rate limiter reset
		limiter := NewTokenBucketRateLimiter()

		config := &RateLimitConfig{
			Rate:    3, // Low rate for testing
			Burst:   2, // Small burst
			KeyType: "IP",
			Window:  time.Second,
		}

		err := limiter.Configure(context.Background(), config)
		if err != nil {
			t.Errorf("Expected successful configuration, got error: %v", err)
		}

		request := &RateLimitRequest{
			Key:     "192.168.1.100",
			Weight:  1,
			Headers: map[string]string{},
		}

		// Exhaust the bucket
		for i := 0; i < 2; i++ {
			_, err := limiter.Allow(context.Background(), request)
			if err != nil {
				t.Errorf("Expected no error for request %d, got: %v", i, err)
			}
		}

		// Next request should be denied
		allowed, err := limiter.Allow(context.Background(), request)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if allowed {
			t.Error("Expected request to be denied")
		}

		// Reset the bucket
		err = limiter.Reset(context.Background(), "192.168.1.100")
		if err != nil {
			t.Errorf("Expected no error resetting, got: %v", err)
		}

		// Request should now be allowed
		allowed, err = limiter.Allow(context.Background(), request)
		if err != nil {
			t.Errorf("Expected no error after reset, got: %v", err)
		}
		if !allowed {
			t.Error("Expected request to be allowed after reset")
		}

		t.Log("✅ Green Phase: Rate limiter reset works")
	})

	t.Run("Green_Phase_-_Rate_Limiter_Health_Check", func(t *testing.T) {
		// Green Phase: Test rate limiter health check
		limiter := NewTokenBucketRateLimiter()

		config := &RateLimitConfig{
			Rate:    10,
			Burst:   5,
			KeyType: "IP",
			Window:  time.Second,
		}

		err := limiter.Configure(context.Background(), config)
		if err != nil {
			t.Errorf("Expected successful configuration, got error: %v", err)
		}

		// Health check should pass
		err = limiter.HealthCheck(context.Background())
		if err != nil {
			t.Errorf("Expected successful health check, got: %v", err)
		}

		t.Log("✅ Green Phase: Rate limiter health check works")
	})
}

func TestRateLimitManager_GreenPhase(t *testing.T) {
	t.Run("Green_Phase_-_Rate_Limit_Manager_Integration", func(t *testing.T) {
		// Green Phase: Test rate limit manager integration
		limiter := NewTokenBucketRateLimiter()

		config := &RateLimitConfig{
			Rate:      10,
			Burst:     5,
			KeyType:   "IP",
			Window:    time.Second,
			Whitelist: []string{"127.0.0.1"},
			Blacklist: []string{"192.168.1.999"},
		}

		err := limiter.Configure(context.Background(), config)
		if err != nil {
			t.Errorf("Expected successful configuration, got error: %v", err)
		}

		manager := NewRateLimitManager(limiter, config)

		// Тест whitelisted IP
		whitelistedRequest := &RateLimitRequest{
			Key:    "127.0.0.1",
			Weight: 1,
			Headers: map[string]string{
				"X-Forwarded-For": "127.0.0.1",
			},
		}

		response, err := manager.Allow(context.Background(), whitelistedRequest)
		if err != nil {
			t.Errorf("Expected no error for whitelisted request, got: %v", err)
		}
		if !response.Allowed {
			t.Error("Expected whitelisted request to be allowed")
		}
		if response.Remaining != -1 {
			t.Errorf("Expected unlimited remaining for whitelisted, got %d", response.Remaining)
		}

		// Тест blacklisted IP
		blacklistedRequest := &RateLimitRequest{
			Key:    "192.168.1.999",
			Weight: 1,
			Headers: map[string]string{
				"X-Forwarded-For": "192.168.1.999",
			},
		}

		response, err = manager.Allow(context.Background(), blacklistedRequest)
		if err != nil {
			t.Errorf("Expected no error for blacklisted request, got: %v", err)
		}
		if response.Allowed {
			t.Error("Expected blacklisted request to be denied")
		}
		if response.RetryAfter == 0 {
			t.Error("Expected retry after for blacklisted request")
		}

		// Тест normal IP
		normalRequest := &RateLimitRequest{
			Key:    "192.168.1.100",
			Weight: 1,
			Headers: map[string]string{
				"X-Forwarded-For": "192.168.1.100",
			},
		}

		response, err = manager.Allow(context.Background(), normalRequest)
		if err != nil {
			t.Errorf("Expected no error for normal request, got: %v", err)
		}
		if !response.Allowed {
			t.Error("Expected normal request to be allowed initially")
		}

		t.Log("✅ Green Phase: Rate limit manager integration works")
	})
}
