package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RequestIDConfig конфигурация RequestID middleware
type RequestIDConfig struct {
	// HeaderName название заголовка для request ID
	HeaderName string
	// Generator функция генерации request ID
	Generator func() string
}

// DefaultRequestIDConfig возвращает стандартную конфигурацию
func DefaultRequestIDConfig() RequestIDConfig {
	return RequestIDConfig{
		HeaderName: "X-Request-ID",
		Generator:  defaultRequestIDGenerator,
	}
}

// RequestID создает middleware для добавления уникального ID к каждому запросу
func RequestID(config RequestIDConfig) gin.HandlerFunc {
	if config.HeaderName == "" {
		config.HeaderName = "X-Request-ID"
	}
	if config.Generator == nil {
		config.Generator = defaultRequestIDGenerator
	}

	return func(c *gin.Context) {
		// Проверяем существующий request ID в заголовке
		requestID := c.GetHeader(config.HeaderName)
		if requestID == "" {
			requestID = config.Generator()
		}

		// Сохраняем в контексте Gin
		c.Set("request_id", requestID)

		// Добавляем в заголовок ответа
		c.Header(config.HeaderName, requestID)

		// Добавляем в контекст запроса для логирования
		requestCtx := context.WithValue(c.Request.Context(), "request_id", requestID)
		c.Request = c.Request.WithContext(requestCtx)

		c.Next()
	}
}

// defaultRequestIDGenerator генерирует UUID v4 как request ID
func defaultRequestIDGenerator() string {
	return uuid.New().String()
}

// timestampRequestIDGenerator генерирует request ID на основе timestamp
func timestampRequestIDGenerator() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// GetRequestID извлекает request ID из контекста Gin
func GetRequestID(c *gin.Context) string {
	if requestID, exists := c.Get("request_id"); exists {
		if id, ok := requestID.(string); ok {
			return id
		}
	}
	return ""
}
