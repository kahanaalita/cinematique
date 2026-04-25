package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"cinematique/shared/pkg/logger"
)

// RecoveryConfig конфигурация Recovery middleware
type RecoveryConfig struct {
	// Logger опциональный логгер
	Logger logger.Logger
	// EnableStackTrace включить stack trace в логи
	EnableStackTrace bool
}

// DefaultRecoveryConfig возвращает стандартную конфигурацию
func DefaultRecoveryConfig() RecoveryConfig {
	return RecoveryConfig{
		Logger:           nil,
		EnableStackTrace: true,
	}
}

// Recovery создает middleware для обработки паник
func Recovery(config RecoveryConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Получаем stack trace
				stack := debug.Stack()

				// Логируем панику
				if config.Logger != nil {
					logData := map[string]interface{}{
						"error":      fmt.Sprintf("%v", err),
						"method":     c.Request.Method,
						"path":       c.Request.URL.Path,
						"client_ip":  c.ClientIP(),
						"request_id": GetRequestID(c),
					}

					if config.EnableStackTrace {
						logData["stack_trace"] = string(stack)
					}

					config.Logger.Error("Panic recovered", fmt.Errorf("%v", err), logData)
				}

				// Возвращаем 500 ошибку
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error":      "Internal server error",
					"message":    "An unexpected error occurred",
					"request_id": GetRequestID(c),
				})
			}
		}()

		c.Next()
	}
}

// RecoveryWithLogger создает middleware с логгером
func RecoveryWithLogger(log logger.Logger) gin.HandlerFunc {
	config := DefaultRecoveryConfig()
	config.Logger = log
	return Recovery(config)
}
