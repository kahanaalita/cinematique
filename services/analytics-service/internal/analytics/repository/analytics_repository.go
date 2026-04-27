package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"cinematique/services/analytics-service/internal/analytics/domain"
	"cinematique/shared/pkg/logger"

	"github.com/ClickHouse/clickhouse-go/v2"
	"go.uber.org/zap"
)

// AnalyticsRepository интерфейс для операций аналитики
type AnalyticsRepository interface {
	// Инициализация схемы
	InitializeTables(ctx context.Context) error

	// Хранение событий
	StoreMovieView(ctx context.Context, event *domain.MovieViewEvent) error
	StoreMovieSearch(ctx context.Context, event *domain.MovieSearchEvent) error
	StoreUserSession(ctx context.Context, event *domain.UserSessionEvent) error
	StoreRecommendation(ctx context.Context, event *domain.RecommendationEvent) error
	StoreRating(ctx context.Context, event *domain.RatingEvent) error
	StoreFavorite(ctx context.Context, event *domain.FavoriteEvent) error

	// Пакетные операции
	StoreMovieViewsBatch(ctx context.Context, events []*domain.MovieViewEvent) error
	StoreMovieSearchesBatch(ctx context.Context, events []*domain.MovieSearchEvent) error

	// Статистика фильмов
	GetMovieStats(ctx context.Context, movieID string, timeRange *domain.TimeRange) (*domain.MovieStats, error)
	GetTopMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.MovieStats, error)
	GetTrendingMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.TrendingMovie, error)

	// Статистика пользователей
	GetUserStats(ctx context.Context, userID string, timeRange *domain.TimeRange) (*domain.UserStats, error)
	GetTopUsers(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.UserStats, error)

	// Статистика жанров
	GetPopularGenres(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.PopularGenre, error)

	// Общая аналитика
	ExecuteQuery(ctx context.Context, query *domain.AnalyticsQuery) (*domain.AnalyticsResult, error)
	GetDailyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error)
	GetWeeklyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error)
	GetMonthlyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error)
	GetLiveUserCount(ctx context.Context, since time.Time) (int64, error)
	GetActiveMovies(ctx context.Context, since time.Time) ([]string, error)

	// Генерация отчетов
	GenerateReport(ctx context.Context, request *domain.ReportRequest) (*domain.Report, error)
	GetReport(ctx context.Context, reportID string) (*domain.Report, error)
	ListReports(ctx context.Context, userID string, limit int) ([]*domain.Report, error)
	DeleteReport(ctx context.Context, reportID string) error
}

// analyticsRepository реализует AnalyticsRepository
type analyticsRepository struct {
	db clickhouse.Conn
}

// NewAnalyticsRepository создает новый репозиторий аналитики
func NewAnalyticsRepository(db clickhouse.Conn) AnalyticsRepository {
	return &analyticsRepository{
		db: db,
	}
}

// InitializeTables создает необходимые таблицы ClickHouse
func (r *analyticsRepository) InitializeTables(ctx context.Context) error {
	queries := analyticsTableQueries()

	for _, query := range queries {
		if err := r.db.Exec(ctx, query); err != nil {
			return fmt.Errorf("failed to execute table creation query: %w", err)
		}
	}

	logger.GetLogger().Info("ClickHouse tables initialized successfully")
	return nil
}

func analyticsTableQueries() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS movie_views (
			event_id String,
			user_id Nullable(String),
			movie_id String,
			timestamp DateTime64(3),
			duration UInt32,
			completed UInt8,
			quality String,
			device_type String,
			ip_address String,
			user_agent String,
			date Date MATERIALIZED toDate(timestamp)
		) ENGINE = MergeTree()
		PARTITION BY toYYYYMM(timestamp)
		ORDER BY (movie_id, timestamp, event_id)
		TTL timestamp + toIntervalDay(90)`,

		`CREATE TABLE IF NOT EXISTS movie_searches (
			event_id String,
			user_id Nullable(String),
			query String,
			fields String,
			results UInt32,
			clicked Nullable(String),
			timestamp DateTime64(3),
			ip_address String,
			user_agent String,
			date Date MATERIALIZED toDate(timestamp)
		) ENGINE = MergeTree()
		PARTITION BY toYYYYMM(timestamp)
		ORDER BY (query, timestamp, event_id)
		TTL timestamp + toIntervalDay(30)`,

		`CREATE TABLE IF NOT EXISTS user_sessions (
			event_id String,
			user_id String,
			session_id String,
			event_type String,
			timestamp DateTime64(3),
			ip_address String,
			user_agent String,
			referrer Nullable(String),
			page Nullable(String),
			duration Nullable(UInt32),
			date Date MATERIALIZED toDate(timestamp)
		) ENGINE = MergeTree()
		PARTITION BY toYYYYMM(timestamp)
		ORDER BY (user_id, session_id, timestamp, event_id)
		TTL timestamp + toIntervalDay(90)`,

		`CREATE TABLE IF NOT EXISTS recommendation_events (
			event_id String,
			user_id Nullable(String),
			recommendation_id String,
			content_type String,
			content_id String,
			event_type String,
			timestamp DateTime64(3),
			ip_address String,
			user_agent String,
			algorithm Nullable(String),
			date Date MATERIALIZED toDate(timestamp)
		) ENGINE = MergeTree()
		PARTITION BY toYYYYMM(timestamp)
		ORDER BY (ifNull(user_id, ''), content_id, timestamp, event_id)
		TTL timestamp + toIntervalDay(60)`,

		`CREATE TABLE IF NOT EXISTS rating_events (
			event_id String,
			user_id Nullable(String),
			movie_id String,
			rating Decimal(3,1),
			previous_rating Nullable(Decimal(3,1)),
			timestamp DateTime64(3),
			ip_address String,
			user_agent String,
			date Date MATERIALIZED toDate(timestamp)
		) ENGINE = MergeTree()
		PARTITION BY toYYYYMM(timestamp)
		ORDER BY (movie_id, timestamp, event_id)
		TTL timestamp + toIntervalDay(365)`,

		`CREATE TABLE IF NOT EXISTS favorite_events (
			event_id String,
			user_id Nullable(String),
			movie_id String,
			event_type String,
			timestamp DateTime64(3),
			ip_address String,
			user_agent String,
			date Date MATERIALIZED toDate(timestamp)
		) ENGINE = MergeTree()
		PARTITION BY toYYYYMM(timestamp)
		ORDER BY (ifNull(user_id, ''), movie_id, timestamp, event_id)
		TTL timestamp + toIntervalDay(365)`,

		`CREATE TABLE IF NOT EXISTS reports (
			report_id String,
			report_type String,
			generated_at DateTime64(3),
			generated_by String,
			start_date Date,
			end_date Date,
			metrics Array(String),
			data String,
			format String,
			file_size UInt64,
			status String,
			expires_at DateTime64(3)
		) ENGINE = MergeTree()
		ORDER BY report_id
		TTL expires_at`,
	}
}

// StoreMovieView сохраняет событие просмотра фильма
func (r *analyticsRepository) StoreMovieView(ctx context.Context, event *domain.MovieViewEvent) error {
	if !event.IsValid() {
		return fmt.Errorf("invalid movie view event")
	}

	query := `
		INSERT INTO movie_views (
			event_id, user_id, movie_id, timestamp, duration, completed,
			quality, device_type, ip_address, user_agent
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	err := r.db.Exec(ctx, query,
		event.EventID,
		nullableString(event.UserID),
		event.MovieID,
		event.Timestamp,
		event.Duration,
		event.Completed,
		event.Quality,
		event.DeviceType,
		event.IPAddress,
		event.UserAgent,
	)

	if err != nil {
		logger.GetLogger().Error("Failed to store movie view event",
			zap.Error(err),
			zap.String("event_id", event.EventID),
			zap.String("movie_id", event.MovieID))
		return fmt.Errorf("failed to store movie view event: %w", err)
	}

	return nil
}

// StoreMovieSearch сохраняет событие поиска фильма
func (r *analyticsRepository) StoreMovieSearch(ctx context.Context, event *domain.MovieSearchEvent) error {
	if !event.IsValid() {
		return fmt.Errorf("invalid movie search event")
	}

	// Сериализация фильтров в JSON
	filtersJSON := ""
	if event.Filters != nil {
		if filtersBytes, err := json.Marshal(event.Filters); err == nil {
			filtersJSON = string(filtersBytes)
		}
	}

	query := `
		INSERT INTO movie_searches (
			event_id, user_id, query, fields, results, clicked,
			timestamp, ip_address, user_agent
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	err := r.db.Exec(ctx, query,
		event.EventID,
		nullableString(event.UserID),
		event.Query,
		filtersJSON,
		event.Results,
		nullableString(event.Clicked),
		event.Timestamp,
		event.IPAddress,
		event.UserAgent,
	)

	if err != nil {
		logger.GetLogger().Error("Failed to store movie search event",
			zap.Error(err),
			zap.String("event_id", event.EventID),
			zap.String("query", event.Query))
		return fmt.Errorf("failed to store movie search event: %w", err)
	}

	return nil
}

// StoreUserSession сохраняет событие сессии пользователя
func (r *analyticsRepository) StoreUserSession(ctx context.Context, event *domain.UserSessionEvent) error {
	if !event.IsValid() {
		return fmt.Errorf("invalid user session event")
	}

	query := `
		INSERT INTO user_sessions (
			event_id, user_id, session_id, event_type, timestamp,
			ip_address, user_agent, referrer, page, duration
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	err := r.db.Exec(ctx, query,
		event.EventID,
		event.UserID,
		event.SessionID,
		string(event.EventType),
		event.Timestamp,
		event.IPAddress,
		event.UserAgent,
		nullableString(event.Referrer),
		nullableString(event.Page),
		nullableInt32(event.Duration),
	)

	if err != nil {
		logger.GetLogger().Error("Failed to store user session event",
			zap.Error(err),
			zap.String("event_id", event.EventID),
			zap.String("user_id", event.UserID))
		return fmt.Errorf("failed to store user session event: %w", err)
	}

	return nil
}

// StoreRecommendation сохраняет событие рекомендации
func (r *analyticsRepository) StoreRecommendation(ctx context.Context, event *domain.RecommendationEvent) error {
	if !event.IsValid() {
		return fmt.Errorf("invalid recommendation event")
	}

	query := `
		INSERT INTO recommendation_events (
			event_id, user_id, recommendation_id, content_type, content_id,
			event_type, timestamp, ip_address, user_agent, algorithm
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	err := r.db.Exec(ctx, query,
		event.EventID,
		nullableString(event.UserID),
		event.RecommendationID,
		event.ContentType,
		event.ContentID,
		string(event.EventType),
		event.Timestamp,
		event.IPAddress,
		event.UserAgent,
		nullableString(event.Algorithm),
	)

	if err != nil {
		logger.GetLogger().Error("Failed to store recommendation event",
			zap.Error(err),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to store recommendation event: %w", err)
	}

	return nil
}

// StoreRating сохраняет событие рейтинга
func (r *analyticsRepository) StoreRating(ctx context.Context, event *domain.RatingEvent) error {
	if !event.IsValid() {
		return fmt.Errorf("invalid rating event")
	}

	query := `
		INSERT INTO rating_events (
			event_id, user_id, movie_id, rating, previous_rating,
			timestamp, ip_address, user_agent
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	err := r.db.Exec(ctx, query,
		event.EventID,
		nullableString(event.UserID),
		event.MovieID,
		event.Rating,
		nullableFloat64(event.PreviousRating),
		event.Timestamp,
		event.IPAddress,
		event.UserAgent,
	)

	if err != nil {
		logger.GetLogger().Error("Failed to store rating event",
			zap.Error(err),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to store rating event: %w", err)
	}

	return nil
}

// StoreFavorite сохраняет событие добавления в избранное
func (r *analyticsRepository) StoreFavorite(ctx context.Context, event *domain.FavoriteEvent) error {
	if !event.IsValid() {
		return fmt.Errorf("invalid favorite event")
	}

	query := `
		INSERT INTO favorite_events (
			event_id, user_id, movie_id, event_type, timestamp,
			ip_address, user_agent
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	err := r.db.Exec(ctx, query,
		event.EventID,
		nullableString(event.UserID),
		event.MovieID,
		string(event.EventType),
		event.Timestamp,
		event.IPAddress,
		event.UserAgent,
	)

	if err != nil {
		logger.GetLogger().Error("Failed to store favorite event",
			zap.Error(err),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to store favorite event: %w", err)
	}

	return nil
}

// StoreMovieViewsBatch сохраняет несколько событий просмотра фильмов пакетно
func (r *analyticsRepository) StoreMovieViewsBatch(ctx context.Context, events []*domain.MovieViewEvent) error {
	if len(events) == 0 {
		return nil
	}

	batch, err := r.db.PrepareBatch(ctx, `
		INSERT INTO movie_views (
			event_id, user_id, movie_id, timestamp, duration, completed,
			quality, device_type, ip_address, user_agent
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare batch: %w", err)
	}

	for _, event := range events {
		if !event.IsValid() {
			continue
		}

		if err := batch.Append(
			event.EventID,
			nullableString(event.UserID),
			event.MovieID,
			event.Timestamp,
			event.Duration,
			event.Completed,
			event.Quality,
			event.DeviceType,
			event.IPAddress,
			event.UserAgent,
		); err != nil {
			return fmt.Errorf("failed to append event to batch: %w", err)
		}
	}

	if err := batch.Send(); err != nil {
		return fmt.Errorf("failed to send batch: %w", err)
	}

	logger.GetLogger().Info("Stored movie views batch",
		zap.Int("events_count", len(events)))

	return nil
}

// StoreMovieSearchesBatch сохраняет несколько событий поиска фильмов пакетно
func (r *analyticsRepository) StoreMovieSearchesBatch(ctx context.Context, events []*domain.MovieSearchEvent) error {
	if len(events) == 0 {
		return nil
	}

	batch, err := r.db.PrepareBatch(ctx, `
		INSERT INTO movie_searches (
			event_id, user_id, query, fields, results, clicked,
			timestamp, ip_address, user_agent
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare batch: %w", err)
	}

	for _, event := range events {
		if !event.IsValid() {
			continue
		}

		// Сериализация фильтров в JSON
		filtersJSON := ""
		if event.Filters != nil {
			if filtersBytes, err := json.Marshal(event.Filters); err == nil {
				filtersJSON = string(filtersBytes)
			}
		}

		if err := batch.Append(
			event.EventID,
			nullableString(event.UserID),
			event.Query,
			filtersJSON,
			event.Results,
			nullableString(event.Clicked),
			event.Timestamp,
			event.IPAddress,
			event.UserAgent,
		); err != nil {
			return fmt.Errorf("failed to append event to batch: %w", err)
		}
	}

	if err := batch.Send(); err != nil {
		return fmt.Errorf("failed to send batch: %w", err)
	}

	logger.GetLogger().Info("Stored movie searches batch",
		zap.Int("events_count", len(events)))

	return nil
}

// GetMovieStats получает статистику для конкретного фильма
func (r *analyticsRepository) GetMovieStats(ctx context.Context, movieID string, timeRange *domain.TimeRange) (*domain.MovieStats, error) {
	query := `
		SELECT 
			movie_id,
			count() as total_views,
			countDistinct(user_id) as unique_views,
			avg(duration) as average_view_time,
			sumIf(completed, 1, 0) / count() as completion_rate,
			0 as total_ratings, -- Будет заполнено из rating_events
			0 as average_rating, -- Будет заполнено из rating_events
			0 as total_favorites, -- Будет заполнено из favorite_events
			max(timestamp) as last_viewed
		FROM movie_views
		WHERE movie_id = ? AND timestamp BETWEEN ? AND ?
		GROUP BY movie_id
	`

	var stats domain.MovieStats
	err := r.db.QueryRow(ctx, query, movieID, timeRange.Start, timeRange.End).Scan(
		&stats.MovieID,
		&stats.TotalViews,
		&stats.UniqueViews,
		&stats.AverageViewTime,
		&stats.CompletionRate,
		&stats.TotalRatings,
		&stats.AverageRating,
		&stats.TotalFavorites,
		&stats.LastViewed,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("movie stats not found")
		}
		return nil, fmt.Errorf("failed to get movie stats: %w", err)
	}

	// Получить статистику рейтинга
	ratingQuery := `
		SELECT 
			count() as total_ratings,
			avg(rating) as average_rating
		FROM rating_events
		WHERE movie_id = ? AND timestamp BETWEEN ? AND ?
	`

	err = r.db.QueryRow(ctx, ratingQuery, movieID, timeRange.Start, timeRange.End).Scan(
		&stats.TotalRatings,
		&stats.AverageRating,
	)

	if err != nil && err != sql.ErrNoRows {
		logger.GetLogger().Warn("Failed to get rating stats", zap.Error(err))
	}

	// Получить количество избранных
	favoritesQuery := `
		SELECT count()
		FROM favorite_events
		WHERE movie_id = ? AND event_type = 'favorite_add' AND timestamp BETWEEN ? AND ?
	`

	err = r.db.QueryRow(ctx, favoritesQuery, movieID, timeRange.Start, timeRange.End).Scan(
		&stats.TotalFavorites,
	)

	if err != nil && err != sql.ErrNoRows {
		logger.GetLogger().Warn("Failed to get favorites count", zap.Error(err))
	}

	// Получить ежедневные просмотры за последние 30 дней
	dailyQuery := `
		SELECT 
			toYYYYMMDD(timestamp) as day,
			count() as views
		FROM movie_views
		WHERE movie_id = ? AND timestamp >= dateSub(DAY, 30, now())
		GROUP BY day
		ORDER BY day
	`

	rows, err := r.db.Query(ctx, dailyQuery, movieID)
	if err == nil {
		defer rows.Close()

		var dailyViews []int64
		for rows.Next() {
			var day time.Time
			var views int64
			if err := rows.Scan(&day, &views); err == nil {
				dailyViews = append(dailyViews, views)
			}
		}
		stats.DailyViews = dailyViews
	}

	return &stats, nil
}

// GetTopMovies получает топ фильмов по просмотрам
func (r *analyticsRepository) GetTopMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.MovieStats, error) {
	query := `
		SELECT 
			movie_id,
			count() as total_views,
			countDistinct(user_id) as unique_views,
			avg(duration) as average_view_time,
			sumIf(completed, 1, 0) / count() as completion_rate,
			max(timestamp) as last_viewed
		FROM movie_views
		WHERE timestamp BETWEEN ? AND ?
		GROUP BY movie_id
		ORDER BY total_views DESC
		LIMIT ?
	`

	rows, err := r.db.Query(ctx, query, timeRange.Start, timeRange.End, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get top movies: %w", err)
	}
	defer rows.Close()

	var movies []*domain.MovieStats
	for rows.Next() {
		var stats domain.MovieStats
		if err := rows.Scan(
			&stats.MovieID,
			&stats.TotalViews,
			&stats.UniqueViews,
			&stats.AverageViewTime,
			&stats.CompletionRate,
			&stats.LastViewed,
		); err != nil {
			continue
		}
		movies = append(movies, &stats)
	}

	return movies, nil
}

// GetTrendingMovies получает трендовые фильмы
func (r *analyticsRepository) GetTrendingMovies(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.TrendingMovie, error) {
	// Рассчитать трендовый скор на основе роста просмотров и вовлеченности
	query := `
		WITH movie_views_24h AS (
			SELECT 
				movie_id,
				count() as views_24h
			FROM movie_views
			WHERE timestamp >= dateSub(HOUR, 24, now())
			GROUP BY movie_id
		),
		movie_views_7d AS (
			SELECT 
				movie_id,
				count() as views_7d
			FROM movie_views
			WHERE timestamp >= dateSub(DAY, 7, now())
			GROUP BY movie_id
		)
		SELECT 
			mv_7d.movie_id,
			mv_7d.views_7d,
			coalesce(mv_24h.views_24h, 0) as views_24h,
			(coalesce(mv_24h.views_24h, 0) * 1.0 / nullIf(mv_7d.views_7d / 7.0, 0)) - 1 as growth_rate,
			(coalesce(mv_24h.views_24h, 0) * 0.7 + 
			 (avg(duration) / 3600.0) * 0.2 + 
			 sumIf(completed, 1, 0) / count() * 0.1) as score
		FROM movie_views_7d mv_7d
		LEFT JOIN movie_views_24h mv_24h ON mv_7d.movie_id = mv_24h.movie_id
		WHERE mv_7d.views_7d >= 10
		ORDER BY score DESC
		LIMIT ?
	`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get trending movies: %w", err)
	}
	defer rows.Close()

	var movies []*domain.TrendingMovie
	for rows.Next() {
		var movie domain.TrendingMovie
		if err := rows.Scan(
			&movie.MovieID,
			&movie.Views7d,
			&movie.Views24h,
			&movie.GrowthRate,
			&movie.Score,
		); err != nil {
			continue
		}
		movie.LastUpdated = time.Now()
		movies = append(movies, &movie)
	}

	return movies, nil
}

// GetLiveUserCount получает количество уникальных активных пользователей с указанного момента
func (r *analyticsRepository) GetLiveUserCount(ctx context.Context, since time.Time) (int64, error) {
	query := `
		SELECT countDistinct(user_id)
		FROM user_sessions
		WHERE timestamp >= ? AND user_id != ''
	`

	var count int64
	if err := r.db.QueryRow(ctx, query, since).Scan(&count); err != nil {
		return 0, fmt.Errorf("failed to get live user count: %w", err)
	}

	return count, nil
}

// GetActiveMovies получает список фильмов с просмотрами с указанного момента
func (r *analyticsRepository) GetActiveMovies(ctx context.Context, since time.Time) ([]string, error) {
	query := `
		SELECT movie_id
		FROM movie_views
		WHERE timestamp >= ?
		GROUP BY movie_id
		ORDER BY count() DESC
	`

	rows, err := r.db.Query(ctx, query, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get active movies: %w", err)
	}
	defer rows.Close()

	var movies []string
	for rows.Next() {
		var movieID string
		if err := rows.Scan(&movieID); err != nil {
			continue
		}
		movies = append(movies, movieID)
	}

	return movies, nil
}

// Вспомогательные функции

func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func nullableInt32(i int) *int32 {
	if i == 0 {
		return nil
	}
	result := int32(i)
	return &result
}

func nullableFloat64(f *float64) *float64 {
	if f == nil || *f == 0 {
		return nil
	}
	return f
}

// DeleteReport удаляет отчет по ID
func (r *analyticsRepository) DeleteReport(ctx context.Context, reportID string) error {
	query := `DELETE FROM reports WHERE report_id = ?`

	err := r.db.Exec(ctx, query, reportID)
	if err != nil {
		logger.GetLogger().Error("Failed to delete report",
			zap.Error(err),
			zap.String("report_id", reportID))
		return fmt.Errorf("failed to delete report: %w", err)
	}

	logger.GetLogger().Info("Report deleted successfully",
		zap.String("report_id", reportID))

	return nil
}

// GetUserStats получает статистику пользователя
func (r *analyticsRepository) GetUserStats(ctx context.Context, userID string, timeRange *domain.TimeRange) (*domain.UserStats, error) {
	// Заглушка для реализации интерфейса
	return &domain.UserStats{}, nil
}

// GetTopUsers получает топ пользователей
func (r *analyticsRepository) GetTopUsers(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.UserStats, error) {
	// Заглушка для реализации интерфейса
	return []*domain.UserStats{}, nil
}

// GetPopularGenres получает популярные жанры
func (r *analyticsRepository) GetPopularGenres(ctx context.Context, timeRange *domain.TimeRange, limit int) ([]*domain.PopularGenre, error) {
	// Заглушка для реализации интерфейса
	return []*domain.PopularGenre{}, nil
}

// ExecuteQuery выполняет произвольный аналитический запрос
func (r *analyticsRepository) ExecuteQuery(ctx context.Context, query *domain.AnalyticsQuery) (*domain.AnalyticsResult, error) {
	// Заглушка для реализации интерфейса
	return &domain.AnalyticsResult{}, nil
}

// GetDailyStats получает ежедневную статистику
func (r *analyticsRepository) GetDailyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	// Заглушка для реализации интерфейса
	return make(map[string]interface{}), nil
}

// GetWeeklyStats получает еженедельную статистику
func (r *analyticsRepository) GetWeeklyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	// Заглушка для реализации интерфейса
	return make(map[string]interface{}), nil
}

// GetMonthlyStats получает месячную статистику
func (r *analyticsRepository) GetMonthlyStats(ctx context.Context, timeRange *domain.TimeRange) (map[string]interface{}, error) {
	// Заглушка для реализации интерфейса
	return make(map[string]interface{}), nil
}

// GenerateReport генерирует отчет
func (r *analyticsRepository) GenerateReport(ctx context.Context, request *domain.ReportRequest) (*domain.Report, error) {
	// Заглушка для реализации интерфейса
	return &domain.Report{}, nil
}

// GetReport получает отчет по ID
func (r *analyticsRepository) GetReport(ctx context.Context, reportID string) (*domain.Report, error) {
	// Заглушка для реализации интерфейса
	return &domain.Report{}, nil
}

// ListReports получает список отчетов пользователя
func (r *analyticsRepository) ListReports(ctx context.Context, userID string, limit int) ([]*domain.Report, error) {
	// Заглушка для реализации интерфейса
	return []*domain.Report{}, nil
}
