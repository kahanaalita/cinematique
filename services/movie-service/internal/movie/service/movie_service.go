package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"cinematique/services/movie-service/internal/movie/domain"
	"cinematique/services/movie-service/internal/movie/repository"
	"cinematique/shared/pkg/logger"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

var (
	ErrMovieNotFound     = errors.New("movie not found")
	ErrInvalidMovieData  = errors.New("invalid movie data")
	ErrInvalidPagination = errors.New("invalid pagination parameters")
)

// Cache defines the interface for caching
type Cache interface {
	Get(ctx context.Context, key string) (interface{}, error)
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Clear(ctx context.Context) error
}

// MovieService implements the business logic for movies
type MovieService struct {
	repo  repository.MovieRepository
	cache Cache
}

// NewMovieService creates a new movie service
func NewMovieService(repo repository.MovieRepository, cache Cache) *MovieService {
	return &MovieService{
		repo:  repo,
		cache: cache,
	}
}

// MovieListResult represents the result of movie list operations
type MovieListResult struct {
	Movies   []*domain.Movie
	Total    int
	Page     int
	PageSize int
}

// GetMovieByID retrieves a movie by ID with caching
func (s *MovieService) GetMovieByID(ctx context.Context, id string) (*domain.Movie, error) {
	if id == "" {
		return nil, ErrInvalidMovieData
	}

	// Try cache first
	cacheKey := fmt.Sprintf("movie:%s", id)
	cached, err := s.cache.Get(ctx, cacheKey)
	if err == nil && cached != nil {
		if movie, ok := cached.(*domain.Movie); ok {
			return movie, nil
		}
	}

	// Get from repository
	movie, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err.Error() == "movie not found: "+id || err.Error() == "movie not found" {
			return nil, ErrMovieNotFound
		}
		return nil, fmt.Errorf("failed to get movie: %w", err)
	}

	// Cache the result
	err = s.cache.Set(ctx, cacheKey, movie, 30*time.Minute)
	if err != nil {
		logger.GetLogger().Warn("Failed to cache movie",
			zap.String("movie_id", id),
			zap.Error(err),
		)
	}

	return movie, nil
}

// GetMovies retrieves movies with filters and pagination
func (s *MovieService) GetMovies(ctx context.Context, filter *domain.MovieFilter, sortBy string, desc bool, page, pageSize int) (*MovieListResult, error) {
	if page <= 0 || pageSize <= 0 || pageSize > 100 {
		return nil, ErrInvalidPagination
	}

	movies, total, err := s.repo.List(ctx, filter, sortBy, desc, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list movies: %w", err)
	}

	return &MovieListResult{
		Movies:   movies,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// SearchMovies searches movies with complex criteria
func (s *MovieService) SearchMovies(ctx context.Context, search *domain.MovieSearch) (*MovieListResult, error) {
	if search == nil || search.Query() == "" {
		return nil, ErrInvalidMovieData
	}

	if err := search.Validate(); err != nil {
		return nil, fmt.Errorf("invalid search criteria: %w", err)
	}

	movies, total, err := s.repo.Search(ctx, search)
	if err != nil {
		return nil, fmt.Errorf("failed to search movies: %w", err)
	}

	return &MovieListResult{
		Movies:   movies,
		Total:    total,
		Page:     search.Page(),
		PageSize: search.PageSize(),
	}, nil
}

// CreateMovie creates a new movie
func (s *MovieService) CreateMovie(ctx context.Context, title, genre string, duration int, rating float64, releaseDate string) (*domain.Movie, error) {
	if title == "" || genre == "" || duration <= 0 || rating < 0 || rating > 10 || releaseDate == "" {
		return nil, ErrInvalidMovieData
	}

	id := "movie_" + uuid.NewString()

	movie, err := domain.NewMovie(id, title, genre, duration, rating, releaseDate)
	if err != nil {
		return nil, fmt.Errorf("failed to create movie domain: %w", err)
	}

	err = s.repo.Create(ctx, movie)
	if err != nil {
		return nil, fmt.Errorf("failed to create movie: %w", err)
	}

	// Cache the new movie
	cacheKey := fmt.Sprintf("movie:%s", id)
	err = s.cache.Set(ctx, cacheKey, movie, 30*time.Minute)
	if err != nil {
		logger.GetLogger().Warn("Failed to cache new movie",
			zap.String("movie_id", id),
			zap.Error(err),
		)
	}

	// Invalidate popular movies cache
	s.cache.Delete(ctx, "popular_movies")

	return movie, nil
}

// UpdateMovie updates an existing movie
func (s *MovieService) UpdateMovie(ctx context.Context, id, title, genre string, duration int, rating float64) (*domain.Movie, error) {
	if id == "" || title == "" || genre == "" || duration <= 0 || rating < 0 || rating > 10 {
		return nil, ErrInvalidMovieData
	}

	// Get existing movie
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err.Error() == "movie not found: "+id || err.Error() == "movie not found" {
			return nil, ErrMovieNotFound
		}
		return nil, fmt.Errorf("failed to get existing movie: %w", err)
	}

	// Update fields
	updated, err := domain.NewMovie(id, title, genre, duration, rating, existing.ReleaseDate().Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("failed to create updated movie domain: %w", err)
	}

	// Preserve actors and views
	for _, actor := range existing.Actors() {
		updated.AddActor(actor.ActorID(), actor.ActorName())
	}
	for i := 0; i < existing.Views(); i++ {
		updated.IncrementViews()
	}

	err = s.repo.Update(ctx, updated)
	if err != nil {
		return nil, fmt.Errorf("failed to update movie: %w", err)
	}

	// Update cache
	cacheKey := fmt.Sprintf("movie:%s", id)
	err = s.cache.Set(ctx, cacheKey, updated, 30*time.Minute)
	if err != nil {
		logger.GetLogger().Warn("Failed to cache updated movie",
			zap.String("movie_id", id),
			zap.Error(err),
		)
	}

	// Invalidate relevant caches
	s.cache.Delete(ctx, "popular_movies")
	s.invalidateGenreCache(ctx, updated.Genre())
	s.invalidateYearCache(ctx, updated.ReleaseDate().Year())

	return updated, nil
}

// DeleteMovie deletes a movie
func (s *MovieService) DeleteMovie(ctx context.Context, id string) error {
	if id == "" {
		return ErrInvalidMovieData
	}

	// Get movie to invalidate caches
	movie, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err.Error() == "movie not found: "+id || err.Error() == "movie not found" {
			return ErrMovieNotFound
		}
		return fmt.Errorf("failed to get movie for cache invalidation: %w", err)
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete movie: %w", err)
	}

	// Remove from cache
	cacheKey := fmt.Sprintf("movie:%s", id)
	s.cache.Delete(ctx, cacheKey)

	// Invalidate relevant caches
	s.cache.Delete(ctx, "popular_movies")
	s.invalidateGenreCache(ctx, movie.Genre())
	s.invalidateYearCache(ctx, movie.ReleaseDate().Year())

	return nil
}

// IncrementMovieViews increments the view count for a movie
func (s *MovieService) IncrementMovieViews(ctx context.Context, id string) error {
	if id == "" {
		return ErrInvalidMovieData
	}

	movie, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err.Error() == "movie not found: "+id || err.Error() == "movie not found" {
			return ErrMovieNotFound
		}
		return fmt.Errorf("failed to get movie: %w", err)
	}

	// Increment views
	movie.IncrementViews()

	// Update in repository
	err = s.repo.Update(ctx, movie)
	if err != nil {
		return fmt.Errorf("failed to update movie views: %w", err)
	}

	// Update cache
	cacheKey := fmt.Sprintf("movie:%s", id)
	err = s.cache.Set(ctx, cacheKey, movie, 30*time.Minute)
	if err != nil {
		logger.GetLogger().Warn("Failed to cache movie after view increment",
			zap.String("movie_id", id),
			zap.Error(err),
		)
	}

	// Invalidate popular movies cache
	s.cache.Delete(ctx, "popular_movies")

	return nil
}

// GetPopularMovies retrieves popular movies with caching
func (s *MovieService) GetPopularMovies(ctx context.Context, limit int) ([]*domain.Movie, error) {
	if limit <= 0 || limit > 100 {
		return nil, ErrInvalidPagination
	}

	cacheKey := fmt.Sprintf("popular_movies:%d", limit)

	// Try cache first
	cached, err := s.cache.Get(ctx, cacheKey)
	if err == nil && cached != nil {
		if movies, ok := cached.([]*domain.Movie); ok {
			return movies, nil
		}
	}

	// Get from repository
	movies, err := s.repo.GetPopular(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get popular movies: %w", err)
	}

	// Cache the result
	err = s.cache.Set(ctx, cacheKey, movies, 15*time.Minute)
	if err != nil {
		logger.GetLogger().Warn("Failed to cache popular movies",
			zap.Error(err),
		)
	}

	return movies, nil
}

// GetMoviesByGenre retrieves movies by genre with caching
func (s *MovieService) GetMoviesByGenre(ctx context.Context, genre string, page, pageSize int) (*MovieListResult, error) {
	if genre == "" || page <= 0 || pageSize <= 0 || pageSize > 100 {
		return nil, ErrInvalidPagination
	}

	cacheKey := fmt.Sprintf("movies_by_genre:%s:%d:%d", genre, page, pageSize)

	// Try cache first
	cached, err := s.cache.Get(ctx, cacheKey)
	if err == nil && cached != nil {
		if result, ok := cached.(*MovieListResult); ok {
			return result, nil
		}
	}

	// Get from repository
	movies, total, err := s.repo.GetByGenre(ctx, genre, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to get movies by genre: %w", err)
	}

	result := &MovieListResult{
		Movies:   movies,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}

	// Cache the result
	err = s.cache.Set(ctx, cacheKey, result, 10*time.Minute)
	if err != nil {
		logger.GetLogger().Warn("Failed to cache movies by genre",
			zap.String("genre", genre),
			zap.Error(err),
		)
	}

	return result, nil
}

// GetMoviesByYear retrieves movies by year with caching
func (s *MovieService) GetMoviesByYear(ctx context.Context, year int, page, pageSize int) (*MovieListResult, error) {
	if year <= 0 || page <= 0 || pageSize <= 0 || pageSize > 100 {
		return nil, ErrInvalidPagination
	}

	cacheKey := fmt.Sprintf("movies_by_year:%d:%d:%d", year, page, pageSize)

	// Try cache first
	cached, err := s.cache.Get(ctx, cacheKey)
	if err == nil && cached != nil {
		if result, ok := cached.(*MovieListResult); ok {
			return result, nil
		}
	}

	// Get from repository
	movies, total, err := s.repo.GetByYear(ctx, year, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to get movies by year: %w", err)
	}

	result := &MovieListResult{
		Movies:   movies,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}

	// Cache the result
	err = s.cache.Set(ctx, cacheKey, result, 10*time.Minute)
	if err != nil {
		logger.GetLogger().Warn("Failed to cache movies by year",
			zap.Int("year", year),
			zap.Error(err),
		)
	}

	return result, nil
}

// AddActorToMovie adds an actor to a movie
func (s *MovieService) AddActorToMovie(ctx context.Context, movieID, actorID, actorName, role string) error {
	if movieID == "" || actorID == "" || actorName == "" {
		return ErrInvalidMovieData
	}

	movie, err := s.repo.GetByID(ctx, movieID)
	if err != nil {
		if err.Error() == "movie not found: "+movieID || err.Error() == "movie not found" {
			return ErrMovieNotFound
		}
		return fmt.Errorf("failed to get movie: %w", err)
	}

	err = movie.AddActor(actorID, actorName)
	if err != nil {
		return fmt.Errorf("failed to add actor to movie: %w", err)
	}

	// Set role if provided
	if role != "" {
		actors := movie.Actors()
		for _, actor := range actors {
			if actor.ActorID() == actorID {
				actor.SetRole(role)
				break
			}
		}
	}

	err = s.repo.Update(ctx, movie)
	if err != nil {
		return fmt.Errorf("failed to update movie with new actor: %w", err)
	}

	// Update cache
	cacheKey := fmt.Sprintf("movie:%s", movieID)
	err = s.cache.Set(ctx, cacheKey, movie, 30*time.Minute)
	if err != nil {
		logger.GetLogger().Warn("Failed to cache movie after adding actor",
			zap.String("movie_id", movieID),
			zap.Error(err),
		)
	}

	return nil
}

// RemoveActorFromMovie removes an actor from a movie
func (s *MovieService) RemoveActorFromMovie(ctx context.Context, movieID, actorID string) error {
	if movieID == "" || actorID == "" {
		return ErrInvalidMovieData
	}

	movie, err := s.repo.GetByID(ctx, movieID)
	if err != nil {
		if err.Error() == "movie not found: "+movieID || err.Error() == "movie not found" {
			return ErrMovieNotFound
		}
		return fmt.Errorf("failed to get movie: %w", err)
	}

	if !movie.RemoveActor(actorID) {
		return ErrMovieNotFound
	}

	err = s.repo.Update(ctx, movie)
	if err != nil {
		return fmt.Errorf("failed to update movie after removing actor: %w", err)
	}

	// Update cache
	cacheKey := fmt.Sprintf("movie:%s", movieID)
	err = s.cache.Set(ctx, cacheKey, movie, 30*time.Minute)
	if err != nil {
		logger.GetLogger().Warn("Failed to cache movie after removing actor",
			zap.String("movie_id", movieID),
			zap.Error(err),
		)
	}

	return nil
}

// Helper methods

func (s *MovieService) invalidateGenreCache(ctx context.Context, genre string) {
	// Invalidate genre-based cache entries
	for i := 1; i <= 10; i++ { // Invalidate first 10 pages
		for pageSize := 10; pageSize <= 50; pageSize += 10 {
			cacheKey := fmt.Sprintf("movies_by_genre:%s:%d:%d", genre, i, pageSize)
			s.cache.Delete(ctx, cacheKey)
		}
	}
}

func (s *MovieService) invalidateYearCache(ctx context.Context, year int) {
	// Invalidate year-based cache entries
	for i := 1; i <= 10; i++ { // Invalidate first 10 pages
		for pageSize := 10; pageSize <= 50; pageSize += 10 {
			cacheKey := fmt.Sprintf("movies_by_year:%d:%d:%d", year, i, pageSize)
			s.cache.Delete(ctx, cacheKey)
		}
	}
}

// GetMovieStats returns movie statistics
func (s *MovieService) GetMovieStats(ctx context.Context) (interface{}, error) {
	// This would typically involve complex queries
	// For now, return basic stats
	return map[string]interface{}{
		"total_movies": 0,
		"total_views":  0,
		"avg_rating":   0.0,
		"top_genres":   []string{},
	}, nil
}

// ValidateMovieData validates movie data
func (s *MovieService) ValidateMovieData(title, genre string, duration int, rating float64, releaseDate string) error {
	if title == "" {
		return errors.New("title cannot be empty")
	}
	if genre == "" {
		return errors.New("genre cannot be empty")
	}
	if duration <= 0 {
		return errors.New("duration must be greater than 0")
	}
	if rating < 0 || rating > 10 {
		return errors.New("rating must be between 0 and 10")
	}
	if releaseDate == "" {
		return errors.New("release date cannot be empty")
	}

	// Validate date format
	_, err := time.Parse("2006-01-02", releaseDate)
	if err != nil {
		return errors.New("invalid release date format, expected YYYY-MM-DD")
	}

	return nil
}
