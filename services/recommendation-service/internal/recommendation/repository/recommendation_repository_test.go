package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"cinematique/services/recommendation-service/internal/recommendation/domain"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// MockCache implements Cache interface for testing
type MockCache struct {
	data map[string]string
}

func NewMockCache() *MockCache {
	return &MockCache{
		data: make(map[string]string),
	}
}

func (c *MockCache) Get(ctx context.Context, key string) (string, error) {
	value, exists := c.data[key]
	if !exists {
		return "", fmt.Errorf("key not found: %s", key)
	}
	return value, nil
}

func (c *MockCache) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	c.data[key] = value
	return nil
}

func (c *MockCache) Delete(ctx context.Context, key string) error {
	delete(c.data, key)
	return nil
}

// MockLogger implements Logger interface for testing
type MockLogger struct{}

func (l *MockLogger) Info(msg string, fields ...zap.Field)  {}
func (l *MockLogger) Error(msg string, fields ...zap.Field) {}
func (l *MockLogger) Debug(msg string, fields ...zap.Field) {}

func TestRecommendationRepository_SaveAndGetRecommendations(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()
	userID := uuid.New()

	// Create test recommendations
	recommendations := []*domain.Recommendation{
		{
			ID:          uuid.New(),
			UserID:      userID,
			MovieID:     "movie-1",
			Score:       0.95,
			Reason:      "Based on your viewing history",
			Algorithm:   "collaborative_filtering",
			GeneratedAt: time.Now(),
			ExpiresAt:   time.Now().Add(24 * time.Hour),
		},
		{
			ID:          uuid.New(),
			UserID:      userID,
			MovieID:     "movie-2",
			Score:       0.87,
			Reason:      "Similar to movies you liked",
			Algorithm:   "content_based",
			GeneratedAt: time.Now(),
			ExpiresAt:   time.Now().Add(24 * time.Hour),
		},
	}

	// Test SaveRecommendations
	err := repo.SaveRecommendations(ctx, userID, recommendations)
	require.NoError(t, err)

	// Test GetRecommendations
	retrieved, err := repo.GetRecommendations(ctx, userID, 10)
	require.NoError(t, err)
	assert.Len(t, retrieved, 2)

	// Verify recommendation data
	assert.Equal(t, recommendations[0].MovieID, retrieved[0].MovieID)
	assert.Equal(t, recommendations[0].Score, retrieved[0].Score)
	assert.Equal(t, recommendations[1].MovieID, retrieved[1].MovieID)
	assert.Equal(t, recommendations[1].Score, retrieved[1].Score)
}

func TestRecommendationRepository_GetRecommendations_WithLimit(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()
	userID := uuid.New()

	// Create multiple recommendations
	recommendations := make([]*domain.Recommendation, 5)
	for i := 0; i < 5; i++ {
		recommendations[i] = &domain.Recommendation{
			ID:          uuid.New(),
			UserID:      userID,
			MovieID:     fmt.Sprintf("movie-%d", i+1),
			Score:       0.9 - float64(i)*0.1,
			Reason:      "Test recommendation",
			Algorithm:   "test",
			GeneratedAt: time.Now(),
			ExpiresAt:   time.Now().Add(24 * time.Hour),
		}
	}

	// Save recommendations
	err := repo.SaveRecommendations(ctx, userID, recommendations)
	require.NoError(t, err)

	// Test with limit
	retrieved, err := repo.GetRecommendations(ctx, userID, 3)
	require.NoError(t, err)
	assert.Len(t, retrieved, 3)
}

func TestRecommendationRepository_GetRecommendations_NotFound(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()
	userID := uuid.New()

	// Test getting non-existent recommendations
	_, err := repo.GetRecommendations(ctx, userID, 10)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "recommendations not found")
}

func TestRecommendationRepository_SaveAndGetUserProfile(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()
	userID := uuid.New()

	// Create test user profile
	profile := &domain.UserProfile{
		UserID:           userID,
		FavoriteGenres:   []string{"Action", "Drama", "Sci-Fi"},
		WatchedMovies:    []string{"movie-1", "movie-2", "movie-3"},
		FavoriteMovies:   []string{"movie-1", "movie-2"},
		GenrePreferences: map[string]float64{"Action": 0.9, "Drama": 0.8, "Sci-Fi": 0.7},
		ActorPreferences: map[string]float64{"actor-1": 0.9, "actor-2": 0.8},
		LastUpdated:      time.Now(),
	}

	// Test SaveUserProfile
	err := repo.SaveUserProfile(ctx, profile)
	require.NoError(t, err)

	// Test GetUserProfile
	retrieved, err := repo.GetUserProfile(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, profile.UserID, retrieved.UserID)
	assert.Equal(t, profile.FavoriteGenres, retrieved.FavoriteGenres)
	assert.Equal(t, profile.WatchedMovies, retrieved.WatchedMovies)
	assert.Equal(t, profile.FavoriteMovies, retrieved.FavoriteMovies)
	assert.Equal(t, profile.GenrePreferences, retrieved.GenrePreferences)
	assert.Equal(t, profile.ActorPreferences, retrieved.ActorPreferences)
}

func TestRecommendationRepository_GetUserProfile_NotFound(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()
	userID := uuid.New()

	// Test getting non-existent user profile
	_, err := repo.GetUserProfile(ctx, userID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user profile not found")
}

func TestRecommendationRepository_SaveAndGetMovieMetadata(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()
	movieID := "movie-123"

	// Create test movie metadata
	metadata := &domain.MovieMetadata{
		MovieID:     movieID,
		Title:       "Test Movie",
		Genres:      []string{"Action", "Adventure"},
		Actors:      []string{"actor-1", "actor-2"},
		Director:    "director-1",
		Year:        2023,
		Rating:      8.5,
		Popularity:  0.8,
		Description: "A test movie for testing purposes",
		Tags:        []string{"blockbuster", "popular"},
	}

	// Test SaveMovieMetadata
	err := repo.SaveMovieMetadata(ctx, metadata)
	require.NoError(t, err)

	// Test GetMovieMetadata
	retrieved, err := repo.GetMovieMetadata(ctx, movieID)
	require.NoError(t, err)
	assert.Equal(t, metadata.MovieID, retrieved.MovieID)
	assert.Equal(t, metadata.Title, retrieved.Title)
	assert.Equal(t, metadata.Genres, retrieved.Genres)
	assert.Equal(t, metadata.Actors, retrieved.Actors)
	assert.Equal(t, metadata.Director, retrieved.Director)
	assert.Equal(t, metadata.Year, retrieved.Year)
	assert.Equal(t, metadata.Rating, retrieved.Rating)
	assert.Equal(t, metadata.Popularity, retrieved.Popularity)
}

func TestRecommendationRepository_GetMovieMetadata_NotFound(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()
	movieID := "non-existent-movie"

	// Test getting non-existent movie metadata
	_, err := repo.GetMovieMetadata(ctx, movieID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "movie metadata not found")
}

func TestRecommendationRepository_SaveInteraction(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()
	userID := uuid.New()

	// Create test interaction
	interaction := &domain.UserInteraction{
		UserID:    userID,
		MovieID:   "movie-123",
		Type:      "view",
		Value:     1.0,
		Timestamp: time.Now(),
	}

	// Test SaveInteraction
	err := repo.SaveInteraction(ctx, interaction)
	require.NoError(t, err)

	// Verify interaction was saved (check cache directly)
	key := fmt.Sprintf("interactions:%s:%d", interaction.UserID.String(), interaction.Timestamp.Unix())
	_, err = cache.Get(ctx, key)
	assert.NoError(t, err)
}

func TestRecommendationRepository_DeleteExpiredRecommendations(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()

	// Test DeleteExpiredRecommendations (placeholder implementation)
	err := repo.DeleteExpiredRecommendations(ctx)
	assert.NoError(t, err)
}

func TestRecommendationRepository_GetSimilarUsers(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()
	userID := uuid.New()

	// Test GetSimilarUsers (placeholder implementation)
	users, err := repo.GetSimilarUsers(ctx, userID, 10)
	assert.NoError(t, err)
	assert.Empty(t, users) // Placeholder returns empty list
}

func TestRecommendationRepository_GetMoviesByGenre(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()

	// Test GetMoviesByGenre (placeholder implementation)
	movies, err := repo.GetMoviesByGenre(ctx, "Action", 10)
	assert.NoError(t, err)
	assert.Empty(t, movies) // Placeholder returns empty list
}

func TestRecommendationRepository_GetSimilarMovies(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()

	// Test GetSimilarMovies (placeholder implementation)
	movies, err := repo.GetSimilarMovies(ctx, "movie-123", 10)
	assert.NoError(t, err)
	assert.Empty(t, movies) // Placeholder returns empty list
}

func TestRecommendationRepository_GetUserInteractions(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()
	userID := uuid.New()

	// Test GetUserInteractions (placeholder implementation)
	interactions, err := repo.GetUserInteractions(ctx, userID, 10)
	assert.NoError(t, err)
	assert.Empty(t, interactions) // Placeholder returns empty list
}

func TestRecommendationRepository_GetMovieInteractions(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()

	// Test GetMovieInteractions (placeholder implementation)
	interactions, err := repo.GetMovieInteractions(ctx, "movie-123", 10)
	assert.NoError(t, err)
	assert.Empty(t, interactions) // Placeholder returns empty list
}

func TestRecommendationRepository_GetTrendingMovies(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()

	// Test GetTrendingMovies (placeholder implementation)
	movies, err := repo.GetTrendingMovies(ctx, "24h", 10)
	assert.NoError(t, err)
	assert.Empty(t, movies) // Placeholder returns empty list
}

func TestRecommendationRepository_FilterExpiredRecommendations(t *testing.T) {
	cache := NewMockCache()
	logger := &MockLogger{}
	repo := NewRecommendationRepository(cache, logger)

	ctx := context.Background()
	userID := uuid.New()

	// Create recommendations with different expiration times
	recommendations := []*domain.Recommendation{
		{
			ID:          uuid.New(),
			UserID:      userID,
			MovieID:     "movie-1",
			Score:       0.95,
			Reason:      "Valid recommendation",
			Algorithm:   "test",
			GeneratedAt: time.Now(),
			ExpiresAt:   time.Now().Add(24 * time.Hour), // Valid
		},
		{
			ID:          uuid.New(),
			UserID:      userID,
			MovieID:     "movie-2",
			Score:       0.87,
			Reason:      "Expired recommendation",
			Algorithm:   "test",
			GeneratedAt: time.Now().Add(-48 * time.Hour),
			ExpiresAt:   time.Now().Add(-24 * time.Hour), // Expired
		},
		{
			ID:          uuid.New(),
			UserID:      userID,
			MovieID:     "movie-3",
			Score:       0.92,
			Reason:      "Another valid recommendation",
			Algorithm:   "test",
			GeneratedAt: time.Now(),
			ExpiresAt:   time.Now().Add(12 * time.Hour), // Valid
		},
	}

	// Save recommendations
	err := repo.SaveRecommendations(ctx, userID, recommendations)
	require.NoError(t, err)

	// Get recommendations - should filter out expired ones
	retrieved, err := repo.GetRecommendations(ctx, userID, 10)
	require.NoError(t, err)

	// Should only return non-expired recommendations
	assert.Len(t, retrieved, 2)

	// Verify the expired recommendation is not included
	for _, rec := range retrieved {
		assert.NotEqual(t, "movie-2", rec.MovieID, "Expired recommendation should be filtered out")
	}
}
