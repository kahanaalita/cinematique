package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestExtractToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	am := NewAuthMiddleware(nil, nil, false)

	t.Run("extracts bearer token from authorization header", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer header-token")
		c.Request = req

		assert.Equal(t, "header-token", am.extractToken(c))
	})

	t.Run("extracts token from cookie", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		req := httptest.NewRequest("GET", "/", nil)
		req.AddCookie(&http.Cookie{Name: "access_token", Value: "cookie-token"})
		c.Request = req

		assert.Equal(t, "cookie-token", am.extractToken(c))
	})

	t.Run("does not extract token from query string", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		req := httptest.NewRequest("GET", "/?token=query-token", nil)
		c.Request = req

		assert.Empty(t, am.extractToken(c))
	})
}
