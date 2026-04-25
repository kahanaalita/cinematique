package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"cinematique/services/auth-service/internal/auth"
	"cinematique/shared/pkg/errors"
)

// AuthHandler - обработчик HTTP запросов для аутентификации
type AuthHandler struct {
	authService auth.AuthServiceInterface
}

// NewAuthHandler - создает новый обработчик аутентификации
func NewAuthHandler(authService auth.AuthServiceInterface) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Register - обработчик регистрации пользователя
func (h *AuthHandler) Register(c *gin.Context) {
	var req auth.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.authService.Register(req)
	if err != nil {
		switch err {
		case errors.ErrDuplicateKey:
			c.JSON(http.StatusConflict, gin.H{"error": "user already exists"})
		case errors.ErrWeakPassword:
			c.JSON(http.StatusBadRequest, gin.H{"error": "password is too weak"})
		case errors.ErrEmptyRequiredField:
			c.JSON(http.StatusBadRequest, gin.H{"error": "required fields are missing"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, response)
}

// Login - обработчик логина пользователя
func (h *AuthHandler) Login(c *gin.Context) {
	var req auth.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.authService.Login(req)
	if err != nil {
		if err == errors.ErrInvalidCredentials {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		} else if err == errors.ErrEmptyRequiredField {
			c.JSON(http.StatusBadRequest, gin.H{"error": "required fields are missing"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, response)
}

// Logout - обработчик logout с ревокацией токена.
func (h *AuthHandler) Logout(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.authService.Logout(req.Token); err != nil {
		if err == errors.ErrInvalidToken || err == errors.ErrTokenExpired {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "logged_out"})
}

// ValidateToken - обработчик валидации токена
func (h *AuthHandler) ValidateToken(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.authService.ValidateToken(req.Token)
	if err != nil {
		if err == errors.ErrInvalidToken || err == errors.ErrTokenExpired {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid": true,
		"user":  user,
	})
}

// RefreshToken - обработчик обновления токена
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		if err == errors.ErrInvalidToken || err == errors.ErrTokenExpired {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, response)
}

// HealthCheck - проверка здоровья сервиса
func (h *AuthHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "auth-service",
	})
}

// ReadyCheck - проверка готовности сервиса.
func (h *AuthHandler) ReadyCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ready",
		"service": "auth-service",
	})
}

// ValidateKeycloakToken - обработчик валидации Keycloak токена
func (h *AuthHandler) ValidateKeycloakToken(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.authService.ValidateKeycloakToken(req.Token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid keycloak token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":  true,
		"user":   user,
		"source": "keycloak",
	})
}

// ValidateTokenUniversal - обработчик универсальной валидации токена
func (h *AuthHandler) ValidateTokenUniversal(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.authService.ValidateTokenUniversal(req.Token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	source := "local"
	if h.authService.IsKeycloakEnabled() {
		source = "auto"
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":  true,
		"user":   user,
		"source": source,
	})
}
