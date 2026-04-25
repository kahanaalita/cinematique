package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"cinematique/services/analytics-service/internal/analytics/domain"
	"cinematique/services/analytics-service/internal/analytics/repository"
	"cinematique/shared/pkg/cache"
	"cinematique/shared/pkg/logger"

	"go.uber.org/zap"
)

// AnalyticsService interface for analytics business logic
type AnalyticsService interface {
	// Event processing
	ProcessMovieView(ctx context.Context, event *domain.MovieViewEvent) error
	ProcessMovieSearch(ctx context.Context, event *domain.MovieSearchEvent) error
	ProcessUserSession(ctx context.Context, event *domain.UserSessionEvent) error
	ProcessRecommendation(ctx context.Context, event *domain.RecommendationEvent) error
	ProcessRating(ctx context.Context, event *domain.RatingEvent) error
	ProcessFavorite(ctx context.Context, event *domain.FavoriteEvent) error

	// Batch processing
	ProcessMovieViewsBatch(ctx context.Context, events []*domain.MovieViewEvent) error
	ProcessMovieSearchesBatch(ctx context.Context, events []*domain.MovieSearchEvent) error

	// Statistics retrieval
	GetMovieStats(ctx context.Context, movieID string, timeRange *domain.TimeRange) (*domain.MovieStats, error)
	GetTopMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.MovieStats, error)
	GetTrendingMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.TrendingMovie, error)
	GetUserStats(ctx context.Context, userID string, timeRange *domain.TimeRange) (*domain.UserStats, error)
	GetTopUsers(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.UserStats, error)
	GetPopularGenres(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.PopularGenre, error)

	// Analytics queries
	ExecuteQuery(ctx context.Context, query *domain.AnalyticsQuery) (*domain.AnalyticsResult, error)
	GetDailyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error)
	GetWeeklyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error)
	GetMonthlyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error)

	// Reports
	GenerateReport(ctx context.Context, request *domain.ReportRequest) (*domain.Report, error)
	GetReport(ctx context.Context, reportID string) (*domain.Report, error)
	ListReports(ctx context.Context, userID string, limit int) ([]*domain.Report, error)
	DeleteReport(ctx context.Context, reportID string) error

	// Real-time analytics
	GetRealTimeStats(ctx context.Context) (map[string]interface{}, error)
	GetLiveUserCount(ctx context.Context) (int64, error)
	GetActiveMovies(ctx context.Context, timeWindow time.Duration) ([]string, error)
}

// analyticsService implements AnalyticsService
type analyticsService struct {
	analyticsRepo repository.AnalyticsRepository
	cache         *cache.Cache
}

// NewAnalyticsService creates a new analytics service
func NewAnalyticsService(analyticsRepo repository.AnalyticsRepository, cache *cache.Cache) AnalyticsService {
	return &analyticsService{
		analyticsRepo: analyticsRepo,
		cache:         cache,
	}
}

// ProcessMovieView processes a movie view event
func (s *analyticsService) ProcessMovieView(ctx context.Context, event *domain.MovieViewEvent) error {
	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("Movie view event processed",
			zap.Duration("duration", time.Since(start)),
			zap.String("event_id", event.EventID),
			zap.String("movie_id", event.MovieID))
	}()

	if err := s.analyticsRepo.StoreMovieView(ctx, event); err != nil {
		logger.GetLogger().Error("Failed to process movie view event",
			zap.Error(err),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to process movie view event: %w", err)
	}

	// Invalidate relevant cache entries
	s.invalidateMovieStatsCache(ctx, event.MovieID)

	return nil
}

// ProcessMovieSearch processes a movie search event
func (s *analyticsService) ProcessMovieSearch(ctx context.Context, event *domain.MovieSearchEvent) error {
	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("Movie search event processed",
			zap.Duration("duration", time.Since(start)),
			zap.String("event_id", event.EventID),
			zap.String("query", event.Query))
	}()

	if err := s.analyticsRepo.StoreMovieSearch(ctx, event); err != nil {
		logger.GetLogger().Error("Failed to process movie search event",
			zap.Error(err),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to process movie search event: %w", err)
	}

	return nil
}

// ProcessUserSession processes a user session event
func (s *analyticsService) ProcessUserSession(ctx context.Context, event *domain.UserSessionEvent) error {
	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("User session event processed",
			zap.Duration("duration", time.Since(start)),
			zap.String("event_id", event.EventID),
			zap.String("user_id", event.UserID))
	}()

	if err := s.analyticsRepo.StoreUserSession(ctx, event); err != nil {
		logger.GetLogger().Error("Failed to process user session event",
			zap.Error(err),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to process user session event: %w", err)
	}

	// Invalidate relevant cache entries
	s.invalidateUserStatsCache(ctx, event.UserID)

	return nil
}

// ProcessRecommendation processes a recommendation event
func (s *analyticsService) ProcessRecommendation(ctx context.Context, event *domain.RecommendationEvent) error {
	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("Recommendation event processed",
			zap.Duration("duration", time.Since(start)),
			zap.String("event_id", event.EventID))
	}()

	if err := s.analyticsRepo.StoreRecommendation(ctx, event); err != nil {
		logger.GetLogger().Error("Failed to process recommendation event",
			zap.Error(err),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to process recommendation event: %w", err)
	}

	return nil
}

// ProcessRating processes a rating event
func (s *analyticsService) ProcessRating(ctx context.Context, event *domain.RatingEvent) error {
	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("Rating event processed",
			zap.Duration("duration", time.Since(start)),
			zap.String("event_id", event.EventID),
			zap.String("movie_id", event.MovieID))
	}()

	if err := s.analyticsRepo.StoreRating(ctx, event); err != nil {
		logger.GetLogger().Error("Failed to process rating event",
			zap.Error(err),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to process rating event: %w", err)
	}

	// Invalidate relevant cache entries
	s.invalidateMovieStatsCache(ctx, event.MovieID)

	return nil
}

// ProcessFavorite processes a favorite event
func (s *analyticsService) ProcessFavorite(ctx context.Context, event *domain.FavoriteEvent) error {
	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("Favorite event processed",
			zap.Duration("duration", time.Since(start)),
			zap.String("event_id", event.EventID),
			zap.String("movie_id", event.MovieID))
	}()

	if err := s.analyticsRepo.StoreFavorite(ctx, event); err != nil {
		logger.GetLogger().Error("Failed to process favorite event",
			zap.Error(err),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to process favorite event: %w", err)
	}

	// Invalidate relevant cache entries
	s.invalidateMovieStatsCache(ctx, event.MovieID)

	return nil
}

// ProcessMovieViewsBatch processes multiple movie view events in batch
func (s *analyticsService) ProcessMovieViewsBatch(ctx context.Context, events []*domain.MovieViewEvent) error {
	if len(events) == 0 {
		return nil
	}

	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("Movie views batch processed",
			zap.Duration("duration", time.Since(start)),
			zap.Int("events_count", len(events)))
	}()

	if err := s.analyticsRepo.StoreMovieViewsBatch(ctx, events); err != nil {
		logger.GetLogger().Error("Failed to process movie views batch",
			zap.Error(err),
			zap.Int("events_count", len(events)))
		return fmt.Errorf("failed to process movie views batch: %w", err)
	}

	// Invalidate cache for affected movies
	movieIDs := make(map[string]bool)
	for _, event := range events {
		movieIDs[event.MovieID] = true
	}

	for movieID := range movieIDs {
		s.invalidateMovieStatsCache(ctx, movieID)
	}

	return nil
}

// ProcessMovieSearchesBatch processes multiple movie search events in batch
func (s *analyticsService) ProcessMovieSearchesBatch(ctx context.Context, events []*domain.MovieSearchEvent) error {
	if len(events) == 0 {
		return nil
	}

	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("Movie searches batch processed",
			zap.Duration("duration", time.Since(start)),
			zap.Int("events_count", len(events)))
	}()

	if err := s.analyticsRepo.StoreMovieSearchesBatch(ctx, events); err != nil {
		logger.GetLogger().Error("Failed to process movie searches batch",
			zap.Error(err),
			zap.Int("events_count", len(events)))
		return fmt.Errorf("failed to process movie searches batch: %w", err)
	}

	return nil
}

// GetMovieStats retrieves statistics for a specific movie
func (s *analyticsService) GetMovieStats(ctx context.Context, movieID string, timeRange *domain.TimeRange) (*domain.MovieStats, error) {
	// Try cache first
	if s.cache != nil {
		cacheKey := fmt.Sprintf("movie_stats:%s:%d:%d", movieID, timeRange.Start.Unix(), timeRange.End.Unix())
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var stats domain.MovieStats
			if err := json.Unmarshal([]byte(cached), &stats); err == nil {
				logger.GetLogger().Debug("Movie stats cache hit",
					zap.String("cache_key", cacheKey))
				return &stats, nil
			}
		}
	}

	// Get from repository
	stats, err := s.analyticsRepo.GetMovieStats(ctx, movieID, timeRange)
	if err != nil {
		logger.GetLogger().Error("Failed to get movie stats",
			zap.Error(err),
			zap.String("movie_id", movieID))
		return nil, fmt.Errorf("failed to get movie stats: %w", err)
	}

	// Cache result
	if s.cache != nil {
		cacheKey := fmt.Sprintf("movie_stats:%s:%d:%d", movieID, timeRange.Start.Unix(), timeRange.End.Unix())
		if statsJSON, err := json.Marshal(stats); err == nil {
			s.cache.Set(ctx, cacheKey, string(statsJSON), 15*time.Minute)
		}
	}

	logger.GetLogger().Info("Movie stats retrieved",
		zap.String("movie_id", movieID),
		zap.Int64("total_views", stats.TotalViews))

	return stats, nil
}

// GetTopMovies retrieves top movies by views
func (s *analyticsService) GetTopMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.MovieStats, error) {
	// Try cache first
	if s.cache != nil {
		cacheKey := fmt.Sprintf("top_movies:%d:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix(), limit)
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var movies []*domain.MovieStats
			if err := json.Unmarshal([]byte(cached), &movies); err == nil {
				logger.GetLogger().Debug("Top movies cache hit",
					zap.String("cache_key", cacheKey))
				return movies, nil
			}
		}
	}

	// Get from repository
	movies, err := s.analyticsRepo.GetTopMovies(ctx, timeRange, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to get top movies",
			zap.Error(err))
		return nil, fmt.Errorf("failed to get top movies: %w", err)
	}

	// Cache result
	if s.cache != nil {
		cacheKey := fmt.Sprintf("top_movies:%d:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix(), limit)
		if moviesJSON, err := json.Marshal(movies); err == nil {
			s.cache.Set(ctx, cacheKey, string(moviesJSON), 10*time.Minute)
		}
	}

	logger.GetLogger().Info("Top movies retrieved",
		zap.Int("movies_count", len(movies)))

	return movies, nil
}

// GetTrendingMovies retrieves trending movies
func (s *analyticsService) GetTrendingMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.TrendingMovie, error) {
	// Try cache first
	if s.cache != nil {
		cacheKey := fmt.Sprintf("trending_movies:%d:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix(), limit)
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var movies []*domain.TrendingMovie
			if err := json.Unmarshal([]byte(cached), &movies); err == nil {
				logger.GetLogger().Debug("Trending movies cache hit",
					zap.String("cache_key", cacheKey))
				return movies, nil
			}
		}
	}

	// Get from repository
	movies, err := s.analyticsRepo.GetTrendingMovies(ctx, timeRange, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to get trending movies",
			zap.Error(err))
		return nil, fmt.Errorf("failed to get trending movies: %w", err)
	}

	// Cache result
	if s.cache != nil {
		cacheKey := fmt.Sprintf("trending_movies:%d:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix(), limit)
		if moviesJSON, err := json.Marshal(movies); err == nil {
			s.cache.Set(ctx, cacheKey, string(moviesJSON), 5*time.Minute) // Shorter cache for trending
		}
	}

	logger.GetLogger().Info("Trending movies retrieved",
		zap.Int("movies_count", len(movies)))

	return movies, nil
}

// GetUserStats retrieves statistics for a specific user
func (s *analyticsService) GetUserStats(ctx context.Context, userID string, timeRange *domain.TimeRange) (*domain.UserStats, error) {
	// Try cache first
	if s.cache != nil {
		cacheKey := fmt.Sprintf("user_stats:%s:%d:%d", userID, timeRange.Start.Unix(), timeRange.End.Unix())
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var stats domain.UserStats
			if err := json.Unmarshal([]byte(cached), &stats); err == nil {
				logger.GetLogger().Debug("User stats cache hit",
					zap.String("cache_key", cacheKey))
				return &stats, nil
			}
		}
	}

	// Get from repository
	stats, err := s.analyticsRepo.GetUserStats(ctx, userID, timeRange)
	if err != nil {
		logger.GetLogger().Error("Failed to get user stats",
			zap.Error(err),
			zap.String("user_id", userID))
		return nil, fmt.Errorf("failed to get user stats: %w", err)
	}

	// Cache result
	if s.cache != nil {
		cacheKey := fmt.Sprintf("user_stats:%s:%d:%d", userID, timeRange.Start.Unix(), timeRange.End.Unix())
		if statsJSON, err := json.Marshal(stats); err == nil {
			s.cache.Set(ctx, cacheKey, string(statsJSON), 15*time.Minute)
		}
	}

	logger.GetLogger().Info("User stats retrieved",
		zap.String("user_id", userID))

	return stats, nil
}

// GetTopUsers retrieves top users by activity
func (s *analyticsService) GetTopUsers(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.UserStats, error) {
	// Try cache first
	if s.cache != nil {
		cacheKey := fmt.Sprintf("top_users:%d:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix(), limit)
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var users []*domain.UserStats
			if err := json.Unmarshal([]byte(cached), &users); err == nil {
				logger.GetLogger().Debug("Top users cache hit",
					zap.String("cache_key", cacheKey))
				return users, nil
			}
		}
	}

	// Get from repository
	users, err := s.analyticsRepo.GetTopUsers(ctx, timeRange, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to get top users",
			zap.Error(err))
		return nil, fmt.Errorf("failed to get top users: %w", err)
	}

	// Cache result
	if s.cache != nil {
		cacheKey := fmt.Sprintf("top_users:%d:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix(), limit)
		if usersJSON, err := json.Marshal(users); err == nil {
			s.cache.Set(ctx, cacheKey, string(usersJSON), 10*time.Minute)
		}
	}

	logger.GetLogger().Info("Top users retrieved",
		zap.Int("users_count", len(users)))

	return users, nil
}

// GetPopularGenres retrieves popular genres
func (s *analyticsService) GetPopularGenres(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.PopularGenre, error) {
	// Try cache first
	if s.cache != nil {
		cacheKey := fmt.Sprintf("popular_genres:%d:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix(), limit)
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var genres []*domain.PopularGenre
			if err := json.Unmarshal([]byte(cached), &genres); err == nil {
				logger.GetLogger().Debug("Popular genres cache hit",
					zap.String("cache_key", cacheKey))
				return genres, nil
			}
		}
	}

	// Get from repository
	genres, err := s.analyticsRepo.GetPopularGenres(ctx, timeRange, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to get popular genres",
			zap.Error(err))
		return nil, fmt.Errorf("failed to get popular genres: %w", err)
	}

	// Cache result
	if s.cache != nil {
		cacheKey := fmt.Sprintf("popular_genres:%d:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix(), limit)
		if genresJSON, err := json.Marshal(genres); err == nil {
			s.cache.Set(ctx, cacheKey, string(genresJSON), 30*time.Minute)
		}
	}

	logger.GetLogger().Info("Popular genres retrieved",
		zap.Int("genres_count", len(genres)))

	return genres, nil
}

// ExecuteQuery executes a custom analytics query
func (s *analyticsService) ExecuteQuery(ctx context.Context, query *domain.AnalyticsQuery) (*domain.AnalyticsResult, error) {
	start := time.Now()

	result, err := s.analyticsRepo.ExecuteQuery(ctx, query)
	if err != nil {
		logger.GetLogger().Error("Failed to execute analytics query",
			zap.Error(err),
			zap.String("metric", query.Metric))
		return nil, fmt.Errorf("failed to execute analytics query: %w", err)
	}

	result.QueryTime = time.Since(start)

	logger.GetLogger().Info("Analytics query executed",
		zap.String("metric", query.Metric),
		zap.Duration("query_time", result.QueryTime),
		zap.Int64("total_results", result.Total))

	return result, nil
}

// GetDailyStats retrieves daily statistics
func (s *analyticsService) GetDailyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	// Try cache first
	if s.cache != nil {
		cacheKey := fmt.Sprintf("daily_stats:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix())
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var stats map[string]interface{}
			if err := json.Unmarshal([]byte(cached), &stats); err == nil {
				logger.GetLogger().Debug("Daily stats cache hit",
					zap.String("cache_key", cacheKey))
				return stats, nil
			}
		}
	}

	// Get from repository
	stats, err := s.analyticsRepo.GetDailyStats(ctx, timeRange)
	if err != nil {
		logger.GetLogger().Error("Failed to get daily stats",
			zap.Error(err))
		return nil, fmt.Errorf("failed to get daily stats: %w", err)
	}

	// Cache result
	if s.cache != nil {
		cacheKey := fmt.Sprintf("daily_stats:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix())
		if statsJSON, err := json.Marshal(stats); err == nil {
			s.cache.Set(ctx, cacheKey, string(statsJSON), 1*time.Hour)
		}
	}

	return stats, nil
}

// GetWeeklyStats retrieves weekly statistics
func (s *analyticsService) GetWeeklyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	// Try cache first
	if s.cache != nil {
		cacheKey := fmt.Sprintf("weekly_stats:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix())
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var stats map[string]interface{}
			if err := json.Unmarshal([]byte(cached), &stats); err == nil {
				logger.GetLogger().Debug("Weekly stats cache hit",
					zap.String("cache_key", cacheKey))
				return stats, nil
			}
		}
	}

	// Get from repository
	stats, err := s.analyticsRepo.GetWeeklyStats(ctx, timeRange)
	if err != nil {
		logger.GetLogger().Error("Failed to get weekly stats",
			zap.Error(err))
		return nil, fmt.Errorf("failed to get weekly stats: %w", err)
	}

	// Cache result
	if s.cache != nil {
		cacheKey := fmt.Sprintf("weekly_stats:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix())
		if statsJSON, err := json.Marshal(stats); err == nil {
			s.cache.Set(ctx, cacheKey, string(statsJSON), 2*time.Hour)
		}
	}

	return stats, nil
}

// GetMonthlyStats retrieves monthly statistics
func (s *analyticsService) GetMonthlyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	// Try cache first
	if s.cache != nil {
		cacheKey := fmt.Sprintf("monthly_stats:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix())
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var stats map[string]interface{}
			if err := json.Unmarshal([]byte(cached), &stats); err == nil {
				logger.GetLogger().Debug("Monthly stats cache hit",
					zap.String("cache_key", cacheKey))
				return stats, nil
			}
		}
	}

	// Get from repository
	stats, err := s.analyticsRepo.GetMonthlyStats(ctx, timeRange)
	if err != nil {
		logger.GetLogger().Error("Failed to get monthly stats",
			zap.Error(err))
		return nil, fmt.Errorf("failed to get monthly stats: %w", err)
	}

	// Cache result
	if s.cache != nil {
		cacheKey := fmt.Sprintf("monthly_stats:%d:%d", timeRange.Start.Unix(), timeRange.End.Unix())
		if statsJSON, err := json.Marshal(stats); err == nil {
			s.cache.Set(ctx, cacheKey, string(statsJSON), 6*time.Hour)
		}
	}

	return stats, nil
}

// GenerateReport generates a report
func (s *analyticsService) GenerateReport(ctx context.Context, request *domain.ReportRequest) (*domain.Report, error) {
	report, err := s.analyticsRepo.GenerateReport(ctx, request)
	if err != nil {
		logger.GetLogger().Error("Failed to generate report",
			zap.Error(err),
			zap.String("report_type", request.ReportType))
		return nil, fmt.Errorf("failed to generate report: %w", err)
	}

	logger.GetLogger().Info("Report generated",
		zap.String("report_id", report.ReportID),
		zap.String("report_type", report.ReportType))

	return report, nil
}

// GetReport retrieves a report
func (s *analyticsService) GetReport(ctx context.Context, reportID string) (*domain.Report, error) {
	report, err := s.analyticsRepo.GetReport(ctx, reportID)
	if err != nil {
		logger.GetLogger().Error("Failed to get report",
			zap.Error(err),
			zap.String("report_id", reportID))
		return nil, fmt.Errorf("failed to get report: %w", err)
	}

	return report, nil
}

// ListReports lists reports for a user
func (s *analyticsService) ListReports(ctx context.Context, userID string, limit int) ([]*domain.Report, error) {
	reports, err := s.analyticsRepo.ListReports(ctx, userID, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to list reports",
			zap.Error(err),
			zap.String("user_id", userID))
		return nil, fmt.Errorf("failed to list reports: %w", err)
	}

	return reports, nil
}

// DeleteReport deletes a report
func (s *analyticsService) DeleteReport(ctx context.Context, reportID string) error {
	if err := s.analyticsRepo.DeleteReport(ctx, reportID); err != nil {
		logger.GetLogger().Error("Failed to delete report",
			zap.Error(err),
			zap.String("report_id", reportID))
		return fmt.Errorf("failed to delete report: %w", err)
	}

	logger.GetLogger().Info("Report deleted",
		zap.String("report_id", reportID))

	return nil
}

// GetRealTimeStats retrieves real-time statistics
func (s *analyticsService) GetRealTimeStats(ctx context.Context) (map[string]interface{}, error) {
	// This would typically use materialized views or real-time aggregations
	// For now, we'll implement a basic version

	activeUsers, _ := s.GetLiveUserCount(ctx)
	activeMovies, _ := s.GetActiveMovies(ctx, 5*time.Minute)

	stats := map[string]interface{}{
		"active_users":  activeUsers,
		"active_movies": activeMovies,
		"last_updated":  time.Now(),
	}

	return stats, nil
}

// GetLiveUserCount retrieves the count of currently active users
func (s *analyticsService) GetLiveUserCount(ctx context.Context) (int64, error) {
	since := time.Now().Add(-5 * time.Minute)
	count, err := s.analyticsRepo.GetLiveUserCount(ctx, since)
	if err != nil {
		logger.GetLogger().Error("Failed to get live user count",
			zap.Error(err),
			zap.Time("since", since))
		return 0, fmt.Errorf("failed to get live user count: %w", err)
	}

	return count, nil
}

// GetActiveMovies retrieves currently active movies
func (s *analyticsService) GetActiveMovies(ctx context.Context, timeWindow time.Duration) ([]string, error) {
	if timeWindow <= 0 {
		timeWindow = 5 * time.Minute
	}

	since := time.Now().Add(-timeWindow)
	movies, err := s.analyticsRepo.GetActiveMovies(ctx, since)
	if err != nil {
		logger.GetLogger().Error("Failed to get active movies",
			zap.Error(err),
			zap.Duration("time_window", timeWindow))
		return nil, fmt.Errorf("failed to get active movies: %w", err)
	}

	return movies, nil
}

// Helper methods

func (s *analyticsService) invalidateMovieStatsCache(ctx context.Context, movieID string) {
	if s.cache == nil {
		return
	}

	// Invalidate various movie-related cache keys
	patterns := []string{
		fmt.Sprintf("movie_stats:%s:", movieID),
		"top_movies:",
		"trending_movies:",
	}

	for _, pattern := range patterns {
		// In a real implementation, you would use cache delete pattern function
		logger.GetLogger().Debug("Invalidating movie stats cache pattern",
			zap.String("pattern", pattern))
	}
}

func (s *analyticsService) invalidateUserStatsCache(ctx context.Context, userID string) {
	if s.cache == nil {
		return
	}

	// Invalidate various user-related cache keys
	patterns := []string{
		fmt.Sprintf("user_stats:%s:", userID),
		"top_users:",
	}

	for _, pattern := range patterns {
		// In a real implementation, you would use cache delete pattern function
		logger.GetLogger().Debug("Invalidating user stats cache pattern",
			zap.String("pattern", pattern))
	}
}
