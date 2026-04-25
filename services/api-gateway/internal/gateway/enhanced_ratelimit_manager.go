package gateway

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"
)

// EnhancedRateLimitManager represents an optimized rate limiting manager
type EnhancedRateLimitManager struct {
	limiter     RateLimiter
	config      *RateLimitConfig
	metrics     *EnhancedMetrics
	cache       *RateLimitCache
	monitor     *RateLimitMonitor
	mu          sync.RWMutex
	configs     map[string]*RateLimitConfig // Per-path configurations
	initialized bool
}

// EnhancedMetrics represents enhanced rate limiting metrics
type EnhancedMetrics struct {
	TotalRequests       int64         `json:"totalRequests"`
	AllowedRequests     int64         `json:"allowedRequests"`
	DeniedRequests      int64         `json:"deniedRequests"`
	WhitelistedRequests int64         `json:"whitelistedRequests"`
	BlacklistedRequests int64         `json:"blacklistedRequests"`
	ActiveKeys          int64         `json:"activeKeys"`
	TotalWeight         int64         `json:"totalWeight"`
	AverageLatency      time.Duration `json:"averageLatency"`
	LastReset           time.Time     `json:"lastReset"`
	AlgorithmType       string        `json:"algorithmType"`
	MemoryUsage         int64         `json:"memoryUsage"`
	CacheHitRate        float64       `json:"cacheHitRate"`
}

// RateLimitCache provides caching for rate limit decisions
type RateLimitCache struct {
	decisions map[string]*CacheEntry
	ttl       time.Duration
	mu        sync.RWMutex
	hits      int64
	misses    int64
}

// CacheEntry represents a cached rate limit decision
type CacheEntry struct {
	Allowed   bool
	Remaining int64
	ResetTime time.Time
	Expiry    time.Time
}

// RateLimitMonitor provides monitoring and alerting for rate limiting
type RateLimitMonitor struct {
	alerts    map[string]*Alert
	threshold map[string]float64
	mu        sync.RWMutex
}

// Alert represents a rate limiting alert
type Alert struct {
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	Severity  string    `json:"severity"`
	Timestamp time.Time `json:"timestamp"`
	Triggered int64     `json:"triggered"`
	Resolved  bool      `json:"resolved"`
}

// NewEnhancedRateLimitManager creates new enhanced rate limit manager
func NewEnhancedRateLimitManager(limiter RateLimiter, config *RateLimitConfig) *EnhancedRateLimitManager {
	manager := &EnhancedRateLimitManager{
		limiter: limiter,
		config:  config,
		metrics: &EnhancedMetrics{
			LastReset:     time.Now(),
			AlgorithmType: "enhanced",
		},
		cache: &RateLimitCache{
			decisions: make(map[string]*CacheEntry),
			ttl:       5 * time.Second,
		},
		monitor: &RateLimitMonitor{
			alerts: make(map[string]*Alert),
			threshold: map[string]float64{
				"denial_rate":  0.1, // 10% denial rate threshold
				"memory_usage": 0.8, // 80% memory usage threshold
				"latency":      0.1, // 100ms latency threshold
			},
		},
		configs: make(map[string]*RateLimitConfig),
	}

	// Initialize with default configuration
	if config != nil {
		manager.configs["default"] = config
	}

	return manager
}

// Allow checks if a request is allowed with enhanced features
func (m *EnhancedRateLimitManager) Allow(ctx context.Context, request *RateLimitRequest) (*RateLimitResponse, error) {
	start := time.Now()
	defer func() {
		m.updateMetrics(time.Since(start), false, false, false, false)
	}()

	if !m.initialized {
		return nil, fmt.Errorf("rate limit manager not initialized")
	}

	// Get path-specific configuration
	config := m.getConfigForPath(request.Path)

	// Check cache first
	if m.cache != nil {
		cacheKey := m.generateCacheKey(request, config)
		if entry := m.cache.Get(cacheKey); entry != nil && entry.Expiry.After(time.Now()) {
			m.updateMetrics(time.Since(start), true, false, false, entry.Allowed)
			return &RateLimitResponse{
				Allowed:   entry.Allowed,
				Remaining: entry.Remaining,
				ResetTime: entry.ResetTime,
				Limit:     int64(config.Rate),
				Window:    config.Window,
			}, nil
		}
	}

	// Check whitelist
	if m.isWhitelisted(request, config) {
		response := &RateLimitResponse{
			Allowed:   true,
			Remaining: -1, // Unlimited
			Limit:     -1,
			Window:    0,
		}

		// Cache whitelist decision
		if m.cache != nil {
			cacheKey := m.generateCacheKey(request, config)
			m.cache.Set(cacheKey, &CacheEntry{
				Allowed:   true,
				Remaining: -1,
				Expiry:    time.Now().Add(m.cache.ttl),
			})
		}

		m.updateMetrics(time.Since(start), true, true, false, true)
		return response, nil
	}

	// Check blacklist
	if m.isBlacklisted(request, config) {
		response := &RateLimitResponse{
			Allowed:    false,
			Remaining:  0,
			RetryAfter: time.Hour, // Long retry after for blacklisted
			Limit:      0,
			Window:     0,
		}

		m.updateMetrics(time.Since(start), false, false, true, false)
		return response, nil
	}

	// Check rate limit
	allowed, err := m.limiter.Allow(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("rate limit check failed: %w", err)
	}

	response := &RateLimitResponse{
		Allowed:   allowed,
		Remaining: m.calculateRemaining(request.Key, config),
		Limit:     int64(config.Rate),
		Window:    config.Window,
	}

	if !allowed {
		response.RetryAfter = m.calculateRetryAfter(request.Key, config)
	}

	// Cache decision
	if m.cache != nil {
		cacheKey := m.generateCacheKey(request, config)
		m.cache.Set(cacheKey, &CacheEntry{
			Allowed:   allowed,
			Remaining: response.Remaining,
			ResetTime: response.ResetTime,
			Expiry:    time.Now().Add(m.cache.ttl),
		})
	}

	// Update metrics
	m.updateMetrics(time.Since(start), true, false, false, allowed)

	// Check for alerts
	m.checkAlerts()

	return response, nil
}

// GetEnhancedMetrics returns enhanced rate limiting metrics
func (m *EnhancedRateLimitManager) GetEnhancedMetrics(ctx context.Context) (*EnhancedMetrics, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Get limiter metrics
	limiterMetrics, err := m.limiter.GetMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get limiter metrics: %w", err)
	}

	// Calculate cache hit rate
	cacheHitRate := float64(0)
	if m.cache != nil {
		hits := atomic.LoadInt64(&m.cache.hits)
		misses := atomic.LoadInt64(&m.cache.misses)
		total := hits + misses
		if total > 0 {
			cacheHitRate = float64(hits) / float64(total)
		}
	}

	// Estimate memory usage
	memoryUsage := int64(len(m.cache.decisions) * 100) // Rough estimate

	// Combine metrics
	combinedMetrics := &EnhancedMetrics{
		TotalRequests:       atomic.LoadInt64(&m.metrics.TotalRequests),
		AllowedRequests:     atomic.LoadInt64(&m.metrics.AllowedRequests),
		DeniedRequests:      atomic.LoadInt64(&m.metrics.DeniedRequests),
		WhitelistedRequests: atomic.LoadInt64(&m.metrics.WhitelistedRequests),
		BlacklistedRequests: atomic.LoadInt64(&m.metrics.BlacklistedRequests),
		ActiveKeys:          limiterMetrics.ActiveKeys,
		TotalWeight:         limiterMetrics.TotalWeight,
		AverageLatency:      limiterMetrics.AverageLatency,
		LastReset:           m.metrics.LastReset,
		AlgorithmType:       m.metrics.AlgorithmType,
		MemoryUsage:         memoryUsage,
		CacheHitRate:        cacheHitRate,
	}

	return combinedMetrics, nil
}

// AddPathConfig adds path-specific rate limiting configuration
func (m *EnhancedRateLimitManager) AddPathConfig(path string, config *RateLimitConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	if err := m.validateConfig(config); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.configs[path] = config
	log.Printf("🚦 Added path-specific rate limit config for: %s", path)

	return nil
}

// RemovePathConfig removes path-specific rate limiting configuration
func (m *EnhancedRateLimitManager) RemovePathConfig(path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.configs, path)
	log.Printf("🗑️ Removed path-specific rate limit config for: %s", path)

	return nil
}

// GetAlerts returns current alerts
func (m *EnhancedRateLimitManager) GetAlerts() []*Alert {
	m.monitor.mu.RLock()
	defer m.monitor.mu.RUnlock()

	alerts := make([]*Alert, 0, len(m.monitor.alerts))
	for _, alert := range m.monitor.alerts {
		alerts = append(alerts, alert)
	}

	return alerts
}

// ClearCache clears the rate limit cache
func (m *EnhancedRateLimitManager) ClearCache() {
	if m.cache != nil {
		m.cache.Clear()
		log.Println("🧹 Rate limit cache cleared")
	}
}

// HealthCheck performs enhanced health check
func (m *EnhancedRateLimitManager) HealthCheck(ctx context.Context) error {
	if !m.initialized {
		return fmt.Errorf("rate limit manager not initialized")
	}

	// Check limiter health
	if err := m.limiter.HealthCheck(ctx); err != nil {
		return fmt.Errorf("limiter health check failed: %w", err)
	}

	// Check cache health
	if m.cache != nil {
		m.cache.mu.RLock()
		cacheSize := len(m.cache.decisions)
		m.cache.mu.RUnlock()
		log.Printf("📊 Cache health: %d entries", cacheSize)
	}

	// Check monitor health
	m.monitor.mu.RLock()
	alertCount := len(m.monitor.alerts)
	m.monitor.mu.RUnlock()
	log.Printf("📈 Monitor health: %d active alerts", alertCount)

	log.Println("💚 Enhanced rate limit manager health check passed")
	return nil
}

// Helper methods

func (m *EnhancedRateLimitManager) getConfigForPath(path string) *RateLimitConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Check for path-specific config
	if config, exists := m.configs[path]; exists {
		return config
	}

	// Return default config
	return m.configs["default"]
}

func (m *EnhancedRateLimitManager) generateCacheKey(request *RateLimitRequest, config *RateLimitConfig) string {
	return fmt.Sprintf("%s:%s:%s:%d", request.Key, request.Path, config.KeyType, request.Weight)
}

func (m *EnhancedRateLimitManager) isWhitelisted(request *RateLimitRequest, config *RateLimitConfig) bool {
	if config == nil || len(config.Whitelist) == 0 {
		return false
	}

	// Check IP whitelist
	ip := request.Key
	for _, whitelisted := range config.Whitelist {
		if ip == whitelisted {
			return true
		}
	}

	// Check header-based whitelist
	if xForwardedFor := request.Headers["X-Forwarded-For"]; xForwardedFor != "" {
		for _, whitelisted := range config.Whitelist {
			if xForwardedFor == whitelisted {
				return true
			}
		}
	}

	return false
}

func (m *EnhancedRateLimitManager) isBlacklisted(request *RateLimitRequest, config *RateLimitConfig) bool {
	if config == nil || len(config.Blacklist) == 0 {
		return false
	}

	// Check IP blacklist
	ip := request.Key
	for _, blacklisted := range config.Blacklist {
		if ip == blacklisted {
			return true
		}
	}

	// Check header-based blacklist
	if xForwardedFor := request.Headers["X-Forwarded-For"]; xForwardedFor != "" {
		for _, blacklisted := range config.Blacklist {
			if xForwardedFor == blacklisted {
				return true
			}
		}
	}

	return false
}

func (m *EnhancedRateLimitManager) calculateRemaining(key string, config *RateLimitConfig) int64 {
	// In real implementation, this would query the limiter for remaining requests
	// For enhanced version, return a more realistic value
	return int64(config.Burst / 2)
}

func (m *EnhancedRateLimitManager) calculateRetryAfter(key string, config *RateLimitConfig) time.Duration {
	// In real implementation, this would calculate actual retry after time
	// For enhanced version, return dynamic retry after based on config
	return config.Window / 2
}

func (m *EnhancedRateLimitManager) updateMetrics(latency time.Duration, cached, whitelisted, blacklisted bool, allowed bool) {
	atomic.AddInt64(&m.metrics.TotalRequests, 1)

	if cached {
		// Cache hits don't count as allowed/denied
		return
	}

	if whitelisted {
		atomic.AddInt64(&m.metrics.WhitelistedRequests, 1)
		atomic.AddInt64(&m.metrics.AllowedRequests, 1)
	} else if blacklisted {
		atomic.AddInt64(&m.metrics.BlacklistedRequests, 1)
		atomic.AddInt64(&m.metrics.DeniedRequests, 1)
	} else {
		// Regular rate limiting decision
		if allowed {
			atomic.AddInt64(&m.metrics.AllowedRequests, 1)
		} else {
			atomic.AddInt64(&m.metrics.DeniedRequests, 1)
		}
	}

	// Update average latency
	currentTotal := atomic.LoadInt64(&m.metrics.TotalRequests)
	if currentTotal == 1 {
		m.metrics.AverageLatency = latency
	} else {
		// Simple moving average
		m.metrics.AverageLatency = time.Duration(
			(int64(m.metrics.AverageLatency)*(currentTotal-1) + int64(latency)) / currentTotal,
		)
	}
}

func (m *EnhancedRateLimitManager) validateConfig(config *RateLimitConfig) error {
	if config.Rate <= 0 {
		return fmt.Errorf("rate must be positive")
	}

	if config.Burst <= 0 {
		return fmt.Errorf("burst must be positive")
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
		return fmt.Errorf("key name is required for header-based rate limiting")
	}

	if config.Window <= 0 {
		return fmt.Errorf("window must be positive")
	}

	return nil
}

func (m *EnhancedRateLimitManager) checkAlerts() {
	metrics := &EnhancedMetrics{
		TotalRequests:       atomic.LoadInt64(&m.metrics.TotalRequests),
		DeniedRequests:      atomic.LoadInt64(&m.metrics.DeniedRequests),
		WhitelistedRequests: atomic.LoadInt64(&m.metrics.WhitelistedRequests),
		BlacklistedRequests: atomic.LoadInt64(&m.metrics.BlacklistedRequests),
		AverageLatency:      m.metrics.AverageLatency,
	}

	// Check denial rate
	if metrics.TotalRequests > 100 {
		denialRate := float64(metrics.DeniedRequests) / float64(metrics.TotalRequests)
		if denialRate > m.monitor.threshold["denial_rate"] {
			m.triggerAlert("high_denial_rate",
				fmt.Sprintf("High denial rate detected: %.2f%%", denialRate*100),
				"warning")
		}
	}

	// Check latency
	if metrics.AverageLatency > time.Duration(m.monitor.threshold["latency"]*float64(time.Second)) {
		m.triggerAlert("high_latency",
			fmt.Sprintf("High latency detected: %v", metrics.AverageLatency),
			"warning")
	}
}

func (m *EnhancedRateLimitManager) triggerAlert(alertType, message, severity string) {
	m.monitor.mu.Lock()
	defer m.monitor.mu.Unlock()

	alert := &Alert{
		Type:      alertType,
		Message:   message,
		Severity:  severity,
		Timestamp: time.Now(),
		Triggered: time.Now().Unix(),
		Resolved:  false,
	}

	m.monitor.alerts[alertType] = alert
	log.Printf("🚨 Rate limit alert triggered: %s - %s", alertType, message)
}

// RateLimitCache methods

func (c *RateLimitCache) Get(key string) *CacheEntry {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.decisions[key]
	if !exists || entry.Expiry.Before(time.Now()) {
		atomic.AddInt64(&c.misses, 1)
		return nil
	}

	atomic.AddInt64(&c.hits, 1)
	return entry
}

func (c *RateLimitCache) Set(key string, entry *CacheEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.decisions[key] = entry
}

func (c *RateLimitCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.decisions = make(map[string]*CacheEntry)
	atomic.StoreInt64(&c.hits, 0)
	atomic.StoreInt64(&c.misses, 0)
}
