package search

import (
	"context"
	"errors"
	"log"
)

// SearchService implements SearchService interface
type SearchService struct {
	repository *SearchRepository
}

// NewSearchService creates new search service
func NewSearchService(repository *SearchRepository) *SearchService {
	return &SearchService{
		repository: repository,
	}
}

// Search performs unified search across movies and actors
func (s *SearchService) Search(ctx context.Context, request *SearchRequest) (*SearchResponse, error) {
	if s.repository == nil {
		return nil, errors.New("search repository not initialized")
	}

	if request == nil {
		return nil, errors.New("search request cannot be nil")
	}

	if request.Query == "" {
		return nil, errors.New("search query cannot be empty")
	}

	response := &SearchResponse{
		Movies: []MovieSearchResult{},
		Actors: []ActorSearchResult{},
		Total:  0,
		Took:   0,
	}

	// Search movies
	if request.Type == "all" || request.Type == "movies" {
		movies, total, err := s.repository.SearchMovies(ctx, request.Query, request.Filters)
		if err != nil {
			log.Printf("Error searching movies: %v", err)
			return nil, err
		}
		response.Movies = movies
		response.Total += total
	}

	// Search actors
	if request.Type == "all" || request.Type == "actors" {
		actors, total, err := s.repository.SearchActors(ctx, request.Query, request.Filters)
		if err != nil {
			log.Printf("Error searching actors: %v", err)
			return nil, err
		}
		response.Actors = actors
		response.Total += total
	}

	return response, nil
}

// IndexMovie indexes a movie in search
func (s *SearchService) IndexMovie(ctx context.Context, movie *Movie) error {
	if s.repository == nil {
		return errors.New("search repository not initialized")
	}

	if movie == nil {
		return errors.New("movie cannot be nil")
	}

	if movie.ID == "" {
		return errors.New("movie ID cannot be empty")
	}

	if movie.Title == "" {
		return errors.New("movie title cannot be empty")
	}

	log.Printf("Indexing movie: %s", movie.Title)
	return s.repository.IndexMovie(ctx, movie)
}

// IndexActor indexes an actor in search
func (s *SearchService) IndexActor(ctx context.Context, actor *Actor) error {
	if s.repository == nil {
		return errors.New("search repository not initialized")
	}

	if actor == nil {
		return errors.New("actor cannot be nil")
	}

	if actor.ID == "" {
		return errors.New("actor ID cannot be empty")
	}

	if actor.Name == "" {
		return errors.New("actor name cannot be empty")
	}

	log.Printf("Indexing actor: %s", actor.Name)
	return s.repository.IndexActor(ctx, actor)
}

// UpdateMovie updates a movie in search
func (s *SearchService) UpdateMovie(ctx context.Context, movie *Movie) error {
	if s.repository == nil {
		return errors.New("search repository not initialized")
	}

	if movie == nil {
		return errors.New("movie cannot be nil")
	}

	if movie.ID == "" {
		return errors.New("movie ID cannot be empty")
	}

	log.Printf("Updating movie: %s", movie.Title)
	return s.repository.UpdateMovie(ctx, movie)
}

// UpdateActor updates an actor in search
func (s *SearchService) UpdateActor(ctx context.Context, actor *Actor) error {
	if s.repository == nil {
		return errors.New("search repository not initialized")
	}

	if actor == nil {
		return errors.New("actor cannot be nil")
	}

	if actor.ID == "" {
		return errors.New("actor ID cannot be empty")
	}

	log.Printf("Updating actor: %s", actor.Name)
	return s.repository.UpdateActor(ctx, actor)
}

// DeleteMovie deletes a movie from search
func (s *SearchService) DeleteMovie(ctx context.Context, movieID string) error {
	if s.repository == nil {
		return errors.New("search repository not initialized")
	}

	if movieID == "" {
		return errors.New("movie ID cannot be empty")
	}

	log.Printf("Deleting movie with ID: %s", movieID)
	return s.repository.DeleteMovie(ctx, movieID)
}

// DeleteActor deletes an actor from search
func (s *SearchService) DeleteActor(ctx context.Context, actorID string) error {
	if s.repository == nil {
		return errors.New("search repository not initialized")
	}

	if actorID == "" {
		return errors.New("actor ID cannot be empty")
	}

	log.Printf("Deleting actor with ID: %s", actorID)
	return s.repository.DeleteActor(ctx, actorID)
}

// GetSuggestions gets search suggestions
func (s *SearchService) GetSuggestions(ctx context.Context, query string, limit int) ([]Suggestion, error) {
	if s.repository == nil {
		return nil, errors.New("search repository not initialized")
	}

	if query == "" {
		return []Suggestion{}, nil
	}

	if limit <= 0 {
		limit = 10 // default limit
	}

	// Get movie suggestions
	movieSuggestions, err := s.repository.GetSuggestions(ctx, query, "movie")
	if err != nil {
		log.Printf("Error getting movie suggestions: %v", err)
		return nil, err
	}

	// Get actor suggestions
	actorSuggestions, err := s.repository.GetSuggestions(ctx, query, "actor")
	if err != nil {
		log.Printf("Error getting actor suggestions: %v", err)
		return nil, err
	}

	// Combine and limit suggestions
	allSuggestions := append(movieSuggestions, actorSuggestions...)

	if len(allSuggestions) > limit {
		allSuggestions = allSuggestions[:limit]
	}

	return allSuggestions, nil
}

// HealthCheck checks search service health
func (s *SearchService) HealthCheck(ctx context.Context) error {
	if s.repository == nil {
		return errors.New("search repository not initialized")
	}

	// In a real implementation, we would check Elasticsearch health
	// For now, we just verify repository is available
	log.Printf("Search service health check")
	return nil
}
