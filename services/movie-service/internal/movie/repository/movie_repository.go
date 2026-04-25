package repository

import (
	"context"

	"cinematique/services/movie-service/internal/movie/domain"
)

// MovieRepository определяет интерфейс для доступа к данным фильмов
type MovieRepository interface {
	// CRUD операции
	Create(ctx context.Context, movie *domain.Movie) error
	GetByID(ctx context.Context, id string) (*domain.Movie, error)
	Update(ctx context.Context, movie *domain.Movie) error
	Delete(ctx context.Context, id string) error

	// Операции списка и поиска
	List(ctx context.Context, filter *domain.MovieFilter, sortBy string, desc bool, page, pageSize int) ([]*domain.Movie, int, error)
	Search(ctx context.Context, search *domain.MovieSearch) ([]*domain.Movie, int, error)

	// Специализированные запросы
	GetByGenre(ctx context.Context, genre string, page, pageSize int) ([]*domain.Movie, int, error)
	GetByYear(ctx context.Context, year int, page, pageSize int) ([]*domain.Movie, int, error)
	GetPopular(ctx context.Context, limit int) ([]*domain.Movie, error)
}
