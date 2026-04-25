package gateway

import (
	"context"
	"testing"
	"time"
)

func TestIngressConfiguration_GreenPhase(t *testing.T) {
	t.Run("Green_Phase_-_Basic_Configuration", func(t *testing.T) {
		// Green Phase: Test with working implementation
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()
		manager := NewIngressManager(controller, validator)

		config := &IngressConfig{
			Name:      "api-gateway-ingress",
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

		err := manager.CreateIngress(context.Background(), config)

		// Should succeed with working implementation
		if err != nil {
			t.Errorf("Expected successful ingress creation, got error: %v", err)
		}

		t.Log("✅ Green Phase: Basic configuration works")
	})

	t.Run("Green_Phase_-_TLS_Configuration", func(t *testing.T) {
		// Green Phase: Test TLS configuration
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()
		manager := NewIngressManager(controller, validator)

		tlsConfig := &TLSConfig{
			SecretName: "api-gateway-tls",
			Hosts:      []string{"api.cinematique.com", "www.cinematique.com"},
		}

		err := manager.ConfigureTLS(context.Background(), tlsConfig)

		// Should succeed with working implementation
		if err != nil {
			t.Errorf("Expected successful TLS configuration, got error: %v", err)
		}

		t.Log("✅ Green Phase: TLS configuration works")
	})

	t.Run("Green_Phase_-_Routing_Rules", func(t *testing.T) {
		// Green Phase: Test routing rules
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()
		manager := NewIngressManager(controller, validator)

		rules := []RoutingRule{
			{
				Host: "api.cinematique.com",
				Paths: []PathRule{
					{
						Path:    "/api/v1/auth/*",
						Service: "auth-service",
						Port:    80,
						Timeout: 30 * time.Second,
					},
					{
						Path:    "/api/v1/movies/*",
						Service: "movie-service",
						Port:    80,
						Timeout: 30 * time.Second,
					},
					{
						Path:    "/api/v1/search/*",
						Service: "search-service",
						Port:    80,
						Timeout: 30 * time.Second,
					},
				},
			},
		}

		err := manager.UpdateRoutingRules(context.Background(), rules)

		// Should succeed with working implementation
		if err != nil {
			t.Errorf("Expected successful routing rules update, got error: %v", err)
		}

		t.Log("✅ Green Phase: Routing rules work")
	})

	t.Run("Green_Phase_-_Load_Balancing", func(t *testing.T) {
		// Green Phase: Test load balancing configuration
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()
		manager := NewIngressManager(controller, validator)

		lbConfig := &LoadBalancerConfig{
			Algorithm: "round_robin",
			SessionAffinity: &SessionAffinity{
				Type:           "ClientIP",
				TimeoutSeconds: 3600,
			},
			HealthCheck: &HealthCheck{
				Path:     "/health",
				Method:   "GET",
				Interval: 30 * time.Second,
				Timeout:  5 * time.Second,
			},
		}

		err := manager.ConfigureLoadBalancing(context.Background(), lbConfig)

		// Should succeed with working implementation
		if err != nil {
			t.Errorf("Expected successful load balancing configuration, got error: %v", err)
		}

		t.Log("✅ Green Phase: Load balancing works")
	})

	t.Run("Green_Phase_-_CORS_Configuration", func(t *testing.T) {
		// Green Phase: Test CORS configuration
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()
		manager := NewIngressManager(controller, validator)

		corsConfig := &CORSConfig{
			AllowedOrigins: []string{"https://cinematique.com", "https://www.cinematique.com"},
			AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders: []string{"Content-Type", "Authorization"},
			MaxAge:         86400,
		}

		err := manager.ConfigureCORS(context.Background(), corsConfig)

		// Should succeed with working implementation
		if err != nil {
			t.Errorf("Expected successful CORS configuration, got error: %v", err)
		}

		t.Log("✅ Green Phase: CORS configuration works")
	})

	t.Run("Green_Phase_-_Rate_Limiting", func(t *testing.T) {
		// Green Phase: Test rate limiting configuration
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()
		manager := NewIngressManager(controller, validator)

		rateLimitConfig := &RateLimitConfig{
			Rate:    100, // requests per second
			Burst:   200,
			KeyType: "IP",
			Paths:   []string{"/api/v1/*"},
		}

		err := manager.ConfigureRateLimiting(context.Background(), rateLimitConfig)

		// Should succeed with working implementation
		if err != nil {
			t.Errorf("Expected successful rate limiting configuration, got error: %v", err)
		}

		t.Log("✅ Green Phase: Rate limiting works")
	})
}

func TestIngressValidation_GreenPhase(t *testing.T) {
	t.Run("Green_Phase_-_Valid_Config", func(t *testing.T) {
		// Green Phase: Test valid configuration validation
		validator := NewDefaultIngressValidator()

		config := &IngressConfig{
			Name:      "test-ingress",
			Namespace: "test-namespace",
			Host:      "test.example.com",
			Services: []IngressService{
				{
					Name:     "test-service",
					Port:     80,
					Path:     "/",
					PathType: "Prefix",
				},
			},
		}

		valid, err := validator.ValidateConfig(config)

		// Should pass validation
		if err != nil {
			t.Errorf("Expected valid configuration, got error: %v", err)
		}
		if !valid {
			t.Error("Expected valid configuration, got invalid")
		}

		t.Log("✅ Green Phase: Valid configuration passes validation")
	})

	t.Run("Green_Phase_-_Valid_TLS_Config", func(t *testing.T) {
		// Green Phase: Test valid TLS configuration validation
		validator := NewDefaultIngressValidator()

		tlsConfig := &TLSConfig{
			SecretName: "test-tls-secret",
			Hosts:      []string{"test.example.com", "www.test.example.com"},
		}

		valid, err := validator.ValidateTLS(tlsConfig)

		// Should pass validation
		if err != nil {
			t.Errorf("Expected valid TLS configuration, got error: %v", err)
		}
		if !valid {
			t.Error("Expected valid TLS configuration, got invalid")
		}

		t.Log("✅ Green Phase: Valid TLS configuration passes validation")
	})

	t.Run("Green_Phase_-_Valid_Routing_Rules", func(t *testing.T) {
		// Green Phase: Test valid routing rules validation
		validator := NewDefaultIngressValidator()

		rules := []RoutingRule{
			{
				Host: "test.example.com",
				Paths: []PathRule{
					{
						Path:    "/api/v1/*",
						Service: "test-service",
						Port:    80,
						Timeout: 30 * time.Second,
					},
				},
			},
		}

		valid, err := validator.ValidateRouting(rules)

		// Should pass validation
		if err != nil {
			t.Errorf("Expected valid routing rules, got error: %v", err)
		}
		if !valid {
			t.Error("Expected valid routing rules, got invalid")
		}

		t.Log("✅ Green Phase: Valid routing rules pass validation")
	})
}

func TestIngressManager_Integration(t *testing.T) {
	t.Run("Green_Phase_-_Full_Integration", func(t *testing.T) {
		// Green Phase: Test full integration
		controller := NewKubernetesIngressController("cinematique")
		validator := NewDefaultIngressValidator()
		manager := NewIngressManager(controller, validator)

		// Create comprehensive ingress configuration
		config := &IngressConfig{
			Name:      "full-api-gateway",
			Namespace: "cinematique",
			Host:      "api.cinematique.com",
			Annotations: map[string]string{
				"kubernetes.io/ingress.class":    "nginx",
				"cert-manager.io/cluster-issuer": "letsencrypt-prod",
			},
			Labels: map[string]string{
				"app":  "cinematique",
				"tier": "gateway",
			},
			TLS: &TLSConfig{
				SecretName: "api-gateway-tls",
				Hosts:      []string{"api.cinematique.com"},
			},
			Services: []IngressService{
				{
					Name:     "api-gateway",
					Port:     80,
					Path:     "/",
					PathType: "Prefix",
					Weight:   100,
				},
			},
		}

		// Create ingress
		err := manager.CreateIngress(context.Background(), config)
		if err != nil {
			t.Errorf("Expected successful ingress creation, got error: %v", err)
		}

		// Configure advanced features
		lbConfig := &LoadBalancerConfig{
			Algorithm: "round_robin",
			SessionAffinity: &SessionAffinity{
				Type:           "ClientIP",
				TimeoutSeconds: 3600,
			},
		}

		err = manager.ConfigureLoadBalancing(context.Background(), lbConfig)
		if err != nil {
			t.Errorf("Expected successful load balancing configuration, got error: %v", err)
		}

		corsConfig := &CORSConfig{
			AllowedOrigins: []string{"https://cinematique.com"},
			AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders: []string{"Content-Type", "Authorization"},
			MaxAge:         86400,
		}

		err = manager.ConfigureCORS(context.Background(), corsConfig)
		if err != nil {
			t.Errorf("Expected successful CORS configuration, got error: %v", err)
		}

		rateLimitConfig := &RateLimitConfig{
			Rate:    100,
			Burst:   200,
			KeyType: "IP",
			Paths:   []string{"/api/v1/*"},
		}

		err = manager.ConfigureRateLimiting(context.Background(), rateLimitConfig)
		if err != nil {
			t.Errorf("Expected successful rate limiting configuration, got error: %v", err)
		}

		// Health check
		err = manager.HealthCheck(context.Background())
		if err != nil {
			t.Errorf("Expected successful health check, got error: %v", err)
		}

		t.Log("✅ Green Phase: Full integration test passed")
	})
}
