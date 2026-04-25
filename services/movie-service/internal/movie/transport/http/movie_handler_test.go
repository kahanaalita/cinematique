package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"cinematique/services/movie-service/internal/movie/domain"
	"cinematique/services/movie-service/internal/movie/service"
	sharedauth "cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/config"
)

// MockMovieService implements MovieService for testing
type MockMovieService struct {
	movies map[string]*domain.Movie
}

type MockMovieEventPublisher struct {
	created []string
	updated []string
	deleted []string
	viewed  []string
	err     error
}

func NewMockMovieService() *MockMovieService {
	return &MockMovieService{
		movies: make(map[string]*domain.Movie),
	}
}

func (p *MockMovieEventPublisher) PublishMovieCreated(ctx context.Context, movie *domain.Movie) error {
	if p.err != nil {
		return p.err
	}
	p.created = append(p.created, movie.ID())
	return nil
}

func (p *MockMovieEventPublisher) PublishMovieUpdated(ctx context.Context, movie *domain.Movie) error {
	if p.err != nil {
		return p.err
	}
	p.updated = append(p.updated, movie.ID())
	return nil
}

func (p *MockMovieEventPublisher) PublishMovieDeleted(ctx context.Context, movieID, title string) error {
	if p.err != nil {
		return p.err
	}
	p.deleted = append(p.deleted, movieID+":"+title)
	return nil
}

func (p *MockMovieEventPublisher) PublishMovieView(ctx context.Context, movieID string, views int) error {
	if p.err != nil {
		return p.err
	}
	p.viewed = append(p.viewed, fmt.Sprintf("%s:%d", movieID, views))
	return nil
}

func (s *MockMovieService) GetMovieByID(ctx context.Context, id string) (*domain.Movie, error) {
	movie, exists := s.movies[id]
	if !exists {
		return nil, service.ErrMovieNotFound
	}
	return movie, nil
}

func (s *MockMovieService) GetMovies(ctx context.Context, filter *domain.MovieFilter, sortBy string, desc bool, page, pageSize int) (*service.MovieListResult, error) {
	var movies []*domain.Movie
	for _, movie := range s.movies {
		movies = append(movies, movie)
	}
	return &service.MovieListResult{
		Movies:   movies,
		Total:    len(movies),
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *MockMovieService) SearchMovies(ctx context.Context, search *domain.MovieSearch) (*service.MovieListResult, error) {
	var movies []*domain.Movie
	for _, movie := range s.movies {
		movies = append(movies, movie)
	}
	return &service.MovieListResult{
		Movies:   movies,
		Total:    len(movies),
		Page:     search.Page(),
		PageSize: search.PageSize(),
	}, nil
}

func (s *MockMovieService) CreateMovie(ctx context.Context, title, genre string, duration int, rating float64, releaseDate string) (*domain.Movie, error) {
	id := "movie_" + time.Now().Format("20060102150405")
	movie, err := domain.NewMovie(id, title, genre, duration, rating, releaseDate)
	if err != nil {
		return nil, err
	}
	s.movies[id] = movie
	return movie, nil
}

func (s *MockMovieService) UpdateMovie(ctx context.Context, id, title, genre string, duration int, rating float64) (*domain.Movie, error) {
	movie, exists := s.movies[id]
	if !exists {
		return nil, service.ErrMovieNotFound
	}

	updated, err := domain.NewMovie(id, title, genre, duration, rating, movie.ReleaseDate().Format("2006-01-02"))
	if err != nil {
		return nil, err
	}

	// Preserve actors and views
	for _, actor := range movie.Actors() {
		updated.AddActor(actor.ActorID(), actor.ActorName())
	}
	for i := 0; i < movie.Views(); i++ {
		updated.IncrementViews()
	}

	s.movies[id] = updated
	return updated, nil
}

func (s *MockMovieService) DeleteMovie(ctx context.Context, id string) error {
	if _, exists := s.movies[id]; !exists {
		return service.ErrMovieNotFound
	}
	delete(s.movies, id)
	return nil
}

func (s *MockMovieService) IncrementMovieViews(ctx context.Context, id string) error {
	movie, exists := s.movies[id]
	if !exists {
		return service.ErrMovieNotFound
	}
	movie.IncrementViews()
	return nil
}

func (s *MockMovieService) GetPopularMovies(ctx context.Context, limit int) ([]*domain.Movie, error) {
	var movies []*domain.Movie
	for _, movie := range s.movies {
		movies = append(movies, movie)
	}
	return movies, nil
}

func (s *MockMovieService) GetMoviesByGenre(ctx context.Context, genre string, page, pageSize int) (*service.MovieListResult, error) {
	var movies []*domain.Movie
	for _, movie := range s.movies {
		if movie.Genre() == genre {
			movies = append(movies, movie)
		}
	}
	return &service.MovieListResult{
		Movies:   movies,
		Total:    len(movies),
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *MockMovieService) GetMoviesByYear(ctx context.Context, year int, page, pageSize int) (*service.MovieListResult, error) {
	var movies []*domain.Movie
	for _, movie := range s.movies {
		if movie.ReleaseDate().Year() == year {
			movies = append(movies, movie)
		}
	}
	return &service.MovieListResult{
		Movies:   movies,
		Total:    len(movies),
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *MockMovieService) AddActorToMovie(ctx context.Context, movieID, actorID, actorName, role string) error {
	movie, exists := s.movies[movieID]
	if !exists {
		return service.ErrMovieNotFound
	}
	return movie.AddActor(actorID, actorName)
}

func (s *MockMovieService) RemoveActorFromMovie(ctx context.Context, movieID, actorID string) error {
	return nil // Not implemented for tests
}

func (s *MockMovieService) GetMovieStats(ctx context.Context) (interface{}, error) {
	return map[string]interface{}{
		"total_movies": len(s.movies),
		"total_views":  0,
		"avg_rating":   0.0,
		"top_genres":   []string{},
	}, nil
}

func (s *MockMovieService) ValidateMovieData(title, genre string, duration int, rating float64, releaseDate string) error {
	return nil // Not implemented for tests
}

// Helper function to create test movies
func createTestMovie(id, title, genre string, year int) *domain.Movie {
	movie, err := domain.NewMovie(id, title, genre, 120, 8.0, time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02"))
	if err != nil {
		panic(err)
	}
	return movie
}

func newTestAuthMiddleware() *sharedauth.AuthMiddleware {
	jwtManager := sharedauth.NewJWTManager(config.JWTConfig{
		Secret:     "test-secret",
		Expiration: time.Hour,
	})
	tokenValidator := sharedauth.NewTokenValidator(jwtManager)
	tokenBlacklist := sharedauth.NewInMemoryTokenBlacklist()
	return sharedauth.NewAuthMiddleware(tokenValidator, tokenBlacklist, true)
}

func newAdminAuthHeader(t *testing.T) string {
	t.Helper()

	jwtManager := sharedauth.NewJWTManager(config.JWTConfig{
		Secret:     "test-secret",
		Expiration: time.Hour,
	})

	tokenPair, err := jwtManager.GenerateTokenPair("admin-1", "admin@example.com", []string{"admin"})
	if err != nil {
		t.Fatalf("failed to generate admin token: %v", err)
	}

	return "Bearer " + tokenPair.AccessToken
}

// Setup helper for tests
func setupTestRouter(handler *MovieHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler.RegisterRoutes(router)
	return router
}

func TestMovieHandler_GetMovies_Gin(t *testing.T) {
	mockService := NewMockMovieService()
	handler := NewMovieHandler(mockService, nil, nil)

	// Create test movies
	movies := []*domain.Movie{
		createTestMovie("movie1", "Forrest Gump", "Drama", 1994),
		createTestMovie("movie2", "The Shawshank Redemption", "Drama", 1994),
		createTestMovie("movie3", "Pulp Fiction", "Crime", 1994),
	}

	for _, movie := range movies {
		mockService.movies[movie.ID()] = movie
	}

	router := setupTestRouter(handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/movies?page=1&page_size=20", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response MovieListResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, 3, len(response.Movies))
	assert.Equal(t, 3, response.Total)
}

func TestMovieHandler_GetMovieByID_Gin(t *testing.T) {
	mockService := NewMockMovieService()
	handler := NewMovieHandler(mockService, nil, nil)

	movie := createTestMovie("movie1", "Forrest Gump", "Drama", 1994)
	mockService.movies["movie1"] = movie

	router := setupTestRouter(handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/movies/movie1", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response MovieResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, "movie1", response.ID)
	assert.Equal(t, "Forrest Gump", response.Title)
}

func TestMovieHandler_GetMovieByID_PublishesUpdatedViews(t *testing.T) {
	mockService := NewMockMovieService()
	publisher := &MockMovieEventPublisher{}
	handler := NewMovieHandler(mockService, nil, publisher)

	movie := createTestMovie("movie1", "Forrest Gump", "Drama", 1994)
	mockService.movies["movie1"] = movie

	router := setupTestRouter(handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/movies/movie1", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Eventually(t, func() bool {
		return len(publisher.viewed) == 1
	}, time.Second, 10*time.Millisecond)
	assert.Equal(t, []string{"movie1:1"}, publisher.viewed)
}

func TestMovieHandler_GetMovieActors_Gin(t *testing.T) {
	mockService := NewMockMovieService()
	handler := NewMovieHandler(mockService, nil, nil)

	movie := createTestMovie("movie1", "Forrest Gump", "Drama", 1994)
	err := movie.AddActor("actor1", "Tom Hanks")
	assert.NoError(t, err)
	err = movie.AddActor("actor2", "Robin Wright")
	assert.NoError(t, err)
	mockService.movies["movie1"] = movie

	router := setupTestRouter(handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/movies/movie1/actors", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response MovieActorsResponse
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, 2, response.Total)
	assert.Len(t, response.Actors, 2)
	assert.Equal(t, "actor1", response.Actors[0]["id"])
	assert.Equal(t, "Tom Hanks", response.Actors[0]["name"])
}

func TestMovieHandler_CreateMovie_Gin(t *testing.T) {
	mockService := NewMockMovieService()
	publisher := &MockMovieEventPublisher{}
	handler := NewMovieHandler(mockService, newTestAuthMiddleware(), publisher)

	router := setupTestRouter(handler)

	requestBody := CreateMovieRequest{
		Title:       "Forrest Gump",
		Genre:       "Drama",
		Duration:    142,
		Rating:      8.8,
		ReleaseDate: "1994-07-06",
	}

	body, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/movies", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", newAdminAuthHeader(t))
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response MovieResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, "Forrest Gump", response.Title)
	assert.Equal(t, "Drama", response.Genre)
	assert.Len(t, publisher.created, 1)
}

func TestMovieHandler_UpdateMovie_Gin(t *testing.T) {
	mockService := NewMockMovieService()
	publisher := &MockMovieEventPublisher{}
	handler := NewMovieHandler(mockService, newTestAuthMiddleware(), publisher)

	movie := createTestMovie("movie1", "Forrest Gump", "Drama", 1994)
	mockService.movies["movie1"] = movie

	router := setupTestRouter(handler)

	requestBody := UpdateMovieRequest{
		Title:    "Forrest Gump: Updated",
		Genre:    "Drama",
		Duration: 145,
		Rating:   9.0,
	}

	body, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/api/v1/movies/movie1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", newAdminAuthHeader(t))
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response MovieResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, "Forrest Gump: Updated", response.Title)
	assert.Equal(t, []string{"movie1"}, publisher.updated)
}

func TestMovieHandler_DeleteMovie_Gin(t *testing.T) {
	mockService := NewMockMovieService()
	publisher := &MockMovieEventPublisher{}
	handler := NewMovieHandler(mockService, newTestAuthMiddleware(), publisher)

	movie := createTestMovie("movie1", "Forrest Gump", "Drama", 1994)
	mockService.movies["movie1"] = movie

	router := setupTestRouter(handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/api/v1/movies/movie1", nil)
	req.Header.Set("Authorization", newAdminAuthHeader(t))
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)

	// Verify movie is deleted
	_, exists := mockService.movies["movie1"]
	assert.False(t, exists)
	assert.Equal(t, []string{"movie1:Forrest Gump"}, publisher.deleted)
}

func TestMovieHandler_CreateMovie_RequiresAdmin_Gin(t *testing.T) {
	mockService := NewMockMovieService()
	handler := NewMovieHandler(mockService, newTestAuthMiddleware(), nil)

	router := setupTestRouter(handler)

	requestBody := CreateMovieRequest{
		Title:       "Forrest Gump",
		Genre:       "Drama",
		Duration:    142,
		Rating:      8.8,
		ReleaseDate: "1994-07-06",
	}

	body, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/movies", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestMovieHandler_CreateMovie_PublishError_DoesNotBreakRequest_Gin(t *testing.T) {
	mockService := NewMockMovieService()
	publisher := &MockMovieEventPublisher{err: errors.New("kafka unavailable")}
	handler := NewMovieHandler(mockService, newTestAuthMiddleware(), publisher)

	router := setupTestRouter(handler)

	requestBody := CreateMovieRequest{
		Title:       "Forrest Gump",
		Genre:       "Drama",
		Duration:    142,
		Rating:      8.8,
		ReleaseDate: "1994-07-06",
	}

	body, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/movies", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", newAdminAuthHeader(t))
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}
