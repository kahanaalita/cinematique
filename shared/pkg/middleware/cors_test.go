package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("стандартная конфигурация", func(t *testing.T) {
		config := DefaultCORSConfig()
		router := gin.New()
		router.Use(CORS(config))
		router.GET("/test", func(c *gin.Context) {
			c.String(http.StatusOK, "ok")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Origin", "http://example.com")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
		assert.Contains(t, w.Header().Get("Access-Control-Allow-Methods"), "GET")
		assert.Contains(t, w.Header().Get("Access-Control-Allow-Methods"), "POST")
	})

	t.Run("preflight запрос", func(t *testing.T) {
		config := DefaultCORSConfig()
		router := gin.New()
		router.Use(CORS(config))
		router.POST("/test", func(c *gin.Context) {
			c.String(http.StatusOK, "ok")
		})

		req := httptest.NewRequest(http.MethodOptions, "/test", nil)
		req.Header.Set("Origin", "http://example.com")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("конкретные origins", func(t *testing.T) {
		config := CORSConfig{
			AllowOrigins: []string{"http://example.com", "http://test.com"},
			AllowMethods: []string{"GET", "POST"},
		}
		router := gin.New()
		router.Use(CORS(config))
		router.GET("/test", func(c *gin.Context) {
			c.String(http.StatusOK, "ok")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Origin", "http://example.com")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "http://example.com", w.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("credentials enabled", func(t *testing.T) {
		config := CORSConfig{
			AllowOrigins:     []string{"*"},
			AllowCredentials: true,
		}
		router := gin.New()
		router.Use(CORS(config))
		router.GET("/test", func(c *gin.Context) {
			c.String(http.StatusOK, "ok")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, "true", w.Header().Get("Access-Control-Allow-Credentials"))
	})
}

func TestContains(t *testing.T) {
	t.Run("элемент присутствует", func(t *testing.T) {
		slice := []string{"a", "b", "c"}
		assert.True(t, contains(slice, "b"))
	})

	t.Run("элемент отсутствует", func(t *testing.T) {
		slice := []string{"a", "b", "c"}
		assert.False(t, contains(slice, "d"))
	})

	t.Run("пустой слайс", func(t *testing.T) {
		slice := []string{}
		assert.False(t, contains(slice, "a"))
	})
}

func TestJoinStrings(t *testing.T) {
	t.Run("несколько элементов", func(t *testing.T) {
		slice := []string{"a", "b", "c"}
		result := joinStrings(slice, ", ")
		assert.Equal(t, "a, b, c", result)
	})

	t.Run("один элемент", func(t *testing.T) {
		slice := []string{"a"}
		result := joinStrings(slice, ", ")
		assert.Equal(t, "a", result)
	})

	t.Run("пустой слайс", func(t *testing.T) {
		slice := []string{}
		result := joinStrings(slice, ", ")
		assert.Equal(t, "", result)
	})
}
