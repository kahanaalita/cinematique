package http

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"cinematique/services/analytics-service/internal/analytics/domain"
	"cinematique/services/analytics-service/internal/analytics/service"
	"cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AnalyticsHandler handles HTTP requests for analytics
type AnalyticsHandler struct {
	analyticsService service.AnalyticsService
	authMiddleware   *auth.AuthMiddleware
}

// NewAnalyticsHandler creates a new analytics handler
func NewAnalyticsHandler(analyticsService service.AnalyticsService, authMiddleware *auth.AuthMiddleware) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsService: analyticsService,
		authMiddleware:   authMiddleware,
	}
}

// MovieViewRequest represents a movie view event request
type MovieViewRequest struct {
	UserID     string `json:"user_id,omitempty"`
	MovieID    string `json:"movie_id" binding:"required"`
	Duration   int    `json:"duration"`
	Completed  bool   `json:"completed"`
	Quality    string `json:"quality"`
	DeviceType string `json:"device_type"`
}

// MovieSearchRequest represents a movie search event request
type MovieSearchRequest struct {
	UserID  string                 `json:"user_id,omitempty"`
	Query   string                 `json:"query" binding:"required"`
	Filters map[string]interface{} `json:"filters,omitempty"`
	Results int                    `json:"results"`
	Clicked string                 `json:"clicked,omitempty"`
}

// UserSessionRequest represents a user session event request
type UserSessionRequest struct {
	UserID    string `json:"user_id" binding:"required"`
	SessionID string `json:"session_id" binding:"required"`
	EventType string `json:"event_type" binding:"required"`
	Referrer  string `json:"referrer,omitempty"`
	Page      string `json:"page,omitempty"`
	Duration  int    `json:"duration,omitempty"`
}

// RecommendationRequest represents a recommendation event request
type RecommendationRequest struct {
	UserID           string `json:"user_id,omitempty"`
	RecommendationID string `json:"recommendation_id" binding:"required"`
	ContentType      string `json:"content_type" binding:"required"`
	ContentID        string `json:"content_id" binding:"required"`
	EventType        string `json:"event_type" binding:"required"`
	Algorithm        string `json:"algorithm,omitempty"`
}

// RatingRequest represents a rating event request
type RatingRequest struct {
	UserID         string   `json:"user_id,omitempty"`
	MovieID        string   `json:"movie_id" binding:"required"`
	Rating         float64  `json:"rating" binding:"required,min=0,max=10"`
	PreviousRating *float64 `json:"previous_rating,omitempty"`
}

// FavoriteRequest represents a favorite event request
type FavoriteRequest struct {
	UserID    string `json:"user_id,omitempty"`
	MovieID   string `json:"movie_id" binding:"required"`
	EventType string `json:"event_type" binding:"required,oneof=favorite_add favorite_remove"`
}

// TimeRangeRequest represents a time range request
type TimeRangeRequest struct {
	Start string `json:"start" binding:"required"`
	End   string `json:"end" binding:"required"`
}

// AnalyticsQueryRequest represents an analytics query request
type AnalyticsQueryRequest struct {
	Metric     string                 `json:"metric" binding:"required"`
	EntityType string                 `json:"entity_type" binding:"required"`
	EntityID   string                 `json:"entity_id,omitempty"`
	TimeRange  TimeRangeRequest       `json:"time_range" binding:"required"`
	Filters    map[string]interface{} `json:"filters,omitempty"`
	GroupBy    []string               `json:"group_by,omitempty"`
	OrderBy    string                 `json:"order_by,omitempty"`
	Limit      int                    `json:"limit,omitempty"`
	Offset     int                    `json:"offset,omitempty"`
}

// ReportRequest represents a report generation request
type ReportRequest struct {
	ReportType string                 `json:"report_type" binding:"required,oneof=daily weekly monthly custom"`
	TimeRange  TimeRangeRequest       `json:"time_range" binding:"required"`
	Metrics    []string               `json:"metrics" binding:"required"`
	Filters    map[string]interface{} `json:"filters,omitempty"`
	Format     string                 `json:"format" binding:"required,oneof=json csv pdf"`
	Email      string                 `json:"email,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// RegisterRoutes registers analytics routes
func (h *AnalyticsHandler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1/analytics")
	{
		// Event ingestion
		api.POST("/events/movie-view", h.TrackMovieView)
		api.POST("/events/movie-search", h.TrackMovieSearch)
		api.POST("/events/user-session", h.TrackUserSession)
		api.POST("/events/recommendation", h.TrackRecommendation)
		api.POST("/events/rating", h.TrackRating)
		api.POST("/events/favorite", h.TrackFavorite)

		// Batch events
		api.POST("/events/movie-views/batch", h.TrackMovieViewsBatch)
		api.POST("/events/movie-searches/batch", h.TrackMovieSearchesBatch)

		// Real-time analytics
		api.GET("/realtime", h.GetRealTimeStats)
		api.GET("/realtime/users", h.GetLiveUserCount)
		api.GET("/realtime/movies", h.GetActiveMovies)
	}

	admin := api.Group("")
	if h.authMiddleware != nil {
		admin.Use(h.authMiddleware.RequireRole("admin"))
	}
	{
		// Movie statistics
		admin.GET("/movies/:id/stats", h.GetMovieStats)
		admin.GET("/movies/top", h.GetTopMovies)
		admin.GET("/movies/trending", h.GetTrendingMovies)

		// User statistics
		admin.GET("/users/:id/stats", h.GetUserStats)
		admin.GET("/users/top", h.GetTopUsers)

		// Genre statistics
		admin.GET("/genres/popular", h.GetPopularGenres)

		// General analytics
		admin.POST("/query", h.ExecuteQuery)
		admin.GET("/stats/daily", h.GetDailyStats)
		admin.GET("/stats/weekly", h.GetWeeklyStats)
		admin.GET("/stats/monthly", h.GetMonthlyStats)

		// Reports
		admin.POST("/reports", h.GenerateReport)
		admin.GET("/reports/:id", h.GetReport)
		admin.GET("/reports", h.ListReports)
		admin.DELETE("/reports/:id", h.DeleteReport)
	}
}

// TrackMovieView tracks a movie view event
func (h *AnalyticsHandler) TrackMovieView(c *gin.Context) {
	var req MovieViewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Get client information
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	// Create event
	event := domain.NewMovieViewEvent(
		req.UserID,
		req.MovieID,
		ipAddress,
		userAgent,
		req.Quality,
		req.DeviceType,
		req.Duration,
		req.Completed,
	)

	if err := h.analyticsService.ProcessMovieView(c.Request.Context(), event); err != nil {
		logger.GetLogger().Error("Failed to track movie view",
			zap.Error(err),
			zap.String("movie_id", req.MovieID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "tracking_failed",
			Message: "Failed to track movie view",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "tracked", "event_id": event.EventID})
}

// TrackMovieSearch tracks a movie search event
func (h *AnalyticsHandler) TrackMovieSearch(c *gin.Context) {
	var req MovieSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Get client information
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	// Create event
	event := domain.NewMovieSearchEvent(
		req.UserID,
		req.Query,
		ipAddress,
		userAgent,
		req.Filters,
		req.Results,
		req.Clicked,
	)

	if err := h.analyticsService.ProcessMovieSearch(c.Request.Context(), event); err != nil {
		logger.GetLogger().Error("Failed to track movie search",
			zap.Error(err),
			zap.String("query", req.Query))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "tracking_failed",
			Message: "Failed to track movie search",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "tracked", "event_id": event.EventID})
}

// TrackUserSession tracks a user session event
func (h *AnalyticsHandler) TrackUserSession(c *gin.Context) {
	var req UserSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Get client information
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")
	referrer := c.GetHeader("Referer")

	// Create event
	event := domain.NewUserSessionEvent(
		req.UserID,
		req.SessionID,
		req.EventType,
		ipAddress,
		userAgent,
		referrer,
		req.Page,
	)

	if req.Duration > 0 {
		event.Duration = req.Duration
	}

	if err := h.analyticsService.ProcessUserSession(c.Request.Context(), event); err != nil {
		logger.GetLogger().Error("Failed to track user session",
			zap.Error(err),
			zap.String("user_id", req.UserID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "tracking_failed",
			Message: "Failed to track user session",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "tracked", "event_id": event.EventID})
}

// TrackRecommendation tracks a recommendation event
func (h *AnalyticsHandler) TrackRecommendation(c *gin.Context) {
	var req RecommendationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Get client information
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	// Create event
	event := domain.NewRecommendationEvent(
		req.UserID,
		req.RecommendationID,
		req.ContentType,
		req.ContentID,
		req.EventType,
		ipAddress,
		userAgent,
		req.Algorithm,
	)

	if err := h.analyticsService.ProcessRecommendation(c.Request.Context(), event); err != nil {
		logger.GetLogger().Error("Failed to track recommendation",
			zap.Error(err),
			zap.String("recommendation_id", req.RecommendationID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "tracking_failed",
			Message: "Failed to track recommendation",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "tracked", "event_id": event.EventID})
}

// TrackRating tracks a rating event
func (h *AnalyticsHandler) TrackRating(c *gin.Context) {
	var req RatingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Get client information
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	// Create event
	var previousRating float64
	if req.PreviousRating != nil {
		previousRating = *req.PreviousRating
	}

	event := domain.NewRatingEvent(
		req.UserID,
		req.MovieID,
		ipAddress,
		userAgent,
		req.Rating,
		previousRating,
	)

	if err := h.analyticsService.ProcessRating(c.Request.Context(), event); err != nil {
		logger.GetLogger().Error("Failed to track rating",
			zap.Error(err),
			zap.String("movie_id", req.MovieID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "tracking_failed",
			Message: "Failed to track rating",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "tracked", "event_id": event.EventID})
}

// TrackFavorite tracks a favorite event
func (h *AnalyticsHandler) TrackFavorite(c *gin.Context) {
	var req FavoriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Get client information
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	// Create event
	event := domain.NewFavoriteEvent(
		req.UserID,
		req.MovieID,
		req.EventType,
		ipAddress,
		userAgent,
	)

	if err := h.analyticsService.ProcessFavorite(c.Request.Context(), event); err != nil {
		logger.GetLogger().Error("Failed to track favorite",
			zap.Error(err),
			zap.String("movie_id", req.MovieID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "tracking_failed",
			Message: "Failed to track favorite",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "tracked", "event_id": event.EventID})
}

// TrackMovieViewsBatch tracks multiple movie view events
func (h *AnalyticsHandler) TrackMovieViewsBatch(c *gin.Context) {
	var events []MovieViewRequest
	if err := c.ShouldBindJSON(&events); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	if len(events) == 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "empty_batch",
			Message: "No events provided",
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Get client information
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	// Convert to domain events
	domainEvents := make([]*domain.MovieViewEvent, len(events))
	for i, req := range events {
		domainEvents[i] = domain.NewMovieViewEvent(
			req.UserID,
			req.MovieID,
			ipAddress,
			userAgent,
			req.Quality,
			req.DeviceType,
			req.Duration,
			req.Completed,
		)
	}

	if err := h.analyticsService.ProcessMovieViewsBatch(c.Request.Context(), domainEvents); err != nil {
		logger.GetLogger().Error("Failed to track movie views batch",
			zap.Error(err),
			zap.Int("events_count", len(events)))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "tracking_failed",
			Message: "Failed to track movie views batch",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":       "tracked",
		"events_count": len(events),
	})
}

// TrackMovieSearchesBatch tracks multiple movie search events
func (h *AnalyticsHandler) TrackMovieSearchesBatch(c *gin.Context) {
	var events []MovieSearchRequest
	if err := c.ShouldBindJSON(&events); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	if len(events) == 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "empty_batch",
			Message: "No events provided",
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Get client information
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	// Convert to domain events
	domainEvents := make([]*domain.MovieSearchEvent, len(events))
	for i, req := range events {
		domainEvents[i] = domain.NewMovieSearchEvent(
			req.UserID,
			req.Query,
			ipAddress,
			userAgent,
			req.Filters,
			req.Results,
			req.Clicked,
		)
	}

	if err := h.analyticsService.ProcessMovieSearchesBatch(c.Request.Context(), domainEvents); err != nil {
		logger.GetLogger().Error("Failed to track movie searches batch",
			zap.Error(err),
			zap.Int("events_count", len(events)))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "tracking_failed",
			Message: "Failed to track movie searches batch",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":       "tracked",
		"events_count": len(events),
	})
}

// GetMovieStats retrieves statistics for a specific movie
func (h *AnalyticsHandler) GetMovieStats(c *gin.Context) {
	movieID := c.Param("id")
	if movieID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_movie_id",
			Message: "Movie ID is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_time_range",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	stats, err := h.analyticsService.GetMovieStats(c.Request.Context(), movieID, timeRange)
	if err != nil {
		logger.GetLogger().Error("Failed to get movie stats",
			zap.Error(err),
			zap.String("movie_id", movieID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: "Failed to get movie stats",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetTopMovies retrieves top movies by views
func (h *AnalyticsHandler) GetTopMovies(c *gin.Context) {
	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_time_range",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	movies, err := h.analyticsService.GetTopMovies(c.Request.Context(), timeRange, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to get top movies",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: "Failed to get top movies",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"movies": movies, "total": len(movies)})
}

// GetTrendingMovies retrieves trending movies
func (h *AnalyticsHandler) GetTrendingMovies(c *gin.Context) {
	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_time_range",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	movies, err := h.analyticsService.GetTrendingMovies(c.Request.Context(), timeRange, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to get trending movies",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: "Failed to get trending movies",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"movies": movies, "total": len(movies)})
}

// GetUserStats retrieves statistics for a specific user
func (h *AnalyticsHandler) GetUserStats(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_user_id",
			Message: "User ID is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_time_range",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	stats, err := h.analyticsService.GetUserStats(c.Request.Context(), userID, timeRange)
	if err != nil {
		logger.GetLogger().Error("Failed to get user stats",
			zap.Error(err),
			zap.String("user_id", userID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: "Failed to get user stats",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetTopUsers retrieves top users by activity
func (h *AnalyticsHandler) GetTopUsers(c *gin.Context) {
	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_time_range",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	users, err := h.analyticsService.GetTopUsers(c.Request.Context(), timeRange, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to get top users",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: "Failed to get top users",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"users": users, "total": len(users)})
}

// GetPopularGenres retrieves popular genres
func (h *AnalyticsHandler) GetPopularGenres(c *gin.Context) {
	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_time_range",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit < 1 || limit > 50 {
		limit = 10
	}

	genres, err := h.analyticsService.GetPopularGenres(c.Request.Context(), timeRange, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to get popular genres",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: "Failed to get popular genres",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"genres": genres, "total": len(genres)})
}

// ExecuteQuery executes a custom analytics query
func (h *AnalyticsHandler) ExecuteQuery(c *gin.Context) {
	var req AnalyticsQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	timeRange, err := h.parseTimeRangeFromRequest(req.TimeRange)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_time_range",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	query := &domain.AnalyticsQuery{
		Metric:     req.Metric,
		EntityType: req.EntityType,
		EntityID:   req.EntityID,
		StartDate:  timeRange.Start,
		EndDate:    timeRange.End,
		Filters:    req.Filters,
		GroupBy:    req.GroupBy,
		OrderBy:    req.OrderBy,
		Limit:      req.Limit,
		Offset:     req.Offset,
	}

	result, err := h.analyticsService.ExecuteQuery(c.Request.Context(), query)
	if err != nil {
		logger.GetLogger().Error("Failed to execute analytics query",
			zap.Error(err),
			zap.String("metric", req.Metric))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "query_failed",
			Message: "Failed to execute analytics query",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetDailyStats retrieves daily statistics
func (h *AnalyticsHandler) GetDailyStats(c *gin.Context) {
	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_time_range",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	stats, err := h.analyticsService.GetDailyStats(c.Request.Context(), timeRange)
	if err != nil {
		logger.GetLogger().Error("Failed to get daily stats",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: "Failed to get daily stats",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetWeeklyStats retrieves weekly statistics
func (h *AnalyticsHandler) GetWeeklyStats(c *gin.Context) {
	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_time_range",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	stats, err := h.analyticsService.GetWeeklyStats(c.Request.Context(), timeRange)
	if err != nil {
		logger.GetLogger().Error("Failed to get weekly stats",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: "Failed to get weekly stats",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetMonthlyStats retrieves monthly statistics
func (h *AnalyticsHandler) GetMonthlyStats(c *gin.Context) {
	timeRange, err := h.parseTimeRange(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_time_range",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	stats, err := h.analyticsService.GetMonthlyStats(c.Request.Context(), timeRange)
	if err != nil {
		logger.GetLogger().Error("Failed to get monthly stats",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: "Failed to get monthly stats",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetRealTimeStats retrieves real-time statistics
func (h *AnalyticsHandler) GetRealTimeStats(c *gin.Context) {
	stats, err := h.analyticsService.GetRealTimeStats(c.Request.Context())
	if err != nil {
		logger.GetLogger().Error("Failed to get real-time stats",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: "Failed to get real-time stats",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetLiveUserCount retrieves live user count
func (h *AnalyticsHandler) GetLiveUserCount(c *gin.Context) {
	count, err := h.analyticsService.GetLiveUserCount(c.Request.Context())
	if err != nil {
		logger.GetLogger().Error("Failed to get live user count",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: "Failed to get live user count",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"live_users": count})
}

// GetActiveMovies retrieves active movies
func (h *AnalyticsHandler) GetActiveMovies(c *gin.Context) {
	timeWindow, _ := strconv.Atoi(c.DefaultQuery("time_window", "300")) // 5 minutes default
	duration := time.Duration(timeWindow) * time.Second

	movies, err := h.analyticsService.GetActiveMovies(c.Request.Context(), duration)
	if err != nil {
		logger.GetLogger().Error("Failed to get active movies",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: "Failed to get active movies",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"active_movies": movies, "total": len(movies)})
}

// GenerateReport generates a report
func (h *AnalyticsHandler) GenerateReport(c *gin.Context) {
	var req ReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	timeRange, err := h.parseTimeRangeFromRequest(req.TimeRange)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_time_range",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	request := &domain.ReportRequest{
		ReportType: req.ReportType,
		StartDate:  timeRange.Start,
		EndDate:    timeRange.End,
		Metrics:    req.Metrics,
		Filters:    req.Filters,
		Format:     req.Format,
		Email:      req.Email,
	}

	report, err := h.analyticsService.GenerateReport(c.Request.Context(), request)
	if err != nil {
		logger.GetLogger().Error("Failed to generate report",
			zap.Error(err),
			zap.String("report_type", req.ReportType))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "report_failed",
			Message: "Failed to generate report",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, report)
}

// GetReport retrieves a report
func (h *AnalyticsHandler) GetReport(c *gin.Context) {
	reportID := c.Param("id")
	if reportID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_report_id",
			Message: "Report ID is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	report, err := h.analyticsService.GetReport(c.Request.Context(), reportID)
	if err != nil {
		logger.GetLogger().Error("Failed to get report",
			zap.Error(err),
			zap.String("report_id", reportID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "report_failed",
			Message: "Failed to get report",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, report)
}

// ListReports lists reports
func (h *AnalyticsHandler) ListReports(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_user_id",
			Message: "User ID is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	reports, err := h.analyticsService.ListReports(c.Request.Context(), userID, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to list reports",
			zap.Error(err),
			zap.String("user_id", userID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "report_failed",
			Message: "Failed to list reports",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"reports": reports, "total": len(reports)})
}

// DeleteReport deletes a report
func (h *AnalyticsHandler) DeleteReport(c *gin.Context) {
	reportID := c.Param("id")
	if reportID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_report_id",
			Message: "Report ID is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	if err := h.analyticsService.DeleteReport(c.Request.Context(), reportID); err != nil {
		logger.GetLogger().Error("Failed to delete report",
			zap.Error(err),
			zap.String("report_id", reportID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "report_failed",
			Message: "Failed to delete report",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted", "report_id": reportID})
}

// Helper methods

func (h *AnalyticsHandler) parseTimeRange(c *gin.Context) (*domain.TimeRange, error) {
	startStr := c.Query("start")
	endStr := c.Query("end")

	if startStr == "" || endStr == "" {
		// Default to last 7 days
		return &domain.TimeRangeLast7d, nil
	}

	start, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		return nil, fmt.Errorf("invalid start time format")
	}

	end, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		return nil, fmt.Errorf("invalid end time format")
	}

	return &domain.TimeRange{
		Start: start,
		End:   end,
	}, nil
}

func (h *AnalyticsHandler) parseTimeRangeFromRequest(req TimeRangeRequest) (*domain.TimeRange, error) {
	start, err := time.Parse(time.RFC3339, req.Start)
	if err != nil {
		return nil, fmt.Errorf("invalid start time format")
	}

	end, err := time.Parse(time.RFC3339, req.End)
	if err != nil {
		return nil, fmt.Errorf("invalid end time format")
	}

	return &domain.TimeRange{
		Start: start,
		End:   end,
	}, nil
}
