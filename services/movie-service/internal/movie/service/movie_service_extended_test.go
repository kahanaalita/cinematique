package service

import (
	"context"
	"testing"

	"cinematique/services/movie-service/internal/movie/domain"
)

// TestMovieService_AddActorToMovie tests adding an actor to a movie
func TestMovieService_AddActorToMovie(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	// Create a test movie
	movie, _ := domain.NewMovie("movie1", "Test Movie", "Action", 120, 8.0, "2024-01-01")
	repo.Create(ctx, movie)

	// Test adding an actor
	err := service.AddActorToMovie(ctx, "movie1", "actor1", "John Doe", "Hero")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify actor was added
	updatedMovie, _ := repo.GetByID(ctx, "movie1")
	if len(updatedMovie.Actors()) != 1 {
		t.Errorf("Expected 1 actor, got %d", len(updatedMovie.Actors()))
	}
}

// TestMovieService_AddActorToMovie_InvalidData tests validation
func TestMovieService_AddActorToMovie_InvalidData(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	tests := []struct {
		name      string
		movieID   string
		actorID   string
		actorName string
		role      string
	}{
		{"empty movie ID", "", "actor1", "John Doe", "Hero"},
		{"empty actor ID", "movie1", "", "John Doe", "Hero"},
		{"empty actor name", "movie1", "actor1", "", "Hero"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.AddActorToMovie(ctx, tt.movieID, tt.actorID, tt.actorName, tt.role)
			if err != ErrInvalidMovieData {
				t.Errorf("Expected ErrInvalidMovieData, got %v", err)
			}
		})
	}
}

// TestMovieService_AddActorToMovie_MovieNotFound tests movie not found scenario
func TestMovieService_AddActorToMovie_MovieNotFound(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	err := service.AddActorToMovie(ctx, "nonexistent", "actor1", "John Doe", "Hero")
	if err == nil {
		t.Error("Expected error for nonexistent movie")
	}
}

// TestMovieService_RemoveActorFromMovie tests removing an actor from a movie
func TestMovieService_RemoveActorFromMovie(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	// Create a test movie with an actor
	movie, _ := domain.NewMovie("movie1", "Test Movie", "Action", 120, 8.0, "2024-01-01")
	movie.AddActor("actor1", "John Doe")
	repo.Create(ctx, movie)

	// Verify actor was added
	if len(movie.Actors()) != 1 {
		t.Errorf("Expected 1 actor before removal, got %d", len(movie.Actors()))
	}

	// Test removing the actor
	err := service.RemoveActorFromMovie(ctx, "movie1", "actor1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify actor was removed from the movie object
	updatedMovie, _ := repo.GetByID(ctx, "movie1")
	if len(updatedMovie.Actors()) != 0 {
		t.Errorf("Expected 0 actors, got %d", len(updatedMovie.Actors()))
	}
}

// TestMovieService_RemoveActorFromMovie_InvalidData tests validation
func TestMovieService_RemoveActorFromMovie_InvalidData(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	tests := []struct {
		name    string
		movieID string
		actorID string
	}{
		{"empty movie ID", "", "actor1"},
		{"empty actor ID", "movie1", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.RemoveActorFromMovie(ctx, tt.movieID, tt.actorID)
			if err != ErrInvalidMovieData {
				t.Errorf("Expected ErrInvalidMovieData, got %v", err)
			}
		})
	}
}

// TestMovieService_RemoveActorFromMovie_MovieNotFound tests movie not found scenario
func TestMovieService_RemoveActorFromMovie_MovieNotFound(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	err := service.RemoveActorFromMovie(ctx, "nonexistent", "actor1")
	if err == nil {
		t.Error("Expected error for nonexistent movie")
	}
}

// TestMovieService_GetMovieStats tests getting movie statistics
func TestMovieService_GetMovieStats(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	// Create some test movies
	movie1, _ := domain.NewMovie("movie1", "Movie 1", "Action", 120, 8.0, "2024-01-01")
	movie2, _ := domain.NewMovie("movie2", "Movie 2", "Drama", 110, 7.5, "2024-02-01")
	repo.Create(ctx, movie1)
	repo.Create(ctx, movie2)

	stats, err := service.GetMovieStats(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if stats == nil {
		t.Error("Expected stats to be returned")
	}
}

// TestMovieService_ValidateMovieData tests movie data validation
func TestMovieService_ValidateMovieData(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	tests := []struct {
		name        string
		title       string
		genre       string
		duration    int
		rating      float64
		releaseDate string
		expectError bool
	}{
		{"valid data", "Test Movie", "Action", 120, 8.0, "2024-01-01", false},
		{"empty title", "", "Action", 120, 8.0, "2024-01-01", true},
		{"empty genre", "Test Movie", "", 120, 8.0, "2024-01-01", true},
		{"invalid duration", "Test Movie", "Action", 0, 8.0, "2024-01-01", true},
		{"negative duration", "Test Movie", "Action", -10, 8.0, "2024-01-01", true},
		{"invalid rating low", "Test Movie", "Action", 120, -1.0, "2024-01-01", true},
		{"invalid rating high", "Test Movie", "Action", 120, 11.0, "2024-01-01", true},
		{"empty release date", "Test Movie", "Action", 120, 8.0, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateMovieData(tt.title, tt.genre, tt.duration, tt.rating, tt.releaseDate)
			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Expected no error but got %v", err)
			}
		})
	}
}

// TestMovieService_GetMovies_EdgeCases tests edge cases for GetMovies
func TestMovieService_GetMovies_EdgeCases(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	tests := []struct {
		name     string
		page     int
		pageSize int
		wantErr  bool
	}{
		{"zero page", 0, 10, true},
		{"negative page", -1, 10, true},
		{"zero page size", 1, 0, true},
		{"negative page size", 1, -1, true},
		{"page size too large", 1, 101, true},
		{"valid parameters", 1, 10, false},
		{"max page size", 1, 100, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.GetMovies(ctx, nil, "title", false, tt.page, tt.pageSize)
			if tt.wantErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Expected no error but got %v", err)
			}
		})
	}
}

// TestMovieService_GetPopularMovies_EdgeCases tests edge cases for GetPopularMovies
func TestMovieService_GetPopularMovies_EdgeCases(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	tests := []struct {
		name    string
		limit   int
		wantErr bool
	}{
		{"zero limit", 0, true},
		{"negative limit", -1, true},
		{"limit too large", 101, true},
		{"valid limit", 10, false},
		{"max limit", 100, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.GetPopularMovies(ctx, tt.limit)
			if tt.wantErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Expected no error but got %v", err)
			}
		})
	}
}

// TestMovieService_GetMoviesByGenre_EdgeCases tests edge cases for GetMoviesByGenre
func TestMovieService_GetMoviesByGenre_EdgeCases(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	tests := []struct {
		name     string
		genre    string
		page     int
		pageSize int
		wantErr  bool
	}{
		{"empty genre", "", 1, 10, true},
		{"zero page", "Action", 0, 10, true},
		{"zero page size", "Action", 1, 0, true},
		{"page size too large", "Action", 1, 101, true},
		{"valid parameters", "Action", 1, 10, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.GetMoviesByGenre(ctx, tt.genre, tt.page, tt.pageSize)
			if tt.wantErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Expected no error but got %v", err)
			}
		})
	}
}

// TestMovieService_GetMoviesByYear_EdgeCases tests edge cases for GetMoviesByYear
func TestMovieService_GetMoviesByYear_EdgeCases(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	tests := []struct {
		name     string
		year     int
		page     int
		pageSize int
		wantErr  bool
	}{
		{"zero year", 0, 1, 10, true},
		{"negative year", -1, 1, 10, true},
		{"zero page", 2024, 0, 10, true},
		{"zero page size", 2024, 1, 0, true},
		{"page size too large", 2024, 1, 101, true},
		{"valid parameters", 2024, 1, 10, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.GetMoviesByYear(ctx, tt.year, tt.page, tt.pageSize)
			if tt.wantErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Expected no error but got %v", err)
			}
		})
	}
}

// TestMovieService_CreateMovie_EdgeCases tests edge cases for CreateMovie
func TestMovieService_CreateMovie_EdgeCases(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	tests := []struct {
		name        string
		title       string
		genre       string
		duration    int
		rating      float64
		releaseDate string
		wantErr     bool
	}{
		{"boundary rating 0", "Movie", "Action", 120, 0.0, "2024-01-01", false},
		{"boundary rating 10", "Movie", "Action", 120, 10.0, "2024-01-01", false},
		{"minimum duration", "Movie", "Action", 1, 8.0, "2024-01-01", false},
		{"very long title", "Very Long Movie Title That Goes On And On And On", "Action", 120, 8.0, "2024-01-01", false},
		{"special characters in title", "Movie: The Return (2024)", "Action", 120, 8.0, "2024-01-01", false},
		{"numeric genre", "Movie", "Sci-Fi", 120, 8.0, "2024-01-01", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.CreateMovie(ctx, tt.title, tt.genre, tt.duration, tt.rating, tt.releaseDate)
			if tt.wantErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Expected no error but got %v", err)
			}
		})
	}
}

// TestMovieService_CacheInvalidation tests cache invalidation scenarios
func TestMovieService_CacheInvalidation(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	// Create a movie
	movie, _ := service.CreateMovie(ctx, "Test Movie", "Action", 120, 8.0, "2024-01-01")

	// Update the movie (should invalidate cache)
	_, err := service.UpdateMovie(ctx, movie.ID(), "Updated Movie", "Drama", 130, 8.5)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Delete the movie (should invalidate cache)
	err = service.DeleteMovie(ctx, movie.ID())
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

// TestMovieService_ConcurrentOperations tests concurrent operations
func TestMovieService_ConcurrentOperations(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	// Create a movie
	movie, _ := service.CreateMovie(ctx, "Test Movie", "Action", 120, 8.0, "2024-01-01")

	// Simulate concurrent view increments
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			service.IncrementMovieViews(ctx, movie.ID())
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify the movie still exists
	_, err := service.GetMovieByID(ctx, movie.ID())
	if err != nil {
		t.Errorf("Expected movie to exist after concurrent operations, got %v", err)
	}
}

// TestMovieService_SearchMovies_EdgeCases tests edge cases for SearchMovies
func TestMovieService_SearchMovies_EdgeCases(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	// Test with empty search query
	search := domain.NewMovieSearch("")
	_, err := service.SearchMovies(ctx, search)
	if err == nil {
		t.Error("Expected error for empty search query")
	}

	// Test with valid search
	validSearch := domain.NewMovieSearch("test movie")
	validSearch.SetPagination(1, 10)
	_, err = service.SearchMovies(ctx, validSearch)
	if err != nil {
		t.Errorf("Expected no error for valid search, got %v", err)
	}
}

// TestMovieService_UpdateMovie_EdgeCases tests edge cases for UpdateMovie
func TestMovieService_UpdateMovie_EdgeCases(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	// Create a movie first
	movie, _ := service.CreateMovie(ctx, "Original Movie", "Action", 120, 8.0, "2024-01-01")

	tests := []struct {
		name     string
		id       string
		title    string
		genre    string
		duration int
		rating   float64
		wantErr  bool
	}{
		{"boundary rating 0", movie.ID(), "Updated", "Drama", 130, 0.0, false},
		{"boundary rating 10", movie.ID(), "Updated", "Drama", 130, 10.0, false},
		{"minimum duration", movie.ID(), "Updated", "Drama", 1, 8.0, false},
		{"rating too high", movie.ID(), "Updated", "Drama", 130, 10.1, true},
		{"rating too low", movie.ID(), "Updated", "Drama", 130, -0.1, true},
		{"zero duration", movie.ID(), "Updated", "Drama", 0, 8.0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.UpdateMovie(ctx, tt.id, tt.title, tt.genre, tt.duration, tt.rating)
			if tt.wantErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Expected no error but got %v", err)
			}
		})
	}
}

// TestMovieService_IncrementMovieViews_EdgeCases tests edge cases for IncrementMovieViews
func TestMovieService_IncrementMovieViews_EdgeCases(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	// Test with empty ID
	err := service.IncrementMovieViews(ctx, "")
	if err != ErrInvalidMovieData {
		t.Errorf("Expected ErrInvalidMovieData, got %v", err)
	}

	// Create a movie and test multiple increments
	movie, _ := service.CreateMovie(ctx, "Test Movie", "Action", 120, 8.0, "2024-01-01")

	// Increment views multiple times
	for i := 0; i < 5; i++ {
		err := service.IncrementMovieViews(ctx, movie.ID())
		if err != nil {
			t.Errorf("Expected no error on increment %d, got %v", i+1, err)
		}
	}
}

// TestMovieService_CacheOperations tests cache-specific operations
func TestMovieService_CacheOperations(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	// Create a movie
	movie, _ := service.CreateMovie(ctx, "Cached Movie", "Action", 120, 8.0, "2024-01-01")

	// Test cache hit scenario
	_, err := service.GetMovieByID(ctx, movie.ID())
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test popular movies caching
	_, err = service.GetPopularMovies(ctx, 10)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test genre-based caching
	_, err = service.GetMoviesByGenre(ctx, "Action", 1, 10)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test year-based caching
	_, err = service.GetMoviesByYear(ctx, 2024, 1, 10)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

// TestMovieService_ErrorHandling tests error handling scenarios
func TestMovieService_ErrorHandling(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	// Test GetMovieByID with empty ID
	_, err := service.GetMovieByID(ctx, "")
	if err != ErrInvalidMovieData {
		t.Errorf("Expected ErrInvalidMovieData, got %v", err)
	}

	// Test DeleteMovie with empty ID
	err = service.DeleteMovie(ctx, "")
	if err != ErrInvalidMovieData {
		t.Errorf("Expected ErrInvalidMovieData, got %v", err)
	}

	// Test CreateMovie with invalid data combinations
	invalidTests := []struct {
		name        string
		title       string
		genre       string
		duration    int
		rating      float64
		releaseDate string
	}{
		{"all empty", "", "", 0, -1, ""},
		{"partial invalid", "Movie", "", 120, 8.0, "2024-01-01"},
		{"rating out of bounds", "Movie", "Action", 120, 15.0, "2024-01-01"},
	}

	for _, tt := range invalidTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.CreateMovie(ctx, tt.title, tt.genre, tt.duration, tt.rating, tt.releaseDate)
			if err == nil {
				t.Error("Expected error for invalid data")
			}
		})
	}
}

// TestMovieService_BusinessLogic tests business logic scenarios
func TestMovieService_BusinessLogic(t *testing.T) {
	repo := NewMockMovieServiceRepository()
	cache := NewMockCache()
	service := NewMovieService(repo, cache)

	ctx := context.Background()

	// Create multiple movies for testing
	movies := []struct {
		title    string
		genre    string
		duration int
		rating   float64
	}{
		{"Action Movie 1", "Action", 120, 8.5},
		{"Action Movie 2", "Action", 110, 7.8},
		{"Drama Movie 1", "Drama", 130, 9.0},
		{"Comedy Movie 1", "Comedy", 95, 7.2},
	}

	createdMovies := make([]*domain.Movie, len(movies))
	for i, m := range movies {
		movie, err := service.CreateMovie(ctx, m.title, m.genre, m.duration, m.rating, "2024-01-01")
		if err != nil {
			t.Errorf("Failed to create movie %d: %v", i, err)
		}
		createdMovies[i] = movie
	}

	// Test getting movies by genre
	actionMovies, err := service.GetMoviesByGenre(ctx, "Action", 1, 10)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if actionMovies.Total < 2 {
		t.Errorf("Expected at least 2 action movies, got %d", actionMovies.Total)
	}

	// Test getting popular movies
	popularMovies, err := service.GetPopularMovies(ctx, 5)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(popularMovies) == 0 {
		t.Error("Expected some popular movies")
	}

	// Test movie stats
	stats, err := service.GetMovieStats(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if stats == nil {
		t.Error("Expected stats to be returned")
	}
}
