package logger

import (
	"context"
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var DefaultLogger *zap.Logger

// Config is a compatibility alias for packages that still use the older name.
type Config = LogConfig

// Logger is a small compatibility interface used by shared middleware.
type Logger interface {
	Debug(msg string, fields ...map[string]interface{})
	Info(msg string, fields ...map[string]interface{})
	Warn(msg string, fields ...map[string]interface{})
	Error(msg string, err error, fields ...map[string]interface{})
}

type compatLogger struct {
	base *zap.Logger
}

// LogConfig represents logger configuration
type LogConfig struct {
	Level      string `json:"level"`
	Format     string `json:"format"` // json or console
	Service    string `json:"service"`
	Production bool   `json:"production"`
}

// InitLogger initializes the global logger
func InitLogger(config LogConfig) (*zap.Logger, error) {
	var zapConfig zap.Config

	if config.Production {
		zapConfig = zap.NewProductionConfig()
	} else {
		zapConfig = zap.NewDevelopmentConfig()
	}

	// Set log level
	level, err := zap.ParseAtomicLevel(config.Level)
	if err != nil {
		level = zap.NewAtomicLevelAt(zapcore.InfoLevel)
	}
	zapConfig.Level = level

	// Set format
	if config.Format == "console" {
		zapConfig.Encoding = "console"
		zapConfig.EncoderConfig = zap.NewDevelopmentEncoderConfig()
	} else {
		zapConfig.Encoding = "json"
		zapConfig.EncoderConfig = zap.NewProductionEncoderConfig()
	}

	// Add service name to output
	zapConfig.OutputPaths = []string{"stdout"}
	if config.Service != "" {
		zapConfig.InitialFields = map[string]interface{}{
			"service": config.Service,
		}
	}

	logger, err := zapConfig.Build()
	if err != nil {
		return nil, fmt.Errorf("failed to build logger: %w", err)
	}

	DefaultLogger = logger
	return logger, nil
}

// GetLogger returns the default logger or creates a new one
func GetLogger() *zap.Logger {
	if DefaultLogger == nil {
		// Fallback to a basic logger
		logger, _ := InitLogger(LogConfig{
			Level:      "info",
			Format:     "json",
			Service:    "cinematique",
			Production: false,
		})
		return logger
	}
	return DefaultLogger
}

// NewLogger keeps older shared packages working without forcing them onto zap APIs.
func NewLogger(config Config) Logger {
	base, err := InitLogger(config)
	if err != nil {
		base = GetLogger()
	}
	return &compatLogger{base: base}
}

// WithContext adds context fields to logger
func WithContext(ctx context.Context) *zap.Logger {
	logger := GetLogger()

	// Add trace ID if available
	if traceID := getTraceID(ctx); traceID != "" {
		logger = logger.With(zap.String("trace_id", traceID))
	}

	// Add request ID if available
	if requestID := getRequestID(ctx); requestID != "" {
		logger = logger.With(zap.String("request_id", requestID))
	}

	// Add user ID if available
	if userID := getUserID(ctx); userID != "" {
		logger = logger.With(zap.String("user_id", userID))
	}

	return logger
}

// WithService adds service name to logger
func WithService(serviceName string) *zap.Logger {
	return GetLogger().With(zap.String("service", serviceName))
}

// WithFields adds multiple fields to logger
func WithFields(fields map[string]interface{}) *zap.Logger {
	logger := GetLogger()

	for k, v := range fields {
		switch val := v.(type) {
		case string:
			logger = logger.With(zap.String(k, val))
		case int:
			logger = logger.With(zap.Int(k, val))
		case int64:
			logger = logger.With(zap.Int64(k, val))
		case float64:
			logger = logger.With(zap.Float64(k, val))
		case bool:
			logger = logger.With(zap.Bool(k, val))
		default:
			logger = logger.With(zap.Any(k, val))
		}
	}

	return logger
}

// HTTPMiddleware creates a Gin middleware for logging HTTP requests
func HTTPMiddleware() gin.HandlerFunc {
	logger := GetLogger()

	return gin.LoggerWithConfig(gin.LoggerConfig{
		Formatter: func(param gin.LogFormatterParams) string {
			// Skip logging for health check endpoints
			if param.Path == "/health" || param.Path == "/ready" || param.Path == "/metrics" {
				return ""
			}

			logEntry := logger.With(
				zap.String("method", param.Method),
				zap.String("path", param.Path),
				zap.Int("status", param.StatusCode),
				zap.Duration("latency", param.Latency),
				zap.String("client_ip", param.ClientIP),
				zap.String("user_agent", param.Request.UserAgent()),
				zap.Int("body_size", param.BodySize),
			)

			// Add request ID from header if available
			if requestID := param.Request.Header.Get("X-Request-ID"); requestID != "" {
				logEntry = logEntry.With(zap.String("request_id", requestID))
			}

			// Add user ID from context if available
			if userID, exists := param.Keys["user_id"]; exists {
				if uid, ok := userID.(string); ok {
					logEntry = logEntry.With(zap.String("user_id", uid))
				}
			}

			if param.ErrorMessage != "" {
				logEntry.Error("HTTP request error",
					zap.String("error", param.ErrorMessage),
				)
			} else {
				logEntry.Info("HTTP request")
			}

			return "" // Return empty string since we're using zap logger
		},
		Output: os.Stdout,
	})
}

// RecoveryMiddleware creates a Gin middleware for panic recovery
func RecoveryMiddleware() gin.HandlerFunc {
	logger := GetLogger()

	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		logger.Error("Panic recovered",
			zap.Any("panic", recovered),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("client_ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
		)

		c.JSON(500, gin.H{
			"error": "Internal server error",
		})
	})
}

// Helper functions to extract context values
func getTraceID(ctx context.Context) string {
	if traceID := ctx.Value("trace_id"); traceID != nil {
		if id, ok := traceID.(string); ok {
			return id
		}
	}
	return ""
}

func getRequestID(ctx context.Context) string {
	if requestID := ctx.Value("request_id"); requestID != nil {
		if id, ok := requestID.(string); ok {
			return id
		}
	}
	return ""
}

func getUserID(ctx context.Context) string {
	if userID := ctx.Value("user_id"); userID != nil {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}

func (l *compatLogger) Debug(msg string, fields ...map[string]interface{}) {
	l.withFields(fields...).Debug(msg)
}

func (l *compatLogger) Info(msg string, fields ...map[string]interface{}) {
	l.withFields(fields...).Info(msg)
}

func (l *compatLogger) Warn(msg string, fields ...map[string]interface{}) {
	l.withFields(fields...).Warn(msg)
}

func (l *compatLogger) Error(msg string, err error, fields ...map[string]interface{}) {
	log := l.withFields(fields...)
	if err != nil {
		log.Error(msg, zap.Error(err))
		return
	}
	log.Error(msg)
}

func (l *compatLogger) withFields(fieldSets ...map[string]interface{}) *zap.Logger {
	if l == nil || l.base == nil {
		return GetLogger()
	}

	log := l.base
	for _, fieldSet := range fieldSets {
		if len(fieldSet) == 0 {
			continue
		}
		log = log.With(toZapFields(fieldSet)...)
	}

	return log
}

func toZapFields(fields map[string]interface{}) []zap.Field {
	zapFields := make([]zap.Field, 0, len(fields))
	for key, value := range fields {
		switch v := value.(type) {
		case string:
			zapFields = append(zapFields, zap.String(key, v))
		case int:
			zapFields = append(zapFields, zap.Int(key, v))
		case int64:
			zapFields = append(zapFields, zap.Int64(key, v))
		case float64:
			zapFields = append(zapFields, zap.Float64(key, v))
		case bool:
			zapFields = append(zapFields, zap.Bool(key, v))
		default:
			zapFields = append(zapFields, zap.Any(key, value))
		}
	}
	return zapFields
}

// Logging helpers for common operations
func LogDatabaseQuery(query string, duration float64, err error) {
	logger := GetLogger().With(
		zap.String("query", query),
		zap.Float64("duration_ms", duration),
	)

	if err != nil {
		logger.Error("Database query failed", zap.Error(err))
	} else {
		logger.Debug("Database query executed")
	}
}

func LogKafkaMessage(topic string, key string, err error) {
	logger := GetLogger().With(
		zap.String("topic", topic),
		zap.String("key", key),
	)

	if err != nil {
		logger.Error("Kafka message failed", zap.Error(err))
	} else {
		logger.Info("Kafka message processed")
	}
}

func LogCacheOperation(operation string, key string, hit bool) {
	logger := GetLogger().With(
		zap.String("operation", operation),
		zap.String("key", key),
		zap.Bool("hit", hit),
	)

	logger.Debug("Cache operation")
}

func LogExternalServiceCall(service string, endpoint string, duration float64, statusCode int, err error) {
	logger := GetLogger().With(
		zap.String("service", service),
		zap.String("endpoint", endpoint),
		zap.Float64("duration_ms", duration),
		zap.Int("status_code", statusCode),
	)

	if err != nil {
		logger.Error("External service call failed", zap.Error(err))
	} else if statusCode >= 400 {
		logger.Warn("External service call returned error status")
	} else {
		logger.Debug("External service call completed")
	}
}
