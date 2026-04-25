package ratelimit

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"cinematique/shared/pkg/logger"
)

// Middleware создает middleware для rate limiting с поддержкой логирования
func Middleware(limiter RateLimiter, config Config) gin.HandlerFunc {
	return MiddlewareWithLogger(limiter, config, nil)
}

// MiddlewareWithLogger создает middleware для rate limiting с логированием
func MiddlewareWithLogger(limiter RateLimiter, config Config, log logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		if log != nil {
			log.Debug("RateLimit middleware triggered", map[string]interface{}{
				"path": c.Request.URL.Path,
			})
		}

		// Если rate limiting отключен, пропускаем
		if !config.Enabled {
			if log != nil {
				log.Debug("Rate limiting disabled")
			}
			c.Next()
			return
		}

		// Проверяем, нужно ли ограничивать данный endpoint
		if len(config.RestrictedEndpoints) > 0 {
			currentPath := c.Request.URL.Path
			shouldLimit := false
			for _, endpoint := range config.RestrictedEndpoints {
				if strings.HasPrefix(currentPath, endpoint) {
					shouldLimit = true
					break
				}
			}
			if !shouldLimit {
				c.Next()
				return
			}
		}

		// Получаем user_id
		userID := ""
		if config.GetUserID != nil {
			userID = config.GetUserID(c)
		}
		if userID == "" {
			userID = "anonymous"
		}

		// Получаем IP адрес
		ip := getClientIP(c)

		// Получаем endpoint
		endpoint := c.Request.URL.Path

		// Проверяем лимит
		ctx := c.Request.Context()
		allowed, err := limiter.IsAllowed(ctx, userID, ip, endpoint)
		if err != nil {
			if log != nil {
				log.Error("Rate limiter error", err, map[string]interface{}{
					"user_id":  userID,
					"ip":       ip,
					"endpoint": endpoint,
				})
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Rate limiter error",
			})
			c.Abort()
			return
		}

		if !allowed {
			// Получаем текущий счетчик для информативности
			currentCount, _ := limiter.GetCurrentCount(ctx, userID, ip, endpoint)

			if log != nil {
				log.Warn("Rate limit exceeded", map[string]interface{}{
					"user_id":       userID,
					"ip":            ip,
					"endpoint":      endpoint,
					"current_count": currentCount,
					"limit":         limiter.GetLimit(),
				})
			}

			c.Header("X-RateLimit-Limit", strconv.Itoa(limiter.GetLimit()))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(limiter.GetWindow()).Unix(), 10))

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":         "Too many requests",
				"message":       fmt.Sprintf("Rate limit exceeded. Maximum %d requests per %v", limiter.GetLimit(), limiter.GetWindow()),
				"current_count": currentCount,
				"limit":         limiter.GetLimit(),
				"window":        limiter.GetWindow().String(),
				"retry_after":   int(limiter.GetWindow().Seconds()),
			})
			c.Abort()
			return
		}

		// Добавляем заголовки с информацией о лимитах
		currentCount, _ := limiter.GetCurrentCount(ctx, userID, ip, endpoint)
		remaining := limiter.GetLimit() - currentCount
		if remaining < 0 {
			remaining = 0
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(limiter.GetLimit()))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(limiter.GetWindow()).Unix(), 10))

		c.Next()
	}
}

// getClientIP извлекает IP адрес клиента
func getClientIP(c *gin.Context) string {
	// Проверяем заголовки прокси
	if ip := c.GetHeader("X-Forwarded-For"); ip != "" {
		// X-Forwarded-For может содержать несколько IP через запятую
		ips := strings.Split(ip, ",")
		return strings.TrimSpace(ips[0])
	}

	if ip := c.GetHeader("X-Real-IP"); ip != "" {
		return ip
	}

	if ip := c.GetHeader("X-Client-IP"); ip != "" {
		return ip
	}

	// Используем RemoteAddr как fallback
	ip := c.ClientIP()
	return ip
}
