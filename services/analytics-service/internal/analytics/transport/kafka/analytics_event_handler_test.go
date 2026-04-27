package kafka

import (
	"context"
	"errors"
	"testing"
	"time"

	"cinematique/services/analytics-service/internal/analytics/domain"
	"cinematique/shared/pkg/messaging"

	"github.com/stretchr/testify/assert"
)

type stubAnalyticsService struct {
	lastMovieView *domain.MovieViewEvent
	lastFavorite  *domain.FavoriteEvent
	lastRating    *domain.RatingEvent
	movieViewErr  error
}

func (s *stubAnalyticsService) ProcessMovieView(ctx context.Context, event *domain.MovieViewEvent) error {
	s.lastMovieView = event
	if s.movieViewErr != nil {
		return s.movieViewErr
	}
	return nil
}

func (s *stubAnalyticsService) ProcessMovieSearch(ctx context.Context, event *domain.MovieSearchEvent) error {
	return nil
}

func (s *stubAnalyticsService) ProcessUserSession(ctx context.Context, event *domain.UserSessionEvent) error {
	return nil
}

func (s *stubAnalyticsService) ProcessRecommendation(ctx context.Context, event *domain.RecommendationEvent) error {
	return nil
}

func (s *stubAnalyticsService) ProcessRating(ctx context.Context, event *domain.RatingEvent) error {
	s.lastRating = event
	return nil
}

func (s *stubAnalyticsService) ProcessFavorite(ctx context.Context, event *domain.FavoriteEvent) error {
	s.lastFavorite = event
	return nil
}

func (s *stubAnalyticsService) ProcessMovieViewsBatch(ctx context.Context, events []*domain.MovieViewEvent) error {
	return nil
}

func (s *stubAnalyticsService) ProcessMovieSearchesBatch(ctx context.Context, events []*domain.MovieSearchEvent) error {
	return nil
}

func (s *stubAnalyticsService) GetMovieStats(ctx context.Context, movieID string, timeRange *domain.TimeRange) (*domain.MovieStats, error) {
	return nil, nil
}

func (s *stubAnalyticsService) GetTopMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.MovieStats, error) {
	return nil, nil
}

func (s *stubAnalyticsService) GetTrendingMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.TrendingMovie, error) {
	return nil, nil
}

func (s *stubAnalyticsService) GetUserStats(ctx context.Context, userID string, timeRange *domain.TimeRange) (*domain.UserStats, error) {
	return nil, nil
}

func (s *stubAnalyticsService) GetTopUsers(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.UserStats, error) {
	return nil, nil
}

func (s *stubAnalyticsService) GetPopularGenres(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.PopularGenre, error) {
	return nil, nil
}

func (s *stubAnalyticsService) ExecuteQuery(ctx context.Context, query *domain.AnalyticsQuery) (*domain.AnalyticsResult, error) {
	return nil, nil
}

func (s *stubAnalyticsService) GetDailyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	return nil, nil
}

func (s *stubAnalyticsService) GetWeeklyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	return nil, nil
}

func (s *stubAnalyticsService) GetMonthlyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	return nil, nil
}

func (s *stubAnalyticsService) GenerateReport(ctx context.Context, request *domain.ReportRequest) (*domain.Report, error) {
	return nil, nil
}

func (s *stubAnalyticsService) GetReport(ctx context.Context, reportID string) (*domain.Report, error) {
	return nil, nil
}

func (s *stubAnalyticsService) ListReports(ctx context.Context, userID string, limit int) ([]*domain.Report, error) {
	return nil, nil
}

func (s *stubAnalyticsService) DeleteReport(ctx context.Context, reportID string) error {
	return nil
}

func (s *stubAnalyticsService) GetRealTimeStats(ctx context.Context) (map[string]interface{}, error) {
	return nil, nil
}

func (s *stubAnalyticsService) GetLiveUserCount(ctx context.Context) (int64, error) {
	return 0, nil
}

func (s *stubAnalyticsService) GetActiveMovies(ctx context.Context, timeWindow time.Duration) ([]string, error) {
	return nil, nil
}

func TestAnalyticsEventHandler_HandleMovieViewsTopic(t *testing.T) {
	svc := &stubAnalyticsService{}
	handler := NewAnalyticsEventHandler(svc)

	err := handler.handleMovieEvent(context.Background(), &messaging.Message{
		Topic: "movie-views",
		Key:   "movie-1",
		Value: []byte(`{"type":"movie-view","movie_id":"movie-1","duration":120,"completed":true,"quality":"hd","device_type":"web","timestamp":"2026-04-16T12:00:00Z"}`),
	})

	assert.NoError(t, err)
	if assert.NotNil(t, svc.lastMovieView) {
		assert.Equal(t, "movie-1", svc.lastMovieView.MovieID)
		assert.Equal(t, 120, svc.lastMovieView.Duration)
		assert.True(t, svc.lastMovieView.Completed)
	}
}

func TestAnalyticsEventHandler_HandleMovieViewsTopic_PropagatesServiceError(t *testing.T) {
	svc := &stubAnalyticsService{movieViewErr: errors.New("clickhouse unavailable")}
	handler := NewAnalyticsEventHandler(svc)

	err := handler.handleMovieEvent(context.Background(), &messaging.Message{
		Topic: "movie-views",
		Key:   "movie-1",
		Value: []byte(`{"type":"movie-view","movie_id":"movie-1","duration":120,"completed":true,"quality":"hd","device_type":"web","timestamp":"2026-04-16T12:00:00Z"}`),
	})

	assert.EqualError(t, err, "failed to process movie view event: clickhouse unavailable")
}

func TestAnalyticsEventHandler_HandleMovieCompletedEvent(t *testing.T) {
	svc := &stubAnalyticsService{}
	handler := NewAnalyticsEventHandler(svc)

	err := handler.handleMovieEvent(context.Background(), &messaging.Message{
		Topic: "movie-events",
		Key:   "movie-9",
		Value: []byte(`{"event_type":"movie_completed","movie_id":"movie-9","user_id":"user-7","duration":142,"quality":"4k","device_type":"tv","timestamp":"2026-04-16T12:00:00Z"}`),
	})

	assert.NoError(t, err)
	if assert.NotNil(t, svc.lastMovieView) {
		assert.Equal(t, "movie-9", svc.lastMovieView.MovieID)
		assert.Equal(t, "user-7", svc.lastMovieView.UserID)
		assert.Equal(t, 142, svc.lastMovieView.Duration)
		assert.True(t, svc.lastMovieView.Completed)
	}
}

func TestAnalyticsEventHandler_HandleFavoriteAliases(t *testing.T) {
	svc := &stubAnalyticsService{}
	handler := NewAnalyticsEventHandler(svc)

	err := handler.handleFavoriteEvent(context.Background(), &messaging.Message{
		Topic: "favorite-events",
		Key:   "movie-2",
		Value: []byte(`{"type":"favorite_add","movie_id":"movie-2","user_id":"user-1","timestamp":"2026-04-16T12:00:00Z"}`),
	})

	assert.NoError(t, err)
	if assert.NotNil(t, svc.lastFavorite) {
		assert.Equal(t, domain.EventTypeFavoriteAdd, svc.lastFavorite.EventType)
		assert.Equal(t, "movie-2", svc.lastFavorite.MovieID)
	}
}

func TestAnalyticsEventHandler_HandleRatingWithoutPreviousValue(t *testing.T) {
	svc := &stubAnalyticsService{}
	handler := NewAnalyticsEventHandler(svc)

	err := handler.handleRatingEvent(context.Background(), &messaging.Message{
		Topic: "rating-events",
		Key:   "movie-3",
		Value: []byte(`{"event_type":"rating_given","movie_id":"movie-3","user_id":"user-1","rating":9.1,"timestamp":1713268800}`),
	})

	assert.NoError(t, err)
	if assert.NotNil(t, svc.lastRating) {
		assert.Equal(t, "movie-3", svc.lastRating.MovieID)
		assert.NotNil(t, svc.lastRating.PreviousRating)
		assert.Equal(t, 0.0, *svc.lastRating.PreviousRating)
	}
}
