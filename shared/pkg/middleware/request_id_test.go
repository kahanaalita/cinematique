package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("генерация нового request ID", func(t *testing.T) {
		config := DefaultRequestIDConfig()
		router := gin.New()
		router.Use(RequestID(config))
		router.GET("/test", func(c *gin.Context) {
			requestID := GetRequestID(c)
			assert.NotEmpty(t, requestID)
			c.String(http.StatusOK, requestID)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.NotEmpty(t, w.Header().Get("X-Request-ID"))
		assert.NotEmpty(t, w.Body.String())
	})

	t.Run("использование существующего request ID", func(t *testing.T) {
		config := DefaultRequestIDConfig()
		router := gin.New()
		router.Use(RequestID(config))
		router.GET("/test", func(c *gin.Context) {
			requestID := GetRequestID(c)
			c.String(http.StatusOK, requestID)
		})

		existingID := "test-request-id-123"
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("X-Request-ID", existingID)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, existingID, w.Header().Get("X-Request-ID"))
		assert.Equal(t, existingID, w.Body.String())
	})

	t.Run("кастомный генератор", func(t *testing.T) {
		customID := "custom-id-12345"
		config := RequestIDConfig{
			HeaderName: "X-Request-ID",
			Generator: func() string {
				return customID
			},
		}
		router := gin.New()
		router.Use(RequestID(config))
		router.GET("/test", func(c *gin.Context) {
			c.String(http.StatusOK, "ok")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, customID, w.Header().Get("X-Request-ID"))
	})

	t.Run("кастомное название заголовка", func(t *testing.T) {
		config := RequestIDConfig{
			HeaderName: "X-Custom-Request-ID",
			Generator:  defaultRequestIDGenerator,
		}
		router := gin.New()
		router.Use(RequestID(config))
		router.GET("/test", func(c *gin.Context) {
			c.String(http.StatusOK, "ok")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.NotEmpty(t, w.Header().Get("X-Custom-Request-ID"))
		assert.Empty(t, w.Header().Get("X-Request-ID"))
	})
}

func TestGetRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("получение request ID из контекста", func(t *testing.T) {
		config := DefaultRequestIDConfig()
		router := gin.New()
		router.Use(RequestID(config))

		var capturedID string
		router.GET("/test", func(c *gin.Context) {
			capturedID = GetRequestID(c)
			c.String(http.StatusOK, "ok")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.NotEmpty(t, capturedID)
		assert.Equal(t, capturedID, w.Header().Get("X-Request-ID"))
	})

	t.Run("пустой request ID когда middleware не применен", func(t *testing.T) {
		router := gin.New()

		var capturedID string
		router.GET("/test", func(c *gin.Context) {
			capturedID = GetRequestID(c)
			c.String(http.StatusOK, "ok")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Empty(t, capturedID)
	})
}

func TestDefaultRequestIDGenerator(t *testing.T) {
	id1 := defaultRequestIDGenerator()
	id2 := defaultRequestIDGenerator()

	assert.NotEmpty(t, id1)
	assert.NotEmpty(t, id2)
	assert.NotEqual(t, id1, id2, "каждый вызов должен генерировать уникальный ID")
}

func TestTimestampRequestIDGenerator(t *testing.T) {
	id1 := timestampRequestIDGenerator()
	id2 := timestampRequestIDGenerator()

	assert.NotEmpty(t, id1)
	assert.NotEmpty(t, id2)
	// IDs могут быть одинаковыми если вызваны очень быстро, но обычно разные
}
