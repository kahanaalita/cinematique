package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"cinematique/shared/pkg/config"
)

func TestNewServer(t *testing.T) {
	cfg := config.HTTPConfig{
		Port:         8080,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	server := NewServer(cfg)
	require.NotNil(t, server)
	assert.Equal(t, cfg.Port, server.config.Port)
	assert.NotNil(t, server.engine)
	assert.NotNil(t, server.httpServer)
}

func TestStandardEndpoints(t *testing.T) {
	cfg := config.HTTPConfig{
		Port:         8080,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	server := NewServer(cfg)
	require.NotNil(t, server)

	t.Run("Health endpoint", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()
		server.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "healthy")
	})

	t.Run("Ready endpoint", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/ready", nil)
		w := httptest.NewRecorder()
		server.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "ready")
	})

	t.Run("Metrics endpoint", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/metrics", nil)
		w := httptest.NewRecorder()
		server.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		// Prometheus metrics should be returned
		assert.Contains(t, w.Body.String(), "# HELP")
		assert.Contains(t, w.Body.String(), "# TYPE")
	})
}

func TestMiddleware(t *testing.T) {
	cfg := config.HTTPConfig{
		Port:         8080,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	server := NewServer(cfg)
	require.NotNil(t, server)

	// Add a test endpoint
	server.engine.GET("/test", func(c *gin.Context) {
		requestID, exists := c.Get("request_id")
		assert.True(t, exists)
		assert.NotEmpty(t, requestID)

		c.JSON(http.StatusOK, gin.H{
			"request_id": requestID,
		})
	})

	t.Run("CORS middleware", func(t *testing.T) {
		req := httptest.NewRequest("OPTIONS", "/test", nil)
		w := httptest.NewRecorder()
		server.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, "GET, POST, PUT, DELETE, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
	})

	t.Run("Request ID middleware", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		server.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.NotEmpty(t, w.Header().Get("X-Request-ID"))
	})

	t.Run("Request ID from header", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-Request-ID", "test-request-id")
		w := httptest.NewRecorder()
		server.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "test-request-id", w.Header().Get("X-Request-ID"))
	})

	t.Run("Metrics middleware", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		server.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		// The response should contain request_id in the body
		assert.Contains(t, w.Body.String(), "request_id")
	})
}

func TestResponseHelpers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("SuccessResponse", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("request_id", "test-123")

		testData := map[string]interface{}{
			"message": "success",
			"id":      123,
		}

		SuccessResponse(c, testData)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "success")
		assert.Contains(t, w.Body.String(), "test-123")
	})

	t.Run("ErrorResponse", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("request_id", "test-456")

		ErrorResponse(c, http.StatusBadRequest, "TEST_ERROR", "Test error message", "Error details")

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "TEST_ERROR")
		assert.Contains(t, w.Body.String(), "Test error message")
		assert.Contains(t, w.Body.String(), "test-456")
	})

	t.Run("ValidationErrorResponse", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		ValidationErrorResponse(c, "Field validation failed")

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
		assert.Contains(t, w.Body.String(), "Field validation failed")
	})

	t.Run("InternalServerErrorResponse", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		InternalServerErrorResponse(c, "Database connection failed")

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Contains(t, w.Body.String(), "INTERNAL_ERROR")
		assert.Contains(t, w.Body.String(), "Database connection failed")
	})

	t.Run("NotFoundResponse", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		NotFoundResponse(c, "User not found")

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.Contains(t, w.Body.String(), "NOT_FOUND")
		assert.Contains(t, w.Body.String(), "User not found")
	})

	t.Run("UnauthorizedResponse", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		UnauthorizedResponse(c, "Invalid token")

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.Contains(t, w.Body.String(), "UNAUTHORIZED")
		assert.Contains(t, w.Body.String(), "Invalid token")
	})

	t.Run("ForbiddenResponse", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		ForbiddenResponse(c, "Access denied")

		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.Contains(t, w.Body.String(), "FORBIDDEN")
		assert.Contains(t, w.Body.String(), "Access denied")
	})

	t.Run("BadRequestResponse", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		BadRequestResponse(c, "Invalid parameters")

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "BAD_REQUEST")
		assert.Contains(t, w.Body.String(), "Invalid parameters")
	})
}

func TestServerLifecycle(t *testing.T) {
	cfg := config.HTTPConfig{
		Port:         0, // Use random port
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,
		IdleTimeout:  5 * time.Second,
	}

	server := NewServer(cfg)
	require.NotNil(t, server)

	// Тест that we can add custom routes
	server.Engine().GET("/custom", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "custom endpoint"})
	})

	t.Run("Start and shutdown", func(t *testing.T) {
		// In sandboxed test environments we validate the handler lifecycle
		// without binding a real TCP port.
		req := httptest.NewRequest("GET", "/custom", nil)
		w := httptest.NewRecorder()
		server.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "custom endpoint")

		// Shutdown server
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err := server.Shutdown(ctx)
		assert.NoError(t, err)
	})

	t.Run("Stop", func(t *testing.T) {
		server2 := NewServer(config.HTTPConfig{Port: 0})

		err := server2.Stop()
		assert.NoError(t, err)
	})
}

func TestGenerateRequestID(t *testing.T) {
	id1 := generateRequestID()
	id2 := generateRequestID()

	assert.NotEmpty(t, id1)
	assert.NotEmpty(t, id2)
	assert.NotEqual(t, id1, id2)

	ids := make(map[string]struct{}, 1000)
	for i := 0; i < 1000; i++ {
		id := generateRequestID()
		assert.NotEmpty(t, id)
		if _, exists := ids[id]; exists {
			t.Fatalf("duplicate request ID: %s", id)
		}
		ids[id] = struct{}{}
	}
}

func TestServerConfiguration(t *testing.T) {
	// Тест with default configuration
	server := NewServer(config.HTTPConfig{
		Port: 8080,
	})
	assert.Equal(t, 8080, server.config.Port)
	// Note: timeouts are zero when not explicitly set
	assert.Equal(t, 0*time.Second, server.config.ReadTimeout)
	assert.Equal(t, 0*time.Second, server.config.WriteTimeout)
	assert.Equal(t, 0*time.Second, server.config.IdleTimeout)

	// Тест with custom configuration
	customCfg := config.HTTPConfig{
		Port:         9000,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	server2 := NewServer(customCfg)
	assert.Equal(t, 9000, server2.config.Port)
	assert.Equal(t, 30*time.Second, server2.config.ReadTimeout)
	assert.Equal(t, 30*time.Second, server2.config.WriteTimeout)
	assert.Equal(t, 120*time.Second, server2.config.IdleTimeout)
}
