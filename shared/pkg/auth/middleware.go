package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"cinematique/shared/pkg/logger"
)

// AuthMiddleware provides JWT authentication middleware
type AuthMiddleware struct {
	validator *TokenValidator
	blacklist TokenBlacklist
	roleBased bool
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(validator *TokenValidator, blacklist TokenBlacklist, roleBased bool) *AuthMiddleware {
	return &AuthMiddleware{
		validator: validator,
		blacklist: blacklist,
		roleBased: roleBased,
	}
}

// RequireAuth creates middleware that requires authentication
func (am *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return am.authenticate(false, "")
}

// RequireRole creates middleware that requires authentication and specific role
func (am *AuthMiddleware) RequireRole(role string) gin.HandlerFunc {
	return am.authenticate(true, role)
}

// RequireAnyRole создает middleware, который требует аутентификацию и любую из указанных ролей
func (am *AuthMiddleware) RequireAnyRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if am.validator.ShouldSkipPath(c.Request.URL.Path) {
			c.Next()
			return
		}

		token := am.extractToken(c)
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token required"})
			c.Abort()
			return
		}

		claims, err := am.validator.ValidateToken(token)
		if err != nil {
			logger.WithContext(c.Request.Context()).Warn("Invalid token",
				zap.Error(err),
				zap.String("path", c.Request.URL.Path),
			)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Check blacklist if available
		if am.blacklist != nil {
			isBlacklisted, err := am.blacklist.IsBlacklisted(c.Request.Context(), claims.ID)
			if err != nil {
				logger.WithContext(c.Request.Context()).Error("Error checking token blacklist",
					zap.Error(err),
					zap.String("token_id", claims.ID),
				)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Error validating token"})
				c.Abort()
				return
			}

			if isBlacklisted {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Token has been revoked"})
				c.Abort()
				return
			}
		}

		// Check roles if required
		if len(roles) > 0 {
			hasRequiredRole := false
			for _, role := range roles {
				if claims.HasRole(role) {
					hasRequiredRole = true
					break
				}
			}

			if !hasRequiredRole {
				c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
				c.Abort()
				return
			}
		}

		// Add user context
		am.addUserContext(c, claims)
		c.Next()
	}
}

// OptionalAuth создает middleware, который опционально извлекает информацию о пользователе, если токен присутствует
func (am *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := am.extractToken(c)
		if token == "" {
			c.Next()
			return
		}

		claims, err := am.validator.ValidateToken(token)
		if err != nil {
			// Don't abort the request, just continue without user context
			logger.WithContext(c.Request.Context()).Debug("Optional auth failed",
				zap.Error(err),
				zap.String("path", c.Request.URL.Path),
			)
			c.Next()
			return
		}

		// Check blacklist if available
		if am.blacklist != nil {
			isBlacklisted, err := am.blacklist.IsBlacklisted(c.Request.Context(), claims.ID)
			if err != nil || isBlacklisted {
				// Don't abort, just continue without user context
				c.Next()
				return
			}
		}

		// Add user context
		am.addUserContext(c, claims)
		c.Next()
	}
}

// authenticate является основной логикой аутентификации
func (am *AuthMiddleware) authenticate(checkRole bool, requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if am.validator.ShouldSkipPath(c.Request.URL.Path) {
			c.Next()
			return
		}

		token := am.extractToken(c)
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token required"})
			c.Abort()
			return
		}

		claims, err := am.validator.ValidateToken(token)
		if err != nil {
			logger.WithContext(c.Request.Context()).Warn("Invalid token",
				zap.Error(err),
				zap.String("path", c.Request.URL.Path),
			)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Check blacklist if available
		if am.blacklist != nil {
			isBlacklisted, err := am.blacklist.IsBlacklisted(c.Request.Context(), claims.ID)
			if err != nil {
				logger.WithContext(c.Request.Context()).Error("Error checking token blacklist",
					zap.Error(err),
					zap.String("token_id", claims.ID),
				)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Error validating token"})
				c.Abort()
				return
			}

			if isBlacklisted {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Token has been revoked"})
				c.Abort()
				return
			}
		}

		// Check role if required
		if checkRole && requiredRole != "" {
			if !claims.HasRole(requiredRole) {
				logger.WithContext(c.Request.Context()).Warn("Insufficient permissions",
					zap.String("required_role", requiredRole),
					zap.Strings("user_roles", claims.Roles),
					zap.String("user_id", claims.UserID),
				)
				c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
				c.Abort()
				return
			}
		}

		// Add user context
		am.addUserContext(c, claims)
		c.Next()
	}
}

// extractToken extracts the JWT token from the request
func (am *AuthMiddleware) extractToken(c *gin.Context) string {
	// Try Authorization header first
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && parts[0] == "Bearer" {
			return parts[1]
		}
	}

	// Try cookie
	cookie, err := c.Cookie("access_token")
	if err == nil && cookie != "" {
		return cookie
	}

	return ""
}

// addUserContext adds user information to the request context
func (am *AuthMiddleware) addUserContext(c *gin.Context, claims *Claims) {
	// Add to Gin context
	c.Set("user_id", claims.UserID)
	c.Set("user_email", claims.Email)
	c.Set("user_roles", claims.Roles)
	c.Set("user_scope", claims.Scope)
	c.Set("token_claims", claims)

	// Add to request context for logging
	ctx := context.WithValue(c.Request.Context(), "user_id", claims.UserID)
	ctx = context.WithValue(ctx, "user_email", claims.Email)
	ctx = context.WithValue(ctx, "user_roles", claims.Roles)
	ctx = context.WithValue(ctx, "token_id", claims.ID)

	c.Request = c.Request.WithContext(ctx)

	logger.WithContext(c.Request.Context()).Debug("User authenticated",
		zap.String("user_id", claims.UserID),
		zap.String("user_email", claims.Email),
		zap.Strings("roles", claims.Roles),
	)
}

// GetUserFromContext extracts user information from the Gin context
func GetUserFromContext(c *gin.Context) *UserInfo {
	userID, exists := c.Get("user_id")
	if !exists {
		return nil
	}

	userEmail, _ := c.Get("user_email")
	roles, _ := c.Get("user_roles")
	scope, _ := c.Get("user_scope")
	claims, _ := c.Get("token_claims")

	// Convert roles to string slice
	var roleSlice []string
	if r, ok := roles.([]string); ok {
		roleSlice = r
	}

	// Convert scope to string slice
	var scopeSlice []string
	if s, ok := scope.([]string); ok {
		scopeSlice = s
	}

	return &UserInfo{
		UserID:   userID.(string),
		Email:    userEmail.(string),
		Roles:    roleSlice,
		Scope:    scopeSlice,
		Claims:   claims.(*Claims),
		IsAuthed: true,
	}
}

// UserInfo represents user information extracted from the request context
type UserInfo struct {
	UserID   string   `json:"user_id"`
	Email    string   `json:"email"`
	Roles    []string `json:"roles"`
	Scope    []string `json:"scope"`
	Claims   *Claims  `json:"claims,omitempty"`
	IsAuthed bool     `json:"is_authenticated"`
}

// HasRole checks if the user has the specified role
func (u *UserInfo) HasRole(role string) bool {
	if u == nil {
		return false
	}
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasScope checks if the user has the specified scope
func (u *UserInfo) HasScope(scope string) bool {
	if u == nil {
		return false
	}
	for _, s := range u.Scope {
		if s == scope {
			return true
		}
	}
	return false
}

// RequireOwnership создает middleware, который требует, чтобы пользователь владел ресурсом
func RequireOwnership(getResourceOwnerID func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := GetUserFromContext(c)
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		resourceOwnerID := getResourceOwnerID(c)
		if resourceOwnerID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Unable to determine resource ownership"})
			c.Abort()
			return
		}

		// Проверяем, владеет ли пользователь ресурсом или является администратором
		if user.UserID != resourceOwnerID && !user.HasRole("admin") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied: you don't own this resource"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RateLimitByUser создает middleware, который применяет ограничение частоты запросов для каждого пользователя
func RateLimitByUser(limiter UserRateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := GetUserFromContext(c)
		var key string

		if user != nil {
			key = "user:" + user.UserID
		} else {
			// Используем IP для неаутентифицированных запросов
			key = "ip:" + c.ClientIP()
		}

		allowed, resetTime, err := limiter.AllowRequest(key)
		if err != nil {
			logger.WithContext(c.Request.Context()).Error("Rate limiter error",
				zap.Error(err),
				zap.String("key", key),
			)
			// Продолжаем без ограничения частоты при ошибке
			c.Next()
			return
		}

		if !allowed {
			c.Header("X-RateLimit-Limit", limiter.GetLimit())
			c.Header("X-RateLimit-Reset", resetTime.Format(time.RFC3339))
			c.Header("Retry-After", resetTime.Sub(time.Now()).String())

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error_code": "RATE_LIMIT_EXCEEDED",
				"error":      "Too many requests",
				"message":    "Please try again later",
			})
			c.Abort()
			return
		}

		c.Header("X-RateLimit-Limit", limiter.GetLimit())
		c.Next()
	}
}

// UserRateLimiter interface for user-specific rate limiting
type UserRateLimiter interface {
	AllowRequest(key string) (bool, time.Time, error)
	GetLimit() string
}
