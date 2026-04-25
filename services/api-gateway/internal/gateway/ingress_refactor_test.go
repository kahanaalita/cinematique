package gateway

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestEnhancedIngressManager_RefactorPhase(t *testing.T) {
	t.Run("Refactor_Phase_-_Enhanced_Creation", func(t *testing.T) {
		// Refactor Phase: Test enhanced ingress creation with caching and monitoring
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()

		config := &ManagerConfig{
			CacheEnabled:      true,
			CacheTTL:          5 * time.Minute,
			MonitoringEnabled: true,
			RetryAttempts:     3,
			RetryDelay:        time.Second,
		}

		manager := NewEnhancedIngressManager(controller, validator, config)

		ingressConfig := &IngressConfig{
			Name:      "enhanced-api-gateway",
			Namespace: "cinematique",
			Host:      "api.cinematique.com",
			Services: []IngressService{
				{
					Name:     "api-gateway",
					Port:     80,
					Path:     "/",
					PathType: "Prefix",
				},
			},
		}

		err := manager.CreateIngress(context.Background(), ingressConfig)

		// Should succeed with enhanced implementation
		if err != nil {
			t.Errorf("Expected successful enhanced ingress creation, got error: %v", err)
		}

		// Тест cache hit
		cached, err := manager.GetIngress(context.Background(), ingressConfig.Name, ingressConfig.Namespace)
		if err != nil {
			t.Errorf("Expected successful cache retrieval, got error: %v", err)
		}
		if cached == nil {
			t.Error("Expected cached ingress, got nil")
		}

		// Тест metrics
		metrics := manager.GetMetrics()
		if metrics == nil {
			t.Error("Expected metrics, got nil")
		}

		createMetrics, exists := metrics["CreateIngress"]
		if !exists {
			t.Error("Expected CreateIngress metrics, got none")
		}
		if createMetrics.Count != 1 {
			t.Errorf("Expected 1 CreateIngress operation, got %d", createMetrics.Count)
		}
		if createMetrics.Success != 1 {
			t.Errorf("Expected 1 successful CreateIngress operation, got %d", createMetrics.Success)
		}

		t.Log("✅ Refactor Phase: Enhanced creation works with caching and monitoring")
	})

	t.Run("Refactor_Phase_-_Enhanced_Update", func(t *testing.T) {
		// Refactor Phase: Test enhanced ingress update
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()

		config := &ManagerConfig{
			CacheEnabled:      true,
			MonitoringEnabled: true,
			RetryAttempts:     1,
			RetryDelay:        time.Second,
		}

		manager := NewEnhancedIngressManager(controller, validator, config)

		ingressConfig := &IngressConfig{
			Name:      "updatable-gateway",
			Namespace: "cinematique",
			Host:      "api.cinematique.com",
			Services: []IngressService{
				{
					Name:     "api-gateway",
					Port:     80,
					Path:     "/",
					PathType: "Prefix",
				},
			},
		}

		// Create first
		err := manager.CreateIngress(context.Background(), ingressConfig)
		if err != nil {
			t.Errorf("Expected successful ingress creation, got error: %v", err)
		}

		// Update with new configuration
		ingressConfig.Annotations = map[string]string{
			"kubernetes.io/ingress.class":    "nginx",
			"cert-manager.io/cluster-issuer": "letsencrypt-prod",
		}

		err = manager.UpdateIngress(context.Background(), ingressConfig)
		if err != nil {
			t.Errorf("Expected successful enhanced ingress update, got error: %v", err)
		}

		// Verify cache is updated
		cached, err := manager.GetIngress(context.Background(), ingressConfig.Name, ingressConfig.Namespace)
		if err != nil {
			t.Errorf("Expected successful cache retrieval, got error: %v", err)
		}
		if cached == nil {
			t.Error("Expected cached ingress, got nil")
		}
		if len(cached.Annotations) != 2 {
			t.Errorf("Expected 2 annotations in cached ingress, got %d", len(cached.Annotations))
		}

		t.Log("✅ Refactor Phase: Enhanced update works with cache invalidation")
	})

	t.Run("Refactor_Phase_-_Enhanced_TLS_Configuration", func(t *testing.T) {
		// Refactor Phase: Test enhanced TLS configuration
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()

		config := &ManagerConfig{
			CacheEnabled:      true,
			MonitoringEnabled: true,
			RetryAttempts:     1,
			RetryDelay:        time.Second,
		}

		manager := NewEnhancedIngressManager(controller, validator, config)

		tlsConfig := &TLSConfig{
			SecretName: "enhanced-api-gateway-tls",
			Hosts:      []string{"api.cinematique.com", "www.cinematique.com", "admin.cinematique.com"},
		}

		err := manager.ConfigureTLS(context.Background(), tlsConfig)

		// Should succeed with enhanced implementation
		if err != nil {
			t.Errorf("Expected successful enhanced TLS configuration, got error: %v", err)
		}

		// Тест metrics
		metrics := manager.GetMetrics()
		tlsMetrics, exists := metrics["ConfigureTLS"]
		if !exists {
			t.Error("Expected ConfigureTLS metrics, got none")
		}
		if tlsMetrics.Count != 1 {
			t.Errorf("Expected 1 ConfigureTLS operation, got %d", tlsMetrics.Count)
		}

		t.Log("✅ Refactor Phase: Enhanced TLS configuration works with metrics")
	})

	t.Run("Refactor_Phase_-_Enhanced_Routing_Rules", func(t *testing.T) {
		// Refactor Phase: Test enhanced routing rules
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()

		config := &ManagerConfig{
			CacheEnabled:      true,
			MonitoringEnabled: true,
			RetryAttempts:     1,
			RetryDelay:        time.Second,
		}

		manager := NewEnhancedIngressManager(controller, validator, config)

		rules := []RoutingRule{
			{
				Host: "api.cinematique.com",
				Paths: []PathRule{
					{
						Path:    "/api/v1/auth/*",
						Service: "auth-service",
						Port:    80,
						Timeout: 30 * time.Second,
						Headers: map[string]string{
							"X-Auth-Service": "true",
						},
					},
					{
						Path:    "/api/v1/movies/*",
						Service: "movie-service",
						Port:    80,
						Timeout: 30 * time.Second,
						Rewrite: &RewriteRule{
							Regex:       "^/api/v1/movies/(.*)",
							Replacement: "/movies/$1",
						},
					},
					{
						Path:    "/api/v1/search/*",
						Service: "search-service",
						Port:    80,
						Timeout: 30 * time.Second,
					},
					{
						Path:    "/api/v1/analytics/*",
						Service: "analytics-service",
						Port:    80,
						Timeout: 60 * time.Second,
					},
				},
			},
		}

		err := manager.UpdateRoutingRules(context.Background(), rules)

		// Should succeed with enhanced implementation
		if err != nil {
			t.Errorf("Expected successful enhanced routing rules update, got error: %v", err)
		}

		t.Log("✅ Refactor Phase: Enhanced routing rules work with advanced features")
	})

	t.Run("Refactor_Phase_-_Enhanced_Load_Balancing", func(t *testing.T) {
		// Refactor Phase: Test enhanced load balancing
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()

		config := &ManagerConfig{
			CacheEnabled:      true,
			MonitoringEnabled: true,
			RetryAttempts:     1,
			RetryDelay:        time.Second,
		}

		manager := NewEnhancedIngressManager(controller, validator, config)

		lbConfig := &LoadBalancerConfig{
			Algorithm: "least_conn",
			SessionAffinity: &SessionAffinity{
				Type:           "Cookie",
				TimeoutSeconds: 7200,
				CookieName:     "cinematique_session",
			},
			HealthCheck: &HealthCheck{
				Path:     "/healthz",
				Method:   "GET",
				Interval: 15 * time.Second,
				Timeout:  3 * time.Second,
				Headers: map[string]string{
					"User-Agent": "cinematique-health-check/1.0",
				},
			},
		}

		err := manager.ConfigureLoadBalancing(context.Background(), lbConfig)

		// Should succeed with enhanced implementation
		if err != nil {
			t.Errorf("Expected successful enhanced load balancing configuration, got error: %v", err)
		}

		t.Log("✅ Refactor Phase: Enhanced load balancing works with cookie affinity")
	})

	t.Run("Refactor_Phase_-_Enhanced_CORS_Configuration", func(t *testing.T) {
		// Refactor Phase: Test enhanced CORS configuration
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()

		config := &ManagerConfig{
			CacheEnabled:      true,
			MonitoringEnabled: true,
			RetryAttempts:     1,
			RetryDelay:        time.Second,
		}

		manager := NewEnhancedIngressManager(controller, validator, config)

		corsConfig := &CORSConfig{
			AllowedOrigins: []string{
				"https://cinematique.com",
				"https://www.cinematique.com",
				"https://admin.cinematique.com",
				"https://api.cinematique.com",
			},
			AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "HEAD", "PATCH"},
			AllowedHeaders: []string{
				"Content-Type",
				"Authorization",
				"X-Requested-With",
				"X-API-Version",
			},
			ExposedHeaders:   []string{"X-Total-Count", "X-Request-ID"},
			MaxAge:           86400,
			AllowCredentials: true,
		}

		err := manager.ConfigureCORS(context.Background(), corsConfig)

		// Should succeed with enhanced implementation
		if err != nil {
			t.Errorf("Expected successful enhanced CORS configuration, got error: %v", err)
		}

		t.Log("✅ Refactor Phase: Enhanced CORS configuration works with credentials")
	})

	t.Run("Refactor_Phase_-_Enhanced_Rate_Limiting", func(t *testing.T) {
		// Refactor Phase: Test enhanced rate limiting
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()

		config := &ManagerConfig{
			CacheEnabled:      true,
			MonitoringEnabled: true,
			RetryAttempts:     1,
			RetryDelay:        time.Second,
		}

		manager := NewEnhancedIngressManager(controller, validator, config)

		rateLimitConfig := &RateLimitConfig{
			Rate:      1000, // requests per second
			Burst:     2000,
			KeyType:   "Header",
			KeyName:   "X-API-Key",
			Paths:     []string{"/api/v1/*", "/api/v2/*"},
			Whitelist: []string{"127.0.0.1", "10.0.0.0/8", "192.168.0.0/16"},
		}

		err := manager.ConfigureRateLimiting(context.Background(), rateLimitConfig)

		// Should succeed with enhanced implementation
		if err != nil {
			t.Errorf("Expected successful enhanced rate limiting configuration, got error: %v", err)
		}

		t.Log("✅ Refactor Phase: Enhanced rate limiting works with header-based keys")
	})

	t.Run("Refactor_Phase_-_Enhanced_Health_Check", func(t *testing.T) {
		// Refactor Phase: Test enhanced health check
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()

		config := &ManagerConfig{
			CacheEnabled:      true,
			MonitoringEnabled: true,
			RetryAttempts:     1,
			RetryDelay:        time.Second,
		}

		manager := NewEnhancedIngressManager(controller, validator, config)

		// Perform health check
		err := manager.HealthCheck(context.Background())

		// Should succeed with enhanced implementation
		if err != nil {
			t.Errorf("Expected successful enhanced health check, got error: %v", err)
		}

		// Тест metrics collection
		metrics := manager.GetMetrics()
		healthMetrics, exists := metrics["HealthCheck"]
		if !exists {
			t.Error("Expected HealthCheck metrics, got none")
		}
		if healthMetrics.Count != 1 {
			t.Errorf("Expected 1 HealthCheck operation, got %d", healthMetrics.Count)
		}
		if healthMetrics.Success != 1 {
			t.Errorf("Expected 1 successful HealthCheck operation, got %d", healthMetrics.Success)
		}

		t.Log("✅ Refactor Phase: Enhanced health check works with monitoring")
	})

	t.Run("Refactor_Phase_-_Cache_Management", func(t *testing.T) {
		// Refactor Phase: Test cache management
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()

		config := &ManagerConfig{
			CacheEnabled:      true,
			CacheTTL:          1 * time.Second,
			MonitoringEnabled: true,
			RetryAttempts:     1,
			RetryDelay:        time.Second,
		}

		manager := NewEnhancedIngressManager(controller, validator, config)

		ingressConfig := &IngressConfig{
			Name:      "cache-test-gateway",
			Namespace: "cinematique",
			Host:      "cache-test.cinematique.com",
			Services: []IngressService{
				{
					Name:     "api-gateway",
					Port:     80,
					Path:     "/",
					PathType: "Prefix",
				},
			},
		}

		// Create ingress
		err := manager.CreateIngress(context.Background(), ingressConfig)
		if err != nil {
			t.Errorf("Expected successful ingress creation, got error: %v", err)
		}

		// Get from cache
		cached, err := manager.GetIngress(context.Background(), ingressConfig.Name, ingressConfig.Namespace)
		if err != nil {
			t.Errorf("Expected successful cache retrieval, got error: %v", err)
		}
		if cached == nil {
			t.Error("Expected cached ingress, got nil")
		}

		// Clear cache
		manager.ClearCache()

		// Get again (should fetch from controller)
		cached2, err := manager.GetIngress(context.Background(), ingressConfig.Name, ingressConfig.Namespace)
		if err != nil {
			t.Errorf("Expected successful retrieval after cache clear, got error: %v", err)
		}
		if cached2 == nil {
			t.Error("Expected ingress after cache clear, got nil")
		}

		t.Log("✅ Refactor Phase: Cache management works correctly")
	})
}

func TestEnhancedIngressManager_Performance(t *testing.T) {
	t.Run("Refactor_Phase_-_Performance_Test", func(t *testing.T) {
		// Refactor Phase: Test performance with multiple operations
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()

		config := &ManagerConfig{
			CacheEnabled:      true,
			MonitoringEnabled: true,
			RetryAttempts:     1,
			RetryDelay:        time.Second,
		}

		manager := NewEnhancedIngressManager(controller, validator, config)

		// Create multiple ingresses
		for i := 0; i < 10; i++ {
			ingressConfig := &IngressConfig{
				Name:      fmt.Sprintf("perf-test-gateway-%d", i),
				Namespace: "cinematique",
				Host:      fmt.Sprintf("perf-test-%d.cinematique.com", i),
				Services: []IngressService{
					{
						Name:     "api-gateway",
						Port:     80,
						Path:     "/",
						PathType: "Prefix",
					},
				},
			}

			err := manager.CreateIngress(context.Background(), ingressConfig)
			if err != nil {
				t.Errorf("Expected successful ingress creation %d, got error: %v", i, err)
				return
			}
		}

		// Тест cache performance
		start := time.Now()
		for i := 0; i < 10; i++ {
			_, err := manager.GetIngress(context.Background(), fmt.Sprintf("perf-test-gateway-%d", i), "cinematique")
			if err != nil {
				t.Errorf("Expected successful cache retrieval %d, got error: %v", i, err)
				return
			}
		}
		cacheTime := time.Since(start)

		// Тест metrics
		metrics := manager.GetMetrics()
		createMetrics, exists := metrics["CreateIngress"]
		if !exists {
			t.Error("Expected CreateIngress metrics, got none")
		}
		if createMetrics.Count != 10 {
			t.Errorf("Expected 10 CreateIngress operations, got %d", createMetrics.Count)
		}

		getMetrics, exists := metrics["GetIngress"]
		if !exists {
			t.Error("Expected GetIngress metrics, got none")
		}
		if getMetrics.Count != 10 {
			t.Errorf("Expected 10 GetIngress operations, got %d", getMetrics.Count)
		}

		// Cache should be fast (less than 10ms for 10 operations)
		if cacheTime > 10*time.Millisecond {
			t.Errorf("Expected cache operations to be fast (<10ms), got %v", cacheTime)
		}

		t.Logf("✅ Refactor Phase: Performance test passed - cache time: %v", cacheTime)
	})
}
