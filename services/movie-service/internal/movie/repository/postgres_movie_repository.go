package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"cinematique/services/movie-service/internal/movie/domain"
)

// PostgreSQL implementation of MovieRepository
type PostgresMovieRepository struct {
	db *sql.DB
}

// NewPostgresMovieRepository creates a new PostgreSQL movie repository
func NewPostgresMovieRepository(db *sql.DB) *PostgresMovieRepository {
	return &PostgresMovieRepository{db: db}
}

// Create создает a new movie
func (r *PostgresMovieRepository) Create(ctx context.Context, movie *domain.Movie) error {
	query := `
		INSERT INTO movies (id, title, genre, duration_minutes, rating, rating_count, release_date, views, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (id) DO NOTHING
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query,
		movie.ID(),
		movie.Title(),
		movie.Genre(),
		movie.Duration().Minutes(),
		movie.Rating().Value(),
		movie.Rating().Count(),
		movie.ReleaseDate(),
		movie.Views(),
		now,
		now,
	)

	if err != nil {
		return fmt.Errorf("failed to create movie: %w", err)
	}

	// Add actors if any
	for _, actor := range movie.Actors() {
		err = r.addMovieActor(ctx, movie.ID(), actor.ActorID(), actor.ActorName(), actor.Role())
		if err != nil {
			return fmt.Errorf("failed to add actor to movie: %w", err)
		}
	}

	return nil
}

// GetByID retrieves a movie by ID
func (r *PostgresMovieRepository) GetByID(ctx context.Context, id string) (*domain.Movie, error) {
	query := `
		SELECT id, title, genre, duration_minutes, rating, rating_count, release_date, views, created_at, updated_at
		FROM movies
		WHERE id = $1
	`

	var movieID, title, genre string
	var durationMinutes int
	var ratingValue float64
	var ratingCount int
	var releaseDate time.Time
	var views int
	var createdAt, updatedAt time.Time

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&movieID, &title, &genre, &durationMinutes, &ratingValue, &ratingCount, &releaseDate, &views, &createdAt, &updatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("movie not found: %s", id)
		}
		return nil, fmt.Errorf("failed to get movie: %w", err)
	}

	// Create domain objects
	_, err = domain.NewDuration(durationMinutes)
	if err != nil {
		return nil, fmt.Errorf("invalid duration: %w", err)
	}

	_, err = domain.NewRating(ratingValue, ratingCount)
	if err != nil {
		return nil, fmt.Errorf("invalid rating: %w", err)
	}

	movie, err := hydrateMovie(movieID, title, genre, durationMinutes, ratingValue, ratingCount, releaseDate, views)
	if err != nil {
		return nil, fmt.Errorf("failed to create movie domain: %w", err)
	}

	// Load actors
	actors, err := r.getMovieActors(ctx, movieID)
	if err != nil {
		return nil, fmt.Errorf("failed to load movie actors: %w", err)
	}

	for _, actor := range actors {
		movie.AddActor(actor.ActorID, actor.ActorName)
	}

	return movie, nil
}

// Update обновляет a movie
func (r *PostgresMovieRepository) Update(ctx context.Context, movie *domain.Movie) error {
	query := `
		UPDATE movies
		SET title = $2, genre = $3, duration_minutes = $4, rating = $5, rating_count = $6, 
			release_date = $7, views = $8, updated_at = $9
		WHERE id = $1
	`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query,
		movie.ID(),
		movie.Title(),
		movie.Genre(),
		movie.Duration().Minutes(),
		movie.Rating().Value(),
		movie.Rating().Count(),
		movie.ReleaseDate(),
		movie.Views(),
		now,
	)

	if err != nil {
		return fmt.Errorf("failed to update movie: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("movie not found: %s", movie.ID())
	}

	// Update actors - remove existing and add new
	err = r.removeAllMovieActors(ctx, movie.ID())
	if err != nil {
		return fmt.Errorf("failed to remove existing actors: %w", err)
	}

	for _, actor := range movie.Actors() {
		err = r.addMovieActor(ctx, movie.ID(), actor.ActorID(), actor.ActorName(), actor.Role())
		if err != nil {
			return fmt.Errorf("failed to add actor to movie: %w", err)
		}
	}

	return nil
}

// Delete удаляет a movie
func (r *PostgresMovieRepository) Delete(ctx context.Context, id string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Remove movie actors first
	err = r.removeAllMovieActorsTx(ctx, tx, id)
	if err != nil {
		return fmt.Errorf("failed to remove movie actors: %w", err)
	}

	// Delete movie
	query := `DELETE FROM movies WHERE id = $1`
	result, err := tx.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete movie: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("movie not found: %s", id)
	}

	return tx.Commit()
}

// List retrieves movies with filters and pagination
func (r *PostgresMovieRepository) List(ctx context.Context, filter *domain.MovieFilter, sortBy string, desc bool, page, pageSize int) ([]*domain.Movie, int, error) {
	// Build WHERE clause
	whereConditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if filter.HasGenreFilter() {
		placeholders := make([]string, len(filter.Genres()))
		for i, genre := range filter.Genres() {
			placeholders[i] = fmt.Sprintf("$%d", argIndex)
			args = append(args, genre)
			argIndex++
		}
		whereConditions = append(whereConditions, fmt.Sprintf("genre IN (%s)", strings.Join(placeholders, ",")))
	}

	if filter.HasYearFilter() {
		yearRange := filter.YearRange()
		if yearRange[0] > 0 && yearRange[1] > 0 {
			whereConditions = append(whereConditions, fmt.Sprintf("EXTRACT(YEAR FROM release_date) BETWEEN $%d AND $%d", argIndex, argIndex+1))
			args = append(args, yearRange[0], yearRange[1])
			argIndex += 2
		} else if yearRange[0] > 0 {
			whereConditions = append(whereConditions, fmt.Sprintf("EXTRACT(YEAR FROM release_date) >= $%d", argIndex))
			args = append(args, yearRange[0])
			argIndex++
		} else if yearRange[1] > 0 {
			whereConditions = append(whereConditions, fmt.Sprintf("EXTRACT(YEAR FROM release_date) <= $%d", argIndex))
			args = append(args, yearRange[1])
			argIndex++
		}
	}

	if filter.HasRatingFilter() {
		ratingRange := filter.RatingRange()
		if ratingRange[0] > 0 && ratingRange[1] > 0 {
			whereConditions = append(whereConditions, fmt.Sprintf("rating BETWEEN $%d AND $%d", argIndex, argIndex+1))
			args = append(args, ratingRange[0], ratingRange[1])
			argIndex += 2
		} else if ratingRange[0] > 0 {
			whereConditions = append(whereConditions, fmt.Sprintf("rating >= $%d", argIndex))
			args = append(args, ratingRange[0])
			argIndex++
		} else if ratingRange[1] > 0 {
			whereConditions = append(whereConditions, fmt.Sprintf("rating <= $%d", argIndex))
			args = append(args, ratingRange[1])
			argIndex++
		}
	}

	whereClause := strings.Join(whereConditions, " AND ")

	// Build ORDER BY clause
	orderDirection := "ASC"
	if desc {
		orderDirection = "DESC"
	}

	validSortFields := map[string]bool{
		"title":  true,
		"rating": true,
		"year":   true,
		"views":  true,
	}

	if !validSortFields[sortBy] {
		sortBy = "title"
	}

	sortColumn := sortBy
	if sortBy == "year" {
		sortColumn = "EXTRACT(YEAR FROM release_date)"
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM movies WHERE %s", whereClause)
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count movies: %w", err)
	}

	// Get movies with pagination
	offset := (page - 1) * pageSize
	query := fmt.Sprintf(`
		SELECT id, title, genre, duration_minutes, rating, rating_count, release_date, views
		FROM movies
		WHERE %s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d
	`, whereClause, sortColumn, orderDirection, argIndex, argIndex+1)

	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query movies: %w", err)
	}
	defer rows.Close()

	var movies []*domain.Movie
	for rows.Next() {
		var id, title, genre string
		var durationMinutes int
		var ratingValue float64
		var ratingCount int
		var releaseDate time.Time
		var views int

		err := rows.Scan(&id, &title, &genre, &durationMinutes, &ratingValue, &ratingCount, &releaseDate, &views)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan movie row: %w", err)
		}

		movie, err := hydrateMovie(id, title, genre, durationMinutes, ratingValue, ratingCount, releaseDate, views)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to create movie domain: %w", err)
		}

		// Load actors
		actors, err := r.getMovieActors(ctx, id)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to load movie actors: %w", err)
		}

		for _, actor := range actors {
			movie.AddActor(actor.ActorID, actor.ActorName)
		}

		movies = append(movies, movie)
	}

	return movies, total, nil
}

// Search searches movies with complex criteria
func (r *PostgresMovieRepository) Search(ctx context.Context, search *domain.MovieSearch) ([]*domain.Movie, int, error) {
	// Build WHERE clause
	whereConditions := []string{"1=1"}
	args := []interface{}{}
	argIndex := 1

	if search.Query() != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("title ILIKE $%d", argIndex))
		args = append(args, "%"+search.Query()+"%")
		argIndex++
	}

	if search.Genre() != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("genre = $%d", argIndex))
		args = append(args, search.Genre())
		argIndex++
	}

	if search.Year() > 0 {
		whereConditions = append(whereConditions, fmt.Sprintf("EXTRACT(YEAR FROM release_date) = $%d", argIndex))
		args = append(args, search.Year())
		argIndex++
	}

	if search.MinRating() > 0 {
		whereConditions = append(whereConditions, fmt.Sprintf("rating >= $%d", argIndex))
		args = append(args, search.MinRating())
		argIndex++
	}

	whereClause := strings.Join(whereConditions, " AND ")

	// Build ORDER BY clause
	orderDirection := "ASC"
	if search.SortDesc() {
		orderDirection = "DESC"
	}

	validSortFields := map[string]bool{
		"title":  true,
		"rating": true,
		"year":   true,
		"views":  true,
	}

	sortColumn := search.SortBy()
	if !validSortFields[sortColumn] {
		sortColumn = "title"
	}

	if sortColumn == "year" {
		sortColumn = "EXTRACT(YEAR FROM release_date)"
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM movies WHERE %s", whereClause)
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count movies: %w", err)
	}

	// Get movies with pagination
	offset := (search.Page() - 1) * search.PageSize()
	query := fmt.Sprintf(`
		SELECT id, title, genre, duration_minutes, rating, rating_count, release_date, views
		FROM movies
		WHERE %s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d
	`, whereClause, sortColumn, orderDirection, argIndex, argIndex+1)

	args = append(args, search.PageSize(), offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to search movies: %w", err)
	}
	defer rows.Close()

	var movies []*domain.Movie
	for rows.Next() {
		var id, title, genre string
		var durationMinutes int
		var ratingValue float64
		var ratingCount int
		var releaseDate time.Time
		var views int

		err := rows.Scan(&id, &title, &genre, &durationMinutes, &ratingValue, &ratingCount, &releaseDate, &views)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan movie row: %w", err)
		}

		movie, err := hydrateMovie(id, title, genre, durationMinutes, ratingValue, ratingCount, releaseDate, views)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to create movie domain: %w", err)
		}

		// Load actors
		actors, err := r.getMovieActors(ctx, id)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to load movie actors: %w", err)
		}

		for _, actor := range actors {
			movie.AddActor(actor.ActorID, actor.ActorName)
		}

		movies = append(movies, movie)
	}

	return movies, total, nil
}

// GetByGenre retrieves movies by genre
func (r *PostgresMovieRepository) GetByGenre(ctx context.Context, genre string, page, pageSize int) ([]*domain.Movie, int, error) {
	query := `
		SELECT COUNT(*) FROM movies WHERE genre = $1
	`
	var total int
	err := r.db.QueryRowContext(ctx, query, genre).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count movies by genre: %w", err)
	}

	offset := (page - 1) * pageSize
	query = `
		SELECT id, title, genre, duration_minutes, rating, rating_count, release_date, views
		FROM movies
		WHERE genre = $1
		ORDER BY title ASC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, genre, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get movies by genre: %w", err)
	}
	defer rows.Close()

	movies, err := r.scanMoviesFromRows(ctx, rows)
	if err != nil {
		return nil, 0, err
	}

	return movies, total, nil
}

// GetByYear retrieves movies by year
func (r *PostgresMovieRepository) GetByYear(ctx context.Context, year int, page, pageSize int) ([]*domain.Movie, int, error) {
	query := `
		SELECT COUNT(*) FROM movies WHERE EXTRACT(YEAR FROM release_date) = $1
	`
	var total int
	err := r.db.QueryRowContext(ctx, query, year).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count movies by year: %w", err)
	}

	offset := (page - 1) * pageSize
	query = `
		SELECT id, title, genre, duration_minutes, rating, rating_count, release_date, views
		FROM movies
		WHERE EXTRACT(YEAR FROM release_date) = $1
		ORDER BY title ASC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, year, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get movies by year: %w", err)
	}
	defer rows.Close()

	movies, err := r.scanMoviesFromRows(ctx, rows)
	if err != nil {
		return nil, 0, err
	}

	return movies, total, nil
}

// GetPopular retrieves popular movies by views
func (r *PostgresMovieRepository) GetPopular(ctx context.Context, limit int) ([]*domain.Movie, error) {
	query := `
		SELECT id, title, genre, duration_minutes, rating, rating_count, release_date, views
		FROM movies
		ORDER BY views DESC, rating DESC
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get popular movies: %w", err)
	}
	defer rows.Close()

	movies, err := r.scanMoviesFromRows(ctx, rows)
	if err != nil {
		return nil, err
	}

	return movies, nil
}

// Helper methods

func (r *PostgresMovieRepository) scanMoviesFromRows(ctx context.Context, rows *sql.Rows) ([]*domain.Movie, error) {
	var movies []*domain.Movie
	for rows.Next() {
		var id, title, genre string
		var durationMinutes int
		var ratingValue float64
		var ratingCount int
		var releaseDate time.Time
		var views int

		err := rows.Scan(&id, &title, &genre, &durationMinutes, &ratingValue, &ratingCount, &releaseDate, &views)
		if err != nil {
			return nil, fmt.Errorf("failed to scan movie row: %w", err)
		}

		movie, err := hydrateMovie(id, title, genre, durationMinutes, ratingValue, ratingCount, releaseDate, views)
		if err != nil {
			return nil, fmt.Errorf("failed to create movie domain: %w", err)
		}

		// Load actors
		actors, err := r.getMovieActors(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("failed to load movie actors: %w", err)
		}

		for _, actor := range actors {
			movie.AddActor(actor.ActorID, actor.ActorName)
		}

		movies = append(movies, movie)
	}

	return movies, nil
}

func hydrateMovie(id, title, genre string, durationMinutes int, ratingValue float64, ratingCount int, releaseDate time.Time, views int) (*domain.Movie, error) {
	movie, err := domain.NewMovie(id, title, genre, durationMinutes, ratingValue, releaseDate.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}

	for i := 1; i < ratingCount; i++ {
		if err := movie.UpdateRating(ratingValue); err != nil {
			return nil, err
		}
	}

	for i := 0; i < views; i++ {
		movie.IncrementViews()
	}

	return movie, nil
}

type MovieActor struct {
	ActorID   string
	ActorName string
	Role      string
}

func (r *PostgresMovieRepository) getMovieActors(ctx context.Context, movieID string) ([]*MovieActor, error) {
	query := `
		SELECT actor_id, actor_name, role
		FROM movie_actors
		WHERE movie_id = $1
		ORDER BY actor_name
	`

	rows, err := r.db.QueryContext(ctx, query, movieID)
	if err != nil {
		return nil, fmt.Errorf("failed to get movie actors: %w", err)
	}
	defer rows.Close()

	var actors []*MovieActor
	for rows.Next() {
		var actor MovieActor
		err := rows.Scan(&actor.ActorID, &actor.ActorName, &actor.Role)
		if err != nil {
			return nil, fmt.Errorf("failed to scan actor row: %w", err)
		}
		actors = append(actors, &actor)
	}

	return actors, nil
}

func (r *PostgresMovieRepository) addMovieActor(ctx context.Context, movieID, actorID, actorName, role string) error {
	query := `
		INSERT INTO movie_actors (movie_id, actor_id, actor_name, role)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (movie_id, actor_id) DO UPDATE SET
			actor_name = EXCLUDED.actor_name,
			role = EXCLUDED.role
	`

	_, err := r.db.ExecContext(ctx, query, movieID, actorID, actorName, role)
	if err != nil {
		return fmt.Errorf("failed to add movie actor: %w", err)
	}

	return nil
}

func (r *PostgresMovieRepository) removeAllMovieActors(ctx context.Context, movieID string) error {
	query := `DELETE FROM movie_actors WHERE movie_id = $1`
	_, err := r.db.ExecContext(ctx, query, movieID)
	if err != nil {
		return fmt.Errorf("failed to remove movie actors: %w", err)
	}
	return nil
}

func (r *PostgresMovieRepository) removeAllMovieActorsTx(ctx context.Context, tx *sql.Tx, movieID string) error {
	query := `DELETE FROM movie_actors WHERE movie_id = $1`
	_, err := tx.ExecContext(ctx, query, movieID)
	if err != nil {
		return fmt.Errorf("failed to remove movie actors: %w", err)
	}
	return nil
}
