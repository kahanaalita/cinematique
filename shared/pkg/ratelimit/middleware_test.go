package ratelimit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRateLimiter мок для RateLimiter
type MockRateLimiter struct {
	mock.Mock
}

func (m *MockRateLimiter) IsAllowed(ctx context.Context, userID, ip, endpoint string) (bool, error) {
	args := m.Called(ctx, userID, ip, endpoint)
	return args.Bool(0), args.Error(1)
}

func (m *MockRateLimiter) GetCurrentCount(ctx context.Context, userID, ip, endpoint string) (int, error) {
	args := m.Called(ctx, userID, ip, endpoint)
	return args.Int(0), args.Error(1)
}

func (m *MockRateLimiter) GetLimit() int {
	args := m.Called()
	return args.Int(0)
}

func (m *MockRateLimiter) GetWindow() time.Duration {
	args := m.Called()
	return args.Get(0).(time.Duration)
}

// TestMiddleware_Disabled проверяет что middleware пропускает запросы когда отключен
func TestMiddleware_Disabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockLimiter := new(MockRateLimiter)

	config := Config{
		Enabled: false,
		GetUserID: func(c *gin.Context) string {
			return "user123"
		},
	}

	router := gin.New()
	router.Use(Middleware(mockLimiter, config))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockLimiter.AssertNotCalled(t, "IsAllowed")
}

// TestMiddleware_AllowedRequest проверяет разрешенный запрос
func TestMiddleware_AllowedRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockLimiter := new(MockRateLimiter)

	config := Config{
		Enabled: true,
		GetUserID: func(c *gin.Context) string {
			return "user123"
		},
	}

	mockLimiter.On("IsAllowed", mock.Anything, "user123", mock.AnythingOfType("string"), "/test").Return(true, nil)
	mockLimiter.On("GetCurrentCount", mock.Anything, "user123", mock.AnythingOfType("string"), "/test").Return(5, nil)
	mockLimiter.On("GetLimit").Return(10)
	mockLimiter.On("GetWindow").Return(time.Minute)

	router := gin.New()
	router.Use(Middleware(mockLimiter, config))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "10", w.Header().Get("X-RateLimit-Limit"))
	assert.Equal(t, "5", w.Header().Get("X-RateLimit-Remaining"))
	mockLimiter.AssertExpectations(t)
}

// TestMiddleware_DeniedRequest проверяет отклоненный запрос
func TestMiddleware_DeniedRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockLimiter := new(MockRateLimiter)

	config := Config{
		Enabled: true,
		GetUserID: func(c *gin.Context) string {
			return "user123"
		},
	}

	mockLimiter.On("IsAllowed", mock.Anything, "user123", mock.AnythingOfType("string"), "/test").Return(false, nil)
	mockLimiter.On("GetCurrentCount", mock.Anything, "user123", mock.AnythingOfType("string"), "/test").Return(11, nil)
	mockLimiter.On("GetLimit").Return(10)
	mockLimiter.On("GetWindow").Return(time.Minute)

	router := gin.New()
	router.Use(Middleware(mockLimiter, config))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusTooManyRequests, w.Code)
	assert.Equal(t, "10", w.Header().Get("X-RateLimit-Limit"))
	assert.Equal(t, "0", w.Header().Get("X-RateLimit-Remaining"))
	mockLimiter.AssertExpectations(t)
}

// TestMiddleware_AnonymousUser проверяет обработку анонимного пользователя
func TestMiddleware_AnonymousUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockLimiter := new(MockRateLimiter)

	config := Config{
		Enabled: true,
		GetUserID: func(c *gin.Context) string {
			return ""
		},
	}

	mockLimiter.On("IsAllowed", mock.Anything, "anonymous", mock.AnythingOfType("string"), "/test").Return(true, nil)
	mockLimiter.On("GetCurrentCount", mock.Anything, "anonymous", mock.AnythingOfType("string"), "/test").Return(1, nil)
	mockLimiter.On("GetLimit").Return(10)
	mockLimiter.On("GetWindow").Return(time.Minute)

	router := gin.New()
	router.Use(Middleware(mockLimiter, config))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockLimiter.AssertExpectations(t)
}

// TestMiddleware_RestrictedEndpoints проверяет ограничение только определенных endpoints
func TestMiddleware_RestrictedEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockLimiter := new(MockRateLimiter)

	config := Config{
		Enabled:             true,
		RestrictedEndpoints: []string{"/api/restricted"},
		GetUserID: func(c *gin.Context) string {
			return "user123"
		},
	}

	router := gin.New()
	router.Use(Middleware(mockLimiter, config))
	router.GET("/api/public", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "public"})
	})
	router.GET("/api/restricted", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "restricted"})
	})

	// Публичный endpoint не должен проверяться
	req := httptest.NewRequest(http.MethodGet, "/api/public", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	mockLimiter.AssertNotCalled(t, "IsAllowed")

	// Ограниченный endpoint должен проверяться
	mockLimiter.On("IsAllowed", mock.Anything, "user123", mock.AnythingOfType("string"), "/api/restricted").Return(true, nil)
	mockLimiter.On("GetCurrentCount", mock.Anything, "user123", mock.AnythingOfType("string"), "/api/restricted").Return(1, nil)
	mockLimiter.On("GetLimit").Return(10)
	mockLimiter.On("GetWindow").Return(time.Minute)

	req = httptest.NewRequest(http.MethodGet, "/api/restricted", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	mockLimiter.AssertExpectations(t)
}

// TestGetClientIP проверяет извлечение IP адреса клиента
func TestGetClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		headers        map[string]string
		expectedPrefix string
	}{
		{
			name: "X-Forwarded-For header",
			headers: map[string]string{
				"X-Forwarded-For": "203.0.113.1, 198.51.100.1",
			},
			expectedPrefix: "203.0.113.1",
		},
		{
			name: "X-Real-IP header",
			headers: map[string]string{
				"X-Real-IP": "203.0.113.2",
			},
			expectedPrefix: "203.0.113.2",
		},
		{
			name: "X-Client-IP header",
			headers: map[string]string{
				"X-Client-IP": "203.0.113.3",
			},
			expectedPrefix: "203.0.113.3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			var capturedIP string
			router.GET("/test", func(c *gin.Context) {
				capturedIP = getClientIP(c)
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedPrefix, capturedIP)
		})
	}
}
