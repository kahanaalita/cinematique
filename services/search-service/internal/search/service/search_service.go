package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"cinematique/services/search-service/internal/search/domain"
	"cinematique/services/search-service/internal/search/repository"
	"cinematique/shared/pkg/logger"

	"go.uber.org/zap"
)

// Cache interface for search service caching
type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
}

// SearchService interface for search business logic
type SearchService interface {
	SearchMovies(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error)
	SearchActors(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error)
	SearchAll(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error)
	GetSuggestions(ctx context.Context, query string, limit int) ([]string, error)
	IndexMovie(ctx context.Context, movie *domain.MovieItem) error
	IndexActor(ctx context.Context, actor *domain.ActorItem) error
	UpdateMovieMetrics(ctx context.Context, movieID string, views *int, rating *float64) error
	DeleteMovie(ctx context.Context, movieID string) error
	DeleteActor(ctx context.Context, actorID string) error
	GetAggregations(ctx context.Context, query *domain.SearchQuery) (*domain.SearchAggregation, error)
	IndexMoviesBatch(ctx context.Context, movies []*domain.MovieItem) error
	IndexActorsBatch(ctx context.Context, actors []*domain.ActorItem) error
}

// searchService implements SearchService
type searchService struct {
	searchRepo repository.SearchRepository
	cache      Cache
}

// NewSearchService creates a new search service
func NewSearchService(searchRepo repository.SearchRepository, cache Cache) SearchService {
	return &searchService{
		searchRepo: searchRepo,
		cache:      cache,
	}
}

// SearchMovies searches for movies with caching
func (s *searchService) SearchMovies(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("Search movies completed",
			zap.Duration("duration", time.Since(start)),
			zap.String("query", query.Query()),
		)
	}()

	// Try cache first for exact queries
	if s.cache != nil && query.Filters() == nil {
		cacheKey := fmt.Sprintf("search:movies:%s:%d:%d", query.Query(), query.Page(), query.PageSize())
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var result domain.SearchResult
			if err := json.Unmarshal([]byte(cached), &result); err == nil {
				logger.GetLogger().Debug("Search movies cache hit",
					zap.String("cache_key", cacheKey))
				return &result, nil
			}
		}
	}

	// Search in Elasticsearch
	result, err := s.searchRepo.SearchMovies(ctx, query)
	if err != nil {
		logger.GetLogger().Error("Failed to search movies",
			zap.Error(err),
			zap.String("query", query.Query()))
		return nil, fmt.Errorf("failed to search movies: %w", err)
	}

	// Cache result for simple queries
	if s.cache != nil && query.Filters() == nil {
		cacheKey := fmt.Sprintf("search:movies:%s:%d:%d", query.Query(), query.Page(), query.PageSize())
		if resultJSON, err := json.Marshal(result); err == nil {
			s.cache.Set(ctx, cacheKey, string(resultJSON), 15*time.Minute)
		}
	}

	logger.GetLogger().Info("Movie search completed",
		zap.String("query", query.Query()),
		zap.Int("results_count", len(result.Items())),
		zap.Int("total_results", result.Total()))

	return result, nil
}

// SearchActors searches for actors with caching
func (s *searchService) SearchActors(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("Search actors completed",
			zap.Duration("duration", time.Since(start)),
			zap.String("query", query.Query()),
		)
	}()

	// Try cache first
	if s.cache != nil && query.Filters() == nil {
		cacheKey := fmt.Sprintf("search:actors:%s:%d:%d", query.Query(), query.Page(), query.PageSize())
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var result domain.SearchResult
			if err := json.Unmarshal([]byte(cached), &result); err == nil {
				logger.GetLogger().Debug("Search actors cache hit",
					zap.String("cache_key", cacheKey))
				return &result, nil
			}
		}
	}

	// Search in Elasticsearch
	result, err := s.searchRepo.SearchActors(ctx, query)
	if err != nil {
		logger.GetLogger().Error("Failed to search actors",
			zap.Error(err),
			zap.String("query", query.Query()))
		return nil, fmt.Errorf("failed to search actors: %w", err)
	}

	// Cache result for simple queries
	if s.cache != nil && query.Filters() == nil {
		cacheKey := fmt.Sprintf("search:actors:%s:%d:%d", query.Query(), query.Page(), query.PageSize())
		if resultJSON, err := json.Marshal(result); err == nil {
			s.cache.Set(ctx, cacheKey, string(resultJSON), 15*time.Minute)
		}
	}

	logger.GetLogger().Info("Actor search completed",
		zap.String("query", query.Query()),
		zap.Int("results_count", len(result.Items())),
		zap.Int("total_results", result.Total()))

	return result, nil
}

// SearchAll searches across all content types
func (s *searchService) SearchAll(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("Search all completed",
			zap.Duration("duration", time.Since(start)),
			zap.String("query", query.Query()),
		)
	}()

	// Try cache first
	if s.cache != nil && query.Filters() == nil {
		cacheKey := fmt.Sprintf("search:all:%s:%d:%d", query.Query(), query.Page(), query.PageSize())
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var result domain.SearchResult
			if err := json.Unmarshal([]byte(cached), &result); err == nil {
				logger.GetLogger().Debug("Search all cache hit",
					zap.String("cache_key", cacheKey))
				return &result, nil
			}
		}
	}

	// Search in Elasticsearch
	result, err := s.searchRepo.SearchAll(ctx, query)
	if err != nil {
		logger.GetLogger().Error("Failed to search all",
			zap.Error(err),
			zap.String("query", query.Query()))
		return nil, fmt.Errorf("failed to search all: %w", err)
	}

	// Cache result for simple queries
	if s.cache != nil && query.Filters() == nil {
		cacheKey := fmt.Sprintf("search:all:%s:%d:%d", query.Query(), query.Page(), query.PageSize())
		if resultJSON, err := json.Marshal(result); err == nil {
			s.cache.Set(ctx, cacheKey, string(resultJSON), 10*time.Minute)
		}
	}

	logger.GetLogger().Info("Global search completed",
		zap.String("query", query.Query()),
		zap.Int("results_count", len(result.Items())),
		zap.Int("total_results", result.Total()))

	return result, nil
}

// GetSuggestions returns autocomplete suggestions
func (s *searchService) GetSuggestions(ctx context.Context, query string, limit int) ([]string, error) {
	if len(query) < 2 {
		return []string{}, nil
	}

	// Try cache first
	if s.cache != nil {
		cacheKey := fmt.Sprintf("suggest:%s:%d", query, limit)
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var suggestions []string
			if err := json.Unmarshal([]byte(cached), &suggestions); err == nil {
				logger.GetLogger().Debug("Suggestions cache hit",
					zap.String("cache_key", cacheKey))
				return suggestions, nil
			}
		}
	}

	// Get suggestions from Elasticsearch
	suggestions, err := s.searchRepo.GetSuggestions(ctx, query, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to get suggestions",
			zap.Error(err),
			zap.String("query", query))
		return nil, fmt.Errorf("failed to get suggestions: %w", err)
	}

	// Cache suggestions
	if s.cache != nil {
		cacheKey := fmt.Sprintf("suggest:%s:%d", query, limit)
		if suggestionsJSON, err := json.Marshal(suggestions); err == nil {
			s.cache.Set(ctx, cacheKey, string(suggestionsJSON), 30*time.Minute)
		}
	}

	logger.GetLogger().Debug("Suggestions generated",
		zap.String("query", query),
		zap.Int("suggestions_count", len(suggestions)))

	return suggestions, nil
}

// IndexMovie indexes a movie document
func (s *searchService) IndexMovie(ctx context.Context, movie *domain.MovieItem) error {
	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("Movie indexing completed",
			zap.Duration("duration", time.Since(start)),
			zap.String("movie_id", movie.ID()),
		)
	}()

	if err := s.searchRepo.IndexMovie(ctx, movie); err != nil {
		logger.GetLogger().Error("Failed to index movie",
			zap.Error(err),
			zap.String("movie_id", movie.ID()))
		return fmt.Errorf("failed to index movie: %w", err)
	}

	// Invalidate relevant cache entries
	s.invalidateSearchCache(ctx, movie.Title())

	logger.GetLogger().Info("Movie indexed successfully",
		zap.String("movie_id", movie.ID()),
		zap.String("title", movie.Title()))

	return nil
}

// IndexActor indexes an actor document
func (s *searchService) IndexActor(ctx context.Context, actor *domain.ActorItem) error {
	start := time.Now()
	defer func() {
		logger.GetLogger().Debug("Actor indexing completed",
			zap.Duration("duration", time.Since(start)),
			zap.String("actor_id", actor.ID()),
		)
	}()

	if err := s.searchRepo.IndexActor(ctx, actor); err != nil {
		logger.GetLogger().Error("Failed to index actor",
			zap.Error(err),
			zap.String("actor_id", actor.ID()))
		return fmt.Errorf("failed to index actor: %w", err)
	}

	// Invalidate relevant cache entries
	s.invalidateSearchCache(ctx, actor.Name())

	logger.GetLogger().Info("Actor indexed successfully",
		zap.String("actor_id", actor.ID()),
		zap.String("name", actor.Name()))

	return nil
}

// UpdateMovieMetrics updates mutable movie metrics in the search index.
func (s *searchService) UpdateMovieMetrics(ctx context.Context, movieID string, views *int, rating *float64) error {
	if err := s.searchRepo.UpdateMovieMetrics(ctx, movieID, views, rating); err != nil {
		logger.GetLogger().Error("Failed to update movie metrics",
			zap.Error(err),
			zap.String("movie_id", movieID))
		return fmt.Errorf("failed to update movie metrics: %w", err)
	}

	return nil
}

// DeleteMovie deletes a movie from the search index
func (s *searchService) DeleteMovie(ctx context.Context, movieID string) error {
	if err := s.searchRepo.DeleteMovie(ctx, movieID); err != nil {
		logger.GetLogger().Error("Failed to delete movie from search",
			zap.Error(err),
			zap.String("movie_id", movieID))
		return fmt.Errorf("failed to delete movie: %w", err)
	}

	// Invalidate all search cache
	s.invalidateAllSearchCache(ctx)

	logger.GetLogger().Info("Movie deleted from search index",
		zap.String("movie_id", movieID))

	return nil
}

// DeleteActor deletes an actor from the search index
func (s *searchService) DeleteActor(ctx context.Context, actorID string) error {
	if err := s.searchRepo.DeleteActor(ctx, actorID); err != nil {
		logger.GetLogger().Error("Failed to delete actor from search",
			zap.Error(err),
			zap.String("actor_id", actorID))
		return fmt.Errorf("failed to delete actor: %w", err)
	}

	// Invalidate all search cache
	s.invalidateAllSearchCache(ctx)

	logger.GetLogger().Info("Actor deleted from search index",
		zap.String("actor_id", actorID))

	return nil
}

// GetAggregations returns aggregation results for faceted search
func (s *searchService) GetAggregations(ctx context.Context, query *domain.SearchQuery) (*domain.SearchAggregation, error) {
	// Try cache first
	if s.cache != nil {
		cacheKey := "search:aggregations"
		if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
			var result domain.SearchAggregation
			if err := json.Unmarshal([]byte(cached), &result); err == nil {
				logger.GetLogger().Debug("Aggregations cache hit")
				return &result, nil
			}
		}
	}

	// Get aggregations from Elasticsearch
	result, err := s.searchRepo.GetAggregations(ctx, query)
	if err != nil {
		logger.GetLogger().Error("Failed to get aggregations",
			zap.Error(err))
		return nil, fmt.Errorf("failed to get aggregations: %w", err)
	}

	// Cache aggregations
	if s.cache != nil {
		cacheKey := "search:aggregations"
		if resultJSON, err := json.Marshal(result); err == nil {
			s.cache.Set(ctx, cacheKey, string(resultJSON), 1*time.Hour)
		}
	}

	return result, nil
}

// IndexMoviesBatch indexes multiple movies in bulk
func (s *searchService) IndexMoviesBatch(ctx context.Context, movies []*domain.MovieItem) error {
	if len(movies) == 0 {
		return nil
	}

	start := time.Now()
	successCount := 0
	errorCount := 0

	for _, movie := range movies {
		if err := s.IndexMovie(ctx, movie); err != nil {
			errorCount++
			logger.GetLogger().Error("Failed to index movie in batch",
				zap.Error(err),
				zap.String("movie_id", movie.ID()))
		} else {
			successCount++
		}
	}

	logger.GetLogger().Info("Batch movie indexing completed",
		zap.Duration("duration", time.Since(start)),
		zap.Int("total_movies", len(movies)),
		zap.Int("success_count", successCount),
		zap.Int("error_count", errorCount))

	if errorCount > 0 {
		return fmt.Errorf("failed to index %d out of %d movies", errorCount, len(movies))
	}

	return nil
}

// IndexActorsBatch indexes multiple actors in bulk
func (s *searchService) IndexActorsBatch(ctx context.Context, actors []*domain.ActorItem) error {
	if len(actors) == 0 {
		return nil
	}

	start := time.Now()
	successCount := 0
	errorCount := 0

	for _, actor := range actors {
		if err := s.IndexActor(ctx, actor); err != nil {
			errorCount++
			logger.GetLogger().Error("Failed to index actor in batch",
				zap.Error(err),
				zap.String("actor_id", actor.ID()))
		} else {
			successCount++
		}
	}

	logger.GetLogger().Info("Batch actor indexing completed",
		zap.Duration("duration", time.Since(start)),
		zap.Int("total_actors", len(actors)),
		zap.Int("success_count", successCount),
		zap.Int("error_count", errorCount))

	if errorCount > 0 {
		return fmt.Errorf("failed to index %d out of %d actors", errorCount, len(actors))
	}

	return nil
}

// Helper methods

func (s *searchService) invalidateSearchCache(ctx context.Context, query string) {
	if s.cache == nil {
		return
	}

	// Invalidate cache entries that might contain this query
	patterns := []string{
		fmt.Sprintf("search:movies:%s:", query),
		fmt.Sprintf("search:actors:%s:", query),
		fmt.Sprintf("search:all:%s:", query),
		fmt.Sprintf("suggest:%s:", query),
	}

	for _, pattern := range patterns {
		// In a real implementation, you would use cache delete pattern function
		logger.GetLogger().Debug("Invalidating search cache pattern",
			zap.String("pattern", pattern))
	}
}

func (s *searchService) invalidateAllSearchCache(ctx context.Context) {
	if s.cache == nil {
		return
	}

	// Invalidate all search-related cache
	patterns := []string{
		"search:",
		"suggest:",
	}

	for _, pattern := range patterns {
		// In a real implementation, you would use cache delete pattern function
		logger.GetLogger().Debug("Invalidating cache pattern",
			zap.String("pattern", pattern))
	}
}
