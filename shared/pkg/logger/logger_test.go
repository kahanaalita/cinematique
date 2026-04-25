package logger

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestInitLogger(t *testing.T) {
	tests := []struct {
		name    string
		config  LogConfig
		wantErr bool
	}{
		{
			name: "production config",
			config: LogConfig{
				Level:      "info",
				Format:     "json",
				Service:    "test-service",
				Production: true,
			},
			wantErr: false,
		},
		{
			name: "development config",
			config: LogConfig{
				Level:      "debug",
				Format:     "console",
				Service:    "test-service",
				Production: false,
			},
			wantErr: false,
		},
		{
			name: "invalid log level",
			config: LogConfig{
				Level:      "invalid",
				Format:     "json",
				Service:    "test-service",
				Production: false,
			},
			wantErr: false, // Falls back to info
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := InitLogger(tt.config)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.NotNil(t, DefaultLogger)
		})
	}
}

func TestGetLogger(t *testing.T) {
	// Initialize with a simple config
	_, err := InitLogger(LogConfig{
		Level:      "info",
		Format:     "console",
		Service:    "test-service",
		Production: false,
	})
	assert.NoError(t, err)

	logger := GetLogger()
	assert.NotNil(t, logger)
	assert.Equal(t, DefaultLogger, logger)
}

func TestWithContext(t *testing.T) {
	_, err := InitLogger(LogConfig{
		Level:      "info",
		Format:     "console",
		Service:    "test-service",
		Production: false,
	})
	assert.NoError(t, err)

	ctx := context.Background()
	ctx = context.WithValue(ctx, "trace_id", "trace-123")
	ctx = context.WithValue(ctx, "request_id", "req-456")

	logger := WithContext(ctx)
	assert.NotNil(t, logger)

	// Тест logging doesn't panic
	assert.NotPanics(t, func() {
		logger.Info("test message")
	})
}

func TestWithService(t *testing.T) {
	_, err := InitLogger(LogConfig{
		Level:      "info",
		Format:     "console",
		Service:    "test-service",
		Production: false,
	})
	assert.NoError(t, err)

	logger := WithService("test-service")
	assert.NotNil(t, logger)

	// Тест logging doesn't panic
	assert.NotPanics(t, func() {
		logger.Info("test message")
	})
}

func TestWithFields(t *testing.T) {
	_, err := InitLogger(LogConfig{
		Level:      "info",
		Format:     "console",
		Service:    "test-service",
		Production: false,
	})
	assert.NoError(t, err)

	logger := WithFields(map[string]interface{}{
		"component": "test",
		"user_id":   42,
	})
	assert.NotNil(t, logger)

	// Тест logging doesn't panic
	assert.NotPanics(t, func() {
		logger.Info("test message")
	})
}

func TestHTTPMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	_, err := InitLogger(LogConfig{
		Level:      "info",
		Format:     "console",
		Service:    "test-service",
		Production: false,
	})
	assert.NoError(t, err)

	// Create a test router with middleware
	router := gin.New()
	router.Use(HTTPMiddleware())

	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "test"})
	})

	// Skip health endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Тест regular endpoint
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("User-Agent", "test-agent")
	w := httptest.NewRecorder()

	assert.NotPanics(t, func() {
		router.ServeHTTP(w, req)
	})

	assert.Equal(t, 200, w.Code)
}

func TestRecoveryMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	_, err := InitLogger(LogConfig{
		Level:      "info",
		Format:     "console",
		Service:    "test-service",
		Production: false,
	})
	assert.NoError(t, err)

	// Create a test router with middleware
	router := gin.New()
	router.Use(RecoveryMiddleware())

	router.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})

	router.GET("/ok", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	// Тест panic recovery
	req := httptest.NewRequest("GET", "/panic", nil)
	w := httptest.NewRecorder()

	// Should not panic due to recovery middleware
	assert.NotPanics(t, func() {
		router.ServeHTTP(w, req)
	})

	// Тест normal request
	req = httptest.NewRequest("GET", "/ok", nil)
	w = httptest.NewRecorder()

	assert.NotPanics(t, func() {
		router.ServeHTTP(w, req)
	})

	assert.Equal(t, 200, w.Code)
}

func TestLoggingHelpers(t *testing.T) {
	_, err := InitLogger(LogConfig{
		Level:      "info",
		Format:     "console",
		Service:    "test-service",
		Production: false,
	})
	assert.NoError(t, err)

	t.Run("LogDatabaseQuery", func(t *testing.T) {
		assert.NotPanics(t, func() {
			LogDatabaseQuery("SELECT * FROM users", 50.5, nil)
		})
	})

	t.Run("LogDatabaseQueryError", func(t *testing.T) {
		assert.NotPanics(t, func() {
			LogDatabaseQuery("SELECT * FROM users", 50.5, assert.AnError)
		})
	})

	t.Run("LogKafkaMessage", func(t *testing.T) {
		assert.NotPanics(t, func() {
			LogKafkaMessage("test-topic", "test-key", nil)
		})
	})

	t.Run("LogCacheOperation", func(t *testing.T) {
		assert.NotPanics(t, func() {
			LogCacheOperation("get", "test-key", true)
		})
	})

	t.Run("LogExternalServiceCall", func(t *testing.T) {
		assert.NotPanics(t, func() {
			LogExternalServiceCall("payment-service", "/charge", 150.0, 200, nil)
		})
	})
}

func TestContextHelpers(t *testing.T) {
	ctx := context.Background()

	t.Run("getTraceID", func(t *testing.T) {
		ctx = context.WithValue(ctx, "trace_id", "trace-123")
		traceID := getTraceID(ctx)
		assert.Equal(t, "trace-123", traceID)

		// Тест missing trace ID
		ctx2 := context.Background()
		traceID2 := getTraceID(ctx2)
		assert.Empty(t, traceID2)
	})

	t.Run("getRequestID", func(t *testing.T) {
		ctx = context.WithValue(ctx, "request_id", "req-456")
		requestID := getRequestID(ctx)
		assert.Equal(t, "req-456", requestID)

		// Тест missing request ID
		ctx2 := context.Background()
		requestID2 := getRequestID(ctx2)
		assert.Empty(t, requestID2)
	})

	t.Run("getUserID", func(t *testing.T) {
		ctx = context.WithValue(ctx, "user_id", "user-789")
		userID := getUserID(ctx)
		assert.Equal(t, "user-789", userID)

		// Тест missing user ID
		ctx2 := context.Background()
		userID2 := getUserID(ctx2)
		assert.Empty(t, userID2)
	})
}

func TestLoggerLevels(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error", "dpanic", "panic", "fatal"}

	for _, level := range levels {
		t.Run("level_"+level, func(t *testing.T) {
			_, err := InitLogger(LogConfig{
				Level:      level,
				Format:     "console",
				Service:    "test-service",
				Production: false,
			})
			assert.NoError(t, err)

			logger := GetLogger()
			assert.NotNil(t, logger)

			// Тест each log level doesn't panic
			assert.NotPanics(t, func() {
				switch level {
				case "debug":
					logger.Debug("debug message")
				case "info":
					logger.Info("info message")
				case "warn":
					logger.Warn("warn message")
				case "error":
					logger.Error("error message")
				}
			})
		})
	}
}
