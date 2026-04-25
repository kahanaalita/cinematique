package http

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"

	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/logger"
)

var requestIDCounter uint64

// HealthChecker interface для проверки зависимостей
type HealthChecker interface {
	Ping(ctx context.Context) error
}

// Server represents an HTTP server
type Server struct {
	config           config.HTTPConfig
	engine           *gin.Engine
	httpServer       *http.Server
	dbHealthCheck    HealthChecker
	redisHealthCheck HealthChecker
}

// NewServer creates a new HTTP server
func NewServer(cfg config.HTTPConfig) *Server {
	if cfg.Port == 0 {
		cfg.Port = 8080
	}

	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	engine := gin.New()

	// Add default middleware
	engine.Use(gin.Recovery())
	engine.Use(logger.HTTPMiddleware())
	engine.Use(corsMiddleware())
	engine.Use(requestIDMiddleware())
	engine.Use(metricsMiddleware())

	server := &Server{
		config: cfg,
		engine: engine,
		httpServer: &http.Server{
			Addr:         fmt.Sprintf(":%d", cfg.Port),
			Handler:      engine,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		},
	}

	// Add standard endpoints
	server.setupStandardEndpoints()

	return server
}

// setupStandardEndpoints adds standard health, ready, and metrics endpoints
func (s *Server) setupStandardEndpoints() {
	// Health endpoint - basic health check
	s.engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().UTC(),
			"service":   "cinematique",
		})
	})

	// Ready endpoint - проверяет готовность сервиса и его зависимостей
	s.engine.GET("/ready", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		checks := make(map[string]string)
		allReady := true

		// Проверка БД
		if s.dbHealthCheck != nil {
			if err := s.dbHealthCheck.Ping(ctx); err != nil {
				checks["database"] = fmt.Sprintf("unavailable: %v", err)
				allReady = false
			} else {
				checks["database"] = "ok"
			}
		}

		// Проверка Redis
		if s.redisHealthCheck != nil {
			if err := s.redisHealthCheck.Ping(ctx); err != nil {
				checks["redis"] = fmt.Sprintf("unavailable: %v", err)
				allReady = false
			} else {
				checks["redis"] = "ok"
			}
		}

		status := "ready"
		statusCode := http.StatusOK
		if !allReady {
			status = "not ready"
			statusCode = http.StatusServiceUnavailable
		}

		c.JSON(statusCode, gin.H{
			"status":    status,
			"timestamp": time.Now().UTC(),
			"service":   "cinematique",
			"checks":    checks,
		})
	})

	// Metrics endpoint for Prometheus
	s.engine.GET("/metrics", gin.WrapH(promhttp.Handler()))
}

// Engine returns the Gin engine for adding custom routes
func (s *Server) Engine() *gin.Engine {
	return s.engine
}

// SetHealthCheckers устанавливает health checkers для зависимостей
func (s *Server) SetHealthCheckers(db, redis HealthChecker) {
	s.dbHealthCheck = db
	s.redisHealthCheck = redis
}

// Start запускает the HTTP server
func (s *Server) Start() error {
	logger.GetLogger().Info("Starting HTTP server",
		zap.Int("port", s.config.Port),
		zap.Duration("read_timeout", s.config.ReadTimeout),
		zap.Duration("write_timeout", s.config.WriteTimeout),
		zap.Duration("idle_timeout", s.config.IdleTimeout),
	)

	return s.httpServer.ListenAndServe()
}

// StartWithTLS starts the HTTP server with TLS
func (s *Server) StartWithTLS(certFile, keyFile string) error {
	logger.GetLogger().Info("Starting HTTPS server",
		zap.Int("port", s.config.Port),
		zap.String("cert_file", certFile),
	)

	return s.httpServer.ListenAndServeTLS(certFile, keyFile)
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	logger.GetLogger().Info("Shutting down HTTP server")

	return s.httpServer.Shutdown(ctx)
}

// Stop immediately stops the server
func (s *Server) Stop() error {
	logger.GetLogger().Info("Stopping HTTP server")

	return s.httpServer.Close()
}

// corsMiddleware adds CORS headers
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-Request-ID")
		c.Header("Access-Control-Expose-Headers", "X-Request-ID")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// requestIDMiddleware adds a unique request ID to each request
func requestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}

		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)

		// Add request ID to logger context
		requestCtx := context.WithValue(c.Request.Context(), "request_id", requestID)
		c.Request = c.Request.WithContext(requestCtx)

		c.Next()
	}
}

// metricsMiddleware collects basic HTTP metrics
func metricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start)

		// Log request details
		logger.WithContext(c.Request.Context()).Info("HTTP request completed",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("duration", duration),
			zap.String("client_ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
		)
	}
}

// generateRequestID generates a unique request ID
func generateRequestID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), atomic.AddUint64(&requestIDCounter, 1))
}

// Response represents a standard API response
type Response struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     *ErrorInfo  `json:"error,omitempty"`
	Metadata  *Metadata   `json:"metadata,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// ErrorInfo represents error information in API responses
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// Metadata represents response metadata
type Metadata struct {
	RequestID string `json:"request_id"`
	Version   string `json:"version,omitempty"`
}

// SuccessResponse creates a successful response
func SuccessResponse(c *gin.Context, data interface{}) {
	requestID, _ := c.Get("request_id")

	response := Response{
		Success: true,
		Data:    data,
		Metadata: &Metadata{
			RequestID: fmt.Sprintf("%v", requestID),
		},
		Timestamp: time.Now().UTC(),
	}

	c.JSON(http.StatusOK, response)
}

// ErrorResponse creates an error response
func ErrorResponse(c *gin.Context, statusCode int, code, message, details string) {
	requestID, _ := c.Get("request_id")

	response := Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
			Details: details,
		},
		Metadata: &Metadata{
			RequestID: fmt.Sprintf("%v", requestID),
		},
		Timestamp: time.Now().UTC(),
	}

	c.JSON(statusCode, response)
}

// ValidationErrorResponse creates a validation error response
func ValidationErrorResponse(c *gin.Context, details string) {
	ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Request validation failed", details)
}

// InternalServerErrorResponse creates an internal server error response
func InternalServerErrorResponse(c *gin.Context, details string) {
	ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error", details)
}

// NotFoundResponse creates a not found response
func NotFoundResponse(c *gin.Context, details string) {
	ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Resource not found", details)
}

// UnauthorizedResponse creates an unauthorized response
func UnauthorizedResponse(c *gin.Context, details string) {
	ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized access", details)
}

// ForbiddenResponse creates a forbidden response
func ForbiddenResponse(c *gin.Context, details string) {
	ErrorResponse(c, http.StatusForbidden, "FORBIDDEN", "Access forbidden", details)
}

// BadRequestResponse creates a bad request response
func BadRequestResponse(c *gin.Context, details string) {
	ErrorResponse(c, http.StatusBadRequest, "BAD_REQUEST", "Bad request", details)
}
