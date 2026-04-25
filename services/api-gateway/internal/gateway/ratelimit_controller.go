package gateway

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// TokenBucketRateLimiter implements token bucket algorithm for rate limiting
type TokenBucketRateLimiter struct {
	buckets map[string]*TokenBucket
	mu      sync.RWMutex
	config  *RateLimitConfig
	metrics *RateLimitMetrics
}

// TokenBucket represents a token bucket for rate limiting
type TokenBucket struct {
	capacity   int64
	tokens     int64
	refillRate int64
	lastRefill time.Time
	mu         sync.Mutex
}

// NewTokenBucketRateLimiter creates a new token bucket rate limiter
func NewTokenBucketRateLimiter() *TokenBucketRateLimiter {
	return &TokenBucketRateLimiter{
		buckets: make(map[string]*TokenBucket),
		metrics: &RateLimitMetrics{
			LastReset: time.Now(),
		},
	}
}

// Configure configures the rate limiter
func (r *TokenBucketRateLimiter) Configure(ctx context.Context, config *RateLimitConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.config = config
	log.Printf("🚦 Rate limiter configured: rate=%d, burst=%d, keyType=%s",
		config.Rate, config.Burst, config.KeyType)

	return nil
}

// Allow checks if a request is allowed
func (r *TokenBucketRateLimiter) Allow(ctx context.Context, request *RateLimitRequest) (bool, error) {
	if r.config == nil {
		return false, fmt.Errorf("rate limiter not configured")
	}

	key := r.extractKey(request)
	if key == "" {
		return false, fmt.Errorf("cannot extract rate limit key from request")
	}

	// Get or create bucket
	bucket := r.getOrCreateBucket(key)

	// Check if request is allowed
	allowed := bucket.consume(request.Weight)

	// Update metrics
	r.updateMetrics(allowed, request.Weight)

	if allowed {
		log.Printf("✅ Request allowed for key: %s (tokens: %d)", key, bucket.tokens)
	} else {
		log.Printf("🚫 Request denied for key: %s (tokens: %d)", key, bucket.tokens)
	}

	return allowed, nil
}

// GetMetrics returns rate limiting metrics
func (r *TokenBucketRateLimiter) GetMetrics(ctx context.Context) (*RateLimitMetrics, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Count active buckets
	activeKeys := int64(len(r.buckets))

	return &RateLimitMetrics{
		TotalRequests:   r.metrics.TotalRequests,
		AllowedRequests: r.metrics.AllowedRequests,
		DeniedRequests:  r.metrics.DeniedRequests,
		ActiveKeys:      activeKeys,
		TotalWeight:     r.metrics.TotalWeight,
		AverageLatency:  r.metrics.AverageLatency,
		LastReset:       r.metrics.LastReset,
	}, nil
}

// Reset resets rate limiting for a specific key
func (r *TokenBucketRateLimiter) Reset(ctx context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if bucket, exists := r.buckets[key]; exists {
		bucket.mu.Lock()
		bucket.tokens = bucket.capacity
		bucket.lastRefill = time.Now()
		bucket.mu.Unlock()

		log.Printf("🔄 Rate limit reset for key: %s", key)
	}

	return nil
}

// ResetAll resets all rate limiting counters
func (r *TokenBucketRateLimiter) ResetAll(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Clear all buckets
	r.buckets = make(map[string]*TokenBucket)

	// Reset metrics
	r.metrics = &RateLimitMetrics{
		LastReset: time.Now(),
	}

	log.Println("🔄 All rate limits reset")
	return nil
}

// HealthCheck performs health check on rate limiter
func (r *TokenBucketRateLimiter) HealthCheck(ctx context.Context) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.config == nil {
		return fmt.Errorf("rate limiter not configured")
	}

	// Check if we can create a test bucket
	testBucket := &TokenBucket{
		capacity:   int64(r.config.Burst),
		tokens:     int64(r.config.Burst),
		refillRate: int64(r.config.Rate),
		lastRefill: time.Now(),
	}

	// Тест token consumption
	if !testBucket.consume(1) {
		return fmt.Errorf("token bucket test failed")
	}

	log.Println("💚 Rate limiter health check passed")
	return nil
}

// Helper methods

func (r *TokenBucketRateLimiter) extractKey(request *RateLimitRequest) string {
	switch r.config.KeyType {
	case "IP":
		// Try X-Forwarded-For first, then use request key
		if xff := request.Headers["X-Forwarded-For"]; xff != "" {
			return xff
		}
		return request.Key
	case "User":
		// Try X-User-ID first, then use request key
		if userID := request.Headers["X-User-ID"]; userID != "" {
			return userID
		}
		return request.Key
	case "Header":
		// Use specified header
		if r.config.KeyName != "" {
			if headerValue := request.Headers[r.config.KeyName]; headerValue != "" {
				return headerValue
			}
		}
		return request.Key
	default:
		return request.Key
	}
}

func (r *TokenBucketRateLimiter) getOrCreateBucket(key string) *TokenBucket {
	r.mu.Lock()
	defer r.mu.Unlock()

	bucket, exists := r.buckets[key]
	if !exists {
		bucket = &TokenBucket{
			capacity:   int64(r.config.Burst),
			tokens:     int64(r.config.Burst),
			refillRate: int64(r.config.Rate),
			lastRefill: time.Now(),
		}
		r.buckets[key] = bucket
	}

	return bucket
}

func (r *TokenBucketRateLimiter) updateMetrics(allowed bool, weight int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.metrics.TotalRequests++
	r.metrics.TotalWeight += int64(weight)

	if allowed {
		r.metrics.AllowedRequests++
	} else {
		r.metrics.DeniedRequests++
	}
}

// TokenBucket methods

func (tb *TokenBucket) consume(tokens int) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	// Refill tokens based on time elapsed
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill)
	tokensToAdd := int64(elapsed.Seconds()) * tb.refillRate

	if tokensToAdd > 0 {
		tb.tokens = min(tb.capacity, tb.tokens+tokensToAdd)
		tb.lastRefill = now
	}

	// Check if we have enough tokens
	if tb.tokens >= int64(tokens) {
		tb.tokens -= int64(tokens)
		return true
	}

	return false
}

func min(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// SlidingWindowRateLimiter implements sliding window algorithm for rate limiting
type SlidingWindowRateLimiter struct {
	windows map[string]*SlidingWindow
	mu      sync.RWMutex
	config  *RateLimitConfig
	metrics *RateLimitMetrics
}

// SlidingWindow represents a sliding window for rate limiting
type SlidingWindow struct {
	windowSize time.Duration
	maxCount   int64
	requests   []time.Time
	mu         sync.Mutex
}

// NewSlidingWindowRateLimiter creates a new sliding window rate limiter
func NewSlidingWindowRateLimiter() *SlidingWindowRateLimiter {
	return &SlidingWindowRateLimiter{
		windows: make(map[string]*SlidingWindow),
		metrics: &RateLimitMetrics{
			LastReset: time.Now(),
		},
	}
}

// Configure configures the sliding window rate limiter
func (r *SlidingWindowRateLimiter) Configure(ctx context.Context, config *RateLimitConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.config = config
	log.Printf("🪟 Sliding window rate limiter configured: rate=%d, window=%v",
		config.Rate, config.Window)

	return nil
}

// Allow checks if a request is allowed
func (r *SlidingWindowRateLimiter) Allow(ctx context.Context, request *RateLimitRequest) (bool, error) {
	if r.config == nil {
		return false, fmt.Errorf("rate limiter not configured")
	}

	key := r.extractKey(request)
	if key == "" {
		return false, fmt.Errorf("cannot extract rate limit key from request")
	}

	// Get or create window
	window := r.getOrCreateWindow(key)

	// Check if request is allowed
	allowed := window.allow()

	// Update metrics
	r.updateMetrics(allowed, request.Weight)

	if allowed {
		log.Printf("✅ Request allowed for key: %s (window count: %d)", key, len(window.requests))
	} else {
		log.Printf("🚫 Request denied for key: %s (window count: %d)", key, len(window.requests))
	}

	return allowed, nil
}

// GetMetrics returns rate limiting metrics
func (r *SlidingWindowRateLimiter) GetMetrics(ctx context.Context) (*RateLimitMetrics, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Count active windows
	activeKeys := int64(len(r.windows))

	return &RateLimitMetrics{
		TotalRequests:   r.metrics.TotalRequests,
		AllowedRequests: r.metrics.AllowedRequests,
		DeniedRequests:  r.metrics.DeniedRequests,
		ActiveKeys:      activeKeys,
		TotalWeight:     r.metrics.TotalWeight,
		AverageLatency:  r.metrics.AverageLatency,
		LastReset:       r.metrics.LastReset,
	}, nil
}

// Reset resets rate limiting for a specific key
func (r *SlidingWindowRateLimiter) Reset(ctx context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if window, exists := r.windows[key]; exists {
		window.mu.Lock()
		window.requests = []time.Time{}
		window.mu.Unlock()

		log.Printf("🔄 Sliding window reset for key: %s", key)
	}

	return nil
}

// ResetAll resets all rate limiting counters
func (r *SlidingWindowRateLimiter) ResetAll(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Clear all windows
	r.windows = make(map[string]*SlidingWindow)

	// Reset metrics
	r.metrics = &RateLimitMetrics{
		LastReset: time.Now(),
	}

	log.Println("🔄 All sliding windows reset")
	return nil
}

// HealthCheck performs health check on sliding window rate limiter
func (r *SlidingWindowRateLimiter) HealthCheck(ctx context.Context) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.config == nil {
		return fmt.Errorf("rate limiter not configured")
	}

	// Тест window creation and cleanup
	testWindow := &SlidingWindow{
		windowSize: r.config.Window,
		maxCount:   int64(r.config.Rate),
		requests:   []time.Time{},
	}

	// Тест request allowance
	if !testWindow.allow() {
		return fmt.Errorf("sliding window test failed")
	}

	log.Println("💚 Sliding window rate limiter health check passed")
	return nil
}

// Helper methods for sliding window

func (r *SlidingWindowRateLimiter) extractKey(request *RateLimitRequest) string {
	switch r.config.KeyType {
	case "IP":
		if xff := request.Headers["X-Forwarded-For"]; xff != "" {
			return xff
		}
		return request.Key
	case "User":
		if userID := request.Headers["X-User-ID"]; userID != "" {
			return userID
		}
		return request.Key
	case "Header":
		if r.config.KeyName != "" {
			if headerValue := request.Headers[r.config.KeyName]; headerValue != "" {
				return headerValue
			}
		}
		return request.Key
	default:
		return request.Key
	}
}

func (r *SlidingWindowRateLimiter) getOrCreateWindow(key string) *SlidingWindow {
	r.mu.Lock()
	defer r.mu.Unlock()

	window, exists := r.windows[key]
	if !exists {
		window = &SlidingWindow{
			windowSize: r.config.Window,
			maxCount:   int64(r.config.Rate),
			requests:   []time.Time{},
		}
		r.windows[key] = window
	}

	return window
}

func (r *SlidingWindowRateLimiter) updateMetrics(allowed bool, weight int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.metrics.TotalRequests++
	r.metrics.TotalWeight += int64(weight)

	if allowed {
		r.metrics.AllowedRequests++
	} else {
		r.metrics.DeniedRequests++
	}
}

// SlidingWindow methods

func (sw *SlidingWindow) allow() bool {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	now := time.Now()

	// Remove old requests outside the window
	cutoff := now.Add(-sw.windowSize)
	validRequests := []time.Time{}
	for _, reqTime := range sw.requests {
		if reqTime.After(cutoff) {
			validRequests = append(validRequests, reqTime)
		}
	}
	sw.requests = validRequests

	// Check if we're under the limit
	if int64(len(sw.requests)) < sw.maxCount {
		sw.requests = append(sw.requests, now)
		return true
	}

	return false
}
