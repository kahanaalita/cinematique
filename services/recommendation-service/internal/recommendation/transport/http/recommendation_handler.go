package http

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"cinematique/services/recommendation-service/internal/recommendation/domain"
	"cinematique/services/recommendation-service/internal/recommendation/service"
)

// RecommendationHandler handles HTTP requests for recommendations
type RecommendationHandler struct {
	engine service.RecommendationEngine
	logger *zap.Logger
}

// NewRecommendationHandler creates a new recommendation handler
func NewRecommendationHandler(engine service.RecommendationEngine, logger *zap.Logger) *RecommendationHandler {
	return &RecommendationHandler{
		engine: engine,
		logger: logger,
	}
}

// RegisterRoutes registers recommendation routes
func (h *RecommendationHandler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		// Recommendations
		api.GET("/recommendations", h.GetRecommendations)
		api.GET("/recommendations/trending", h.GetTrending)
		api.GET("/recommendations/similar/:movieId", h.GetSimilarMovies)

		// User interactions (for tracking)
		api.POST("/interactions", h.RecordInteraction)

		// Health check
		api.GET("/health", h.HealthCheck)
		api.GET("/ready", h.ReadyCheck)
	}
}

// GetRecommendations handles getting personalized recommendations
// GET /api/v1/recommendations?user_id=xxx&limit=10&algorithm=hybrid
func (h *RecommendationHandler) GetRecommendations(c *gin.Context) {
	// Парсинг user_id
	userIDStr := c.Query("user_id")
	if userIDStr == "" {
		h.errorResponse(c, http.StatusBadRequest, "user_id is required")
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.errorResponse(c, http.StatusBadRequest, "invalid user_id format")
		return
	}

	// Парсинг лимита
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 50 {
			limit = parsedLimit
		}
	}

	// Парсинг алгоритма
	algorithm := c.DefaultQuery("algorithm", domain.AlgorithmHybrid)

	// Парсинг фильтров
	filters := h.parseFilters(c)

	// Create request
	req := &domain.RecommendationRequest{
		UserID:    userID,
		Limit:     limit,
		Algorithm: algorithm,
		Filters:   filters,
	}

	// Generate recommendations
	response, err := h.engine.GenerateRecommendations(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("Failed to generate recommendations",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		h.errorResponse(c, http.StatusInternalServerError, "Failed to generate recommendations")
		return
	}

	h.logger.Info("Generated recommendations",
		zap.String("user_id", userID.String()),
		zap.String("algorithm", response.Algorithm),
		zap.Int("count", response.Count),
	)

	h.successResponse(c, response)
}

// GetTrending handles getting trending movies
// GET /api/v1/recommendations/trending?limit=20&time_window=week&genres=sci-fi,drama
func (h *RecommendationHandler) GetTrending(c *gin.Context) {
	// Парсинг лимита
	limit := 20
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}

	// Парсинг временного окна
	timeWindow := c.DefaultQuery("time_window", "week")

	// Парсинг жанров
	var genres []string
	if genresStr := c.Query("genres"); genresStr != "" {
		genres = parseCommaSeparated(genresStr)
	}

	// Create request
	req := &domain.TrendingRequest{
		Limit:      limit,
		TimeWindow: timeWindow,
		Genres:     genres,
	}

	// Get trending movies
	trendingMovies, err := h.engine.GetTrendingMovies(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("Failed to get trending movies", zap.Error(err))
		h.errorResponse(c, http.StatusInternalServerError, "Failed to get trending movies")
		return
	}

	h.logger.Info("Retrieved trending movies",
		zap.Int("count", len(trendingMovies)),
		zap.String("time_window", timeWindow),
	)

	h.successResponse(c, gin.H{
		"trending":    trendingMovies,
		"count":       len(trendingMovies),
		"time_window": timeWindow,
	})
}

// GetSimilarMovies handles getting similar movies
// GET /api/v1/recommendations/similar/:movieId?limit=10
func (h *RecommendationHandler) GetSimilarMovies(c *gin.Context) {
	movieID := c.Param("movieId")
	if movieID == "" {
		h.errorResponse(c, http.StatusBadRequest, "movie_id is required")
		return
	}

	// Парсинг лимита
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 50 {
			limit = parsedLimit
		}
	}

	// Create request
	req := &domain.SimilarMoviesRequest{
		MovieID: movieID,
		Limit:   limit,
	}

	// Get similar movies
	similarMovies, err := h.engine.GetSimilarMovies(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("Failed to get similar movies",
			zap.Error(err),
			zap.String("movie_id", movieID),
		)
		h.errorResponse(c, http.StatusInternalServerError, "Failed to get similar movies")
		return
	}

	h.logger.Info("Retrieved similar movies",
		zap.String("movie_id", movieID),
		zap.Int("count", len(similarMovies)),
	)

	h.successResponse(c, gin.H{
		"movie_id":       movieID,
		"similar_movies": similarMovies,
		"count":          len(similarMovies),
	})
}

// RecordInteraction handles recording user interactions
// POST /api/v1/interactions
// Body: {"user_id": "xxx", "movie_id": "yyy", "type": "view", "value": 0.0}
func (h *RecommendationHandler) RecordInteraction(c *gin.Context) {
	var req struct {
		UserID  string  `json:"user_id" binding:"required"`
		MovieID string  `json:"movie_id" binding:"required"`
		Type    string  `json:"type" binding:"required"`
		Value   float64 `json:"value"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.errorResponse(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Парсинг user_id
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		h.errorResponse(c, http.StatusBadRequest, "Invalid user_id format")
		return
	}

	// Validate interaction type
	validTypes := map[string]bool{
		domain.InteractionView:     true,
		domain.InteractionFavorite: true,
		domain.InteractionRating:   true,
		domain.InteractionSearch:   true,
		domain.InteractionComplete: true,
	}

	if !validTypes[req.Type] {
		h.errorResponse(c, http.StatusBadRequest, "Invalid interaction type")
		return
	}

	// Create interaction
	interaction := &domain.UserInteraction{
		UserID:    userID,
		MovieID:   req.MovieID,
		Type:      req.Type,
		Value:     req.Value,
		Timestamp: time.Now(),
	}

	// Process interaction
	if err := h.engine.ProcessInteraction(c.Request.Context(), interaction); err != nil {
		h.logger.Error("Failed to process interaction",
			zap.Error(err),
			zap.String("user_id", userID.String()),
			zap.String("movie_id", req.MovieID),
		)
		h.errorResponse(c, http.StatusInternalServerError, "Failed to process interaction")
		return
	}

	h.logger.Info("Recorded interaction",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", req.MovieID),
		zap.String("type", req.Type),
	)

	h.successResponse(c, gin.H{
		"message": "Interaction recorded successfully",
	})
}

// HealthCheck handles health check requests
func (h *RecommendationHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "recommendation-service",
	})
}

// ReadyCheck handles readiness check requests
func (h *RecommendationHandler) ReadyCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ready",
		"service": "recommendation-service",
	})
}

// Helper methods

func (h *RecommendationHandler) parseFilters(c *gin.Context) *domain.Filters {
	filters := &domain.Filters{}

	// Парсинг жанров
	if genresStr := c.Query("genres"); genresStr != "" {
		filters.Genres = parseCommaSeparated(genresStr)
	}

	// Парсинг min_rating
	if minRatingStr := c.Query("min_rating"); minRatingStr != "" {
		if minRating, err := strconv.ParseFloat(minRatingStr, 64); err == nil {
			filters.MinRating = minRating
		}
	}

	// Парсинг max_rating
	if maxRatingStr := c.Query("max_rating"); maxRatingStr != "" {
		if maxRating, err := strconv.ParseFloat(maxRatingStr, 64); err == nil {
			filters.MaxRating = maxRating
		}
	}

	// Парсинг year_from
	if yearFromStr := c.Query("year_from"); yearFromStr != "" {
		if yearFrom, err := strconv.Atoi(yearFromStr); err == nil {
			filters.YearFrom = yearFrom
		}
	}

	// Парсинг year_to
	if yearToStr := c.Query("year_to"); yearToStr != "" {
		if yearTo, err := strconv.Atoi(yearToStr); err == nil {
			filters.YearTo = yearTo
		}
	}

	// Парсинг exclude_movies
	if excludeStr := c.Query("exclude_movies"); excludeStr != "" {
		filters.ExcludeMovies = parseCommaSeparated(excludeStr)
	}

	return filters
}

func parseCommaSeparated(s string) []string {
	if s == "" {
		return []string{}
	}

	result := []string{}
	for _, item := range strings.Split(s, ",") {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func (h *RecommendationHandler) successResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
	})
}

func (h *RecommendationHandler) errorResponse(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"success": false,
		"error":   message,
	})
}
