package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"cinematique/services/user-service/internal/user/domain"
	"cinematique/shared/pkg/database"
	"cinematique/shared/pkg/logger"
)

// WatchHistoryRepository определяет операции репозитория истории просмотров
type WatchHistoryRepository interface {
	AddToHistory(ctx context.Context, userID uuid.UUID, entry *domain.WatchHistoryEntry) error
	GetHistory(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*domain.WatchHistoryEntry, int64, error)
	GetHistoryByMovieID(ctx context.Context, userID uuid.UUID, movieID string) (*domain.WatchHistoryEntry, error)
	DeleteFromHistory(ctx context.Context, userID uuid.UUID, movieID string) error
	ClearHistory(ctx context.Context, userID uuid.UUID) error
}

// watchHistoryRepository реализует WatchHistoryRepository
type watchHistoryRepository struct {
	db *database.Database
}

// NewWatchHistoryRepository создает новый репозиторий истории просмотров
func NewWatchHistoryRepository(db *database.Database) WatchHistoryRepository {
	return &watchHistoryRepository{
		db: db,
	}
}

// AddToHistory добавляет или обновляет запись в истории просмотров
func (r *watchHistoryRepository) AddToHistory(ctx context.Context, userID uuid.UUID, entry *domain.WatchHistoryEntry) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("watch_history.add", time.Since(start).Seconds()*1000, nil)
	}()

	query := `
		INSERT INTO watch_history (user_id, movie_id, runtime, progress, watched_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, movie_id) 
		DO UPDATE SET 
			runtime = EXCLUDED.runtime,
			progress = EXCLUDED.progress,
			watched_at = EXCLUDED.watched_at
	`

	_, err := r.db.Exec(ctx, query,
		userID,
		entry.MovieID,
		entry.Runtime,
		entry.Progress,
		entry.WatchedAt,
	)

	if err != nil {
		logger.GetLogger().Error("Failed to add to watch history",
			zap.Error(err),
			zap.String("user_id", userID.String()),
			zap.String("movie_id", entry.MovieID),
		)
		return fmt.Errorf("failed to add to watch history: %w", err)
	}

	logger.GetLogger().Info("Added to watch history",
		zap.String("user_id", userID.String()),
		zap.String("movie_id", entry.MovieID),
	)

	return nil
}

// GetHistory получает постраничную историю просмотров пользователя
func (r *watchHistoryRepository) GetHistory(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*domain.WatchHistoryEntry, int64, error) {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("watch_history.get", time.Since(start).Seconds()*1000, nil)
	}()

	// Count total entries
	countQuery := `SELECT COUNT(*) FROM watch_history WHERE user_id = $1`
	var total int64
	err := r.db.QueryRow(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count watch history: %w", err)
	}

	// Get paginated entries
	offset := (page - 1) * pageSize
	query := `
		SELECT movie_id, runtime, progress, watched_at
		FROM watch_history
		WHERE user_id = $1
		ORDER BY watched_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query watch history: %w", err)
	}
	defer rows.Close()

	var entries []*domain.WatchHistoryEntry
	for rows.Next() {
		var entry domain.WatchHistoryEntry
		entry.UserID = userID

		err := rows.Scan(
			&entry.MovieID,
			&entry.Runtime,
			&entry.Progress,
			&entry.WatchedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan watch history row: %w", err)
		}

		entries = append(entries, &entry)
	}

	return entries, total, nil
}

// GetHistoryByMovieID получает конкретную запись истории просмотров по ID фильма
func (r *watchHistoryRepository) GetHistoryByMovieID(ctx context.Context, userID uuid.UUID, movieID string) (*domain.WatchHistoryEntry, error) {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("watch_history.get_by_movie", time.Since(start).Seconds()*1000, nil)
	}()

	query := `
		SELECT movie_id, runtime, progress, watched_at
		FROM watch_history
		WHERE user_id = $1 AND movie_id = $2
	`

	var entry domain.WatchHistoryEntry
	entry.UserID = userID

	err := r.db.QueryRow(ctx, query, userID, movieID).Scan(
		&entry.MovieID,
		&entry.Runtime,
		&entry.Progress,
		&entry.WatchedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("watch history entry not found")
		}
		return nil, fmt.Errorf("failed to get watch history entry: %w", err)
	}

	return &entry, nil
}

// DeleteFromHistory удаляет запись из истории просмотров
func (r *watchHistoryRepository) DeleteFromHistory(ctx context.Context, userID uuid.UUID, movieID string) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("watch_history.delete", time.Since(start).Seconds()*1000, nil)
	}()

	query := `DELETE FROM watch_history WHERE user_id = $1 AND movie_id = $2`

	result, err := r.db.Exec(ctx, query, userID, movieID)
	if err != nil {
		return fmt.Errorf("failed to delete from watch history: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("watch history entry not found")
	}

	return nil
}

// ClearHistory очищает всю историю просмотров пользователя
func (r *watchHistoryRepository) ClearHistory(ctx context.Context, userID uuid.UUID) error {
	start := time.Now()
	defer func() {
		logger.LogDatabaseQuery("watch_history.clear", time.Since(start).Seconds()*1000, nil)
	}()

	query := `DELETE FROM watch_history WHERE user_id = $1`

	_, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to clear watch history: %w", err)
	}

	return nil
}
