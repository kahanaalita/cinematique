package gateway

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// RateLimitRequest represents a rate limiting request
type RateLimitRequest struct {
	Key     string            `json:"key"`
	Weight  int               `json:"weight"`
	Headers map[string]string `json:"headers,omitempty"`
	Path    string            `json:"path,omitempty"`
	Method  string            `json:"method,omitempty"`
}

// RateLimitResponse represents a rate limiting response
type RateLimitResponse struct {
	Allowed    bool          `json:"allowed"`
	Remaining  int64         `json:"remaining"`
	ResetTime  time.Time     `json:"resetTime"`
	RetryAfter time.Duration `json:"retryAfter,omitempty"`
	Limit      int64         `json:"limit"`
	Window     time.Duration `json:"window"`
}

// RateLimitMetrics represents rate limiting metrics
type RateLimitMetrics struct {
	TotalRequests   int64         `json:"totalRequests"`
	AllowedRequests int64         `json:"allowedRequests"`
	DeniedRequests  int64         `json:"deniedRequests"`
	ActiveKeys      int64         `json:"activeKeys"`
	TotalWeight     int64         `json:"totalWeight"`
	AverageLatency  time.Duration `json:"averageLatency"`
	LastReset       time.Time     `json:"lastReset"`
}

// RateLimitConfig represents rate limiting configuration
type RateLimitConfig struct {
	Rate      int           `json:"rate"`                // requests per second
	Burst     int           `json:"burst"`               // maximum burst size
	KeyType   string        `json:"keyType"`             // IP, User, Header
	KeyName   string        `json:"keyName,omitempty"`   // header name for Header key type
	Paths     []string      `json:"paths"`               // paths to apply rate limiting
	Methods   []string      `json:"methods"`             // HTTP methods to limit
	Whitelist []string      `json:"whitelist,omitempty"` // IPs to whitelist
	Blacklist []string      `json:"blacklist,omitempty"` // IPs to blacklist
	Window    time.Duration `json:"window"`              // time window for rate limiting
}

// RateLimiter represents the rate limiting interface
type RateLimiter interface {
	Configure(ctx context.Context, config *RateLimitConfig) error
	Allow(ctx context.Context, request *RateLimitRequest) (bool, error)
	GetMetrics(ctx context.Context) (*RateLimitMetrics, error)
	Reset(ctx context.Context, key string) error
	ResetAll(ctx context.Context) error
	HealthCheck(ctx context.Context) error
}

// RateLimitManager represents the main rate limiting manager
type RateLimitManager struct {
	limiter RateLimiter
	config  *RateLimitConfig
	metrics *RateLimitMetrics
}

// NewRateLimitManager creates a new rate limit manager
func NewRateLimitManager(limiter RateLimiter, config *RateLimitConfig) *RateLimitManager {
	return &RateLimitManager{
		limiter: limiter,
		config:  config,
		metrics: &RateLimitMetrics{
			LastReset: time.Now(),
		},
	}
}

// Allow checks if a request is allowed based on rate limiting
func (m *RateLimitManager) Allow(ctx context.Context, request *RateLimitRequest) (*RateLimitResponse, error) {
	start := time.Now()
	defer func() {
		m.updateMetrics(time.Since(start), false)
	}()

	if m.limiter == nil {
		return nil, errors.New("rate limiter not initialized")
	}

	// Check whitelist
	if m.isWhitelisted(request) {
		return &RateLimitResponse{
			Allowed:   true,
			Remaining: -1, // Unlimited
			Limit:     -1,
			Window:    0,
		}, nil
	}

	// Check blacklist
	if m.isBlacklisted(request) {
		return &RateLimitResponse{
			Allowed:    false,
			Remaining:  0,
			RetryAfter: time.Hour, // Long retry after for blacklisted
			Limit:      0,
			Window:     0,
		}, nil
	}

	// Check rate limit
	allowed, err := m.limiter.Allow(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("rate limit check failed: %w", err)
	}

	response := &RateLimitResponse{
		Allowed:   allowed,
		Remaining: m.calculateRemaining(request.Key),
		Limit:     int64(m.config.Rate),
		Window:    m.config.Window,
	}

	if !allowed {
		response.RetryAfter = m.calculateRetryAfter(request.Key)
	}

	// Update metrics
	m.updateMetrics(time.Since(start), allowed)

	return response, nil
}

// GetMetrics returns rate limiting metrics
func (m *RateLimitManager) GetMetrics(ctx context.Context) (*RateLimitMetrics, error) {
	if m.limiter == nil {
		return nil, errors.New("rate limiter not initialized")
	}

	// Get limiter metrics
	limiterMetrics, err := m.limiter.GetMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get limiter metrics: %w", err)
	}

	// Combine with manager metrics
	combinedMetrics := &RateLimitMetrics{
		TotalRequests:   m.metrics.TotalRequests,
		AllowedRequests: m.metrics.AllowedRequests,
		DeniedRequests:  m.metrics.DeniedRequests,
		ActiveKeys:      limiterMetrics.ActiveKeys,
		TotalWeight:     limiterMetrics.TotalWeight,
		AverageLatency:  limiterMetrics.AverageLatency,
		LastReset:       m.metrics.LastReset,
	}

	return combinedMetrics, nil
}

// Reset resets rate limiting for a specific key
func (m *RateLimitManager) Reset(ctx context.Context, key string) error {
	if m.limiter == nil {
		return errors.New("rate limiter not initialized")
	}

	return m.limiter.Reset(ctx, key)
}

// ResetAll resets all rate limiting counters
func (m *RateLimitManager) ResetAll(ctx context.Context) error {
	if m.limiter == nil {
		return errors.New("rate limiter not initialized")
	}

	err := m.limiter.ResetAll(ctx)
	if err != nil {
		return err
	}

	// Reset manager metrics
	m.metrics = &RateLimitMetrics{
		LastReset: time.Now(),
	}

	return nil
}

// HealthCheck performs health check on rate limiter
func (m *RateLimitManager) HealthCheck(ctx context.Context) error {
	if m.limiter == nil {
		return errors.New("rate limiter not initialized")
	}

	return m.limiter.HealthCheck(ctx)
}

// UpdateConfig updates rate limiting configuration
func (m *RateLimitManager) UpdateConfig(ctx context.Context, config *RateLimitConfig) error {
	if m.limiter == nil {
		return errors.New("rate limiter not initialized")
	}

	if config == nil {
		return errors.New("config cannot be nil")
	}

	// Validate configuration
	if err := m.validateConfig(config); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// Update limiter configuration
	err := m.limiter.Configure(ctx, config)
	if err != nil {
		return fmt.Errorf("failed to configure limiter: %w", err)
	}

	m.config = config
	return nil
}

// Helper methods

func (m *RateLimitManager) isWhitelisted(request *RateLimitRequest) bool {
	if m.config == nil || len(m.config.Whitelist) == 0 {
		return false
	}

	// Check IP whitelist
	ip := request.Key
	for _, whitelisted := range m.config.Whitelist {
		if ip == whitelisted {
			return true
		}
	}

	// Check header-based whitelist
	if xForwardedFor := request.Headers["X-Forwarded-For"]; xForwardedFor != "" {
		for _, whitelisted := range m.config.Whitelist {
			if xForwardedFor == whitelisted {
				return true
			}
		}
	}

	return false
}

func (m *RateLimitManager) isBlacklisted(request *RateLimitRequest) bool {
	if m.config == nil || len(m.config.Blacklist) == 0 {
		return false
	}

	// Check IP blacklist
	ip := request.Key
	for _, blacklisted := range m.config.Blacklist {
		if ip == blacklisted {
			return true
		}
	}

	// Check header-based blacklist
	if xForwardedFor := request.Headers["X-Forwarded-For"]; xForwardedFor != "" {
		for _, blacklisted := range m.config.Blacklist {
			if xForwardedFor == blacklisted {
				return true
			}
		}
	}

	return false
}

func (m *RateLimitManager) calculateRemaining(key string) int64 {
	// In real implementation, this would query the limiter for remaining requests
	// For TDD, return a mock value
	return int64(m.config.Burst / 2)
}

func (m *RateLimitManager) calculateRetryAfter(key string) time.Duration {
	// In real implementation, this would calculate actual retry after time
	// For TDD, return a mock value
	return time.Second * time.Duration(m.config.Window/time.Second)
}

func (m *RateLimitManager) updateMetrics(latency time.Duration, allowed bool) {
	m.metrics.TotalRequests++

	if allowed {
		m.metrics.AllowedRequests++
	} else {
		m.metrics.DeniedRequests++
	}

	// Update average latency (simple moving average)
	if m.metrics.TotalRequests == 1 {
		m.metrics.AverageLatency = latency
	} else {
		m.metrics.AverageLatency = time.Duration(
			(int64(m.metrics.AverageLatency)*(m.metrics.TotalRequests-1) + int64(latency)) / m.metrics.TotalRequests,
		)
	}
}

func (m *RateLimitManager) validateConfig(config *RateLimitConfig) error {
	if config.Rate <= 0 {
		return errors.New("rate must be positive")
	}

	if config.Burst <= 0 {
		return errors.New("burst must be positive")
	}

	validKeyTypes := []string{"IP", "User", "Header"}
	var validKeyType bool
	for _, kt := range validKeyTypes {
		if kt == config.KeyType {
			validKeyType = true
			break
		}
	}
	if !validKeyType {
		return fmt.Errorf("invalid key type: %s", config.KeyType)
	}

	if config.KeyType == "Header" && config.KeyName == "" {
		return errors.New("key name is required for header-based rate limiting")
	}

	if config.Window <= 0 {
		return errors.New("window must be positive")
	}

	return nil
}
