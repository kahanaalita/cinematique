package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"cinematique/services/actor-service/internal/actor/domain"
	"cinematique/services/actor-service/internal/actor/repository"
)

var (
	ErrActorNotFound = errors.New("actor not found")
	ErrInvalidInput  = errors.New("invalid input")
)

// Cache interface for actor caching
type Cache interface {
	Get(key string) (interface{}, error)
	Set(key string, value interface{}, expiration time.Duration) error
	Delete(key string) error
}

// ActorService implements business logic for actors
type ActorService struct {
	repo  repository.ActorRepository
	cache Cache
}

func NewActorService(repo repository.ActorRepository, cache Cache) *ActorService {
	return &ActorService{
		repo:  repo,
		cache: cache,
	}
}

// CreateActorRequest represents request to create a new actor
type CreateActorRequest struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Biography string    `json:"biography"`
	BirthDate time.Time `json:"birth_date"`
}

// UpdateActorRequest represents request to update an actor
type UpdateActorRequest struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Biography string    `json:"biography"`
	BirthDate time.Time `json:"birth_date"`
}

// AddMovieRequest represents request to add a movie to actor's filmography
type AddMovieRequest struct {
	ActorID    string `json:"actor_id"`
	MovieID    string `json:"movie_id"`
	MovieTitle string `json:"movie_title"`
	Year       int    `json:"year"`
	Role       string `json:"role"`
}

// CreateActor creates a new actor
func (s *ActorService) CreateActor(ctx context.Context, req *CreateActorRequest) (*domain.Actor, error) {
	if req == nil {
		return nil, ErrInvalidInput
	}

	actor, err := domain.NewActor(req.ID, req.Name, req.Biography, req.BirthDate)
	if err != nil {
		return nil, fmt.Errorf("invalid actor data: %w", err)
	}

	// Check if actor already exists
	existing, _ := s.repo.GetByID(ctx, req.ID)
	if existing != nil {
		return nil, fmt.Errorf("actor with ID %s already exists", req.ID)
	}

	if err := s.repo.Create(ctx, actor); err != nil {
		return nil, fmt.Errorf("failed to create actor: %w", err)
	}

	// Cache the new actor
	cacheKey := fmt.Sprintf("actor:%s", actor.ID())
	s.cache.Set(cacheKey, actor, time.Hour)

	return actor, nil
}

// GetActorByID retrieves an actor by ID
func (s *ActorService) GetActorByID(ctx context.Context, id string) (*domain.Actor, error) {
	if id == "" {
		return nil, ErrInvalidInput
	}

	// Try cache first
	cacheKey := fmt.Sprintf("actor:%s", id)
	cached, err := s.cache.Get(cacheKey)
	if err == nil && cached != nil {
		if actor, ok := cached.(*domain.Actor); ok {
			return actor, nil
		}
	}

	// Get from repository
	actor, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err.Error() == fmt.Sprintf("actor not found: %s", id) {
			return nil, ErrActorNotFound
		}
		return nil, fmt.Errorf("failed to get actor: %w", err)
	}

	// Cache the result
	s.cache.Set(cacheKey, actor, time.Hour)

	return actor, nil
}

// SearchActors searches actors by name
func (s *ActorService) SearchActors(ctx context.Context, query string) ([]*domain.Actor, error) {
	if query == "" {
		return nil, ErrInvalidInput
	}

	actors, err := s.repo.GetByName(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to search actors: %w", err)
	}

	// Limit results
	if len(actors) > 10 {
		actors = actors[:10]
	}

	return actors, nil
}

// AddMovieToActor adds a movie to actor's filmography
func (s *ActorService) AddMovieToActor(ctx context.Context, req *AddMovieRequest) error {
	if req == nil {
		return ErrInvalidInput
	}

	actor, err := s.repo.GetByID(ctx, req.ActorID)
	if err != nil {
		if err.Error() == fmt.Sprintf("actor not found: %s", req.ActorID) {
			return ErrActorNotFound
		}
		return fmt.Errorf("failed to get actor: %w", err)
	}

	// Add movie to filmography
	err = actor.Filmography().AddMovie(req.MovieID, req.MovieTitle, req.Year)
	if err != nil {
		return fmt.Errorf("failed to add movie to filmography: %w", err)
	}

	// Update actor in repository
	if err := s.repo.Update(ctx, actor); err != nil {
		return fmt.Errorf("failed to update actor: %w", err)
	}

	// Update cache
	cacheKey := fmt.Sprintf("actor:%s", actor.ID())
	s.cache.Set(cacheKey, actor, time.Hour)

	return nil
}

// GetPopularActors returns actors sorted by number of movies in their filmography
func (s *ActorService) GetPopularActors(ctx context.Context, limit int) ([]*domain.Actor, error) {
	if limit <= 0 {
		limit = 10
	}

	// Get all actors
	actors, err := s.repo.List(ctx, 100, 0) // Get up to 100 actors
	if err != nil {
		return nil, fmt.Errorf("failed to list actors: %w", err)
	}

	// Sort by number of movies (descending)
	sort.Slice(actors, func(i, j int) bool {
		return len(actors[i].Filmography().Movies()) > len(actors[j].Filmography().Movies())
	})

	// Limit results
	if len(actors) > limit {
		actors = actors[:limit]
	}

	return actors, nil
}

// UpdateActor updates an existing actor
func (s *ActorService) UpdateActor(ctx context.Context, req *UpdateActorRequest) (*domain.Actor, error) {
	if req == nil {
		return nil, ErrInvalidInput
	}

	// Get existing actor
	existing, err := s.repo.GetByID(ctx, req.ID)
	if err != nil {
		if err.Error() == fmt.Sprintf("actor not found: %s", req.ID) {
			return nil, ErrActorNotFound
		}
		return nil, fmt.Errorf("failed to get actor: %w", err)
	}

	// Create updated actor (preserving filmography)
	updatedActor, err := domain.NewActor(req.ID, req.Name, req.Biography, req.BirthDate)
	if err != nil {
		return nil, fmt.Errorf("invalid actor data: %w", err)
	}

	// Copy filmography from existing actor
	for _, movie := range existing.Filmography().Movies() {
		updatedActor.Filmography().AddMovie(movie.MovieID, movie.Title, movie.Year)
	}

	// Update in repository
	if err := s.repo.Update(ctx, updatedActor); err != nil {
		return nil, fmt.Errorf("failed to update actor: %w", err)
	}

	// Update cache
	cacheKey := fmt.Sprintf("actor:%s", updatedActor.ID())
	s.cache.Set(cacheKey, updatedActor, time.Hour)

	return updatedActor, nil
}

// DeleteActor deletes an actor
func (s *ActorService) DeleteActor(ctx context.Context, id string) error {
	if id == "" {
		return ErrInvalidInput
	}

	err := s.repo.Delete(ctx, id)
	if err != nil {
		if err.Error() == fmt.Sprintf("actor not found: %s", id) {
			return ErrActorNotFound
		}
		return fmt.Errorf("failed to delete actor: %w", err)
	}

	// Remove from cache
	cacheKey := fmt.Sprintf("actor:%s", id)
	s.cache.Delete(cacheKey)

	return nil
}

// ListActors returns a paginated list of actors
func (s *ActorService) ListActors(ctx context.Context, limit, offset int) ([]*domain.Actor, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	actors, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list actors: %w", err)
	}

	return actors, nil
}
