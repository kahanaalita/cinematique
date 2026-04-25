package http

import (
	"fmt"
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

// UserProfileHandler обрабатывает HTTP запросы для операций с профилем пользователя
type UserProfileHandler struct {
	profileService service.UserProfileService
	authMiddleware *auth.AuthMiddleware
}

// NewUserProfileHandler создает новый обработчик профиля пользователя
func NewUserProfileHandler(
	profileService service.UserProfileService,
	tokenValidator *auth.TokenValidator,
	tokenBlacklist auth.TokenBlacklist,
) *UserProfileHandler {
	return &UserProfileHandler{
		profileService: profileService,
		authMiddleware: auth.NewAuthMiddleware(tokenValidator, tokenBlacklist, true),
	}
}

// RegisterRoutes регистрирует маршруты профиля пользователя
func (h *UserProfileHandler) RegisterRoutes(router *gin.Engine) {
	// Защищенные маршруты - пользователь может получить доступ только к своим данным профиля
	protected := router.Group("/api/v1/users")
	protected.Use(h.authMiddlewareFunc())
	{
		// История просмотров
		protected.GET("/:id/history", h.GetWatchHistory)
		protected.POST("/:id/history", h.AddToWatchHistory)
		protected.DELETE("/:id/history/:movieId", h.RemoveFromWatchHistory)
		protected.DELETE("/:id/history", h.ClearWatchHistory)

		// Избранное
		protected.GET("/:id/favorites", h.GetFavorites)
		protected.POST("/:id/favorites", h.AddToFavorites)
		protected.DELETE("/:id/favorites/:movieId", h.RemoveFromFavorites)
		protected.GET("/:id/favorites/:movieId/check", h.CheckFavorite)

		// Рекомендации
		protected.GET("/:id/recommendations", h.GetRecommendations)
	}
}

// Обработчики истории просмотров

// GetWatchHistory обрабатывает получение истории просмотров пользователя
// GET /api/v1/users/:id/history?page=1&page_size=20
func (h *UserProfileHandler) GetWatchHistory(c *gin.Context) {
	userID, err := h.validateUserAccess(c)
	if err != nil {
		return
	}

	// Парсинг параметров пагинации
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

	entries, total, err := h.profileService.GetWatchHistory(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		logger.GetLogger().Error("Failed to get watch history",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		httpshared.InternalServerErrorResponse(c, "Failed to get watch history")
		return
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	httpshared.SuccessResponse(c, gin.H{
		"entries":     entries,
		"total":       total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": totalPages,
	})
}

// AddToWatchHistory обрабатывает добавление в историю просмотров
// POST /api/v1/users/:id/history
// Body: {"movie_id": "movie-123", "runtime": 120, "progress": 0.75}
func (h *UserProfileHandler) AddToWatchHistory(c *gin.Context) {
	userID, err := h.validateUserAccess(c)
	if err != nil {
		return
	}

	var req struct {
		MovieID  string  `json:"movie_id" binding:"required"`
		Runtime  int     `json:"runtime"`
		Progress float64 `json:"progress" binding:"required,min=0,max=1"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		httpshared.ValidationErrorResponse(c, err.Error())
		return
	}

	input := domain.WatchHistoryEntryInput{
		MovieID:  req.MovieID,
		Runtime:  req.Runtime,
		Progress: req.Progress,
	}

	if err := h.profileService.AddToWatchHistory(c.Request.Context(), userID, input); err != nil {
		logger.GetLogger().Error("Failed to add to watch history",
			zap.Error(err),
			zap.String("user_id", userID.String()),
			zap.String("movie_id", req.MovieID),
		)
		httpshared.InternalServerErrorResponse(c, "Failed to add to watch history")
		return
	}

	logger.GetLogger().Info("Added to watch history",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", req.MovieID),
		zap.Float64("progress", req.Progress),
	)

	httpshared.SuccessResponse(c, gin.H{
		"message": "Added to watch history successfully",
	})
}

// RemoveFromWatchHistory обрабатывает удаление из истории просмотров
// DELETE /api/v1/users/:id/history/:movieId
func (h *UserProfileHandler) RemoveFromWatchHistory(c *gin.Context) {
	userID, err := h.validateUserAccess(c)
	if err != nil {
		return
	}

	movieID := c.Param("movieId")
	if movieID == "" {
		httpshared.BadRequestResponse(c, "Movie ID is required")
		return
	}

	if err := h.profileService.RemoveFromWatchHistory(c.Request.Context(), userID, movieID); err != nil {
		if strings.Contains(err.Error(), "not found") {
			httpshared.NotFoundResponse(c, "Watch history entry not found")
			return
		}
		logger.GetLogger().Error("Failed to remove from watch history",
			zap.Error(err),
			zap.String("user_id", userID.String()),
			zap.String("movie_id", movieID),
		)
		httpshared.InternalServerErrorResponse(c, "Failed to remove from watch history")
		return
	}

	logger.GetLogger().Info("Removed from watch history",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", movieID),
	)

	httpshared.SuccessResponse(c, gin.H{
		"message": "Removed from watch history successfully",
	})
}

// ClearWatchHistory обрабатывает очистку всей истории просмотров
// DELETE /api/v1/users/:id/history
func (h *UserProfileHandler) ClearWatchHistory(c *gin.Context) {
	userID, err := h.validateUserAccess(c)
	if err != nil {
		return
	}

	if err := h.profileService.ClearWatchHistory(c.Request.Context(), userID); err != nil {
		logger.GetLogger().Error("Failed to clear watch history",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		httpshared.InternalServerErrorResponse(c, "Failed to clear watch history")
		return
	}

	logger.GetLogger().Info("Cleared watch history",
		zap.String("user_id", userID.String()),
	)

	httpshared.SuccessResponse(c, gin.H{
		"message": "Watch history cleared successfully",
	})
}

// Обработчики избранного

// GetFavorites обрабатывает получение избранного пользователя
// GET /api/v1/users/:id/favorites?page=1&page_size=20
func (h *UserProfileHandler) GetFavorites(c *gin.Context) {
	userID, err := h.validateUserAccess(c)
	if err != nil {
		return
	}

	// Парсинг параметров пагинации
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

	favorites, total, err := h.profileService.GetFavorites(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		logger.GetLogger().Error("Failed to get favorites",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		httpshared.InternalServerErrorResponse(c, "Failed to get favorites")
		return
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	httpshared.SuccessResponse(c, gin.H{
		"favorites":   favorites,
		"total":       total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": totalPages,
	})
}

// AddToFavorites обрабатывает добавление в избранное
// POST /api/v1/users/:id/favorites
// Body: {"movie_id": "movie-123"}
func (h *UserProfileHandler) AddToFavorites(c *gin.Context) {
	userID, err := h.validateUserAccess(c)
	if err != nil {
		return
	}

	var req struct {
		MovieID string `json:"movie_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		httpshared.ValidationErrorResponse(c, err.Error())
		return
	}

	if err := h.profileService.AddToFavorites(c.Request.Context(), userID, req.MovieID); err != nil {
		if strings.Contains(err.Error(), "already in favorites") {
			httpshared.ErrorResponse(c, http.StatusConflict, "ALREADY_FAVORITE", "Movie already in favorites", "")
			return
		}
		logger.GetLogger().Error("Failed to add to favorites",
			zap.Error(err),
			zap.String("user_id", userID.String()),
			zap.String("movie_id", req.MovieID),
		)
		httpshared.InternalServerErrorResponse(c, "Failed to add to favorites")
		return
	}

	logger.GetLogger().Info("Added to favorites",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", req.MovieID),
	)

	httpshared.SuccessResponse(c, gin.H{
		"message": "Added to favorites successfully",
	})
}

// RemoveFromFavorites обрабатывает удаление из избранного
// DELETE /api/v1/users/:id/favorites/:movieId
func (h *UserProfileHandler) RemoveFromFavorites(c *gin.Context) {
	userID, err := h.validateUserAccess(c)
	if err != nil {
		return
	}

	movieID := c.Param("movieId")
	if movieID == "" {
		httpshared.BadRequestResponse(c, "Movie ID is required")
		return
	}

	if err := h.profileService.RemoveFromFavorites(c.Request.Context(), userID, movieID); err != nil {
		if strings.Contains(err.Error(), "not found") {
			httpshared.NotFoundResponse(c, "Movie not found in favorites")
			return
		}
		logger.GetLogger().Error("Failed to remove from favorites",
			zap.Error(err),
			zap.String("user_id", userID.String()),
			zap.String("movie_id", movieID),
		)
		httpshared.InternalServerErrorResponse(c, "Failed to remove from favorites")
		return
	}

	logger.GetLogger().Info("Removed from favorites",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", movieID),
	)

	httpshared.SuccessResponse(c, gin.H{
		"message": "Removed from favorites successfully",
	})
}

// CheckFavorite обрабатывает проверку, находится ли фильм в избранном
// GET /api/v1/users/:id/favorites/:movieId/check
func (h *UserProfileHandler) CheckFavorite(c *gin.Context) {
	userID, err := h.validateUserAccess(c)
	if err != nil {
		return
	}

	movieID := c.Param("movieId")
	if movieID == "" {
		httpshared.BadRequestResponse(c, "Movie ID is required")
		return
	}

	isFavorite, err := h.profileService.IsFavorite(c.Request.Context(), userID, movieID)
	if err != nil {
		logger.GetLogger().Error("Failed to check favorite",
			zap.Error(err),
			zap.String("user_id", userID.String()),
			zap.String("movie_id", movieID),
		)
		httpshared.InternalServerErrorResponse(c, "Failed to check favorite")
		return
	}

	httpshared.SuccessResponse(c, gin.H{
		"is_favorite": isFavorite,
		"movie_id":    movieID,
	})
}

// Обработчик рекомендаций

// GetRecommendations обрабатывает получение рекомендаций фильмов
// GET /api/v1/users/:id/recommendations?limit=10
func (h *UserProfileHandler) GetRecommendations(c *gin.Context) {
	userID, err := h.validateUserAccess(c)
	if err != nil {
		return
	}

	// Парсинг параметра лимита
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 50 {
			limit = parsedLimit
		}
	}

	recommendations, err := h.profileService.GetRecommendations(c.Request.Context(), userID, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to get recommendations",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		httpshared.InternalServerErrorResponse(c, "Failed to get recommendations")
		return
	}

	httpshared.SuccessResponse(c, gin.H{
		"recommendations": recommendations,
		"count":           len(recommendations),
	})
}

// Вспомогательные методы

// validateUserAccess проверяет, что аутентифицированный пользователь может получить доступ к запрошенным данным пользователя
func (h *UserProfileHandler) validateUserAccess(c *gin.Context) (uuid.UUID, error) {
	// Получаем информацию об аутентифицированном пользователе
	userInfo := auth.GetUserFromContext(c)
	if userInfo == nil {
		httpshared.UnauthorizedResponse(c, "Authentication required")
		return uuid.Nil, fmt.Errorf("authentication required")
	}

	authenticatedUserID, err := uuid.Parse(userInfo.UserID)
	if err != nil {
		httpshared.BadRequestResponse(c, "Invalid authenticated user ID")
		return uuid.Nil, err
	}

	// Получаем запрошенный ID пользователя из пути
	requestedUserIDStr := c.Param("id")
	requestedUserID, err := uuid.Parse(requestedUserIDStr)
	if err != nil {
		httpshared.BadRequestResponse(c, "Invalid user ID")
		return uuid.Nil, err
	}

	// Проверяем, что пользователь получает доступ к своим данным или является администратором
	if authenticatedUserID != requestedUserID {
		// Проверяем, есть ли у пользователя роль администратора
		hasAdminRole := false
		for _, role := range userInfo.Roles {
			if role == "admin" {
				hasAdminRole = true
				break
			}
		}

		if !hasAdminRole {
			httpshared.ForbiddenResponse(c, "You can only access your own profile data")
			return uuid.Nil, fmt.Errorf("forbidden")
		}
	}

	return requestedUserID, nil
}

func (h *UserProfileHandler) authMiddlewareFunc() gin.HandlerFunc {
	return h.authMiddleware.RequireAuth()
}
