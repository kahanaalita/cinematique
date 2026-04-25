package service

import (
	"context"
	"testing"
	"time"

	"cinematique/services/analytics-service/internal/analytics/domain"
	"cinematique/shared/pkg/cache"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockAnalyticsRepository мок для репозитория аналитики
type MockAnalyticsRepository struct {
	mock.Mock
}

func (m *MockAnalyticsRepository) StoreMovieView(ctx context.Context, event *domain.MovieViewEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockAnalyticsRepository) StoreMovieSearch(ctx context.Context, event *domain.MovieSearchEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockAnalyticsRepository) StoreUserSession(ctx context.Context, event *domain.UserSessionEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockAnalyticsRepository) StoreRecommendation(ctx context.Context, event *domain.RecommendationEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockAnalyticsRepository) StoreRating(ctx context.Context, event *domain.RatingEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockAnalyticsRepository) StoreFavorite(ctx context.Context, event *domain.FavoriteEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockAnalyticsRepository) InitializeTables(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockAnalyticsRepository) StoreMovieViewsBatch(ctx context.Context, events []*domain.MovieViewEvent) error {
	args := m.Called(ctx, events)
	return args.Error(0)
}

func (m *MockAnalyticsRepository) StoreMovieSearchesBatch(ctx context.Context, events []*domain.MovieSearchEvent) error {
	args := m.Called(ctx, events)
	return args.Error(0)
}

func (m *MockAnalyticsRepository) GetMovieStats(ctx context.Context, movieID string, timeRange *domain.TimeRange) (*domain.MovieStats, error) {
	args := m.Called(ctx, movieID, timeRange)
	return args.Get(0).(*domain.MovieStats), args.Error(1)
}

func (m *MockAnalyticsRepository) GetTopMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.MovieStats, error) {
	args := m.Called(ctx, timeRange, limit)
	return args.Get(0).([]*domain.MovieStats), args.Error(1)
}

func (m *MockAnalyticsRepository) GetTrendingMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.TrendingMovie, error) {
	args := m.Called(ctx, timeRange, limit)
	return args.Get(0).([]*domain.TrendingMovie), args.Error(1)
}

func (m *MockAnalyticsRepository) GetUserStats(ctx context.Context, userID string, timeRange *domain.TimeRange) (*domain.UserStats, error) {
	args := m.Called(ctx, userID, timeRange)
	return args.Get(0).(*domain.UserStats), args.Error(1)
}

func (m *MockAnalyticsRepository) GetTopUsers(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.UserStats, error) {
	args := m.Called(ctx, timeRange, limit)
	return args.Get(0).([]*domain.UserStats), args.Error(1)
}

func (m *MockAnalyticsRepository) GetPopularGenres(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.PopularGenre, error) {
	args := m.Called(ctx, timeRange, limit)
	return args.Get(0).([]*domain.PopularGenre), args.Error(1)
}

func (m *MockAnalyticsRepository) ExecuteQuery(ctx context.Context, query *domain.AnalyticsQuery) (*domain.AnalyticsResult, error) {
	args := m.Called(ctx, query)
	return args.Get(0).(*domain.AnalyticsResult), args.Error(1)
}

func (m *MockAnalyticsRepository) GetDailyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	args := m.Called(ctx, timeRange)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockAnalyticsRepository) GetWeeklyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	args := m.Called(ctx, timeRange)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockAnalyticsRepository) GetMonthlyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	args := m.Called(ctx, timeRange)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockAnalyticsRepository) GetLiveUserCount(ctx context.Context, since time.Time) (int64, error) {
	args := m.Called(ctx, since)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockAnalyticsRepository) GetActiveMovies(ctx context.Context, since time.Time) ([]string, error) {
	args := m.Called(ctx, since)
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockAnalyticsRepository) GenerateReport(ctx context.Context, request *domain.ReportRequest) (*domain.Report, error) {
	args := m.Called(ctx, request)
	return args.Get(0).(*domain.Report), args.Error(1)
}

func (m *MockAnalyticsRepository) GetReport(ctx context.Context, reportID string) (*domain.Report, error) {
	args := m.Called(ctx, reportID)
	return args.Get(0).(*domain.Report), args.Error(1)
}

func (m *MockAnalyticsRepository) ListReports(ctx context.Context, userID string, limit int) ([]*domain.Report, error) {
	args := m.Called(ctx, userID, limit)
	return args.Get(0).([]*domain.Report), args.Error(1)
}

func (m *MockAnalyticsRepository) DeleteReport(ctx context.Context, reportID string) error {
	args := m.Called(ctx, reportID)
	return args.Error(0)
}

func TestAnalyticsService_ProcessMovieView(t *testing.T) {
	tests := []struct {
		name    string
		event   *domain.MovieViewEvent
		setup   func(*MockAnalyticsRepository)
		wantErr bool
	}{
		{
			name: "successful processing",
			event: &domain.MovieViewEvent{
				EventID:    "event-123",
				UserID:     "user-456",
				MovieID:    "movie-789",
				Timestamp:  time.Now(),
				Duration:   120,
				Completed:  true,
				Quality:    "HD",
				DeviceType: "web",
				IPAddress:  "192.168.1.1",
				UserAgent:  "Mozilla/5.0",
			},
			setup: func(repo *MockAnalyticsRepository) {
				repo.On("StoreMovieView", mock.Anything, mock.AnythingOfType("*domain.MovieViewEvent")).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "repository error",
			event: &domain.MovieViewEvent{
				EventID:   "event-123",
				MovieID:   "movie-789",
				Timestamp: time.Now(),
			},
			setup: func(repo *MockAnalyticsRepository) {
				repo.On("StoreMovieView", mock.Anything, mock.AnythingOfType("*domain.MovieViewEvent")).Return(assert.AnError)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &MockAnalyticsRepository{}
			tt.setup(mockRepo)

			service := NewAnalyticsService(mockRepo, nil)
			err := service.ProcessMovieView(context.Background(), tt.event)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestAnalyticsService_ProcessMovieViewsBatch(t *testing.T) {
	tests := []struct {
		name    string
		events  []*domain.MovieViewEvent
		setup   func(*MockAnalyticsRepository)
		wantErr bool
	}{
		{
			name: "successful batch processing",
			events: []*domain.MovieViewEvent{
				{
					EventID:   "event-1",
					MovieID:   "movie-1",
					Timestamp: time.Now(),
				},
				{
					EventID:   "event-2",
					MovieID:   "movie-2",
					Timestamp: time.Now(),
				},
			},
			setup: func(repo *MockAnalyticsRepository) {
				repo.On("StoreMovieViewsBatch", mock.Anything, mock.AnythingOfType("[]*domain.MovieViewEvent")).Return(nil)
			},
			wantErr: false,
		},
		{
			name:    "empty events slice",
			events:  []*domain.MovieViewEvent{},
			setup:   func(repo *MockAnalyticsRepository) {},
			wantErr: false,
		},
		{
			name: "repository error",
			events: []*domain.MovieViewEvent{
				{EventID: "event-1", MovieID: "movie-1", Timestamp: time.Now()},
			},
			setup: func(repo *MockAnalyticsRepository) {
				repo.On("StoreMovieViewsBatch", mock.Anything, mock.AnythingOfType("[]*domain.MovieViewEvent")).Return(assert.AnError)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &MockAnalyticsRepository{}
			tt.setup(mockRepo)

			service := NewAnalyticsService(mockRepo, nil)
			err := service.ProcessMovieViewsBatch(context.Background(), tt.events)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestNewAnalyticsService(t *testing.T) {
	mockRepo := &MockAnalyticsRepository{}
	mockCache := &cache.Cache{}

	service := NewAnalyticsService(mockRepo, mockCache)

	require.NotNil(t, service)
	assert.IsType(t, &analyticsService{}, service)
}

func TestAnalyticsService_GetLiveUserCount(t *testing.T) {
	mockRepo := &MockAnalyticsRepository{}
	mockRepo.On("GetLiveUserCount", mock.Anything, mock.AnythingOfType("time.Time")).Return(int64(7), nil)

	service := NewAnalyticsService(mockRepo, nil)
	count, err := service.GetLiveUserCount(context.Background())

	assert.NoError(t, err)
	assert.Equal(t, int64(7), count)
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetActiveMovies(t *testing.T) {
	mockRepo := &MockAnalyticsRepository{}
	mockRepo.On("GetActiveMovies", mock.Anything, mock.AnythingOfType("time.Time")).Return([]string{"movie-1", "movie-2"}, nil)

	service := NewAnalyticsService(mockRepo, nil)
	movies, err := service.GetActiveMovies(context.Background(), 5*time.Minute)

	assert.NoError(t, err)
	assert.Equal(t, []string{"movie-1", "movie-2"}, movies)
	mockRepo.AssertExpectations(t)
}
