package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"cinematique/services/movie-service/internal/movie/domain"
)

// MockMovieRepository implements MovieRepository for testing
type MockMovieServiceRepository struct {
	movies map[string]*domain.Movie
	mu     sync.RWMutex
}

func NewMockMovieServiceRepository() *MockMovieServiceRepository {
	return &MockMovieServiceRepository{
		movies: make(map[string]*domain.Movie),
	}
}

func (r *MockMovieServiceRepository) Create(ctx context.Context, movie *domain.Movie) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.movies[movie.ID()]; exists {
		return errors.New("movie already exists")
	}
	r.movies[movie.ID()] = movie
	return nil
}

func (r *MockMovieServiceRepository) GetByID(ctx context.Context, id string) (*domain.Movie, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	movie, exists := r.movies[id]
	if !exists {
		return nil, errors.New("movie not found")
	}
	return movie, nil
}

func (r *MockMovieServiceRepository) Update(ctx context.Context, movie *domain.Movie) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.movies[movie.ID()]; !exists {
		return errors.New("movie not found")
	}
	r.movies[movie.ID()] = movie
	return nil
}

func (r *MockMovieServiceRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.movies[id]; !exists {
		return errors.New("movie not found")
	}
	delete(r.movies, id)
	return nil
}

func (r *MockMovieServiceRepository) List(ctx context.Context, filter *domain.MovieFilter, sortBy string, desc bool, page, pageSize int) ([]*domain.Movie, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var movies []*domain.Movie
	for _, movie := range r.movies {
		movies = append(movies, movie)
	}
	return movies, len(movies), nil
}

func (r *MockMovieServiceRepository) Search(ctx context.Context, search *domain.MovieSearch) ([]*domain.Movie, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var movies []*domain.Movie
	for _, movie := range r.movies {
		movies = append(movies, movie)
	}
	return movies, len(movies), nil
}

func (r *MockMovieServiceRepository) GetByGenre(ctx context.Context, genre string, page, pageSize int) ([]*domain.Movie, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var movies []*domain.Movie
	for _, movie := range r.movies {
		if movie.Genre() == genre {
			movies = append(movies, movie)
		}
	}
	return movies, len(movies), nil
}

func (r *MockMovieServiceRepository) GetByYear(ctx context.Context, year int, page, pageSize int) ([]*domain.Movie, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var movies []*domain.Movie
	for _, movie := range r.movies {
		if movie.ReleaseDate().Year() == year {
			movies = append(movies, movie)
		}
	}
	return movies, len(movies), nil
}

func (r *MockMovieServiceRepository) GetPopular(ctx context.Context, limit int) ([]*domain.Movie, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var movies []*domain.Movie
	for _, movie := range r.movies {
		movies = append(movies, movie)
	}
	return movies, nil
}

// MockCache implements Cache interface for testing
type MockCache struct {
	data map[string]interface{}
}

func NewMockCache() *MockCache {
	return &MockCache{
		data: make(map[string]interface{}),
	}
}

func (c *MockCache) Get(ctx context.Context, key string) (interface{}, error) {
	value, exists := c.data[key]
	if !exists {
		return nil, errors.New("cache miss")
	}
	return value, nil
}

func (c *MockCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	c.data[key] = value
	return nil
}

func (c *MockCache) Delete(ctx context.Context, key string) error {
	delete(c.data, key)
	return nil
}

func (c *MockCache) Clear(ctx context.Context) error {
	c.data = make(map[string]interface{})
	return nil
}

func TestMovieService_GetMovieByID(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	// Create a movie
	movie := createTestMovie("movie1", "Forrest Gump", "Drama", 1994)
	repo.Create(context.Background(), movie)

	// Get movie by ID
	retrieved, err := service.GetMovieByID(context.Background(), "movie1")
	if err != nil {
		t.Errorf("Expected no error getting movie, got %v", err)
	}

	if retrieved.ID() != "movie1" {
		t.Errorf("Expected movie ID 'movie1', got '%s'", retrieved.ID())
	}

	if retrieved.Title() != "Forrest Gump" {
		t.Errorf("Expected title 'Forrest Gump', got '%s'", retrieved.Title())
	}
}

func TestMovieService_GetMovieByID_NotFound(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	_, err := service.GetMovieByID(context.Background(), "nonexistent")
	if err == nil {
		t.Error("Expected error getting nonexistent movie, got nil")
	}

	if err.Error() != "movie not found" {
		t.Errorf("Expected 'movie not found', got '%s'", err.Error())
	}
}

func TestMovieService_GetMovieByID_CacheHit(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	// Create a movie
	movie := createTestMovie("movie1", "Forrest Gump", "Drama", 1994)
	repo.Create(context.Background(), movie)

	// First call - should cache
	_, err := service.GetMovieByID(context.Background(), "movie1")
	if err != nil {
		t.Errorf("Expected no error getting movie, got %v", err)
	}

	// Verify movie is cached
	cached, err := cache.Get(context.Background(), "movie:movie1")
	if err != nil {
		t.Errorf("Expected movie to be cached, got %v", err)
	}

	if cached == nil {
		t.Error("Expected cached movie, got nil")
	}
}

func TestMovieService_GetMovies(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	// Create movies
	movies := []*domain.Movie{
		createTestMovie("movie1", "Forrest Gump", "Drama", 1994),
		createTestMovie("movie2", "The Shawshank Redemption", "Drama", 1994),
		createTestMovie("movie3", "Pulp Fiction", "Crime", 1994),
	}

	for _, movie := range movies {
		repo.Create(context.Background(), movie)
	}

	filter := domain.NewMovieFilter()
	result, err := service.GetMovies(context.Background(), filter, "title", false, 1, 20)
	if err != nil {
		t.Errorf("Expected no error getting movies, got %v", err)
	}

	if len(result.Movies) != 3 {
		t.Errorf("Expected 3 movies, got %d", len(result.Movies))
	}

	if result.Total != 3 {
		t.Errorf("Expected total 3, got %d", result.Total)
	}

	if result.Page != 1 {
		t.Errorf("Expected page 1, got %d", result.Page)
	}

	if result.PageSize != 20 {
		t.Errorf("Expected page size 20, got %d", result.PageSize)
	}
}

func TestMovieService_SearchMovies(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	// Create movies
	movies := []*domain.Movie{
		createTestMovie("movie1", "Forrest Gump", "Drama", 1994),
		createTestMovie("movie2", "Forrest Gump 2", "Drama", 1995),
		createTestMovie("movie3", "The Godfather", "Crime", 1972),
	}

	for _, movie := range movies {
		repo.Create(context.Background(), movie)
	}

	search := domain.NewMovieSearch("Forrest")
	search.SetPagination(1, 10)
	err := search.Validate()
	if err != nil {
		t.Fatalf("Invalid search criteria: %v", err)
	}

	result, err := service.SearchMovies(context.Background(), search)
	if err != nil {
		t.Errorf("Expected no error searching movies, got %v", err)
	}

	if len(result.Movies) != 3 {
		t.Errorf("Expected 3 movies, got %d", len(result.Movies))
	}

	if result.Total != 3 {
		t.Errorf("Expected total 3, got %d", result.Total)
	}
}

func TestMovieService_CreateMovie(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	movie, err := service.CreateMovie(context.Background(), "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Errorf("Expected no error creating movie, got %v", err)
	}

	if movie.Title() != "Forrest Gump" {
		t.Errorf("Expected title 'Forrest Gump', got '%s'", movie.Title())
	}

	if movie.Genre() != "Drama" {
		t.Errorf("Expected genre 'Drama', got '%s'", movie.Genre())
	}

	if movie.Duration().Minutes() != 142 {
		t.Errorf("Expected duration 142, got %d", movie.Duration().Minutes())
	}

	if movie.Rating().Value() != 8.8 {
		t.Errorf("Expected rating 8.8, got %f", movie.Rating().Value())
	}
}

func TestMovieService_CreateMovie_InvalidData(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	// Тест empty title
	_, err := service.CreateMovie(context.Background(), "", "Drama", 142, 8.8, "1994-07-06")
	if err == nil {
		t.Error("Expected error for empty title, got nil")
	}

	// Тест invalid duration
	_, err = service.CreateMovie(context.Background(), "Forrest Gump", "Drama", 0, 8.8, "1994-07-06")
	if err == nil {
		t.Error("Expected error for invalid duration, got nil")
	}

	// Тест invalid rating
	_, err = service.CreateMovie(context.Background(), "Forrest Gump", "Drama", 142, 11.0, "1994-07-06")
	if err == nil {
		t.Error("Expected error for invalid rating, got nil")
	}
}

func TestMovieService_UpdateMovie(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	// Create a movie
	movie := createTestMovie("movie1", "Forrest Gump", "Drama", 1994)
	repo.Create(context.Background(), movie)

	// Update movie
	updated, err := service.UpdateMovie(context.Background(), "movie1", "Forrest Gump: The Story", "Drama", 145, 9.0)
	if err != nil {
		t.Errorf("Expected no error updating movie, got %v", err)
	}

	if updated.Title() != "Forrest Gump: The Story" {
		t.Errorf("Expected updated title 'Forrest Gump: The Story', got '%s'", updated.Title())
	}

	if updated.Duration().Minutes() != 145 {
		t.Errorf("Expected updated duration 145, got %d", updated.Duration().Minutes())
	}

	if updated.Rating().Value() != 9.0 {
		t.Errorf("Expected updated rating 9.0, got %f", updated.Rating().Value())
	}
}

func TestMovieService_UpdateMovie_NotFound(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	_, err := service.UpdateMovie(context.Background(), "nonexistent", "Forrest Gump", "Drama", 142, 8.8)
	if err == nil {
		t.Error("Expected error updating nonexistent movie, got nil")
	}
}

func TestMovieService_DeleteMovie(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	// Create a movie
	movie := createTestMovie("movie1", "Forrest Gump", "Drama", 1994)
	repo.Create(context.Background(), movie)

	err := service.DeleteMovie(context.Background(), "movie1")
	if err != nil {
		t.Errorf("Expected no error deleting movie, got %v", err)
	}

	// Verify movie is deleted
	_, err = repo.GetByID(context.Background(), "movie1")
	if err == nil {
		t.Error("Expected movie to be deleted, but it still exists")
	}
}

func TestMovieService_DeleteMovie_NotFound(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	err := service.DeleteMovie(context.Background(), "nonexistent")
	if err == nil {
		t.Error("Expected error deleting nonexistent movie, got nil")
	}
}

func TestMovieService_IncrementMovieViews(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	// Create a movie
	movie := createTestMovie("movie1", "Forrest Gump", "Drama", 1994)
	repo.Create(context.Background(), movie)

	initialViews := movie.Views()

	err := service.IncrementMovieViews(context.Background(), "movie1")
	if err != nil {
		t.Errorf("Expected no error incrementing views, got %v", err)
	}

	// Verify views incremented
	updated, err := repo.GetByID(context.Background(), "movie1")
	if err != nil {
		t.Errorf("Expected no error getting movie, got %v", err)
	}

	if updated.Views() != initialViews+1 {
		t.Errorf("Expected views %d, got %d", initialViews+1, updated.Views())
	}
}

func TestMovieService_IncrementMovieViews_NotFound(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	err := service.IncrementMovieViews(context.Background(), "nonexistent")
	if err == nil {
		t.Error("Expected error incrementing views for nonexistent movie, got nil")
	}
}

func TestMovieService_GetPopularMovies(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	// Create movies
	movies := []*domain.Movie{
		createTestMovie("movie1", "Forrest Gump", "Drama", 1994),
		createTestMovie("movie2", "The Shawshank Redemption", "Drama", 1994),
		createTestMovie("movie3", "Pulp Fiction", "Crime", 1994),
	}

	for _, movie := range movies {
		repo.Create(context.Background(), movie)
	}

	// Increment views for first movie
	movie1, _ := repo.GetByID(context.Background(), "movie1")
	movie1.IncrementViews()
	repo.Update(context.Background(), movie1)

	result, err := service.GetPopularMovies(context.Background(), 10)
	if err != nil {
		t.Errorf("Expected no error getting popular movies, got %v", err)
	}

	if len(result) != 3 {
		t.Errorf("Expected 3 movies, got %d", len(result))
	}
}

func TestMovieService_GetMoviesByGenre(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	// Create movies with different genres
	movies := []*domain.Movie{
		createTestMovie("movie1", "Forrest Gump", "Drama", 1994),
		createTestMovie("movie2", "The Shawshank Redemption", "Drama", 1994),
		createTestMovie("movie3", "Pulp Fiction", "Crime", 1994),
	}

	for _, movie := range movies {
		repo.Create(context.Background(), movie)
	}

	result, err := service.GetMoviesByGenre(context.Background(), "Drama", 1, 20)
	if err != nil {
		t.Errorf("Expected no error getting movies by genre, got %v", err)
	}

	if len(result.Movies) != 2 {
		t.Errorf("Expected 2 movies, got %d", len(result.Movies))
	}

	if result.Total != 2 {
		t.Errorf("Expected total 2, got %d", result.Total)
	}

	// Verify all results are Drama genre
	for _, movie := range result.Movies {
		if movie.Genre() != "Drama" {
			t.Errorf("Expected genre 'Drama', got '%s'", movie.Genre())
		}
	}
}

func TestMovieService_GetMoviesByYear(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	// Create movies from different years
	movies := []*domain.Movie{
		createTestMovie("movie1", "Forrest Gump", "Drama", 1994),
		createTestMovie("movie2", "The Shawshank Redemption", "Drama", 1994),
		createTestMovie("movie3", "The Godfather", "Crime", 1972),
	}

	for _, movie := range movies {
		repo.Create(context.Background(), movie)
	}

	result, err := service.GetMoviesByYear(context.Background(), 1994, 1, 20)
	if err != nil {
		t.Errorf("Expected no error getting movies by year, got %v", err)
	}

	if len(result.Movies) != 2 {
		t.Errorf("Expected 2 movies, got %d", len(result.Movies))
	}

	if result.Total != 2 {
		t.Errorf("Expected total 2, got %d", result.Total)
	}

	// Verify all results are from 1994
	for _, movie := range result.Movies {
		if movie.ReleaseDate().Year() != 1994 {
			t.Errorf("Expected year 1994, got %d", movie.ReleaseDate().Year())
		}
	}
}

// Helper function to create test movies
func createTestMovie(id, title, genre string, year int) *domain.Movie {
	movie, err := domain.NewMovie(id, title, genre, 120, 8.0, time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02"))
	if err != nil {
		panic(err)
	}
	return movie
}
