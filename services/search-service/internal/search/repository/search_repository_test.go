package repository

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"cinematique/services/search-service/internal/search/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockElasticsearchClient для тестирования без реального Elasticsearch
type MockElasticsearchClient struct {
	movies map[string]*domain.MovieItem
	actors map[string]*domain.ActorItem
}

func NewMockElasticsearchClient() *MockElasticsearchClient {
	return &MockElasticsearchClient{
		movies: make(map[string]*domain.MovieItem),
		actors: make(map[string]*domain.ActorItem),
	}
}

// MockSearchRepository для unit тестов
type MockSearchRepository struct {
	client *MockElasticsearchClient
}

func NewMockSearchRepository() *MockSearchRepository {
	return &MockSearchRepository{
		client: NewMockElasticsearchClient(),
	}
}

func (m *MockSearchRepository) CreateIndices(ctx context.Context) error {
	return nil
}

func (m *MockSearchRepository) IndexMovie(ctx context.Context, movie *domain.MovieItem) error {
	m.client.movies[movie.ID()] = movie
	return nil
}

func (m *MockSearchRepository) IndexActor(ctx context.Context, actor *domain.ActorItem) error {
	m.client.actors[actor.ID()] = actor
	return nil
}

func (m *MockSearchRepository) UpdateMovieMetrics(ctx context.Context, movieID string, views *int, rating *float64) error {
	movie, exists := m.client.movies[movieID]
	if !exists {
		return nil
	}

	nextViews := 0
	if views != nil {
		nextViews = *views
	}

	nextRating := movie.Rating()
	if rating != nil {
		nextRating = *rating
	}

	m.client.movies[movieID] = domain.NewMovieItem(movie.ID(), movie.Title(), movie.Year(), movie.Genre(), nextRating)
	_ = nextViews
	return nil
}

func (m *MockSearchRepository) SearchMovies(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	var items []domain.SearchItem

	// Простой поиск по названию
	for _, movie := range m.client.movies {
		if containsIgnoreCase(movie.Title(), query.Query()) {
			items = append(items, movie)
		}
	}

	// Применяем фильтры
	if query.Filters() != nil {
		items = m.applyFilters(items, query.Filters())
	}

	// Пагинация
	start := (query.Page() - 1) * query.PageSize()
	end := start + query.PageSize()

	if start >= len(items) {
		items = []domain.SearchItem{}
	} else if end > len(items) {
		items = items[start:]
	} else {
		items = items[start:end]
	}

	return domain.NewSearchResult(items, len(m.client.movies), query.Page(), query.PageSize(), query.Query()), nil
}

func (m *MockSearchRepository) SearchActors(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	var items []domain.SearchItem

	for _, actor := range m.client.actors {
		if containsIgnoreCase(actor.Name(), query.Query()) {
			items = append(items, actor)
		}
	}

	// Пагинация
	start := (query.Page() - 1) * query.PageSize()
	end := start + query.PageSize()

	if start >= len(items) {
		items = []domain.SearchItem{}
	} else if end > len(items) {
		items = items[start:]
	} else {
		items = items[start:end]
	}

	return domain.NewSearchResult(items, len(m.client.actors), query.Page(), query.PageSize(), query.Query()), nil
}

func (m *MockSearchRepository) SearchAll(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	var items []domain.SearchItem

	// Поиск по фильмам
	for _, movie := range m.client.movies {
		if containsIgnoreCase(movie.Title(), query.Query()) {
			items = append(items, movie)
		}
	}

	// Поиск по актерам
	for _, actor := range m.client.actors {
		if containsIgnoreCase(actor.Name(), query.Query()) {
			items = append(items, actor)
		}
	}

	total := len(items)

	// Пагинация
	start := (query.Page() - 1) * query.PageSize()
	end := start + query.PageSize()

	if start >= len(items) {
		items = []domain.SearchItem{}
	} else if end > len(items) {
		items = items[start:]
	} else {
		items = items[start:end]
	}

	return domain.NewSearchResult(items, total, query.Page(), query.PageSize(), query.Query()), nil
}

func (m *MockSearchRepository) GetSuggestions(ctx context.Context, query string, limit int) ([]string, error) {
	suggestions := []string{}

	// Собираем предложения из фильмов
	for _, movie := range m.client.movies {
		if containsIgnoreCase(movie.Title(), query) {
			suggestions = append(suggestions, movie.Title())
			if len(suggestions) >= limit {
				break
			}
		}
	}

	return suggestions, nil
}

func (m *MockSearchRepository) DeleteMovie(ctx context.Context, movieID string) error {
	delete(m.client.movies, movieID)
	return nil
}

func (m *MockSearchRepository) DeleteActor(ctx context.Context, actorID string) error {
	delete(m.client.actors, actorID)
	return nil
}

func (m *MockSearchRepository) GetAggregations(ctx context.Context, query *domain.SearchQuery) (*domain.SearchAggregation, error) {
	agg := domain.NewSearchAggregation("test_aggregation")

	// Подсчет по жанрам
	genreCounts := make(map[string]int)
	for _, movie := range m.client.movies {
		genreCounts[movie.Genre()]++
	}

	for genre, count := range genreCounts {
		agg.AddBucket("genre:"+genre, count)
	}

	return agg, nil
}

// Вспомогательные функции
func containsIgnoreCase(s, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

func (m *MockSearchRepository) applyFilters(items []domain.SearchItem, filters *domain.SearchFilter) []domain.SearchItem {
	filtered := []domain.SearchItem{}

	minYear, maxYear := filters.YearRange()
	minRating, maxRating := filters.RatingRange()
	genres := filters.Genres()

	for _, item := range items {
		if movie, ok := item.(*domain.MovieItem); ok {
			// Фильтр по году
			if filters.HasYearRange() {
				if minYear > 0 && movie.Year() < minYear {
					continue
				}
				if maxYear > 0 && movie.Year() > maxYear {
					continue
				}
			}

			// Фильтр по рейтингу
			if filters.HasRatingRange() {
				if minRating > 0 && movie.Rating() < minRating {
					continue
				}
				if maxRating > 0 && movie.Rating() > maxRating {
					continue
				}
			}

			// Фильтр по жанрам
			if filters.HasGenres() {
				found := false
				for _, genre := range genres {
					if movie.Genre() == genre {
						found = true
						break
					}
				}
				if !found {
					continue
				}
			}

			filtered = append(filtered, item)
		}
	}

	return filtered
}

// Тесты

func TestSearchRepository_IndexMovie(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	movie := domain.NewMovieItem("movie-1", "The Matrix", 1999, "Sci-Fi", 8.7)

	err := repo.IndexMovie(ctx, movie)
	require.NoError(t, err)

	// Проверяем, что фильм добавлен
	assert.Equal(t, 1, len(repo.client.movies))
	assert.Equal(t, movie, repo.client.movies["movie-1"])
}

func TestSearchRepository_IndexActor(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	birthDate := time.Date(1964, 9, 2, 0, 0, 0, 0, time.UTC)
	actor := domain.NewActorItem("actor-1", "Keanu Reeves", birthDate, "Canadian actor")

	err := repo.IndexActor(ctx, actor)
	require.NoError(t, err)

	// Проверяем, что актер добавлен
	assert.Equal(t, 1, len(repo.client.actors))
	assert.Equal(t, actor, repo.client.actors["actor-1"])
}

func TestSearchRepository_SearchMovies_Success(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	// Добавляем тестовые фильмы
	movie1 := domain.NewMovieItem("movie-1", "The Matrix", 1999, "Sci-Fi", 8.7)
	movie2 := domain.NewMovieItem("movie-2", "The Matrix Reloaded", 2003, "Sci-Fi", 7.2)
	movie3 := domain.NewMovieItem("movie-3", "Inception", 2010, "Sci-Fi", 8.8)

	repo.IndexMovie(ctx, movie1)
	repo.IndexMovie(ctx, movie2)
	repo.IndexMovie(ctx, movie3)

	// Поиск
	query, err := domain.NewSearchQuery("Matrix", "movie", 1, 10)
	require.NoError(t, err)

	result, err := repo.SearchMovies(ctx, query)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 2, len(result.Items()))
}

func TestSearchRepository_SearchMovies_WithFilters(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	// Добавляем тестовые фильмы
	movie1 := domain.NewMovieItem("movie-1", "The Matrix", 1999, "Sci-Fi", 8.7)
	movie2 := domain.NewMovieItem("movie-2", "The Matrix Reloaded", 2003, "Sci-Fi", 7.2)
	movie3 := domain.NewMovieItem("movie-3", "Inception", 2010, "Action", 8.8)

	repo.IndexMovie(ctx, movie1)
	repo.IndexMovie(ctx, movie2)
	repo.IndexMovie(ctx, movie3)

	// Поиск с фильтром по жанру
	query, err := domain.NewSearchQuery("Matrix", "movie", 1, 10)
	require.NoError(t, err)

	query.Filters().AddGenre("Sci-Fi")

	result, err := repo.SearchMovies(ctx, query)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 2, len(result.Items()))
}

func TestSearchRepository_SearchMovies_WithYearFilter(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	// Добавляем тестовые фильмы
	movie1 := domain.NewMovieItem("movie-1", "The Matrix", 1999, "Sci-Fi", 8.7)
	movie2 := domain.NewMovieItem("movie-2", "The Matrix Reloaded", 2003, "Sci-Fi", 7.2)
	movie3 := domain.NewMovieItem("movie-3", "The Matrix Revolutions", 2003, "Sci-Fi", 6.8)

	repo.IndexMovie(ctx, movie1)
	repo.IndexMovie(ctx, movie2)
	repo.IndexMovie(ctx, movie3)

	// Поиск с фильтром по году
	query, err := domain.NewSearchQuery("Matrix", "movie", 1, 10)
	require.NoError(t, err)

	err = query.Filters().SetYearRange(2000, 2010)
	require.NoError(t, err)

	result, err := repo.SearchMovies(ctx, query)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 2, len(result.Items()))
}

func TestSearchRepository_SearchMovies_WithRatingFilter(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	// Добавляем тестовые фильмы
	movie1 := domain.NewMovieItem("movie-1", "The Matrix", 1999, "Sci-Fi", 8.7)
	movie2 := domain.NewMovieItem("movie-2", "The Matrix Reloaded", 2003, "Sci-Fi", 7.2)
	movie3 := domain.NewMovieItem("movie-3", "The Matrix Revolutions", 2003, "Sci-Fi", 6.8)

	repo.IndexMovie(ctx, movie1)
	repo.IndexMovie(ctx, movie2)
	repo.IndexMovie(ctx, movie3)

	// Поиск с фильтром по рейтингу
	query, err := domain.NewSearchQuery("Matrix", "movie", 1, 10)
	require.NoError(t, err)

	err = query.Filters().SetRatingRange(8.0, 10.0)
	require.NoError(t, err)

	result, err := repo.SearchMovies(ctx, query)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, len(result.Items()))
}

func TestSearchRepository_SearchMovies_Pagination(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	// Добавляем много фильмов
	for i := 1; i <= 25; i++ {
		movie := domain.NewMovieItem(
			fmt.Sprintf("movie-%d", i),
			fmt.Sprintf("Matrix %d", i),
			2000+i,
			"Sci-Fi",
			7.0+float64(i)/10,
		)
		repo.IndexMovie(ctx, movie)
	}

	// Первая страница
	query1, err := domain.NewSearchQuery("Matrix", "movie", 1, 10)
	require.NoError(t, err)

	result1, err := repo.SearchMovies(ctx, query1)
	require.NoError(t, err)
	assert.Equal(t, 10, len(result1.Items()))

	// Вторая страница
	query2, err := domain.NewSearchQuery("Matrix", "movie", 2, 10)
	require.NoError(t, err)

	result2, err := repo.SearchMovies(ctx, query2)
	require.NoError(t, err)
	assert.Equal(t, 10, len(result2.Items()))

	// Третья страница
	query3, err := domain.NewSearchQuery("Matrix", "movie", 3, 10)
	require.NoError(t, err)

	result3, err := repo.SearchMovies(ctx, query3)
	require.NoError(t, err)
	assert.Equal(t, 5, len(result3.Items()))
}

func TestSearchRepository_SearchActors_Success(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	// Добавляем тестовых актеров
	birthDate := time.Date(1964, 9, 2, 0, 0, 0, 0, time.UTC)
	actor1 := domain.NewActorItem("actor-1", "Keanu Reeves", birthDate, "Canadian actor")
	actor2 := domain.NewActorItem("actor-2", "Laurence Fishburne", birthDate, "American actor")

	repo.IndexActor(ctx, actor1)
	repo.IndexActor(ctx, actor2)

	// Поиск
	query, err := domain.NewSearchQuery("Keanu", "actor", 1, 10)
	require.NoError(t, err)

	result, err := repo.SearchActors(ctx, query)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, len(result.Items()))
}

func TestSearchRepository_SearchAll_Success(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	// Добавляем фильмы и актеров
	movie := domain.NewMovieItem("movie-1", "The Matrix", 1999, "Sci-Fi", 8.7)
	repo.IndexMovie(ctx, movie)

	birthDate := time.Date(1964, 9, 2, 0, 0, 0, 0, time.UTC)
	actor := domain.NewActorItem("actor-1", "Keanu Reeves", birthDate, "Canadian actor")
	repo.IndexActor(ctx, actor)

	// Поиск по всем типам
	query, err := domain.NewSearchQuery("Matrix", "all", 1, 10)
	require.NoError(t, err)

	result, err := repo.SearchAll(ctx, query)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, len(result.Items()))
}

func TestSearchRepository_GetSuggestions_Success(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	// Добавляем фильмы
	movie1 := domain.NewMovieItem("movie-1", "The Matrix", 1999, "Sci-Fi", 8.7)
	movie2 := domain.NewMovieItem("movie-2", "The Matrix Reloaded", 2003, "Sci-Fi", 7.2)
	movie3 := domain.NewMovieItem("movie-3", "Inception", 2010, "Sci-Fi", 8.8)

	repo.IndexMovie(ctx, movie1)
	repo.IndexMovie(ctx, movie2)
	repo.IndexMovie(ctx, movie3)

	// Получаем предложения
	suggestions, err := repo.GetSuggestions(ctx, "Matrix", 5)
	require.NoError(t, err)
	assert.NotNil(t, suggestions)
	assert.Equal(t, 2, len(suggestions))
}

func TestSearchRepository_DeleteMovie_Success(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	// Добавляем фильм
	movie := domain.NewMovieItem("movie-1", "The Matrix", 1999, "Sci-Fi", 8.7)
	repo.IndexMovie(ctx, movie)

	assert.Equal(t, 1, len(repo.client.movies))

	// Удаляем фильм
	err := repo.DeleteMovie(ctx, "movie-1")
	require.NoError(t, err)

	assert.Equal(t, 0, len(repo.client.movies))
}

func TestSearchRepository_DeleteActor_Success(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	// Добавляем актера
	birthDate := time.Date(1964, 9, 2, 0, 0, 0, 0, time.UTC)
	actor := domain.NewActorItem("actor-1", "Keanu Reeves", birthDate, "Canadian actor")
	repo.IndexActor(ctx, actor)

	assert.Equal(t, 1, len(repo.client.actors))

	// Удаляем актера
	err := repo.DeleteActor(ctx, "actor-1")
	require.NoError(t, err)

	assert.Equal(t, 0, len(repo.client.actors))
}

func TestSearchRepository_GetAggregations_Success(t *testing.T) {
	repo := NewMockSearchRepository()
	ctx := context.Background()

	// Добавляем фильмы разных жанров
	movie1 := domain.NewMovieItem("movie-1", "The Matrix", 1999, "Sci-Fi", 8.7)
	movie2 := domain.NewMovieItem("movie-2", "Inception", 2010, "Sci-Fi", 8.8)
	movie3 := domain.NewMovieItem("movie-3", "The Dark Knight", 2008, "Action", 9.0)

	repo.IndexMovie(ctx, movie1)
	repo.IndexMovie(ctx, movie2)
	repo.IndexMovie(ctx, movie3)

	// Получаем агрегации
	query, err := domain.NewSearchQuery("*", "movie", 1, 10)
	require.NoError(t, err)

	agg, err := repo.GetAggregations(ctx, query)
	require.NoError(t, err)
	assert.NotNil(t, agg)
	assert.Equal(t, 2, len(agg.Buckets()))
}
