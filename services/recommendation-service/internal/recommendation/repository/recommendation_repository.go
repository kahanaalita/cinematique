package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"cinematique/services/recommendation-service/internal/recommendation/domain"
)

// RecommendationRepository interface defines recommendation repository operations
type RecommendationRepository interface {
	// Recommendations
	SaveRecommendations(ctx context.Context, userID uuid.UUID, recommendations []*domain.Recommendation) error
	GetRecommendations(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.Recommendation, error)
	DeleteExpiredRecommendations(ctx context.Context) error

	// User Profiles
	SaveUserProfile(ctx context.Context, profile *domain.UserProfile) error
	GetUserProfile(ctx context.Context, userID uuid.UUID) (*domain.UserProfile, error)
	GetSimilarUsers(ctx context.Context, userID uuid.UUID, limit int) ([]uuid.UUID, error)

	// Movie Metadata
	SaveMovieMetadata(ctx context.Context, metadata *domain.MovieMetadata) error
	GetMovieMetadata(ctx context.Context, movieID string) (*domain.MovieMetadata, error)
	GetMoviesByGenre(ctx context.Context, genre string, limit int) ([]*domain.MovieMetadata, error)
	GetSimilarMovies(ctx context.Context, movieID string, limit int) ([]*domain.MovieMetadata, error)

	// User Interactions
	SaveInteraction(ctx context.Context, interaction *domain.UserInteraction) error
	GetUserInteractions(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.UserInteraction, error)
	GetMovieInteractions(ctx context.Context, movieID string, limit int) ([]*domain.UserInteraction, error)

	// Trending
	GetTrendingMovies(ctx context.Context, timeWindow string, limit int) ([]*domain.TrendingMovie, error)
}

// Cache interface for caching layer
type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

// Logger interface
type Logger interface {
	Info(msg string, fields ...zap.Field)
	Error(msg string, fields ...zap.Field)
	Debug(msg string, fields ...zap.Field)
}

// recommendationRepository implements RecommendationRepository using Redis
type recommendationRepository struct {
	cache  Cache
	logger Logger
}

// NewRecommendationRepository creates a new recommendation repository
func NewRecommendationRepository(cache Cache, logger Logger) RecommendationRepository {
	return &recommendationRepository{
		cache:  cache,
		logger: logger,
	}
}

// SaveRecommendations saves recommendations for a user
func (r *recommendationRepository) SaveRecommendations(ctx context.Context, userID uuid.UUID, recommendations []*domain.Recommendation) error {
	key := fmt.Sprintf("recommendations:%s", userID.String())

	data, err := json.Marshal(recommendations)
	if err != nil {
		r.logger.Error("Failed to marshal recommendations",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return fmt.Errorf("failed to marshal recommendations: %w", err)
	}

	// Cache for 24 hours
	if err := r.cache.Set(ctx, key, string(data), 24*time.Hour); err != nil {
		r.logger.Error("Failed to save recommendations",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return fmt.Errorf("failed to save recommendations: %w", err)
	}

	r.logger.Info("Saved recommendations",
		zap.String("user_id", userID.String()),
		zap.Int("count", len(recommendations)),
	)

	return nil
}

// GetRecommendations retrieves recommendations for a user
func (r *recommendationRepository) GetRecommendations(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.Recommendation, error) {
	key := fmt.Sprintf("recommendations:%s", userID.String())

	data, err := r.cache.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("recommendations not found")
	}

	var recommendations []*domain.Recommendation
	if err := json.Unmarshal([]byte(data), &recommendations); err != nil {
		r.logger.Error("Failed to unmarshal recommendations",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return nil, fmt.Errorf("failed to unmarshal recommendations: %w", err)
	}

	// Filter expired recommendations
	validRecommendations := make([]*domain.Recommendation, 0)
	for _, rec := range recommendations {
		if !rec.IsExpired() {
			validRecommendations = append(validRecommendations, rec)
		}
	}

	// Apply limit
	if limit > 0 && len(validRecommendations) > limit {
		validRecommendations = validRecommendations[:limit]
	}

	return validRecommendations, nil
}

// DeleteExpiredRecommendations deletes expired recommendations
func (r *recommendationRepository) DeleteExpiredRecommendations(ctx context.Context) error {
	// In Redis, we rely on TTL for automatic expiration
	// This method is a placeholder for database implementations
	r.logger.Debug("Expired recommendations are automatically removed by Redis TTL")
	return nil
}

// SaveUserProfile saves user profile
func (r *recommendationRepository) SaveUserProfile(ctx context.Context, profile *domain.UserProfile) error {
	key := fmt.Sprintf("user_profile:%s", profile.UserID.String())

	data, err := json.Marshal(profile)
	if err != nil {
		r.logger.Error("Failed to marshal user profile",
			zap.Error(err),
			zap.String("user_id", profile.UserID.String()),
		)
		return fmt.Errorf("failed to marshal user profile: %w", err)
	}

	// Cache for 7 days
	if err := r.cache.Set(ctx, key, string(data), 7*24*time.Hour); err != nil {
		r.logger.Error("Failed to save user profile",
			zap.Error(err),
			zap.String("user_id", profile.UserID.String()),
		)
		return fmt.Errorf("failed to save user profile: %w", err)
	}

	r.logger.Info("Saved user profile",
		zap.String("user_id", profile.UserID.String()),
	)

	return nil
}

// GetUserProfile retrieves user profile
func (r *recommendationRepository) GetUserProfile(ctx context.Context, userID uuid.UUID) (*domain.UserProfile, error) {
	key := fmt.Sprintf("user_profile:%s", userID.String())

	data, err := r.cache.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("user profile not found")
	}

	var profile domain.UserProfile
	if err := json.Unmarshal([]byte(data), &profile); err != nil {
		r.logger.Error("Failed to unmarshal user profile",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return nil, fmt.Errorf("failed to unmarshal user profile: %w", err)
	}

	return &profile, nil
}

// GetSimilarUsers retrieves similar users (placeholder implementation)
func (r *recommendationRepository) GetSimilarUsers(ctx context.Context, userID uuid.UUID, limit int) ([]uuid.UUID, error) {
	// This would require a more sophisticated implementation with a database
	// For now, return empty list
	return []uuid.UUID{}, nil
}

// SaveMovieMetadata saves movie metadata
func (r *recommendationRepository) SaveMovieMetadata(ctx context.Context, metadata *domain.MovieMetadata) error {
	key := fmt.Sprintf("movie_metadata:%s", metadata.MovieID)

	data, err := json.Marshal(metadata)
	if err != nil {
		r.logger.Error("Failed to marshal movie metadata",
			zap.Error(err),
			zap.String("movie_id", metadata.MovieID),
		)
		return fmt.Errorf("failed to marshal movie metadata: %w", err)
	}

	// Cache for 30 days
	if err := r.cache.Set(ctx, key, string(data), 30*24*time.Hour); err != nil {
		r.logger.Error("Failed to save movie metadata",
			zap.Error(err),
			zap.String("movie_id", metadata.MovieID),
		)
		return fmt.Errorf("failed to save movie metadata: %w", err)
	}

	r.logger.Info("Saved movie metadata",
		zap.String("movie_id", metadata.MovieID),
	)

	return nil
}

// GetMovieMetadata retrieves movie metadata
func (r *recommendationRepository) GetMovieMetadata(ctx context.Context, movieID string) (*domain.MovieMetadata, error) {
	key := fmt.Sprintf("movie_metadata:%s", movieID)

	data, err := r.cache.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("movie metadata not found")
	}

	var metadata domain.MovieMetadata
	if err := json.Unmarshal([]byte(data), &metadata); err != nil {
		r.logger.Error("Failed to unmarshal movie metadata",
			zap.Error(err),
			zap.String("movie_id", movieID),
		)
		return nil, fmt.Errorf("failed to unmarshal movie metadata: %w", err)
	}

	return &metadata, nil
}

// GetMoviesByGenre retrieves movies by genre (placeholder)
func (r *recommendationRepository) GetMoviesByGenre(ctx context.Context, genre string, limit int) ([]*domain.MovieMetadata, error) {
	// This would require a database with indexing
	// For now, return empty list
	return []*domain.MovieMetadata{}, nil
}

// GetSimilarMovies retrieves similar movies (placeholder)
func (r *recommendationRepository) GetSimilarMovies(ctx context.Context, movieID string, limit int) ([]*domain.MovieMetadata, error) {
	// This would require a similarity index
	// For now, return empty list
	return []*domain.MovieMetadata{}, nil
}

// SaveInteraction saves user interaction
func (r *recommendationRepository) SaveInteraction(ctx context.Context, interaction *domain.UserInteraction) error {
	key := fmt.Sprintf("interactions:%s:%d", interaction.UserID.String(), interaction.Timestamp.Unix())

	data, err := json.Marshal(interaction)
	if err != nil {
		r.logger.Error("Failed to marshal interaction",
			zap.Error(err),
			zap.String("user_id", interaction.UserID.String()),
		)
		return fmt.Errorf("failed to marshal interaction: %w", err)
	}

	// Cache for 90 days
	if err := r.cache.Set(ctx, key, string(data), 90*24*time.Hour); err != nil {
		r.logger.Error("Failed to save interaction",
			zap.Error(err),
			zap.String("user_id", interaction.UserID.String()),
		)
		return fmt.Errorf("failed to save interaction: %w", err)
	}

	r.logger.Debug("Saved interaction",
		zap.String("user_id", interaction.UserID.String()),
		zap.String("movie_id", interaction.MovieID),
		zap.String("type", interaction.Type),
	)

	return nil
}

// GetUserInteractions retrieves user interactions (placeholder)
func (r *recommendationRepository) GetUserInteractions(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.UserInteraction, error) {
	// This would require scanning keys or using a database
	// For now, return empty list
	return []*domain.UserInteraction{}, nil
}

// GetMovieInteractions retrieves movie interactions (placeholder)
func (r *recommendationRepository) GetMovieInteractions(ctx context.Context, movieID string, limit int) ([]*domain.UserInteraction, error) {
	// This would require scanning keys or using a database
	// For now, return empty list
	return []*domain.UserInteraction{}, nil
}

// GetTrendingMovies retrieves trending movies (placeholder)
func (r *recommendationRepository) GetTrendingMovies(ctx context.Context, timeWindow string, limit int) ([]*domain.TrendingMovie, error) {
	// This would require analytics data from ClickHouse or similar
	// For now, return empty list
	return []*domain.TrendingMovie{}, nil
}
