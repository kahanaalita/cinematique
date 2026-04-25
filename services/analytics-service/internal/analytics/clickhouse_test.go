package analytics

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestClickHouseClient_CreateTable(t *testing.T) {
	// Red Phase: Test ClickHouse table creation
	client := &MockClickHouseClient{shouldFail: true}

	query := `
		CREATE TABLE movie_views (
			user_id UUID,
			movie_id UUID,
			viewed_at DateTime,
			duration UInt32,
			completed Bool
		) ENGINE = MergeTree()
		ORDER BY (user_id, viewed_at)
	`

	err := client.CreateTable(context.Background(), query)

	// Should fail initially
	if err == nil {
		t.Error("Expected error from failing ClickHouse client, got nil")
	}
	if !contains(err.Error(), "not implemented") {
		t.Errorf("Expected 'not implemented' error, got %v", err)
	}
}

func TestClickHouseClient_Insert(t *testing.T) {
	// Red Phase: Test data insertion
	client := &MockClickHouseClient{shouldFail: true}

	query := "INSERT INTO movie_views (user_id, movie_id, viewed_at, duration, completed) VALUES (?, ?, ?, ?, ?)"
	args := []interface{}{
		"user-123",
		"movie-456",
		time.Now(),
		120,
		true,
	}

	err := client.Insert(context.Background(), query, args...)

	// Should fail initially
	if err == nil {
		t.Error("Expected error from failing ClickHouse client, got nil")
	}
	if !contains(err.Error(), "not implemented") {
		t.Errorf("Expected 'not implemented' error, got %v", err)
	}
}

func TestClickHouseClient_Select(t *testing.T) {
	// Red Phase: Test data selection
	client := &MockClickHouseClient{shouldFail: true}

	query := `
		SELECT movie_id, COUNT(*) as view_count, AVG(duration) as avg_duration
		FROM movie_views 
		WHERE viewed_at >= ?
		GROUP BY movie_id
		ORDER BY view_count DESC
		LIMIT 10
	`
	args := []interface{}{time.Now().AddDate(0, -1, 0)}

	result, err := client.Select(context.Background(), query, args...)

	// Should fail initially
	if err == nil {
		t.Error("Expected error from failing ClickHouse client, got nil")
	}
	if !contains(err.Error(), "not implemented") {
		t.Errorf("Expected 'not implemented' error, got %v", err)
	}
	if result != nil {
		t.Error("Expected nil result from failing client, got non-nil")
	}
}

func TestClickHouseClient_HealthCheck(t *testing.T) {
	// Red Phase: Test health check
	client := &MockClickHouseClient{shouldFail: true}

	healthy, err := client.HealthCheck(context.Background())

	// Should fail initially
	if err == nil {
		t.Error("Expected error from failing ClickHouse client, got nil")
	}
	if !contains(err.Error(), "not implemented") {
		t.Errorf("Expected 'not implemented' error, got %v", err)
	}
	if healthy {
		t.Error("Expected unhealthy status from failing client, got healthy")
	}
}

func TestAnalyticsRepository_RecordMovieView(t *testing.T) {
	// Red Phase: Test recording movie view
	repo := &MockAnalyticsRepository{shouldFail: true}

	view := &MovieView{
		UserID:     "user-123",
		MovieID:    "movie-456",
		ViewedAt:   time.Now(),
		Duration:   120,
		Completed:  true,
		DeviceType: "web",
		IPAddress:  "192.168.1.1",
	}

	err := repo.RecordMovieView(context.Background(), view)

	// Should fail initially
	if err == nil {
		t.Error("Expected error from failing repository, got nil")
	}
	if !contains(err.Error(), "not implemented") {
		t.Errorf("Expected 'not implemented' error, got %v", err)
	}
}

func TestAnalyticsRepository_GetMovieViews(t *testing.T) {
	// Red Phase: Test getting movie views
	repo := &MockAnalyticsRepository{shouldFail: true}

	filters := ViewFilters{
		MovieID:   "movie-456",
		StartDate: time.Now().AddDate(0, -1, 0),
		EndDate:   time.Now(),
		Limit:     100,
		Offset:    0,
	}

	views, total, err := repo.GetMovieViews(context.Background(), filters)

	// Should fail initially
	if err == nil {
		t.Error("Expected error from failing repository, got nil")
	}
	if views != nil {
		t.Error("Expected nil views from failing repository, got non-nil")
	}
	if total != 0 {
		t.Errorf("Expected total 0 from failing repository, got %d", total)
	}
	if !contains(err.Error(), "not implemented") {
		t.Errorf("Expected 'not implemented' error, got %v", err)
	}
}

func TestAnalyticsRepository_GetTopMovies(t *testing.T) {
	// Red Phase: Test getting top movies
	repo := &MockAnalyticsRepository{shouldFail: true}

	filters := TopMoviesFilters{
		StartDate: time.Now().AddDate(0, -1, 0),
		EndDate:   time.Now(),
		Limit:     10,
		Metric:    "views", // views, rating, duration
	}

	movies, err := repo.GetTopMovies(context.Background(), filters)

	// Should fail initially
	if err == nil {
		t.Error("Expected error from failing repository, got nil")
	}
	if movies != nil {
		t.Error("Expected nil movies from failing repository, got non-nil")
	}
	if !contains(err.Error(), "not implemented") {
		t.Errorf("Expected 'not implemented' error, got %v", err)
	}
}

func TestAnalyticsRepository_GetUserStats(t *testing.T) {
	// Red Phase: Test getting user statistics
	repo := &MockAnalyticsRepository{shouldFail: true}

	userID := "user-123"
	period := "30d" // 7d, 30d, 90d

	stats, err := repo.GetUserStats(context.Background(), userID, period)

	// Should fail initially
	if err == nil {
		t.Error("Expected error from failing repository, got nil")
	}
	if stats != nil {
		t.Error("Expected nil stats from failing repository, got non-nil")
	}
	if !contains(err.Error(), "not implemented") {
		t.Errorf("Expected 'not implemented' error, got %v", err)
	}
}

func TestAnalyticsRepository_GetGenreStats(t *testing.T) {
	// Red Phase: Test getting genre statistics
	repo := &MockAnalyticsRepository{shouldFail: true}

	filters := GenreStatsFilters{
		StartDate: time.Now().AddDate(0, -1, 0),
		EndDate:   time.Now(),
		Limit:     20,
	}

	genres, err := repo.GetGenreStats(context.Background(), filters)

	// Should fail initially
	if err == nil {
		t.Error("Expected error from failing repository, got nil")
	}
	if genres != nil {
		t.Error("Expected nil genres from failing repository, got non-nil")
	}
	if !contains(err.Error(), "not implemented") {
		t.Errorf("Expected 'not implemented' error, got %v", err)
	}
}

func TestAnalyticsService_RecordView(t *testing.T) {
	// Red Phase: Test service view recording
	service := &MockAnalyticsService{shouldFail: true}

	view := &MovieView{
		UserID:     "user-123",
		MovieID:    "movie-456",
		ViewedAt:   time.Now(),
		Duration:   120,
		Completed:  true,
		DeviceType: "web",
		IPAddress:  "192.168.1.1",
	}

	err := service.RecordView(context.Background(), view)

	// Should fail initially
	if err == nil {
		t.Error("Expected error from failing service, got nil")
	}
	if !contains(err.Error(), "not implemented") {
		t.Errorf("Expected 'not implemented' error, got %v", err)
	}
}

func TestAnalyticsService_GetAnalytics(t *testing.T) {
	// Red Phase: Test service analytics retrieval
	service := &MockAnalyticsService{shouldFail: true}

	request := &AnalyticsRequest{
		Type:      "top_movies",
		StartDate: time.Now().AddDate(0, -1, 0),
		EndDate:   time.Now(),
		Filters: map[string]interface{}{
			"limit":  10,
			"metric": "views",
		},
	}

	result, err := service.GetAnalytics(context.Background(), request)

	// Should fail initially
	if err == nil {
		t.Error("Expected error from failing service, got nil")
	}
	if result != nil {
		t.Error("Expected nil result from failing service, got non-nil")
	}
	if !contains(err.Error(), "not implemented") {
		t.Errorf("Expected 'not implemented' error, got %v", err)
	}
}

func TestAnalyticsService_GetUserAnalytics(t *testing.T) {
	// Red Phase: Test service user analytics
	service := &MockAnalyticsService{shouldFail: true}

	userID := "user-123"
	period := "30d"

	analytics, err := service.GetUserAnalytics(context.Background(), userID, period)

	// Should fail initially
	if err == nil {
		t.Error("Expected error from failing service, got nil")
	}
	if analytics != nil {
		t.Error("Expected nil analytics from failing service, got non-nil")
	}
	if !contains(err.Error(), "not implemented") {
		t.Errorf("Expected 'not implemented' error, got %v", err)
	}
}

// Helper functions and mock types

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) &&
			(s[:len(substr)] == substr ||
				s[len(s)-len(substr):] == substr ||
				indexOf(s, substr) >= 0)))
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// Mock implementations for testing

type MockClickHouseClient struct {
	shouldFail bool
}

func (m *MockClickHouseClient) CreateTable(ctx context.Context, query string) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockClickHouseClient) Insert(ctx context.Context, query string, args ...interface{}) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockClickHouseClient) Select(ctx context.Context, query string, args ...interface{}) ([]map[string]interface{}, error) {
	if m.shouldFail {
		return nil, errors.New("not implemented")
	}
	return []map[string]interface{}{}, nil
}

func (m *MockClickHouseClient) HealthCheck(ctx context.Context) (bool, error) {
	if m.shouldFail {
		return false, errors.New("not implemented")
	}
	return true, nil
}

// Note: Mock types moved to analytics_tdd_test.go to avoid duplication
