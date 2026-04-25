package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"cinematique/shared/pkg/database"
	"cinematique/shared/pkg/logger"
)

// Favorite represents a favorite movie entry
type Favorite struct {
	UserID  uuid.UUID `json:"user_id" db:"user_id"`
	MovieID string    `json:"movie_id" db:"movie_id"`
	AddedAt time.Time `json:"added_at" db:"added_at"`
}

// FavoritesRepository interface defines favorites repository operations
type FavoritesRepository interface {
	AddToFavorites(ctx context.Context, userID uuid.UUID, movieID string) error
	RemoveFromFavorites(ctx context.Context, userID uuid.UUID, movieID string) error
	GetFavorites(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*Favorite, int64, error)
	IsFavorite(ctx context.Context, userID uuid.UUID, movieID string) (bool, error)
	ClearFavorites(ctx context.Context, userID uuid.UUID) error
}

// favoritesRepository implements FavoritesRepository
type favoritesRepository struct {
	db *database.Database
}

// NewFavoritesRepository creates a new favorites repository
func NewFavoritesRepository(db *database.Database) FavoritesRepository {
	return &favoritesRepository{
		db: db,
	}
}

// AddToFavorites adds a movie to user's favorites
func (r *favoritesRepository) AddToFavorites(ctx context.Context, userID uuid.UUID, movieID string) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("favorites.add", time.Since(start).Seconds()*1000, nil)
	}()

	query := `
		INSERT INTO favorites (user_id, movie_id, added_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, movie_id) DO NOTHING
	`

	result, err := r.db.Exec(ctx, query, userID, movieID, time.Now())
	if err != nil {
		logger.GetLogger().Error("Failed to add to favorites",
			zap.Error(err),
			zap.String("user_id", userID.String()),
			zap.String("movie_id", movieID),
		)
		return fmt.Errorf("failed to add to favorites: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("movie already in favorites")
	}

	logger.GetLogger().Info("Added to favorites",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", movieID),
	)

	return nil
}

// RemoveFromFavorites removes a movie from user's favorites
func (r *favoritesRepository) RemoveFromFavorites(ctx context.Context, userID uuid.UUID, movieID string) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("favorites.remove", time.Since(start).Seconds()*1000, nil)
	}()

	query := `DELETE FROM favorites WHERE user_id = $1 AND movie_id = $2`

	result, err := r.db.Exec(ctx, query, userID, movieID)
	if err != nil {
		logger.GetLogger().Error("Failed to remove from favorites",
			zap.Error(err),
			zap.String("user_id", userID.String()),
			zap.String("movie_id", movieID),
		)
		return fmt.Errorf("failed to remove from favorites: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("movie not found in favorites")
	}

	logger.GetLogger().Info("Removed from favorites",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", movieID),
	)

	return nil
}

// GetFavorites retrieves paginated favorites for a user
func (r *favoritesRepository) GetFavorites(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*Favorite, int64, error) {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("favorites.get", time.Since(start).Seconds()*1000, nil)
	}()

	// Count total favorites
	countQuery := `SELECT COUNT(*) FROM favorites WHERE user_id = $1`
	var total int64
	err := r.db.QueryRow(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count favorites: %w", err)
	}

	// Get paginated favorites
	offset := (page - 1) * pageSize
	query := `
		SELECT user_id, movie_id, added_at
		FROM favorites
		WHERE user_id = $1
		ORDER BY added_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query favorites: %w", err)
	}
	defer rows.Close()

	var favorites []*Favorite
	for rows.Next() {
		var fav Favorite

		err := rows.Scan(
			&fav.UserID,
			&fav.MovieID,
			&fav.AddedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan favorite row: %w", err)
		}

		favorites = append(favorites, &fav)
	}

	return favorites, total, nil
}

// IsFavorite checks if a movie is in user's favorites
func (r *favoritesRepository) IsFavorite(ctx context.Context, userID uuid.UUID, movieID string) (bool, error) {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("favorites.is_favorite", time.Since(start).Seconds()*1000, nil)
	}()

	query := `SELECT EXISTS(SELECT 1 FROM favorites WHERE user_id = $1 AND movie_id = $2)`

	var exists bool
	err := r.db.QueryRow(ctx, query, userID, movieID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check favorite: %w", err)
	}

	return exists, nil
}

// ClearFavorites removes all favorites for a user
func (r *favoritesRepository) ClearFavorites(ctx context.Context, userID uuid.UUID) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("favorites.clear", time.Since(start).Seconds()*1000, nil)
	}()

	query := `DELETE FROM favorites WHERE user_id = $1`

	_, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to clear favorites: %w", err)
	}

	return nil
}
