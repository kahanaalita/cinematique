package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cinematique/services/analytics-service/internal/analytics/domain"
	"cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/config"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type MockAnalyticsService struct {
	liveUsers    int64
	activeMovies []string
	err          error
}

func (m *MockAnalyticsService) ProcessMovieView(ctx context.Context, event *domain.MovieViewEvent) error {
	return nil
}

func (m *MockAnalyticsService) ProcessMovieSearch(ctx context.Context, event *domain.MovieSearchEvent) error {
	return nil
}

func (m *MockAnalyticsService) ProcessUserSession(ctx context.Context, event *domain.UserSessionEvent) error {
	return nil
}

func (m *MockAnalyticsService) ProcessRecommendation(ctx context.Context, event *domain.RecommendationEvent) error {
	return nil
}

func (m *MockAnalyticsService) ProcessRating(ctx context.Context, event *domain.RatingEvent) error {
	return nil
}

func (m *MockAnalyticsService) ProcessFavorite(ctx context.Context, event *domain.FavoriteEvent) error {
	return nil
}

func (m *MockAnalyticsService) ProcessMovieViewsBatch(ctx context.Context, events []*domain.MovieViewEvent) error {
	return nil
}

func (m *MockAnalyticsService) ProcessMovieSearchesBatch(ctx context.Context, events []*domain.MovieSearchEvent) error {
	return nil
}

func (m *MockAnalyticsService) GetMovieStats(ctx context.Context, movieID string, timeRange *domain.TimeRange) (*domain.MovieStats, error) {
	return nil, nil
}

func (m *MockAnalyticsService) GetTopMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.MovieStats, error) {
	return nil, nil
}

func (m *MockAnalyticsService) GetTrendingMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.TrendingMovie, error) {
	return nil, nil
}

func (m *MockAnalyticsService) GetUserStats(ctx context.Context, userID string, timeRange *domain.TimeRange) (*domain.UserStats, error) {
	return nil, nil
}

func (m *MockAnalyticsService) GetTopUsers(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.UserStats, error) {
	return nil, nil
}

func (m *MockAnalyticsService) GetPopularGenres(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.PopularGenre, error) {
	return nil, nil
}

func (m *MockAnalyticsService) ExecuteQuery(ctx context.Context, query *domain.AnalyticsQuery) (*domain.AnalyticsResult, error) {
	return nil, nil
}

func (m *MockAnalyticsService) GetDailyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	return nil, nil
}

func (m *MockAnalyticsService) GetWeeklyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	return nil, nil
}

func (m *MockAnalyticsService) GetMonthlyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	return nil, nil
}

func (m *MockAnalyticsService) GenerateReport(ctx context.Context, request *domain.ReportRequest) (*domain.Report, error) {
	return nil, nil
}

func (m *MockAnalyticsService) GetReport(ctx context.Context, reportID string) (*domain.Report, error) {
	return nil, nil
}

func (m *MockAnalyticsService) ListReports(ctx context.Context, userID string, limit int) ([]*domain.Report, error) {
	return nil, nil
}

func (m *MockAnalyticsService) DeleteReport(ctx context.Context, reportID string) error {
	return nil
}

func (m *MockAnalyticsService) GetRealTimeStats(ctx context.Context) (map[string]interface{}, error) {
	return map[string]interface{}{
		"active_users":  m.liveUsers,
		"active_movies": m.activeMovies,
	}, m.err
}

func (m *MockAnalyticsService) GetLiveUserCount(ctx context.Context) (int64, error) {
	return m.liveUsers, m.err
}

func (m *MockAnalyticsService) GetActiveMovies(ctx context.Context, timeWindow time.Duration) ([]string, error) {
	return m.activeMovies, m.err
}

func TestAnalyticsHandler_GetLiveUserCount(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewAnalyticsHandler(&MockAnalyticsService{liveUsers: 12}, nil)
	router := gin.New()
	router.GET("/api/v1/analytics/realtime/users", handler.GetLiveUserCount)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/realtime/users", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.Equal(t, float64(12), response["live_users"])
}

func TestAnalyticsHandler_GetActiveMovies(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewAnalyticsHandler(&MockAnalyticsService{activeMovies: []string{"movie-1", "movie-2"}}, nil)
	router := gin.New()
	router.GET("/api/v1/analytics/realtime/movies", handler.GetActiveMovies)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/realtime/movies?time_window=600", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.Equal(t, float64(2), response["total"])
}

func TestAnalyticsHandler_AdminRoutesRequireAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	authMiddleware := auth.NewAuthMiddleware(
		auth.NewTokenValidator(auth.NewJWTManager(config.JWTConfig{
			Secret:     "analytics-handler-test-secret",
			Expiration: time.Hour,
		}), "/health", "/ready", "/metrics"),
		auth.NewInMemoryTokenBlacklist(),
		true,
	)

	handler := NewAnalyticsHandler(&MockAnalyticsService{}, authMiddleware)
	router := gin.New()
	handler.RegisterRoutes(router)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/stats/daily", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAnalyticsHandler_RealTimeRoutesRemainPublic(t *testing.T) {
	gin.SetMode(gin.TestMode)

	authMiddleware := auth.NewAuthMiddleware(
		auth.NewTokenValidator(auth.NewJWTManager(config.JWTConfig{
			Secret:     "analytics-handler-test-secret",
			Expiration: time.Hour,
		}), "/health", "/ready", "/metrics"),
		auth.NewInMemoryTokenBlacklist(),
		true,
	)

	handler := NewAnalyticsHandler(&MockAnalyticsService{liveUsers: 3}, authMiddleware)
	router := gin.New()
	handler.RegisterRoutes(router)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/realtime/users", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
