package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"cinematique/services/user-service/internal/user/domain"
	"cinematique/services/user-service/internal/user/repository"
	"cinematique/shared/pkg/cache"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"
)

const (
	watchHistoryCacheTTL    = 5 * time.Minute
	recommendationsCacheTTL = 10 * time.Minute
)

type watchHistoryCacheValue struct {
	Entries []*domain.WatchHistoryEntry `json:"entries"`
	Total   int64                       `json:"total"`
}

// UserProfileService interface defines user profile service operations
type UserProfileService interface {
	// Profile Management
	GetProfile(ctx context.Context, userID uuid.UUID) (*domain.User, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, user *domain.User) error

	// Watch History
	AddToWatchHistory(ctx context.Context, userID uuid.UUID, input domain.WatchHistoryEntryInput) error
	GetWatchHistory(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*domain.WatchHistoryEntry, int64, error)
	RemoveFromWatchHistory(ctx context.Context, userID uuid.UUID, movieID string) error
	ClearWatchHistory(ctx context.Context, userID uuid.UUID) error

	// Favorites
	AddToFavorites(ctx context.Context, userID uuid.UUID, movieID string) error
	RemoveFromFavorites(ctx context.Context, userID uuid.UUID, movieID string) error
	GetFavorites(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*repository.Favorite, int64, error)
	IsFavorite(ctx context.Context, userID uuid.UUID, movieID string) (bool, error)

	// Recommendations (based on history)
	GetRecommendations(ctx context.Context, userID uuid.UUID, limit int) ([]string, error)
}

// userProfileService implements UserProfileService
type userProfileService struct {
	watchHistoryRepo repository.WatchHistoryRepository
	favoritesRepo    repository.FavoritesRepository
	userRepo         repository.UserRepository
	kafkaProducer    *messaging.Producer
	cache            *cache.Cache
}

// NewUserProfileService creates a new user profile service
func NewUserProfileService(
	watchHistoryRepo repository.WatchHistoryRepository,
	favoritesRepo repository.FavoritesRepository,
	userRepo repository.UserRepository,
	kafkaProducer *messaging.Producer,
	cache *cache.Cache,
) UserProfileService {
	return &userProfileService{
		watchHistoryRepo: watchHistoryRepo,
		favoritesRepo:    favoritesRepo,
		userRepo:         userRepo,
		kafkaProducer:    kafkaProducer,
		cache:            cache,
	}
}

// GetProfile retrieves user profile by ID
func (s *userProfileService) GetProfile(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}
	return user, nil
}

// UpdateProfile updates user profile information
func (s *userProfileService) UpdateProfile(ctx context.Context, userID uuid.UUID, user *domain.User) error {
	// Validate input
	if user.Email == "" {
		return fmt.Errorf("email is required")
	}
	if user.Username == "" {
		return fmt.Errorf("username is required")
	}

	// Check if user exists
	_, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Update user
	user.ID = userID
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	logger.GetLogger().Info("Updated user profile",
		zap.String("user_id", userID.String()),
		zap.String("email", user.Email),
		zap.String("username", user.Username),
	)

	return nil
}

// AddToWatchHistory adds or updates a watch history entry
func (s *userProfileService) AddToWatchHistory(ctx context.Context, userID uuid.UUID, input domain.WatchHistoryEntryInput) error {
	// Validate input
	if input.MovieID == "" {
		return fmt.Errorf("movie ID is required")
	}
	if input.Progress < 0 || input.Progress > 1 {
		return fmt.Errorf("progress must be between 0 and 1")
	}

	// Create entry
	entry := &domain.WatchHistoryEntry{
		UserID:    userID,
		MovieID:   input.MovieID,
		Runtime:   input.Runtime,
		Progress:  input.Progress,
		WatchedAt: time.Now(),
	}

	if err := s.watchHistoryRepo.AddToHistory(ctx, userID, entry); err != nil {
		return fmt.Errorf("failed to add to watch history: %w", err)
	}

	// Invalidate cache
	s.invalidateWatchHistoryCache(ctx, userID)

	// Send event
	s.sendWatchHistoryEvent(ctx, "watch_history.added", userID, entry)

	logger.GetLogger().Info("Added to watch history",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", input.MovieID),
		zap.Float64("progress", input.Progress),
	)

	return nil
}

// GetWatchHistory retrieves paginated watch history
func (s *userProfileService) GetWatchHistory(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*domain.WatchHistoryEntry, int64, error) {
	// Set defaults
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	// Try cache first for first page
	if page == 1 && s.cache != nil {
		cacheKey := fmt.Sprintf("watch_history:%s:page:1", userID.String())
		var cached watchHistoryCacheValue
		if err := s.cache.GetJSON(ctx, cacheKey, &cached); err == nil {
			return cached.Entries, cached.Total, nil
		} else if !errors.Is(err, cache.ErrNotFound) {
			logger.GetLogger().Warn("Failed to read watch history from cache",
				zap.String("cache_key", cacheKey),
				zap.Error(err),
			)
		}
	}

	entries, total, err := s.watchHistoryRepo.GetHistory(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get watch history: %w", err)
	}

	// Cache first page
	if page == 1 && len(entries) > 0 && s.cache != nil {
		cacheKey := fmt.Sprintf("watch_history:%s:page:1", userID.String())
		cached := watchHistoryCacheValue{
			Entries: entries,
			Total:   total,
		}
		if err := s.cache.SetJSON(ctx, cacheKey, cached, watchHistoryCacheTTL); err != nil {
			logger.GetLogger().Warn("Failed to write watch history to cache",
				zap.String("cache_key", cacheKey),
				zap.Error(err),
			)
		}
	}

	return entries, total, nil
}

// RemoveFromWatchHistory removes a watch history entry
func (s *userProfileService) RemoveFromWatchHistory(ctx context.Context, userID uuid.UUID, movieID string) error {
	if err := s.watchHistoryRepo.DeleteFromHistory(ctx, userID, movieID); err != nil {
		return fmt.Errorf("failed to remove from watch history: %w", err)
	}

	// Invalidate cache
	s.invalidateWatchHistoryCache(ctx, userID)

	// Send event
	s.sendWatchHistoryEvent(ctx, "watch_history.removed", userID, map[string]interface{}{
		"movie_id": movieID,
	})

	logger.GetLogger().Info("Removed from watch history",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", movieID),
	)

	return nil
}

// ClearWatchHistory removes all watch history for a user
func (s *userProfileService) ClearWatchHistory(ctx context.Context, userID uuid.UUID) error {
	if err := s.watchHistoryRepo.ClearHistory(ctx, userID); err != nil {
		return fmt.Errorf("failed to clear watch history: %w", err)
	}

	// Invalidate cache
	s.invalidateWatchHistoryCache(ctx, userID)

	// Send event
	s.sendWatchHistoryEvent(ctx, "watch_history.cleared", userID, nil)

	logger.GetLogger().Info("Cleared watch history",
		zap.String("user_id", userID.String()),
	)

	return nil
}

// AddToFavorites adds a movie to user's favorites
func (s *userProfileService) AddToFavorites(ctx context.Context, userID uuid.UUID, movieID string) error {
	if movieID == "" {
		return fmt.Errorf("movie ID is required")
	}

	if err := s.favoritesRepo.AddToFavorites(ctx, userID, movieID); err != nil {
		return fmt.Errorf("failed to add to favorites: %w", err)
	}

	// Invalidate cache
	s.invalidateFavoritesCache(ctx, userID)

	// Send event
	s.sendFavoritesEvent(ctx, "favorites.added", userID, map[string]interface{}{
		"movie_id": movieID,
	})

	logger.GetLogger().Info("Added to favorites",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", movieID),
	)

	return nil
}

// RemoveFromFavorites removes a movie from user's favorites
func (s *userProfileService) RemoveFromFavorites(ctx context.Context, userID uuid.UUID, movieID string) error {
	if err := s.favoritesRepo.RemoveFromFavorites(ctx, userID, movieID); err != nil {
		return fmt.Errorf("failed to remove from favorites: %w", err)
	}

	// Invalidate cache
	s.invalidateFavoritesCache(ctx, userID)

	// Send event
	s.sendFavoritesEvent(ctx, "favorites.removed", userID, map[string]interface{}{
		"movie_id": movieID,
	})

	logger.GetLogger().Info("Removed from favorites",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", movieID),
	)

	return nil
}

// GetFavorites retrieves paginated favorites
func (s *userProfileService) GetFavorites(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*repository.Favorite, int64, error) {
	// Set defaults
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	favorites, total, err := s.favoritesRepo.GetFavorites(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get favorites: %w", err)
	}

	return favorites, total, nil
}

// IsFavorite checks if a movie is in user's favorites
func (s *userProfileService) IsFavorite(ctx context.Context, userID uuid.UUID, movieID string) (bool, error) {
	return s.favoritesRepo.IsFavorite(ctx, userID, movieID)
}

// GetRecommendations returns movie recommendations based on watch history
func (s *userProfileService) GetRecommendations(ctx context.Context, userID uuid.UUID, limit int) ([]string, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	// Try cache first
	cacheKey := fmt.Sprintf("recommendations:%s:limit:%d", userID.String(), limit)
	if s.cache != nil {
		var cached []string
		if err := s.cache.GetJSON(ctx, cacheKey, &cached); err == nil {
			return cached, nil
		} else if !errors.Is(err, cache.ErrNotFound) {
			logger.GetLogger().Warn("Failed to read recommendations from cache",
				zap.String("cache_key", cacheKey),
				zap.Error(err),
			)
		}
	}

	// Get watch history
	history, _, err := s.watchHistoryRepo.GetHistory(ctx, userID, 1, 20)
	if err != nil {
		return nil, fmt.Errorf("failed to get watch history: %w", err)
	}

	// Extract movie IDs from history
	watchedMovies := make([]string, 0, len(history))
	watchedSet := make(map[string]struct{}, len(history))
	for _, entry := range history {
		watchedMovies = append(watchedMovies, entry.MovieID)
		watchedSet[entry.MovieID] = struct{}{}
	}

	// Lean recommendation heuristic:
	// 1) unfinished recently watched titles
	// 2) favorite titles not present in recent watch history
	recommendations := make([]string, 0, limit)
	seen := make(map[string]struct{}, limit)
	for _, entry := range history {
		if len(recommendations) >= limit {
			break
		}
		if entry.Progress >= 1 {
			continue
		}
		if _, exists := seen[entry.MovieID]; exists {
			continue
		}
		recommendations = append(recommendations, entry.MovieID)
		seen[entry.MovieID] = struct{}{}
	}

	if len(recommendations) < limit {
		favorites, _, err := s.favoritesRepo.GetFavorites(ctx, userID, 1, limit*2)
		if err != nil {
			return nil, fmt.Errorf("failed to get favorites for recommendations: %w", err)
		}
		for _, fav := range favorites {
			if len(recommendations) >= limit {
				break
			}
			if _, watched := watchedSet[fav.MovieID]; watched {
				continue
			}
			if _, exists := seen[fav.MovieID]; exists {
				continue
			}
			recommendations = append(recommendations, fav.MovieID)
			seen[fav.MovieID] = struct{}{}
		}
	}

	if s.cache != nil {
		if err := s.cache.SetJSON(ctx, cacheKey, recommendations, recommendationsCacheTTL); err != nil {
			logger.GetLogger().Warn("Failed to write recommendations to cache",
				zap.String("cache_key", cacheKey),
				zap.Error(err),
			)
		}
	}

	logger.GetLogger().Info("Generated recommendations",
		zap.String("user_id", userID.String()),
		zap.Int("watched_count", len(watchedMovies)),
	)

	return recommendations, nil
}

// Helper methods

func (s *userProfileService) invalidateWatchHistoryCache(ctx context.Context, userID uuid.UUID) {
	// Проверяем, что cache не nil
	if s.cache == nil {
		return
	}

	cacheKeys := []string{
		fmt.Sprintf("watch_history:%s:page:1", userID.String()),
		fmt.Sprintf("watch_history:%s:page:2", userID.String()),
		fmt.Sprintf("watch_history:%s:page:3", userID.String()),
	}

	for _, key := range cacheKeys {
		s.cache.Delete(ctx, key)
	}
}

func (s *userProfileService) invalidateFavoritesCache(ctx context.Context, userID uuid.UUID) {
	// Проверяем, что cache не nil
	if s.cache == nil {
		return
	}

	cacheKeys := []string{
		fmt.Sprintf("favorites:%s:page:1", userID.String()),
		fmt.Sprintf("favorites:%s:page:2", userID.String()),
		fmt.Sprintf("favorites:%s:page:3", userID.String()),
	}

	for _, key := range cacheKeys {
		s.cache.Delete(ctx, key)
	}
}

func (s *userProfileService) sendWatchHistoryEvent(ctx context.Context, eventType string, userID uuid.UUID, data interface{}) {
	// Проверяем, что kafkaProducer не nil
	if s.kafkaProducer == nil {
		return
	}

	event := map[string]interface{}{
		"event_id":   uuid.New().String(),
		"user_id":    userID.String(),
		"event_type": eventType,
		"data":       data,
		"timestamp":  time.Now(),
	}

	if err := s.kafkaProducer.Publish(ctx, "user-watch-history", userID.String(), event, nil); err != nil {
		logger.GetLogger().Error("Failed to send watch history event",
			zap.Error(err),
			zap.String("event_type", eventType),
			zap.String("user_id", userID.String()),
		)
	}
}

func (s *userProfileService) sendFavoritesEvent(ctx context.Context, eventType string, userID uuid.UUID, data interface{}) {
	// Проверяем, что kafkaProducer не nil
	if s.kafkaProducer == nil {
		return
	}

	event := map[string]interface{}{
		"event_id":   uuid.New().String(),
		"user_id":    userID.String(),
		"event_type": eventType,
		"data":       data,
		"timestamp":  time.Now(),
	}

	if err := s.kafkaProducer.Publish(ctx, "user-favorites", userID.String(), event, nil); err != nil {
		logger.GetLogger().Error("Failed to send favorites event",
			zap.Error(err),
			zap.String("event_type", eventType),
			zap.String("user_id", userID.String()),
		)
	}
}
