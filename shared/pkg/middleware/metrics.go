package middleware

import (
	"time"

	"github.com/gin-gonic/gin"

	"cinematique/shared/pkg/logger"
)

// MetricsConfig конфигурация Metrics middleware
type MetricsConfig struct {
	// SkipPaths пути которые не нужно логировать
	SkipPaths []string
	// Logger опциональный логгер
	Logger logger.Logger
}

// DefaultMetricsConfig возвращает стандартную конфигурацию
func DefaultMetricsConfig() MetricsConfig {
	return MetricsConfig{
		SkipPaths: []string{"/health", "/ready", "/metrics"},
		Logger:    nil,
	}
}

// Metrics создает middleware для сбора метрик HTTP запросов
func Metrics(config MetricsConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Проверяем нужно ли пропустить этот путь
		path := c.Request.URL.Path
		for _, skipPath := range config.SkipPaths {
			if path == skipPath {
				c.Next()
				return
			}
		}

		start := time.Now()

		c.Next()

		duration := time.Since(start)

		// Логируем метрики
		if config.Logger != nil {
			config.Logger.Info("HTTP request completed", map[string]interface{}{
				"method":      c.Request.Method,
				"path":        path,
				"status":      c.Writer.Status(),
				"duration":    duration.String(),
				"duration_ms": duration.Milliseconds(),
				"client_ip":   c.ClientIP(),
				"user_agent":  c.Request.UserAgent(),
				"request_id":  GetRequestID(c),
			})
		}

		// Prometheus metrics интегрированы через shared/pkg/metrics
	}
}

// MetricsWithLogger создает middleware с логгером
func MetricsWithLogger(log logger.Logger) gin.HandlerFunc {
	config := DefaultMetricsConfig()
	config.Logger = log
	return Metrics(config)
}
