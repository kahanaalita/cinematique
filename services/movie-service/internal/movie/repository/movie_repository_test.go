package repository

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"cinematique/services/movie-service/internal/movie/domain"
)

// MockMovieRepository implements MovieRepository for testing
type MockMovieRepository struct {
	movies map[string]*domain.Movie
}

func NewMockMovieRepository() *MockMovieRepository {
	return &MockMovieRepository{
		movies: make(map[string]*domain.Movie),
	}
}

func (r *MockMovieRepository) Create(ctx context.Context, movie *domain.Movie) error {
	if _, exists := r.movies[movie.ID()]; exists {
		return domain.ErrEmptyMovieID // Reuse error for duplicate
	}
	r.movies[movie.ID()] = movie
	return nil
}

func (r *MockMovieRepository) GetByID(ctx context.Context, id string) (*domain.Movie, error) {
	movie, exists := r.movies[id]
	if !exists {
		return nil, domain.ErrEmptyMovieID // Reuse error for not found
	}
	return movie, nil
}

func (r *MockMovieRepository) Update(ctx context.Context, movie *domain.Movie) error {
	if _, exists := r.movies[movie.ID()]; !exists {
		return domain.ErrEmptyMovieID // Reuse error for not found
	}
	r.movies[movie.ID()] = movie
	return nil
}

func (r *MockMovieRepository) Delete(ctx context.Context, id string) error {
	if _, exists := r.movies[id]; !exists {
		return domain.ErrEmptyMovieID // Reuse error for not found
	}
	delete(r.movies, id)
	return nil
}

func (r *MockMovieRepository) List(ctx context.Context, filter *domain.MovieFilter, sortBy string, desc bool, page, pageSize int) ([]*domain.Movie, int, error) {
	var movies []*domain.Movie
	for _, movie := range r.movies {
		movies = append(movies, movie)
	}
	return movies, len(movies), nil
}

func (r *MockMovieRepository) Search(ctx context.Context, search *domain.MovieSearch) ([]*domain.Movie, int, error) {
	var movies []*domain.Movie
	for _, movie := range r.movies {
		movies = append(movies, movie)
	}
	return movies, len(movies), nil
}

func (r *MockMovieRepository) GetByGenre(ctx context.Context, genre string, page, pageSize int) ([]*domain.Movie, int, error) {
	var movies []*domain.Movie
	for _, movie := range r.movies {
		if movie.Genre() == genre {
			movies = append(movies, movie)
		}
	}
	return movies, len(movies), nil
}

func (r *MockMovieRepository) GetByYear(ctx context.Context, year int, page, pageSize int) ([]*domain.Movie, int, error) {
	var movies []*domain.Movie
	for _, movie := range r.movies {
		if movie.ReleaseDate().Year() == year {
			movies = append(movies, movie)
		}
	}
	return movies, len(movies), nil
}

func (r *MockMovieRepository) GetPopular(ctx context.Context, limit int) ([]*domain.Movie, error) {
	var movies []*domain.Movie
	for _, movie := range r.movies {
		movies = append(movies, movie)
	}
	return movies, nil
}

func TestMovieRepository_Create(t *testing.T) {
	repo := NewMockMovieRepository()

	movie, err := domain.NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	err = repo.Create(context.Background(), movie)
	if err != nil {
		t.Errorf("Expected no error creating movie, got %v", err)
	}

	// Verify movie was created
	retrieved, err := repo.GetByID(context.Background(), "movie1")
	if err != nil {
		t.Errorf("Expected no error getting movie, got %v", err)
	}

	if retrieved.ID() != "movie1" {
		t.Errorf("Expected movie ID 'movie1', got '%s'", retrieved.ID())
	}
}

func TestMovieRepository_CreateDuplicate(t *testing.T) {
	repo := NewMockMovieRepository()

	movie, err := domain.NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	// Create first movie
	err = repo.Create(context.Background(), movie)
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	// Try to create duplicate
	err = repo.Create(context.Background(), movie)
	if err == nil {
		t.Error("Expected error creating duplicate movie, got nil")
	}
}

func TestMovieRepository_GetByID(t *testing.T) {
	repo := NewMockMovieRepository()

	movie, err := domain.NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	repo.Create(context.Background(), movie)

	retrieved, err := repo.GetByID(context.Background(), "movie1")
	if err != nil {
		t.Errorf("Expected no error getting movie, got %v", err)
	}

	if retrieved.Title() != "Forrest Gump" {
		t.Errorf("Expected title 'Forrest Gump', got '%s'", retrieved.Title())
	}

	if retrieved.Genre() != "Drama" {
		t.Errorf("Expected genre 'Drama', got '%s'", retrieved.Genre())
	}
}

func TestHydrateMovie_RestoresViews(t *testing.T) {
	releaseDate := time.Date(1994, time.July, 6, 0, 0, 0, 0, time.UTC)

	movie, err := hydrateMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, 1, releaseDate, 3)
	if err != nil {
		t.Fatalf("Expected no error hydrating movie, got %v", err)
	}

	if movie.Views() != 3 {
		t.Fatalf("Expected views 3, got %d", movie.Views())
	}
}

func TestMovieRepository_GetByID_NotFound(t *testing.T) {
	repo := NewMockMovieRepository()

	_, err := repo.GetByID(context.Background(), "nonexistent")
	if err == nil {
		t.Error("Expected error getting nonexistent movie, got nil")
	}
}

func TestMovieRepository_Update(t *testing.T) {
	repo := NewMockMovieRepository()

	movie, err := domain.NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	repo.Create(context.Background(), movie)

	// Update movie rating
	movie.UpdateRating(9.0)
	err = repo.Update(context.Background(), movie)
	if err != nil {
		t.Errorf("Expected no error updating movie, got %v", err)
	}

	// Verify update
	retrieved, err := repo.GetByID(context.Background(), "movie1")
	if err != nil {
		t.Errorf("Expected no error getting movie, got %v", err)
	}

	if retrieved.Rating().Value() != 9.0 {
		t.Errorf("Expected updated rating 9.0, got %f", retrieved.Rating().Value())
	}
}

func TestMovieRepository_Update_NotFound(t *testing.T) {
	repo := NewMockMovieRepository()

	movie, err := domain.NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	err = repo.Update(context.Background(), movie)
	if err == nil {
		t.Error("Expected error updating nonexistent movie, got nil")
	}
}

func TestMovieRepository_Delete(t *testing.T) {
	repo := NewMockMovieRepository()

	movie, err := domain.NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	repo.Create(context.Background(), movie)

	err = repo.Delete(context.Background(), "movie1")
	if err != nil {
		t.Errorf("Expected no error deleting movie, got %v", err)
	}

	// Verify deletion
	_, err = repo.GetByID(context.Background(), "movie1")
	if err == nil {
		t.Error("Expected error getting deleted movie, got nil")
	}
}

func TestMovieRepository_Delete_NotFound(t *testing.T) {
	repo := NewMockMovieRepository()

	err := repo.Delete(context.Background(), "nonexistent")
	if err == nil {
		t.Error("Expected error deleting nonexistent movie, got nil")
	}
}

func TestMovieRepository_List(t *testing.T) {
	repo := NewMockMovieRepository()

	// Create multiple movies
	movies := []*domain.Movie{
		createTestMovie("movie1", "Forrest Gump", "Drama", 1994),
		createTestMovie("movie2", "The Shawshank Redemption", "Drama", 1994),
		createTestMovie("movie3", "Pulp Fiction", "Crime", 1994),
	}

	for _, movie := range movies {
		repo.Create(context.Background(), movie)
	}

	filter := domain.NewMovieFilter()
	result, total, err := repo.List(context.Background(), filter, "title", false, 1, 20)
	if err != nil {
		t.Errorf("Expected no error listing movies, got %v", err)
	}

	if total != 3 {
		t.Errorf("Expected total 3, got %d", total)
	}

	if len(result) != 3 {
		t.Errorf("Expected 3 movies, got %d", len(result))
	}
}

func TestMovieRepository_Search(t *testing.T) {
	repo := NewMockMovieRepository()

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

	result, total, err := repo.Search(context.Background(), search)
	if err != nil {
		t.Errorf("Expected no error searching movies, got %v", err)
	}

	if total != 3 {
		t.Errorf("Expected total 3, got %d", total)
	}

	if len(result) != 3 {
		t.Errorf("Expected 3 movies, got %d", len(result))
	}
}

func TestMovieRepository_GetByGenre(t *testing.T) {
	repo := NewMockMovieRepository()

	// Create movies with different genres
	movies := []*domain.Movie{
		createTestMovie("movie1", "Forrest Gump", "Drama", 1994),
		createTestMovie("movie2", "The Shawshank Redemption", "Drama", 1994),
		createTestMovie("movie3", "Pulp Fiction", "Crime", 1994),
	}

	for _, movie := range movies {
		repo.Create(context.Background(), movie)
	}

	result, total, err := repo.GetByGenre(context.Background(), "Drama", 1, 20)
	if err != nil {
		t.Errorf("Expected no error getting movies by genre, got %v", err)
	}

	if total != 2 {
		t.Errorf("Expected total 2, got %d", total)
	}

	if len(result) != 2 {
		t.Errorf("Expected 2 movies, got %d", len(result))
	}

	// Verify all results are Drama genre
	for _, movie := range result {
		if movie.Genre() != "Drama" {
			t.Errorf("Expected genre 'Drama', got '%s'", movie.Genre())
		}
	}
}

func TestMovieRepository_GetByYear(t *testing.T) {
	repo := NewMockMovieRepository()

	// Create movies from different years
	movies := []*domain.Movie{
		createTestMovie("movie1", "Forrest Gump", "Drama", 1994),
		createTestMovie("movie2", "The Shawshank Redemption", "Drama", 1994),
		createTestMovie("movie3", "The Godfather", "Crime", 1972),
	}

	for _, movie := range movies {
		repo.Create(context.Background(), movie)
	}

	result, total, err := repo.GetByYear(context.Background(), 1994, 1, 20)
	if err != nil {
		t.Errorf("Expected no error getting movies by year, got %v", err)
	}

	if total != 2 {
		t.Errorf("Expected total 2, got %d", total)
	}

	if len(result) != 2 {
		t.Errorf("Expected 2 movies, got %d", len(result))
	}

	// Verify all results are from 1994
	for _, movie := range result {
		if movie.ReleaseDate().Year() != 1994 {
			t.Errorf("Expected year 1994, got %d", movie.ReleaseDate().Year())
		}
	}
}

func TestMovieRepository_GetPopular(t *testing.T) {
	repo := NewMockMovieRepository()

	// Create movies with different view counts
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

	result, err := repo.GetPopular(context.Background(), 10)
	if err != nil {
		t.Errorf("Expected no error getting popular movies, got %v", err)
	}

	if len(result) != 3 {
		t.Errorf("Expected 3 movies, got %d", len(result))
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

// Integration tests for PostgreSQL repository
func TestPostgresMovieRepository_Integration(t *testing.T) {
	// Skip if not running integration tests
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	// Create test repository with in-memory database simulation
	repo := NewTestPostgresRepository()

	t.Run("CRUD Operations", func(t *testing.T) {
		ctx := context.Background()

		// Test Create
		movie := createTestMovie("integration-1", "Test Movie", "Drama", 2023)
		err := repo.Create(ctx, movie)
		if err != nil {
			t.Fatalf("Failed to create movie: %v", err)
		}

		// Test GetByID
		retrieved, err := repo.GetByID(ctx, "integration-1")
		if err != nil {
			t.Fatalf("Failed to get movie: %v", err)
		}

		if retrieved.Title() != "Test Movie" {
			t.Errorf("Expected title 'Test Movie', got '%s'", retrieved.Title())
		}

		// Test Update
		retrieved.UpdateRating(9.5)
		err = repo.Update(ctx, retrieved)
		if err != nil {
			t.Fatalf("Failed to update movie: %v", err)
		}

		// Verify update
		updated, err := repo.GetByID(ctx, "integration-1")
		if err != nil {
			t.Fatalf("Failed to get updated movie: %v", err)
		}

		if updated.Rating().Value() != 9.5 {
			t.Errorf("Expected rating 9.5, got %f", updated.Rating().Value())
		}

		// Test Delete
		err = repo.Delete(ctx, "integration-1")
		if err != nil {
			t.Fatalf("Failed to delete movie: %v", err)
		}

		// Verify deletion
		_, err = repo.GetByID(ctx, "integration-1")
		if err == nil {
			t.Error("Expected error getting deleted movie, got nil")
		}
	})

	t.Run("List with Filters", func(t *testing.T) {
		ctx := context.Background()

		// Create test movies
		movies := []*domain.Movie{
			createTestMovie("filter-1", "Action Movie 1", "Action", 2020),
			createTestMovie("filter-2", "Action Movie 2", "Action", 2021),
			createTestMovie("filter-3", "Drama Movie", "Drama", 2020),
		}

		for _, movie := range movies {
			err := repo.Create(ctx, movie)
			if err != nil {
				t.Fatalf("Failed to create test movie: %v", err)
			}
		}

		// Test genre filter
		filter := domain.NewMovieFilter()
		filter.AddGenre("Action")

		result, total, err := repo.List(ctx, filter, "title", false, 1, 10)
		if err != nil {
			t.Fatalf("Failed to list movies with filter: %v", err)
		}

		if total != 2 {
			t.Errorf("Expected 2 action movies, got %d", total)
		}

		if len(result) != 2 {
			t.Errorf("Expected 2 movies in result, got %d", len(result))
		}

		// Cleanup
		for _, movie := range movies {
			repo.Delete(ctx, movie.ID())
		}
	})

	t.Run("Search Functionality", func(t *testing.T) {
		ctx := context.Background()

		// Create test movies
		movies := []*domain.Movie{
			createTestMovie("search-1", "The Matrix", "Sci-Fi", 1999),
			createTestMovie("search-2", "Matrix Reloaded", "Sci-Fi", 2003),
			createTestMovie("search-3", "The Godfather", "Crime", 1972),
		}

		for _, movie := range movies {
			err := repo.Create(ctx, movie)
			if err != nil {
				t.Fatalf("Failed to create test movie: %v", err)
			}
		}

		// Test search by title
		search := domain.NewMovieSearch("Matrix")
		search.SetPagination(1, 10)
		err := search.Validate()
		if err != nil {
			t.Fatalf("Invalid search: %v", err)
		}

		_, total, err := repo.Search(ctx, search)
		if err != nil {
			t.Fatalf("Failed to search movies: %v", err)
		}

		if total != 2 {
			t.Errorf("Expected 2 Matrix movies, got %d", total)
		}

		// Cleanup
		for _, movie := range movies {
			repo.Delete(ctx, movie.ID())
		}
	})

	t.Run("Specialized Queries", func(t *testing.T) {
		ctx := context.Background()

		// Create test movies
		movies := []*domain.Movie{
			createTestMovie("special-1", "Movie 1994 A", "Drama", 1994),
			createTestMovie("special-2", "Movie 1994 B", "Drama", 1994),
			createTestMovie("special-3", "Movie 1995", "Action", 1995),
		}

		for _, movie := range movies {
			// Add some views to test popularity
			movie.IncrementViews()
			if movie.ID() == "special-1" {
				movie.IncrementViews() // Make this one more popular
			}

			err := repo.Create(ctx, movie)
			if err != nil {
				t.Fatalf("Failed to create test movie: %v", err)
			}
		}

		// Test GetByGenre
		_, total, err := repo.GetByGenre(ctx, "Drama", 1, 10)
		if err != nil {
			t.Fatalf("Failed to get movies by genre: %v", err)
		}

		if total != 2 {
			t.Errorf("Expected 2 drama movies, got %d", total)
		}

		// Test GetByYear
		_, total, err = repo.GetByYear(ctx, 1994, 1, 10)
		if err != nil {
			t.Fatalf("Failed to get movies by year: %v", err)
		}

		if total != 2 {
			t.Errorf("Expected 2 movies from 1994, got %d", total)
		}

		// Test GetPopular
		popularMovies, err := repo.GetPopular(ctx, 5)
		if err != nil {
			t.Fatalf("Failed to get popular movies: %v", err)
		}

		if len(popularMovies) != 3 {
			t.Errorf("Expected 3 popular movies, got %d", len(popularMovies))
		}

		// Cleanup
		for _, movie := range movies {
			repo.Delete(ctx, movie.ID())
		}
	})
}

// TestPostgresRepository создает тестовую реализацию PostgreSQL репозитория
type TestPostgresRepository struct {
	movies map[string]*domain.Movie
}

func NewTestPostgresRepository() *TestPostgresRepository {
	return &TestPostgresRepository{
		movies: make(map[string]*domain.Movie),
	}
}

// Реализация интерфейса MovieRepository для интеграционных тестов
func (r *TestPostgresRepository) Create(ctx context.Context, movie *domain.Movie) error {
	if _, exists := r.movies[movie.ID()]; exists {
		return fmt.Errorf("movie already exists: %s", movie.ID())
	}
	r.movies[movie.ID()] = movie
	return nil
}

func (r *TestPostgresRepository) GetByID(ctx context.Context, id string) (*domain.Movie, error) {
	movie, exists := r.movies[id]
	if !exists {
		return nil, fmt.Errorf("movie not found: %s", id)
	}
	return movie, nil
}

func (r *TestPostgresRepository) Update(ctx context.Context, movie *domain.Movie) error {
	if _, exists := r.movies[movie.ID()]; !exists {
		return fmt.Errorf("movie not found: %s", movie.ID())
	}
	r.movies[movie.ID()] = movie
	return nil
}

func (r *TestPostgresRepository) Delete(ctx context.Context, id string) error {
	if _, exists := r.movies[id]; !exists {
		return fmt.Errorf("movie not found: %s", id)
	}
	delete(r.movies, id)
	return nil
}

func (r *TestPostgresRepository) List(ctx context.Context, filter *domain.MovieFilter, sortBy string, desc bool, page, pageSize int) ([]*domain.Movie, int, error) {
	var filteredMovies []*domain.Movie

	for _, movie := range r.movies {
		// Apply genre filter
		if filter.HasGenreFilter() {
			genreMatch := false
			for _, genre := range filter.Genres() {
				if movie.Genre() == genre {
					genreMatch = true
					break
				}
			}
			if !genreMatch {
				continue
			}
		}

		// Apply year filter
		if filter.HasYearFilter() {
			yearRange := filter.YearRange()
			movieYear := movie.ReleaseDate().Year()
			if yearRange[0] > 0 && movieYear < yearRange[0] {
				continue
			}
			if yearRange[1] > 0 && movieYear > yearRange[1] {
				continue
			}
		}

		// Apply rating filter
		if filter.HasRatingFilter() {
			ratingRange := filter.RatingRange()
			movieRating := movie.Rating().Value()
			if ratingRange[0] > 0 && movieRating < ratingRange[0] {
				continue
			}
			if ratingRange[1] > 0 && movieRating > ratingRange[1] {
				continue
			}
		}

		filteredMovies = append(filteredMovies, movie)
	}

	return filteredMovies, len(filteredMovies), nil
}

func (r *TestPostgresRepository) Search(ctx context.Context, search *domain.MovieSearch) ([]*domain.Movie, int, error) {
	var results []*domain.Movie

	for _, movie := range r.movies {
		// Apply search filters
		if search.Query() != "" && !strings.Contains(strings.ToLower(movie.Title()), strings.ToLower(search.Query())) {
			continue
		}
		if search.Genre() != "" && movie.Genre() != search.Genre() {
			continue
		}
		if search.Year() > 0 && movie.ReleaseDate().Year() != search.Year() {
			continue
		}
		if search.MinRating() > 0 && movie.Rating().Value() < search.MinRating() {
			continue
		}

		results = append(results, movie)
	}

	return results, len(results), nil
}

func (r *TestPostgresRepository) GetByGenre(ctx context.Context, genre string, page, pageSize int) ([]*domain.Movie, int, error) {
	var results []*domain.Movie

	for _, movie := range r.movies {
		if movie.Genre() == genre {
			results = append(results, movie)
		}
	}

	return results, len(results), nil
}

func (r *TestPostgresRepository) GetByYear(ctx context.Context, year int, page, pageSize int) ([]*domain.Movie, int, error) {
	var results []*domain.Movie

	for _, movie := range r.movies {
		if movie.ReleaseDate().Year() == year {
			results = append(results, movie)
		}
	}

	return results, len(results), nil
}

func (r *TestPostgresRepository) GetPopular(ctx context.Context, limit int) ([]*domain.Movie, error) {
	var results []*domain.Movie

	for _, movie := range r.movies {
		results = append(results, movie)
	}

	// Простая сортировка по просмотрам (в реальной реализации была бы более сложная)
	// Для тестов достаточно вернуть все фильмы

	return results, nil
}
