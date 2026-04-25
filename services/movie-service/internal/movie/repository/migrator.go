package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
)

type Migrator struct {
	db *sql.DB
}

func NewMigrator(db *sql.DB) *Migrator {
	return &Migrator{db: db}
}

func (m *Migrator) Migrate(ctx context.Context) error {
	migrations := []string{
		m.createMoviesTable(),
		m.createIndexes(),
		m.createMovieActorsTable(),
		m.createMovieActorIndexes(),
	}

	for i, migration := range migrations {
		log.Printf("Running movie migration %d: %s", i+1, getMigrationName(i))

		if err := m.executeMigration(ctx, migration); err != nil {
			return fmt.Errorf("movie migration %d failed: %w", i+1, err)
		}

		log.Printf("Movie migration %d completed successfully", i+1)
	}

	return nil
}

func (m *Migrator) executeMigration(ctx context.Context, query string) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin migration transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err = tx.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit migration: %w", err)
	}

	return nil
}

func (m *Migrator) createMoviesTable() string {
	return `
	CREATE TABLE IF NOT EXISTS movies (
		id VARCHAR(255) PRIMARY KEY,
		title VARCHAR(500) NOT NULL,
		genre VARCHAR(100) NOT NULL,
		duration_minutes INTEGER NOT NULL CHECK (duration_minutes > 0),
		rating DECIMAL(3, 2) NOT NULL CHECK (rating >= 0 AND rating <= 10),
		rating_count INTEGER NOT NULL DEFAULT 1 CHECK (rating_count >= 0),
		release_date DATE NOT NULL,
		views INTEGER NOT NULL DEFAULT 0 CHECK (views >= 0),
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`
}

func (m *Migrator) createIndexes() string {
	return `
	CREATE INDEX IF NOT EXISTS idx_movies_genre ON movies(genre);
	CREATE INDEX IF NOT EXISTS idx_movies_rating ON movies(rating DESC);
	CREATE INDEX IF NOT EXISTS idx_movies_release_date ON movies(release_date DESC);
	CREATE INDEX IF NOT EXISTS idx_movies_views ON movies(views DESC);
	CREATE INDEX IF NOT EXISTS idx_movies_title ON movies(title);
	CREATE INDEX IF NOT EXISTS idx_movies_popular ON movies(views DESC, rating DESC);
	CREATE INDEX IF NOT EXISTS idx_movies_year ON movies(EXTRACT(YEAR FROM release_date));`
}

func (m *Migrator) createMovieActorsTable() string {
	return `
	CREATE TABLE IF NOT EXISTS movie_actors (
		movie_id VARCHAR(255) NOT NULL,
		actor_id VARCHAR(255) NOT NULL,
		actor_name VARCHAR(500) NOT NULL,
		role VARCHAR(500) DEFAULT '',
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (movie_id, actor_id),
		CONSTRAINT fk_movie_actors_movie
			FOREIGN KEY (movie_id)
			REFERENCES movies(id)
			ON DELETE CASCADE
	);`
}

func (m *Migrator) createMovieActorIndexes() string {
	return `
	CREATE INDEX IF NOT EXISTS idx_movie_actors_movie_id ON movie_actors(movie_id);
	CREATE INDEX IF NOT EXISTS idx_movie_actors_actor_id ON movie_actors(actor_id);
	CREATE INDEX IF NOT EXISTS idx_movie_actors_actor_name ON movie_actors(actor_name);`
}

func getMigrationName(index int) string {
	names := []string{
		"create_movies_table",
		"create_indexes",
		"create_movie_actors_table",
		"create_movie_actor_indexes",
	}
	if index < len(names) {
		return names[index]
	}
	return fmt.Sprintf("movie_migration_%d", index+1)
}
