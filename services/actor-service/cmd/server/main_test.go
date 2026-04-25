package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/database"
	httpServer "cinematique/shared/pkg/http"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/metrics"
)

// TestConfigLoading tests configuration loading from environment variables
func TestConfigLoading(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key")
	os.Setenv("HTTP_PORT", "8081")
	os.Setenv("DB_HOST", "test-db")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("DB_NAME", "test_db")
	os.Setenv("KAFKA_BROKERS", "localhost:9093")
	defer func() {
		os.Unsetenv("HTTP_PORT")
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_PORT")
		os.Unsetenv("DB_NAME")
		os.Unsetenv("KAFKA_BROKERS")
	}()

	cfg, err := config.LoadConfig("actor-service")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if cfg.HTTP.Port != 8081 {
		t.Errorf("Expected HTTP port 8081, got %d", cfg.HTTP.Port)
	}
	if cfg.Database.Host != "test-db" {
		t.Errorf("Expected DB host 'test-db', got '%s'", cfg.Database.Host)
	}
	if cfg.Database.Port != 5433 {
		t.Errorf("Expected DB port 5433, got %d", cfg.Database.Port)
	}
}

// TestDatabaseConnection тестирует инициализацию подключения к базе данных
// Требует запущенный экземпляр PostgreSQL (testcontainers или docker-compose)
func TestDatabaseConnection(t *testing.T) {
	t.Skip("Requires running PostgreSQL - run with docker-compose up postgres")
}

// TestKafkaInitialization тестирует инициализацию Kafka producer/consumer
// Требует запущенный экземпляр Kafka (testcontainers или docker-compose)
func TestKafkaInitialization(t *testing.T) {
	t.Skip("Requires running Kafka - run with docker-compose up kafka")
}

// TestHTTPServerInitialization тестирует инициализацию HTTP сервера
func TestHTTPServerInitialization(t *testing.T) {
	cfg := config.HTTPConfig{
		Port:         8080,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	server := httpServer.NewServer(cfg)
	if server == nil {
		t.Fatal("Expected server to be initialized, got nil")
	}
	if server.Engine() == nil {
		t.Fatal("Expected Gin engine to be initialized, got nil")
	}
}

// TestLoggerInitialization тестирует инициализацию логгера
func TestLoggerInitialization(t *testing.T) {
	logCfg := logger.LogConfig{
		Level:      "info",
		Format:     "json",
		Service:    "actor-service",
		Production: false,
	}

	log, err := logger.InitLogger(logCfg)
	if err != nil {
		t.Fatalf("Failed to initialize logger: %v", err)
	}
	if log == nil {
		t.Fatal("Expected logger to be initialized, got nil")
	}
	defer log.Sync()
}

// TestMetricsInitialization тестирует инициализацию сборщика метрик
func TestMetricsInitialization(t *testing.T) {
	cfg := config.MonitoringConfig{
		Enabled:     true,
		MetricsPath: "/metrics",
	}
	metricsCollector := metrics.NewMetricsCollector(cfg)
	if metricsCollector == nil {
		t.Fatal("Expected metrics collector to be initialized, got nil")
	}

	// RegisterDefaultMetrics method doesn't exist, removing call
}

// TestServiceLifecycle тестирует полный жизненный цикл сервиса
// Интеграционный тест, требующий всей инфраструктуры (PostgreSQL, Redis, Kafka)
func TestServiceLifecycle(t *testing.T) {
	t.Skip("Integration test - requires full infrastructure stack")
}

// TestGracefulShutdown тестирует поведение graceful shutdown
// Интеграционный тест, требующий полной инфраструктуры
func TestGracefulShutdown(t *testing.T) {
	t.Skip("Integration test - requires full infrastructure stack")
}

// TestComponentIntegration тестирует интеграцию между компонентами
// Интеграционный тест, требующий PostgreSQL и Redis
func TestComponentIntegration(t *testing.T) {
	t.Skip("Integration test - requires PostgreSQL and Redis")
}

// TestHealthEndpoint тестирует эндпоинт /health
func TestHealthEndpoint(t *testing.T) {
	cfg := config.HTTPConfig{
		Port:         8092,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	server := httpServer.NewServer(cfg)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	server.Engine().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}

// TestReadyEndpoint тестирует эндпоинт /ready
func TestReadyEndpoint(t *testing.T) {
	cfg := config.HTTPConfig{
		Port:         8093,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	server := httpServer.NewServer(cfg)
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()
	server.Engine().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}

// TestMetricsEndpoint tests the /metrics endpoint
func TestMetricsEndpoint(t *testing.T) {
	cfg := config.HTTPConfig{
		Port:         8094,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	server := httpServer.NewServer(cfg)
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	server.Engine().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	contentType := rec.Header().Get("Content-Type")
	if contentType == "" {
		t.Error("Expected Content-Type header, got empty")
	}
}

// TestEnvironmentVariableDefaults tests default values when env vars are not set
func TestEnvironmentVariableDefaults(t *testing.T) {
	savedVars := make(map[string]string)
	envVars := []string{
		"HTTP_PORT", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD",
		"DB_NAME", "REDIS_HOST", "REDIS_PORT", "KAFKA_BROKERS",
	}
	for _, key := range envVars {
		savedVars[key] = os.Getenv(key)
		os.Unsetenv(key)
	}
	defer func() {
		for key, value := range savedVars {
			if value != "" {
				os.Setenv(key, value)
			}
		}
	}()

	cfg, err := config.LoadConfig("actor-service")
	if err != nil {
		t.Fatalf("Failed to load config with defaults: %v", err)
	}

	if cfg.HTTP.Port == 0 {
		t.Error("Expected default HTTP port to be set, got 0")
	}
	if cfg.Database.Host == "" {
		t.Error("Expected default DB host to be set, got empty string")
	}
}

// TestSignalHandling tests OS signal handling for graceful shutdown
// Integration test requiring full infrastructure
func TestSignalHandling(t *testing.T) {
	t.Skip("Integration test - requires full infrastructure stack")
}

// TestConcurrentRequests tests handling of concurrent HTTP requests
// Integration test requiring full infrastructure
func TestConcurrentRequests(t *testing.T) {
	t.Skip("Integration test - requires full infrastructure stack")
}

// TestDatabaseConnectionFailure tests behavior when database is unavailable
func TestDatabaseConnectionFailure(t *testing.T) {
	os.Setenv("DB_HOST", "invalid-host-that-does-not-exist")
	os.Setenv("DB_PORT", "9999")
	os.Setenv("DB_NAME", "nonexistent_db")
	os.Setenv("DB_USER", "invalid_user")
	os.Setenv("DB_PASSWORD", "invalid_password")
	defer func() {
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_PORT")
		os.Unsetenv("DB_NAME")
		os.Unsetenv("DB_USER")
		os.Unsetenv("DB_PASSWORD")
	}()

	cfg, err := config.LoadConfig("actor-service")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	_, err = database.NewConnection(cfg.Database)
	if err == nil {
		t.Error("Expected database connection to fail with invalid config, but it succeeded")
	}
}

// TestKafkaConnectionFailure tests behavior when Kafka is unavailable
// Tests that service can start even when Kafka is down
func TestKafkaConnectionFailure(t *testing.T) {
	t.Skip("Integration test - requires controlled Kafka environment")
}

// TestMigratorInitialization tests database migrator initialization
func TestMigratorInitialization(t *testing.T) {
	t.Skip("Requires running PostgreSQL - actor-service has built-in migrator")
}

// waitForServer waits for HTTP server to become ready
func waitForServer(url string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	client := &http.Client{Timeout: 1 * time.Second}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			resp, err := client.Get(url)
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					return nil
				}
			}
		}
	}
}

// createTestConfig returns test environment configuration
func createTestConfig() map[string]string {
	return map[string]string{
		"HTTP_PORT":      "8081",
		"DB_HOST":        "localhost",
		"DB_PORT":        "5432",
		"DB_USER":        "postgres",
		"DB_PASSWORD":    "password",
		"DB_NAME":        "test_actor_db",
		"DB_SSL_MODE":    "disable",
		"REDIS_HOST":     "localhost",
		"REDIS_PORT":     "6379",
		"KAFKA_BROKERS":  "localhost:9092",
		"KAFKA_GROUP_ID": "actor-service-test",
	}
}

// setEnvVars sets environment variables from map
func setEnvVars(vars map[string]string) {
	for key, value := range vars {
		os.Setenv(key, value)
	}
}

// unsetEnvVars unsets environment variables from map
func unsetEnvVars(vars map[string]string) {
	for key := range vars {
		os.Unsetenv(key)
	}
}
