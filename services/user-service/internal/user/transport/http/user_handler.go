package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"cinematique/services/user-service/internal/user/domain"
	"cinematique/services/user-service/internal/user/service"
	"cinematique/shared/pkg/auth"
	httpshared "cinematique/shared/pkg/http"
	"cinematique/shared/pkg/logger"
)

// UserHandler обрабатывает HTTP-запросы для операций с пользователями
type UserHandler struct {
	userService    service.UserService
	jwtManager     *auth.JWTManager
	authMiddleware *auth.AuthMiddleware
	tokenBlacklist auth.TokenBlacklist
}

// NewUserHandler создает новый обработчик пользователей
func NewUserHandler(
	userService service.UserService,
	jwtManager *auth.JWTManager,
	tokenValidator *auth.TokenValidator,
	tokenBlacklist auth.TokenBlacklist,
) *UserHandler {
	return &UserHandler{
		userService:    userService,
		jwtManager:     jwtManager,
		authMiddleware: auth.NewAuthMiddleware(tokenValidator, tokenBlacklist, true),
		tokenBlacklist: tokenBlacklist,
	}
}

// RegisterRoutes регистрирует маршруты пользователей
func (h *UserHandler) RegisterRoutes(router *gin.Engine) {
	// Публичные маршруты
	public := router.Group("/api/v1/users")
	{
		public.POST("/register", h.Register)
		public.POST("/login", h.Login)
		public.POST("/refresh", h.RefreshToken)
		public.POST("/forgot-password", h.ForgotPassword)
		public.POST("/reset-password", h.ResetPassword)
		public.POST("/verify-email", h.VerifyEmail)
	}

	// Защищенные маршруты
	protected := router.Group("/api/v1/users")
	protected.Use(h.authMiddlewareFunc())
	{
		protected.GET("/me", h.GetCurrentUser)
		protected.PUT("/me", h.UpdateCurrentUser)
		protected.POST("/logout", h.Logout)
		protected.POST("/change-password", h.ChangePassword)
		protected.GET("/activities", h.GetUserActivities)
	}

	// Админ маршруты
	admin := router.Group("/api/v1/users")
	admin.Use(h.authMiddlewareFunc())
	admin.Use(h.requireRoleMiddleware(domain.RoleAdmin))
	{
		admin.GET("", h.ListUsers)
		admin.GET("/:id", h.GetUser)
		admin.PUT("/:id", h.UpdateUser)
		admin.DELETE("/:id", h.DeleteUser)
		admin.POST("/:id/activate", h.ActivateUser)
		admin.POST("/:id/deactivate", h.DeactivateUser)
		admin.PUT("/:id/roles", h.UpdateUserRoles)
		admin.GET("/stats", h.GetUserStats)
	}
}

// Register обрабатывает регистрацию пользователя
func (h *UserHandler) Register(c *gin.Context) {
	var req domain.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpshared.ValidationErrorResponse(c, err.Error())
		return
	}

	user, err := h.userService.CreateUser(c.Request.Context(), &req)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			httpshared.ErrorResponse(c, http.StatusConflict, "USER_EXISTS", err.Error(), "")
			return
		}
		if strings.Contains(err.Error(), "validation failed") {
			httpshared.ValidationErrorResponse(c, err.Error())
			return
		}
		httpshared.InternalServerErrorResponse(c, "Failed to create user")
		return
	}

	logger.GetLogger().Info("User registered successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
	)

	httpshared.SuccessResponse(c, gin.H{
		"user":    user,
		"message": "User registered successfully. Please check your email for verification.",
	})
}

// Login обрабатывает вход пользователя
func (h *UserHandler) Login(c *gin.Context) {
	var req domain.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpshared.ValidationErrorResponse(c, err.Error())
		return
	}

	response, err := h.userService.Login(c.Request.Context(), &req)
	if err != nil {
		if strings.Contains(err.Error(), "invalid credentials") || strings.Contains(err.Error(), "account is deactivated") {
			httpshared.UnauthorizedResponse(c, err.Error())
			return
		}
		httpshared.InternalServerErrorResponse(c, "Login failed")
		return
	}

	logger.GetLogger().Info("User logged in successfully",
		zap.String("user_id", response.User.ID.String()),
	)

	httpshared.SuccessResponse(c, response)
}

// RefreshToken обрабатывает обновление токена
func (h *UserHandler) RefreshToken(c *gin.Context) {
	var req domain.UserRefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpshared.ValidationErrorResponse(c, err.Error())
		return
	}

	response, err := h.userService.RefreshToken(c.Request.Context(), &req)
	if err != nil {
		httpshared.UnauthorizedResponse(c, "Invalid refresh token")
		return
	}

	httpshared.SuccessResponse(c, response)
}

// ForgotPassword обрабатывает запрос на восстановление пароля
func (h *UserHandler) ForgotPassword(c *gin.Context) {
	var req domain.UserForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpshared.ValidationErrorResponse(c, err.Error())
		return
	}

	err := h.userService.ForgotPassword(c.Request.Context(), &req)
	if err != nil {
		httpshared.InternalServerErrorResponse(c, "Failed to process password reset request")
		return
	}

	httpshared.SuccessResponse(c, gin.H{
		"message": "If an account with this email exists, a password reset link has been sent.",
	})
}

// ResetPassword обрабатывает сброс пароля
func (h *UserHandler) ResetPassword(c *gin.Context) {
	var req domain.UserResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpshared.ValidationErrorResponse(c, err.Error())
		return
	}

	err := h.userService.ResetPassword(c.Request.Context(), &req)
	if err != nil {
		if strings.Contains(err.Error(), "invalid or expired") {
			httpshared.BadRequestResponse(c, err.Error())
			return
		}
		httpshared.InternalServerErrorResponse(c, "Failed to reset password")
		return
	}

	httpshared.SuccessResponse(c, gin.H{
		"message": "Password reset successfully",
	})
}

// VerifyEmail обрабатывает подтверждение email
func (h *UserHandler) VerifyEmail(c *gin.Context) {
	var req domain.UserVerifyEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpshared.ValidationErrorResponse(c, err.Error())
		return
	}

	err := h.userService.VerifyEmail(c.Request.Context(), &req)
	if err != nil {
		if strings.Contains(err.Error(), "invalid or expired") {
			httpshared.BadRequestResponse(c, err.Error())
			return
		}
		httpshared.InternalServerErrorResponse(c, "Failed to verify email")
		return
	}

	httpshared.SuccessResponse(c, gin.H{
		"message": "Email verified successfully",
	})
}

// GetCurrentUser обрабатывает получение профиля текущего пользователя
func (h *UserHandler) GetCurrentUser(c *gin.Context) {
	userID, ok := h.resolveCurrentUserID(c)
	if !ok {
		return
	}

	user, err := h.userService.GetUser(c.Request.Context(), userID)
	if err != nil {
		httpshared.NotFoundResponse(c, "User not found")
		return
	}

	httpshared.SuccessResponse(c, user)
}

// UpdateCurrentUser обрабатывает обновление профиля текущего пользователя
func (h *UserHandler) UpdateCurrentUser(c *gin.Context) {
	userID, ok := h.resolveCurrentUserID(c)
	if !ok {
		return
	}

	var req domain.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpshared.ValidationErrorResponse(c, err.Error())
		return
	}

	user, err := h.userService.UpdateUser(c.Request.Context(), userID, &req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			httpshared.NotFoundResponse(c, "User not found")
			return
		}
		httpshared.InternalServerErrorResponse(c, "Failed to update user")
		return
	}

	httpshared.SuccessResponse(c, user)
}

// Logout обрабатывает выход пользователя из системы
func (h *UserHandler) Logout(c *gin.Context) {
	userID, ok := h.resolveCurrentUserID(c)
	if !ok {
		return
	}

	// Получить ID токена из claims
	tokenID := ""
	if claims, ok := c.Get("token_claims"); ok {
		if tokenClaims, ok := claims.(*auth.Claims); ok {
			tokenID = tokenClaims.ID
		}
	}

	err := h.userService.Logout(c.Request.Context(), userID, tokenID)
	if err != nil {
		httpshared.InternalServerErrorResponse(c, "Failed to logout")
		return
	}

	httpshared.SuccessResponse(c, gin.H{
		"message": "Logged out successfully",
	})
}

// ChangePassword обрабатывает смену пароля
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, ok := h.resolveCurrentUserID(c)
	if !ok {
		return
	}

	var req domain.UserChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpshared.ValidationErrorResponse(c, err.Error())
		return
	}

	err := h.userService.ChangePassword(c.Request.Context(), userID, &req)
	if err != nil {
		if strings.Contains(err.Error(), "incorrect") {
			httpshared.BadRequestResponse(c, err.Error())
			return
		}
		httpshared.InternalServerErrorResponse(c, "Failed to change password")
		return
	}

	httpshared.SuccessResponse(c, gin.H{
		"message": "Password changed successfully",
	})
}

// GetUserActivities обрабатывает получение активности пользователя
func (h *UserHandler) GetUserActivities(c *gin.Context) {
	userID, ok := h.resolveCurrentUserID(c)
	if !ok {
		return
	}

	// Парсинг лимита из параметра запроса
	limit := 20
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}

	activities, err := h.userService.GetUserActivities(c.Request.Context(), userID, limit)
	if err != nil {
		httpshared.InternalServerErrorResponse(c, "Failed to get user activities")
		return
	}

	httpshared.SuccessResponse(c, activities)
}

// ListUsers обрабатывает получение списка пользователей (только для администраторов)
func (h *UserHandler) ListUsers(c *gin.Context) {
	// Парсинг параметров запроса
	page := 1
	if pageStr := c.Query("page"); pageStr != "" {
		if parsedPage, err := strconv.Atoi(pageStr); err == nil && parsedPage > 0 {
			page = parsedPage
		}
	}

	pageSize := 20
	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if parsedPageSize, err := strconv.Atoi(pageSizeStr); err == nil && parsedPageSize > 0 && parsedPageSize <= 100 {
			pageSize = parsedPageSize
		}
	}

	req := &domain.UserListRequest{
		Page:     page,
		PageSize: pageSize,
		Search:   c.Query("search"),
		Role:     c.Query("role"),
	}

	if activeStr := c.Query("active"); activeStr != "" {
		if active, err := strconv.ParseBool(activeStr); err == nil {
			req.Active = &active
		}
	}

	result, err := h.userService.ListUsers(c.Request.Context(), req)
	if err != nil {
		httpshared.InternalServerErrorResponse(c, "Failed to list users")
		return
	}

	httpshared.SuccessResponse(c, result)
}

// GetUser обрабатывает получение пользователя по ID (только для администраторов)
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		httpshared.BadRequestResponse(c, "Invalid user ID")
		return
	}

	user, err := h.userService.GetUser(c.Request.Context(), userID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			httpshared.NotFoundResponse(c, "User not found")
			return
		}
		httpshared.InternalServerErrorResponse(c, "Failed to get user")
		return
	}

	httpshared.SuccessResponse(c, user)
}

// UpdateUser обрабатывает обновление пользователя (только для администраторов)
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		httpshared.BadRequestResponse(c, "Invalid user ID")
		return
	}

	var req domain.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpshared.ValidationErrorResponse(c, err.Error())
		return
	}

	user, err := h.userService.UpdateUser(c.Request.Context(), userID, &req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			httpshared.NotFoundResponse(c, "User not found")
			return
		}
		httpshared.InternalServerErrorResponse(c, "Failed to update user")
		return
	}

	httpshared.SuccessResponse(c, user)
}

// DeleteUser обрабатывает удаление пользователя (только для администраторов)
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		httpshared.BadRequestResponse(c, "Invalid user ID")
		return
	}

	err = h.userService.DeleteUser(c.Request.Context(), userID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			httpshared.NotFoundResponse(c, "User not found")
			return
		}
		httpshared.InternalServerErrorResponse(c, "Failed to delete user")
		return
	}

	httpshared.SuccessResponse(c, gin.H{
		"message": "User deleted successfully",
	})
}

// ActivateUser обрабатывает активацию пользователя (только для администраторов)
func (h *UserHandler) ActivateUser(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		httpshared.BadRequestResponse(c, "Invalid user ID")
		return
	}

	err = h.userService.ActivateUser(c.Request.Context(), userID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			httpshared.NotFoundResponse(c, "User not found")
			return
		}
		httpshared.InternalServerErrorResponse(c, "Failed to activate user")
		return
	}

	httpshared.SuccessResponse(c, gin.H{
		"message": "User activated successfully",
	})
}

// DeactivateUser обрабатывает деактивацию пользователя (только для администраторов)
func (h *UserHandler) DeactivateUser(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		httpshared.BadRequestResponse(c, "Invalid user ID")
		return
	}

	err = h.userService.DeactivateUser(c.Request.Context(), userID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			httpshared.NotFoundResponse(c, "User not found")
			return
		}
		httpshared.InternalServerErrorResponse(c, "Failed to deactivate user")
		return
	}

	httpshared.SuccessResponse(c, gin.H{
		"message": "User deactivated successfully",
	})
}

// UpdateUserRoles обрабатывает обновление ролей пользователя (только для администраторов)
func (h *UserHandler) UpdateUserRoles(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		httpshared.BadRequestResponse(c, "Invalid user ID")
		return
	}

	var req struct {
		Roles []string `json:"roles" validate:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		httpshared.ValidationErrorResponse(c, err.Error())
		return
	}

	err = h.userService.UpdateUserRoles(c.Request.Context(), userID, req.Roles)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			httpshared.NotFoundResponse(c, "User not found")
			return
		}
		if strings.Contains(err.Error(), "invalid role") {
			httpshared.ValidationErrorResponse(c, err.Error())
			return
		}
		httpshared.InternalServerErrorResponse(c, "Failed to update user roles")
		return
	}

	httpshared.SuccessResponse(c, gin.H{
		"message": "User roles updated successfully",
	})
}

// GetUserStats обрабатывает получение статистики пользователей (только для администраторов)
func (h *UserHandler) GetUserStats(c *gin.Context) {
	stats, err := h.userService.GetUserStats(c.Request.Context())
	if err != nil {
		httpshared.InternalServerErrorResponse(c, "Failed to get user statistics")
		return
	}

	httpshared.SuccessResponse(c, stats)
}

// Middleware helpers

func (h *UserHandler) authMiddlewareFunc() gin.HandlerFunc {
	return h.authMiddleware.RequireAuth()
}

func (h *UserHandler) resolveCurrentUserID(c *gin.Context) (uuid.UUID, bool) {
	userInfo := auth.GetUserFromContext(c)
	if userInfo == nil {
		httpshared.UnauthorizedResponse(c, "Authentication required")
		return uuid.Nil, false
	}

	userID, err := uuid.Parse(userInfo.UserID)
	if err == nil {
		return userID, true
	}

	if userInfo.Email == "" {
		httpshared.BadRequestResponse(c, "Invalid user ID")
		return uuid.Nil, false
	}

	user, lookupErr := h.userService.GetUserByEmail(c.Request.Context(), userInfo.Email)
	if lookupErr != nil {
		user, lookupErr = h.userService.CreateProfile(c.Request.Context(), userInfo.Email, "", userInfo.Roles)
		if lookupErr != nil {
			httpshared.NotFoundResponse(c, "User not found")
			return uuid.Nil, false
		}
	}

	return user.ID, true
}

func (h *UserHandler) requireRoleMiddleware(role string) gin.HandlerFunc {
	return h.authMiddleware.RequireRole(role)
}
