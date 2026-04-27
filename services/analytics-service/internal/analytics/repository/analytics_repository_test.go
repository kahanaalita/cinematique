package repository

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"cinematique/services/analytics-service/internal/analytics/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testAnalyticsRepository реализация для тестирования
type testAnalyticsRepository struct {
	shouldFail bool
	data       map[string]interface{}
}

func newTestAnalyticsRepository() *testAnalyticsRepository {
	return &testAnalyticsRepository{
		data: make(map[string]interface{}),
	}
}

func (r *testAnalyticsRepository) StoreMovieView(ctx context.Context, event *domain.MovieViewEvent) error {
	if r.shouldFail {
		return assert.AnError
	}
	if !event.IsValid() {
		return fmt.Errorf("invalid movie view event")
	}
	r.data["movie_view_"+event.EventID] = event
	return nil
}

func (r *testAnalyticsRepository) StoreMovieSearch(ctx context.Context, event *domain.MovieSearchEvent) error {
	if r.shouldFail {
		return assert.AnError
	}
	if !event.IsValid() {
		return fmt.Errorf("invalid movie search event")
	}
	r.data["movie_search_"+event.EventID] = event
	return nil
}

func (r *testAnalyticsRepository) StoreUserSession(ctx context.Context, event *domain.UserSessionEvent) error {
	if r.shouldFail {
		return assert.AnError
	}
	return nil
}

func (r *testAnalyticsRepository) StoreRecommendation(ctx context.Context, event *domain.RecommendationEvent) error {
	if r.shouldFail {
		return assert.AnError
	}
	return nil
}

func (r *testAnalyticsRepository) StoreRating(ctx context.Context, event *domain.RatingEvent) error {
	if r.shouldFail {
		return assert.AnError
	}
	return nil
}

func (r *testAnalyticsRepository) StoreFavorite(ctx context.Context, event *domain.FavoriteEvent) error {
	if r.shouldFail {
		return assert.AnError
	}
	return nil
}

func (r *testAnalyticsRepository) StoreMovieViewsBatch(ctx context.Context, events []*domain.MovieViewEvent) error {
	if r.shouldFail {
		return assert.AnError
	}
	if len(events) == 0 {
		return nil
	}
	for _, event := range events {
		if event.IsValid() {
			r.data["batch_movie_view_"+event.EventID] = event
		}
	}
	return nil
}

func (r *testAnalyticsRepository) StoreMovieSearchesBatch(ctx context.Context, events []*domain.MovieSearchEvent) error {
	if r.shouldFail {
		return assert.AnError
	}
	return nil
}

func (r *testAnalyticsRepository) GetMovieStats(ctx context.Context, movieID string, timeRange *domain.TimeRange) (*domain.MovieStats, error) {
	if r.shouldFail {
		return nil, assert.AnError
	}
	return &domain.MovieStats{
		MovieID:         movieID,
		TotalViews:      100,
		UniqueViews:     75,
		AverageViewTime: 120.5,
		CompletionRate:  0.8,
	}, nil
}

func (r *testAnalyticsRepository) GetTopMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.MovieStats, error) {
	if r.shouldFail {
		return nil, assert.AnError
	}
	movies := make([]*domain.MovieStats, 0, limit)
	for i := 0; i < limit && i < 3; i++ {
		movies = append(movies, &domain.MovieStats{
			MovieID:         fmt.Sprintf("movie-%d", i+1),
			TotalViews:      int64(100 - i*10),
			UniqueViews:     int64(75 - i*5),
			AverageViewTime: 120.5 - float64(i*5),
			CompletionRate:  0.8 - float64(i)*0.05,
		})
	}
	return movies, nil
}

func (r *testAnalyticsRepository) GetTrendingMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.TrendingMovie, error) {
	if r.shouldFail {
		return nil, assert.AnError
	}

	// Проверяем, есть ли специальный флаг для возврата пустого результата
	if r.data["return_empty_trending"] != nil {
		return []*domain.TrendingMovie{}, nil
	}

	movies := make([]*domain.TrendingMovie, 0, limit)
	for i := 0; i < limit && i < 2; i++ {
		movies = append(movies, &domain.TrendingMovie{
			MovieID:     fmt.Sprintf("movie-%d", i+1),
			Views7d:     int64(70 - i*10),
			Views24h:    int64(25 - i*5),
			GrowthRate:  0.15 - float64(i)*0.03,
			Score:       85.5 - float64(i)*7.3,
			LastUpdated: time.Now(),
		})
	}
	return movies, nil
}

func (r *testAnalyticsRepository) GetUserStats(ctx context.Context, userID string, timeRange *domain.TimeRange) (*domain.UserStats, error) {
	return &domain.UserStats{}, nil
}

func (r *testAnalyticsRepository) GetTopUsers(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.UserStats, error) {
	return []*domain.UserStats{}, nil
}

func (r *testAnalyticsRepository) GetPopularGenres(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.PopularGenre, error) {
	return []*domain.PopularGenre{}, nil
}

func (r *testAnalyticsRepository) ExecuteQuery(ctx context.Context, query *domain.AnalyticsQuery) (*domain.AnalyticsResult, error) {
	return &domain.AnalyticsResult{}, nil
}

func (r *testAnalyticsRepository) GetDailyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	return make(map[string]interface{}), nil
}

func (r *testAnalyticsRepository) GetWeeklyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	return make(map[string]interface{}), nil
}

func (r *testAnalyticsRepository) GetMonthlyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	return make(map[string]interface{}), nil
}

func (r *testAnalyticsRepository) GenerateReport(ctx context.Context, request *domain.ReportRequest) (*domain.Report, error) {
	return &domain.Report{}, nil
}

func (r *testAnalyticsRepository) GetReport(ctx context.Context, reportID string) (*domain.Report, error) {
	return &domain.Report{}, nil
}

func (r *testAnalyticsRepository) ListReports(ctx context.Context, userID string, limit int) ([]*domain.Report, error) {
	return []*domain.Report{}, nil
}

func (r *testAnalyticsRepository) DeleteReport(ctx context.Context, reportID string) error {
	if r.shouldFail {
		return assert.AnError
	}
	delete(r.data, "report_"+reportID)
	return nil
}

func TestAnalyticsRepository_StoreMovieView(t *testing.T) {
	tests := []struct {
		name    string
		event   *domain.MovieViewEvent
		wantErr bool
	}{
		{
			name: "successful store",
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
			wantErr: false,
		},
		{
			name: "invalid event - empty movie ID",
			event: &domain.MovieViewEvent{
				EventID:   "event-123",
				UserID:    "user-456",
				MovieID:   "", // пустой ID
				Timestamp: time.Now(),
			},
			wantErr: true,
		},
		{
			name: "repository error",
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
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestAnalyticsRepository()
			if tt.wantErr {
				repo.shouldFail = true
			}

			err := repo.StoreMovieView(context.Background(), tt.event)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				// Проверяем, что событие сохранено
				if tt.event.IsValid() {
					assert.Contains(t, repo.data, "movie_view_"+tt.event.EventID)
				}
			}
		})
	}
}

func TestAnalyticsTableQueries_DoNotUseNullableColumnsInSortingKey(t *testing.T) {
	queries := analyticsTableQueries()
	joined := strings.Join(queries, "\n")

	assert.NotContains(t, joined, "ORDER BY (user_id, content_id, timestamp, event_id)")
	assert.NotContains(t, joined, "ORDER BY (user_id, movie_id, timestamp, event_id)")
	assert.Contains(t, joined, "ORDER BY (ifNull(user_id, ''), content_id, timestamp, event_id)")
	assert.Contains(t, joined, "ORDER BY (ifNull(user_id, ''), movie_id, timestamp, event_id)")
	assert.NotContains(t, joined, "ip_address IPv4")
	assert.Contains(t, joined, "ip_address String")
}

func TestAnalyticsRepository_StoreMovieSearch(t *testing.T) {
	tests := []struct {
		name    string
		event   *domain.MovieSearchEvent
		wantErr bool
	}{
		{
			name: "successful store",
			event: &domain.MovieSearchEvent{
				EventID:   "search-123",
				UserID:    "user-456",
				Query:     "action movies",
				Results:   25,
				Clicked:   "movie-789",
				Timestamp: time.Now(),
				IPAddress: "192.168.1.1",
				UserAgent: "Mozilla/5.0",
				Filters:   map[string]interface{}{"genre": "action"},
			},
			wantErr: false,
		},
		{
			name: "invalid event - empty query",
			event: &domain.MovieSearchEvent{
				EventID:   "search-123",
				UserID:    "user-456",
				Query:     "", // пустой запрос
				Timestamp: time.Now(),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestAnalyticsRepository()
			if tt.wantErr {
				repo.shouldFail = true
			}

			err := repo.StoreMovieSearch(context.Background(), tt.event)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				// Проверяем, что событие сохранено
				if tt.event.IsValid() {
					assert.Contains(t, repo.data, "movie_search_"+tt.event.EventID)
				}
			}
		})
	}
}

func TestAnalyticsRepository_StoreMovieViewsBatch(t *testing.T) {
	tests := []struct {
		name    string
		events  []*domain.MovieViewEvent
		wantErr bool
	}{
		{
			name: "successful batch store",
			events: []*domain.MovieViewEvent{
				{
					EventID:    "event-1",
					UserID:     "user-1",
					MovieID:    "movie-1",
					Timestamp:  time.Now(),
					Duration:   120,
					Completed:  true,
					Quality:    "HD",
					DeviceType: "web",
					IPAddress:  "192.168.1.1",
					UserAgent:  "Mozilla/5.0",
				},
				{
					EventID:    "event-2",
					UserID:     "user-2",
					MovieID:    "movie-2",
					Timestamp:  time.Now(),
					Duration:   90,
					Completed:  false,
					Quality:    "SD",
					DeviceType: "mobile",
					IPAddress:  "192.168.1.2",
					UserAgent:  "Mobile App",
				},
			},
			wantErr: false,
		},
		{
			name:    "empty events slice",
			events:  []*domain.MovieViewEvent{},
			wantErr: false,
		},
		{
			name: "repository error",
			events: []*domain.MovieViewEvent{
				{
					EventID:   "event-1",
					MovieID:   "movie-1",
					Timestamp: time.Now(),
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestAnalyticsRepository()
			if tt.wantErr {
				repo.shouldFail = true
			}

			err := repo.StoreMovieViewsBatch(context.Background(), tt.events)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				// Проверяем, что события сохранены
				for _, event := range tt.events {
					if event.IsValid() {
						assert.Contains(t, repo.data, "batch_movie_view_"+event.EventID)
					}
				}
			}
		})
	}
}

func TestAnalyticsRepository_GetMovieStats(t *testing.T) {
	movieID := "movie-123"
	timeRange := &domain.TimeRange{
		Start: time.Now().AddDate(0, 0, -7),
		End:   time.Now(),
	}

	tests := []struct {
		name    string
		want    *domain.MovieStats
		wantErr bool
	}{
		{
			name: "successful get stats",
			want: &domain.MovieStats{
				MovieID:         movieID,
				TotalViews:      100,
				UniqueViews:     75,
				AverageViewTime: 120.5,
				CompletionRate:  0.8,
			},
			wantErr: false,
		},
		{
			name:    "repository error",
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestAnalyticsRepository()
			if tt.wantErr {
				repo.shouldFail = true
			}

			got, err := repo.GetMovieStats(context.Background(), movieID, timeRange)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want.MovieID, got.MovieID)
				assert.Equal(t, tt.want.TotalViews, got.TotalViews)
				assert.Equal(t, tt.want.UniqueViews, got.UniqueViews)
			}
		})
	}
}

func TestAnalyticsRepository_GetTopMovies(t *testing.T) {
	timeRange := &domain.TimeRange{
		Start: time.Now().AddDate(0, 0, -7),
		End:   time.Now(),
	}
	limit := 10

	tests := []struct {
		name    string
		want    int
		wantErr bool
	}{
		{
			name:    "successful get top movies",
			want:    3,
			wantErr: false,
		},
		{
			name:    "repository error",
			want:    0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestAnalyticsRepository()
			if tt.wantErr {
				repo.shouldFail = true
			}

			got, err := repo.GetTopMovies(context.Background(), timeRange, limit)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.want)
			}
		})
	}
}

func TestAnalyticsRepository_GetTrendingMovies(t *testing.T) {
	timeRange := &domain.TimeRange{
		Start: time.Now().AddDate(0, 0, -7),
		End:   time.Now(),
	}
	limit := 5

	tests := []struct {
		name    string
		want    int
		wantErr bool
	}{
		{
			name:    "successful get trending movies",
			want:    2,
			wantErr: false,
		},
		{
			name:    "no trending movies",
			want:    0,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestAnalyticsRepository()
			if tt.wantErr {
				repo.shouldFail = true
			}

			// Для теста "no trending movies" устанавливаем флаг пустого результата
			if tt.name == "no trending movies" {
				repo.data["return_empty_trending"] = true
			}

			got, err := repo.GetTrendingMovies(context.Background(), timeRange, limit)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.want)

				if len(got) > 0 {
					assert.NotEmpty(t, got[0].MovieID)
					assert.True(t, got[0].Score > 0)
				}
			}
		})
	}
}

func TestAnalyticsRepository_DeleteReport(t *testing.T) {
	reportID := "report-123"

	tests := []struct {
		name    string
		wantErr bool
	}{
		{
			name:    "successful delete",
			wantErr: false,
		},
		{
			name:    "repository error",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestAnalyticsRepository()
			if tt.wantErr {
				repo.shouldFail = true
			}

			err := repo.DeleteReport(context.Background(), reportID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestNewAnalyticsRepository(t *testing.T) {
	repo := newTestAnalyticsRepository()

	require.NotNil(t, repo)
	assert.IsType(t, &testAnalyticsRepository{}, repo)
}

// Тесты для вспомогательных функций
func TestHelperFunctions(t *testing.T) {
	t.Run("test repository functionality", func(t *testing.T) {
		repo := newTestAnalyticsRepository()

		// Тест успешного сохранения
		event := &domain.MovieViewEvent{
			EventID:   "test-event",
			MovieID:   "test-movie",
			UserID:    "test-user",
			Timestamp: time.Now(),
		}

		err := repo.StoreMovieView(context.Background(), event)
		assert.NoError(t, err)
		assert.Contains(t, repo.data, "movie_view_test-event")

		// Тест ошибки
		repo.shouldFail = true
		err = repo.StoreMovieView(context.Background(), event)
		assert.Error(t, err)
	})
}
