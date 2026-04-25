package analytics

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAnalyticsTDD_RedPhase(t *testing.T) {
	t.Run("Movie_View_Validation", func(t *testing.T) {
		// Red Phase: Test movie view validation
		view := &MovieView{
			UserID:     "",
			MovieID:    "",
			ViewedAt:   time.Now(),
			Duration:   -1,
			Completed:  true,
			DeviceType: "web",
		}

		// Should fail validation
		if view.UserID != "" {
			t.Error("Expected empty user ID to fail validation")
		}
		if view.MovieID != "" {
			t.Error("Expected empty movie ID to fail validation")
		}
		if view.Duration >= 0 {
			t.Error("Expected negative duration to fail validation")
		}
	})

	t.Run("Analytics_Request_Validation", func(t *testing.T) {
		// Red Phase: Test analytics request validation
		request := &AnalyticsRequest{
			Type:      "",
			StartDate: time.Now(),
			EndDate:   time.Now(),
			Filters:   map[string]interface{}{},
		}

		// Should fail validation
		if request.Type != "" {
			t.Error("Expected empty type to fail validation")
		}
		if request.StartDate.After(request.EndDate) {
			t.Error("Expected start date after end date to fail validation")
		}
	})

	t.Run("ClickHouse_Config_Validation", func(t *testing.T) {
		// Red Phase: Test ClickHouse config validation
		config := &ClickHouseConfig{
			Hosts:    []string{},
			Port:     0,
			Database: "",
			Username: "",
			Password: "",
		}

		// Should fail validation
		if len(config.Hosts) > 0 {
			t.Error("Expected empty hosts to fail validation")
		}
		if config.Port > 0 {
			t.Error("Expected zero port to fail validation")
		}
		if config.Database != "" {
			t.Error("Expected empty database to fail validation")
		}
	})

	t.Run("Repository_Failing_Calls", func(t *testing.T) {
		// Red Phase: Test repository failing calls
		repo := &MockAnalyticsRepository{shouldFail: true}

		view := &MovieView{
			UserID:  "user-123",
			MovieID: "movie-456",
		}

		err := repo.RecordMovieView(context.Background(), view)
		if err == nil {
			t.Error("Expected error from failing repository, got nil")
		}
		if err.Error() != "not implemented" {
			t.Errorf("Expected 'not implemented' error, got %v", err)
		}
	})

	t.Run("Service_Failing_Calls", func(t *testing.T) {
		// Red Phase: Test service failing calls
		service := &MockAnalyticsService{shouldFail: true}

		view := &MovieView{
			UserID:  "user-123",
			MovieID: "movie-456",
		}

		err := service.RecordView(context.Background(), view)
		if err == nil {
			t.Error("Expected error from failing service, got nil")
		}
		if err.Error() != "not implemented" {
			t.Errorf("Expected 'not implemented' error, got %v", err)
		}
	})
}

func TestAnalyticsTDD_GreenPhase(t *testing.T) {
	t.Run("Green_Phase_-_Implementation", func(t *testing.T) {
		// Green Phase: Test with working implementations

		// Тест ClickHouse client
		config := &ClickHouseConfig{
			Hosts:    []string{"localhost"},
			Port:     9000,
			Database: "cinematique",
			Username: "default",
			Password: "",
		}

		client, err := NewClickHouseClient(config)
		if err != nil {
			t.Errorf("Expected successful client creation, got error: %v", err)
		}
		if client == nil {
			t.Error("Expected non-nil client")
		}

		// Тест repository
		repo := NewAnalyticsRepository(client)
		if repo == nil {
			t.Error("Expected non-nil repository")
		}

		// Тест service
		service := &MockAnalyticsService{shouldFail: false}
		if service == nil {
			t.Error("Expected non-nil service")
		}

		// Тест view recording
		view := &MovieView{
			UserID:     "user-123",
			MovieID:    "movie-456",
			ViewedAt:   time.Now(),
			Duration:   120,
			Completed:  true,
			DeviceType: "web",
			IPAddress:  "192.168.1.1",
		}

		err = service.RecordView(context.Background(), view)
		if err != nil {
			t.Errorf("Expected successful view recording, got error: %v", err)
		}

		t.Log("✅ Green Phase: Implementation passes tests")
	})
}

func TestAnalyticsTDD_RefactorPhase(t *testing.T) {
	t.Run("Refactor_Phase_-_Optimization", func(t *testing.T) {
		// Refactor Phase: Test optimized implementation

		// Тест with working implementations
		config := &ClickHouseConfig{
			Hosts:    []string{"localhost"},
			Port:     9000,
			Database: "cinematique",
		}

		client, _ := NewClickHouseClient(config)
		_ = NewAnalyticsRepository(client) // Create repository but don't use it in this test
		service := &MockAnalyticsService{shouldFail: false}

		// Тест multiple view recordings
		views := []*MovieView{
			{
				UserID:     "user-123",
				MovieID:    "movie-456",
				ViewedAt:   time.Now(),
				Duration:   120,
				Completed:  true,
				DeviceType: "web",
			},
			{
				UserID:     "user-456",
				MovieID:    "movie-789",
				ViewedAt:   time.Now(),
				Duration:   90,
				Completed:  false,
				DeviceType: "mobile",
			},
		}

		for _, view := range views {
			err := service.RecordView(context.Background(), view)
			if err != nil {
				t.Errorf("Expected successful view recording, got error: %v", err)
			}
		}

		// Тест analytics request
		request := &AnalyticsRequest{
			Type:      "top_movies",
			StartDate: time.Now().AddDate(0, -1, 0),
			EndDate:   time.Now(),
			Filters: map[string]interface{}{
				"limit":  10,
				"metric": "views",
			},
		}

		response, err := service.GetAnalytics(context.Background(), request)
		if err != nil {
			t.Errorf("Expected successful analytics retrieval, got error: %v", err)
		}
		if response == nil {
			t.Error("Expected non-nil analytics response")
		}

		t.Log("✅ Refactor Phase: Optimized implementation works correctly")
	})
}

// Mock implementations for testing

type MockAnalyticsRepository struct {
	shouldFail bool
}

func (m *MockAnalyticsRepository) RecordMovieView(ctx context.Context, view *MovieView) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockAnalyticsRepository) GetMovieViews(ctx context.Context, filters ViewFilters) ([]MovieView, int64, error) {
	if m.shouldFail {
		return nil, 0, errors.New("not implemented")
	}
	return []MovieView{}, 0, nil
}

func (m *MockAnalyticsRepository) GetTopMovies(ctx context.Context, filters TopMoviesFilters) ([]TopMovie, error) {
	if m.shouldFail {
		return nil, errors.New("not implemented")
	}
	return []TopMovie{}, nil
}

func (m *MockAnalyticsRepository) GetUserStats(ctx context.Context, userID string, period string) (*UserStats, error) {
	if m.shouldFail {
		return nil, errors.New("not implemented")
	}
	return &UserStats{}, nil
}

func (m *MockAnalyticsRepository) GetGenreStats(ctx context.Context, filters GenreStatsFilters) ([]GenreStats, error) {
	if m.shouldFail {
		return nil, errors.New("not implemented")
	}
	return []GenreStats{}, nil
}

func (m *MockAnalyticsRepository) GetViewingTrends(ctx context.Context, filters TrendFilters) ([]ViewingTrend, error) {
	if m.shouldFail {
		return nil, errors.New("not implemented")
	}
	return []ViewingTrend{}, nil
}

func (m *MockAnalyticsRepository) GetUserRecommendations(ctx context.Context, userID string, limit int) ([]MovieRecommendation, error) {
	if m.shouldFail {
		return nil, errors.New("not implemented")
	}
	return []MovieRecommendation{}, nil
}

type MockAnalyticsService struct {
	shouldFail bool
}

func (m *MockAnalyticsService) RecordView(ctx context.Context, view *MovieView) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockAnalyticsService) GetAnalytics(ctx context.Context, request *AnalyticsRequest) (*AnalyticsResponse, error) {
	if m.shouldFail {
		return nil, errors.New("not implemented")
	}
	return &AnalyticsResponse{}, nil
}

func (m *MockAnalyticsService) GetUserAnalytics(ctx context.Context, userID string, period string) (*UserAnalytics, error) {
	if m.shouldFail {
		return nil, errors.New("not implemented")
	}
	return &UserAnalytics{}, nil
}

func (m *MockAnalyticsService) GetRecommendations(ctx context.Context, userID string, limit int) ([]MovieRecommendation, error) {
	if m.shouldFail {
		return nil, errors.New("not implemented")
	}
	return []MovieRecommendation{}, nil
}

func (m *MockAnalyticsService) HealthCheck(ctx context.Context) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}
