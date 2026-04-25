package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"cinematique/shared/pkg/logger"
)

func TestRecovery(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("обработка паники", func(t *testing.T) {
		config := DefaultRecoveryConfig()
		router := gin.New()
		router.Use(Recovery(config))
		router.GET("/panic", func(c *gin.Context) {
			panic("test panic")
		})

		req := httptest.NewRequest(http.MethodGet, "/panic", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Contains(t, w.Body.String(), "Internal server error")
	})

	t.Run("нормальный запрос без паники", func(t *testing.T) {
		config := DefaultRecoveryConfig()
		router := gin.New()
		router.Use(Recovery(config))
		router.GET("/normal", func(c *gin.Context) {
			c.String(http.StatusOK, "ok")
		})

		req := httptest.NewRequest(http.MethodGet, "/normal", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "ok", w.Body.String())
	})

	t.Run("паника с request ID", func(t *testing.T) {
		config := DefaultRecoveryConfig()
		router := gin.New()
		router.Use(RequestID(DefaultRequestIDConfig()))
		router.Use(Recovery(config))
		router.GET("/panic", func(c *gin.Context) {
			panic("test panic with request id")
		})

		req := httptest.NewRequest(http.MethodGet, "/panic", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Contains(t, w.Body.String(), "request_id")
	})

	t.Run("recovery с логгером", func(t *testing.T) {
		log := logger.NewLogger(logger.Config{
			Level:  "info",
			Format: "json",
		})

		router := gin.New()
		router.Use(RecoveryWithLogger(log))
		router.GET("/panic", func(c *gin.Context) {
			panic("test panic with logger")
		})

		req := httptest.NewRequest(http.MethodGet, "/panic", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("stack trace отключен", func(t *testing.T) {
		config := RecoveryConfig{
			Logger:           nil,
			EnableStackTrace: false,
		}
		router := gin.New()
		router.Use(Recovery(config))
		router.GET("/panic", func(c *gin.Context) {
			panic("test panic without stack trace")
		})

		req := httptest.NewRequest(http.MethodGet, "/panic", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}
