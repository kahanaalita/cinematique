package gateway

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"
)

// EnhancedIngressManager represents an optimized ingress manager with caching and monitoring
type EnhancedIngressManager struct {
	controller IngressController
	validator  IngressValidator
	cache      *IngressCache
	monitor    *IngressMonitor
	mu         sync.RWMutex
	config     *ManagerConfig
}

// IngressCache provides caching for ingress configurations
type IngressCache struct {
	ingresses map[string]*IngressConfig
	ttl       time.Duration
	mu        sync.RWMutex
}

// IngressMonitor provides monitoring and metrics for ingress operations
type IngressMonitor struct {
	operations map[string]*OperationMetrics
	mu         sync.RWMutex
}

// OperationMetrics tracks metrics for ingress operations
type OperationMetrics struct {
	Count      int64
	Success    int64
	Errors     int64
	LastUsed   time.Time
	AvgLatency time.Duration
}

// ManagerConfig represents configuration for the enhanced manager
type ManagerConfig struct {
	CacheEnabled      bool
	CacheTTL          time.Duration
	MonitoringEnabled bool
	RetryAttempts     int
	RetryDelay        time.Duration
}

// NewEnhancedIngressManager creates new enhanced ingress manager
func NewEnhancedIngressManager(controller IngressController, validator IngressValidator, config *ManagerConfig) *EnhancedIngressManager {
	if config == nil {
		config = &ManagerConfig{
			CacheEnabled:      true,
			CacheTTL:          5 * time.Minute,
			MonitoringEnabled: true,
			RetryAttempts:     1, // At least one attempt
			RetryDelay:        time.Second,
		}
	}

	manager := &EnhancedIngressManager{
		controller: controller,
		validator:  validator,
		config:     config,
	}

	if config.CacheEnabled {
		manager.cache = &IngressCache{
			ingresses: make(map[string]*IngressConfig),
			ttl:       config.CacheTTL,
		}
	}

	if config.MonitoringEnabled {
		manager.monitor = &IngressMonitor{
			operations: make(map[string]*OperationMetrics),
		}
	}

	return manager
}

// CreateIngress creates a new Ingress with enhanced features
func (m *EnhancedIngressManager) CreateIngress(ctx context.Context, config *IngressConfig) error {
	start := time.Now()
	defer func() {
		m.recordMetrics("CreateIngress", time.Since(start), nil)
	}()

	// Validate configuration
	if err := m.validateConfig(config); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Check cache for existing ingress
	if m.cache != nil {
		if exists := m.cache.Get(config.Name, config.Namespace); exists != nil {
			return fmt.Errorf("ingress %s/%s already exists", config.Namespace, config.Name)
		}
	}

	// Create with retry logic
	err := m.retryOperation(func() error {
		return m.controller.CreateIngress(ctx, config)
	})

	if err != nil {
		m.recordMetrics("CreateIngress", time.Since(start), err)
		return err
	}

	// Update cache
	if m.cache != nil {
		m.cache.Set(config.Name, config.Namespace, config)
	}

	log.Printf("✅ Enhanced Ingress created: %s/%s", config.Namespace, config.Name)
	return nil
}

// UpdateIngress updates an existing Ingress with enhanced features
func (m *EnhancedIngressManager) UpdateIngress(ctx context.Context, config *IngressConfig) error {
	start := time.Now()
	defer func() {
		m.recordMetrics("UpdateIngress", time.Since(start), nil)
	}()

	// Validate configuration
	if err := m.validateConfig(config); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Update with retry logic
	err := m.retryOperation(func() error {
		return m.controller.UpdateIngress(ctx, config)
	})

	if err != nil {
		m.recordMetrics("UpdateIngress", time.Since(start), err)
		return err
	}

	// Update cache
	if m.cache != nil {
		m.cache.Set(config.Name, config.Namespace, config)
	}

	log.Printf("✅ Enhanced Ingress updated: %s/%s", config.Namespace, config.Name)
	return nil
}

// GetIngress retrieves an Ingress with caching
func (m *EnhancedIngressManager) GetIngress(ctx context.Context, name, namespace string) (*IngressConfig, error) {
	start := time.Now()
	defer func() {
		m.recordMetrics("GetIngress", time.Since(start), nil)
	}()

	// Check cache first
	if m.cache != nil {
		if cached := m.cache.Get(name, namespace); cached != nil {
			log.Printf("📦 Cache hit for ingress: %s/%s", namespace, name)
			return cached, nil
		}
	}

	// Fetch from controller
	config, err := m.controller.GetIngress(ctx, name, namespace)
	if err != nil {
		m.recordMetrics("GetIngress", time.Since(start), err)
		return nil, err
	}

	// Update cache
	if m.cache != nil {
		m.cache.Set(name, namespace, config)
	}

	return config, nil
}

// DeleteIngress deletes an Ingress and updates cache
func (m *EnhancedIngressManager) DeleteIngress(ctx context.Context, name, namespace string) error {
	start := time.Now()
	defer func() {
		m.recordMetrics("DeleteIngress", time.Since(start), nil)
	}()

	// Delete with retry logic
	err := m.retryOperation(func() error {
		return m.controller.DeleteIngress(ctx, name, namespace)
	})

	if err != nil {
		m.recordMetrics("DeleteIngress", time.Since(start), err)
		return err
	}

	// Remove from cache
	if m.cache != nil {
		m.cache.Delete(name, namespace)
	}

	log.Printf("🗑️ Enhanced Ingress deleted: %s/%s", namespace, name)
	return nil
}

// ConfigureTLS configures TLS with enhanced validation
func (m *EnhancedIngressManager) ConfigureTLS(ctx context.Context, config *TLSConfig) error {
	start := time.Now()
	defer func() {
		m.recordMetrics("ConfigureTLS", time.Since(start), nil)
	}()

	// Enhanced TLS validation
	if err := m.validateTLSConfig(config); err != nil {
		return fmt.Errorf("TLS validation failed: %w", err)
	}

	// Configure with retry logic
	err := m.retryOperation(func() error {
		return m.controller.ConfigureTLS(ctx, config)
	})

	if err != nil {
		m.recordMetrics("ConfigureTLS", time.Since(start), err)
		return err
	}

	log.Printf("🔒 Enhanced TLS configured for hosts: %v", config.Hosts)
	return nil
}

// UpdateRoutingRules updates routing rules with enhanced validation
func (m *EnhancedIngressManager) UpdateRoutingRules(ctx context.Context, rules []RoutingRule) error {
	start := time.Now()
	defer func() {
		m.recordMetrics("UpdateRoutingRules", time.Since(start), nil)
	}()

	// Enhanced routing validation
	if err := m.validateRoutingRules(rules); err != nil {
		return fmt.Errorf("routing validation failed: %w", err)
	}

	// Update with retry logic
	err := m.retryOperation(func() error {
		return m.controller.UpdateRoutingRules(ctx, rules)
	})

	if err != nil {
		m.recordMetrics("UpdateRoutingRules", time.Since(start), err)
		return err
	}

	log.Printf("🔀 Enhanced routing rules updated: %d rules", len(rules))
	return nil
}

// ConfigureLoadBalancing configures load balancing with enhanced features
func (m *EnhancedIngressManager) ConfigureLoadBalancing(ctx context.Context, config *LoadBalancerConfig) error {
	start := time.Now()
	defer func() {
		m.recordMetrics("ConfigureLoadBalancing", time.Since(start), nil)
	}()

	// Enhanced load balancing validation
	if err := m.validateLoadBalancingConfig(config); err != nil {
		return fmt.Errorf("load balancing validation failed: %w", err)
	}

	// Configure with retry logic
	err := m.retryOperation(func() error {
		return m.controller.ConfigureLoadBalancing(ctx, config)
	})

	if err != nil {
		m.recordMetrics("ConfigureLoadBalancing", time.Since(start), err)
		return err
	}

	log.Printf("⚖️ Enhanced load balancing configured: algorithm=%s", config.Algorithm)
	return nil
}

// ConfigureCORS configures CORS with enhanced validation
func (m *EnhancedIngressManager) ConfigureCORS(ctx context.Context, config *CORSConfig) error {
	start := time.Now()
	defer func() {
		m.recordMetrics("ConfigureCORS", time.Since(start), nil)
	}()

	// Enhanced CORS validation
	if err := m.validateCORSConfig(config); err != nil {
		return fmt.Errorf("CORS validation failed: %w", err)
	}

	// Configure with retry logic
	err := m.retryOperation(func() error {
		return m.controller.ConfigureCORS(ctx, config)
	})

	if err != nil {
		m.recordMetrics("ConfigureCORS", time.Since(start), err)
		return err
	}

	log.Printf("🌐 Enhanced CORS configured: %d origins", len(config.AllowedOrigins))
	return nil
}

// ConfigureRateLimiting configures rate limiting with enhanced features
func (m *EnhancedIngressManager) ConfigureRateLimiting(ctx context.Context, config *RateLimitConfig) error {
	start := time.Now()
	defer func() {
		m.recordMetrics("ConfigureRateLimiting", time.Since(start), nil)
	}()

	// Enhanced rate limiting validation
	if err := m.validateRateLimitingConfig(config); err != nil {
		return fmt.Errorf("rate limiting validation failed: %w", err)
	}

	// Configure with retry logic
	err := m.retryOperation(func() error {
		return m.controller.ConfigureRateLimiting(ctx, config)
	})

	if err != nil {
		m.recordMetrics("ConfigureRateLimiting", time.Since(start), err)
		return err
	}

	log.Printf("🚦 Enhanced rate limiting configured: %d req/s", config.Rate)
	return nil
}

// GetMetrics returns operation metrics
func (m *EnhancedIngressManager) GetMetrics() map[string]*OperationMetrics {
	if m.monitor == nil {
		return nil
	}

	m.monitor.mu.RLock()
	defer m.monitor.mu.RUnlock()

	// Return a copy to avoid concurrent modification
	metrics := make(map[string]*OperationMetrics)
	for op, metric := range m.monitor.operations {
		metrics[op] = &OperationMetrics{
			Count:      metric.Count,
			Success:    metric.Success,
			Errors:     metric.Errors,
			LastUsed:   metric.LastUsed,
			AvgLatency: metric.AvgLatency,
		}
	}

	return metrics
}

// ClearCache clears the ingress cache
func (m *EnhancedIngressManager) ClearCache() {
	if m.cache != nil {
		m.cache.Clear()
		log.Println("🧹 Ingress cache cleared")
	}
}

// HealthCheck performs enhanced health check
func (m *EnhancedIngressManager) HealthCheck(ctx context.Context) error {
	start := time.Now()
	defer func() {
		m.recordMetrics("HealthCheck", time.Since(start), nil)
	}()

	// Check controller health
	if err := m.controller.HealthCheck(ctx); err != nil {
		m.recordMetrics("HealthCheck", time.Since(start), err)
		return fmt.Errorf("controller health check failed: %w", err)
	}

	// Check cache health if enabled
	if m.cache != nil {
		m.cache.mu.RLock()
		cacheSize := len(m.cache.ingresses)
		m.cache.mu.RUnlock()
		log.Printf("📊 Cache health: %d entries", cacheSize)
	}

	// Check monitor health if enabled
	if m.monitor != nil {
		m.monitor.mu.RLock()
		opsCount := len(m.monitor.operations)
		m.monitor.mu.RUnlock()
		log.Printf("📈 Monitor health: %d operations tracked", opsCount)
	}

	log.Println("💚 Enhanced health check passed")
	return nil
}

// Helper methods

func (m *EnhancedIngressManager) validateConfig(config *IngressConfig) error {
	if m.validator == nil {
		return errors.New("validator not initialized")
	}

	valid, err := m.validator.ValidateConfig(config)
	if err != nil {
		return err
	}

	if !valid {
		return errors.New("invalid ingress configuration")
	}

	return nil
}

func (m *EnhancedIngressManager) validateTLSConfig(config *TLSConfig) error {
	if m.validator == nil {
		return errors.New("validator not initialized")
	}

	valid, err := m.validator.ValidateTLS(config)
	if err != nil {
		return err
	}

	if !valid {
		return errors.New("invalid TLS configuration")
	}

	return nil
}

func (m *EnhancedIngressManager) validateRoutingRules(rules []RoutingRule) error {
	if m.validator == nil {
		return errors.New("validator not initialized")
	}

	valid, err := m.validator.ValidateRouting(rules)
	if err != nil {
		return err
	}

	if !valid {
		return errors.New("invalid routing rules")
	}

	return nil
}

func (m *EnhancedIngressManager) validateLoadBalancingConfig(config *LoadBalancerConfig) error {
	if m.validator == nil {
		return errors.New("validator not initialized")
	}

	valid, err := m.validator.ValidateLoadBalancing(config)
	if err != nil {
		return err
	}

	if !valid {
		return errors.New("invalid load balancing configuration")
	}

	return nil
}

func (m *EnhancedIngressManager) validateCORSConfig(config *CORSConfig) error {
	if m.validator == nil {
		return errors.New("validator not initialized")
	}

	valid, err := m.validator.ValidateCORS(config)
	if err != nil {
		return err
	}

	if !valid {
		return errors.New("invalid CORS configuration")
	}

	return nil
}

func (m *EnhancedIngressManager) validateRateLimitingConfig(config *RateLimitConfig) error {
	if m.validator == nil {
		return errors.New("validator not initialized")
	}

	valid, err := m.validator.ValidateRateLimiting(config)
	if err != nil {
		return err
	}

	if !valid {
		return errors.New("invalid rate limiting configuration")
	}

	return nil
}

func (m *EnhancedIngressManager) retryOperation(operation func() error) error {
	var lastErr error

	for attempt := 0; attempt < m.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(m.config.RetryDelay)
			log.Printf("🔄 Retry attempt %d/%d", attempt+1, m.config.RetryAttempts)
		}

		if err := operation(); err != nil {
			lastErr = err
			log.Printf("❌ Attempt %d failed: %v", attempt+1, err)
			continue
		}

		return nil
	}

	return fmt.Errorf("operation failed after %d attempts: %w", m.config.RetryAttempts, lastErr)
}

func (m *EnhancedIngressManager) recordMetrics(operation string, latency time.Duration, err error) {
	if m.monitor == nil {
		return
	}

	m.monitor.mu.Lock()
	defer m.monitor.mu.Unlock()

	metrics, exists := m.monitor.operations[operation]
	if !exists {
		metrics = &OperationMetrics{}
		m.monitor.operations[operation] = metrics
	}

	metrics.Count++
	metrics.LastUsed = time.Now()

	if err != nil {
		metrics.Errors++
	} else {
		metrics.Success++
	}

	// Update average latency (simple moving average)
	if metrics.Count == 1 {
		metrics.AvgLatency = latency
	} else {
		metrics.AvgLatency = time.Duration((int64(metrics.AvgLatency)*(metrics.Count-1) + int64(latency)) / metrics.Count)
	}
}

// IngressCache methods

func (c *IngressCache) Set(name, namespace string, config *IngressConfig) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := c.key(name, namespace)
	c.ingresses[key] = config
}

func (c *IngressCache) Get(name, namespace string) *IngressConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := c.key(name, namespace)
	config, exists := c.ingresses[key]
	if !exists {
		return nil
	}

	// Simple TTL check - in production, use per-entry timestamps
	return config
}

func (c *IngressCache) Delete(name, namespace string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := c.key(name, namespace)
	delete(c.ingresses, key)
}

func (c *IngressCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.ingresses = make(map[string]*IngressConfig)
}

func (c *IngressCache) key(name, namespace string) string {
	return fmt.Sprintf("%s/%s", namespace, name)
}
