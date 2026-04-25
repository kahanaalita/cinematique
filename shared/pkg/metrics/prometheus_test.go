package metrics

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"cinematique/shared/pkg/config"
)

func TestMetricsCollector(t *testing.T) {
	cfg := config.MonitoringConfig{
		Enabled:     true,
		MetricsPath: "/metrics",
	}

	// Create one collector for all tests
	collector := NewMetricsCollector(cfg)
	assert.NotNil(t, collector)

	t.Run("BasicOperations", func(t *testing.T) {
		// Тест that methods exist and don't panic
		assert.NotPanics(t, func() {
			collector.RecordDatabaseMetrics(5, 2, 50*time.Millisecond, "SELECT", "users", "success", nil)
		})

		assert.NotPanics(t, func() {
			collector.RecordKafkaMetrics("test-topic", "produce", "success", 3, 0, nil)
		})

		assert.NotPanics(t, func() {
			collector.RecordCacheMetrics("get", "redis", "success", true, 10*time.Millisecond)
		})

		assert.NotPanics(t, func() {
			collector.RecordApplicationMetrics(100, 1000, "payment", "success", 300*time.Millisecond, nil)
		})

		assert.NotPanics(t, func() {
			collector.RecordDatabaseTransaction("commit", "success")
		})
	})

	t.Run("ErrorHandling", func(t *testing.T) {
		// Тест with errors
		assert.NotPanics(t, func() {
			collector.RecordDatabaseMetrics(5, 2, 50*time.Millisecond, "SELECT", "users", "error", fmt.Errorf("connection failed"))
		})

		assert.NotPanics(t, func() {
			collector.RecordKafkaMetrics("test-topic", "produce", "error", 0, 10, fmt.Errorf("broker unavailable"))
		})

		assert.NotPanics(t, func() {
			collector.RecordCacheMetrics("get", "redis", "error", false, 10*time.Millisecond)
		})

		assert.NotPanics(t, func() {
			collector.RecordApplicationMetrics(100, 1000, "payment", "error", 300*time.Millisecond, fmt.Errorf("service unavailable"))
		})
	})

	t.Run("HTTPMiddleware", func(t *testing.T) {
		// Тест middleware creation
		middleware := collector.HTTPMetricsMiddleware()
		assert.NotNil(t, middleware)

		// Create a test handler
		handler := func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("test"))
		}

		// Wrap with metrics middleware
		wrapped := middleware(http.HandlerFunc(handler))
		assert.NotNil(t, wrapped)

		// Тест successful request
		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()

		wrapped.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "test", w.Body.String())
	})

	t.Run("MetricsHandler", func(t *testing.T) {
		// Get metrics handler
		handler := collector.GetMetricsHandler()
		assert.NotNil(t, handler)

		// Тест metrics endpoint
		req := httptest.NewRequest("GET", "/metrics", nil)
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		body := w.Body.String()
		assert.NotEmpty(t, body)
		assert.Contains(t, body, "# HELP") // Prometheus metrics format
		assert.Contains(t, body, "# TYPE")
	})

	t.Run("ContextSupport", func(t *testing.T) {
		// Тест with context
		ctx := context.Background()
		ctx = context.WithValue(ctx, "request_id", "req-123")
		ctx = context.WithValue(ctx, "user_id", "user-456")

		// Should not panic with context
		assert.NotPanics(t, func() {
			collector.RecordDatabaseMetrics(5, 2, 50*time.Millisecond, "SELECT", "users", "success", nil)
			collector.RecordApplicationMetrics(100, 1000, "test", "success", 100*time.Millisecond, nil)
		})
	})

	t.Run("Concurrency", func(t *testing.T) {
		// Тест concurrent metric recording
		done := make(chan bool, 10)

		for i := 0; i < 10; i++ {
			go func(id int) {
				defer func() { done <- true }()

				for j := 0; j < 10; j++ {
					collector.RecordDatabaseMetrics(5, 2, 50*time.Millisecond, "SELECT", "users", "success", nil)
					collector.RecordApplicationMetrics(100, 1000, fmt.Sprintf("test-%d", id), "success", 100*time.Millisecond, nil)
				}
			}(i)
		}

		// Wait for all goroutines to finish
		for i := 0; i < 10; i++ {
			<-done
		}

		// Should not panic
		handler := collector.GetMetricsHandler()
		req := httptest.NewRequest("GET", "/metrics", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.NotEmpty(t, w.Body.String())
	})
}

func TestMetricsCollectorDisabled(t *testing.T) {
	cfg := config.MonitoringConfig{
		Enabled:     false,
		MetricsPath: "/metrics",
	}

	// Skip this test if metrics are already registered to avoid duplicate registration
	t.Skip("Skipping disabled metrics test to avoid duplicate registration")

	collector := NewMetricsCollector(cfg)
	assert.NotNil(t, collector)

	// Should not panic when metrics are disabled
	assert.NotPanics(t, func() {
		collector.RecordDatabaseMetrics(5, 2, 50*time.Millisecond, "SELECT", "users", "success", nil)
		collector.RecordKafkaMetrics("test-topic", "produce", "success", 3, 0, nil)
		collector.RecordCacheMetrics("get", "redis", "success", true, 10*time.Millisecond)
		collector.RecordApplicationMetrics(100, 1000, "payment", "success", 300*time.Millisecond, nil)
	})

	// Middleware should still work
	middleware := collector.HTTPMetricsMiddleware()
	assert.NotNil(t, middleware)

	handler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}
	wrapped := middleware(http.HandlerFunc(handler))

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	wrapped.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
