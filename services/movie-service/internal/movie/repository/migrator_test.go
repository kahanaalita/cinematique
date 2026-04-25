package repository

import (
	"strings"
	"testing"
)

func TestMigratorCreateMoviesTable(t *testing.T) {
	migrator := &Migrator{}

	moviesTable := migrator.createMoviesTable()

	expectedSnippets := []string{
		"CREATE TABLE IF NOT EXISTS movies",
		"id VARCHAR(255) PRIMARY KEY",
		"title VARCHAR(500) NOT NULL",
		"genre VARCHAR(100) NOT NULL",
		"duration_minutes INTEGER NOT NULL CHECK (duration_minutes > 0)",
		"rating DECIMAL(3, 2) NOT NULL CHECK (rating >= 0 AND rating <= 10)",
		"views INTEGER NOT NULL DEFAULT 0 CHECK (views >= 0)",
	}

	for _, snippet := range expectedSnippets {
		if !strings.Contains(moviesTable, snippet) {
			t.Errorf("expected movies migration to contain %q", snippet)
		}
	}
}

func TestMigratorCreateIndexes(t *testing.T) {
	migrator := &Migrator{}

	indexes := migrator.createIndexes()

	expectedSnippets := []string{
		"CREATE INDEX IF NOT EXISTS idx_movies_genre ON movies(genre)",
		"CREATE INDEX IF NOT EXISTS idx_movies_rating ON movies(rating DESC)",
		"CREATE INDEX IF NOT EXISTS idx_movies_release_date ON movies(release_date DESC)",
		"CREATE INDEX IF NOT EXISTS idx_movies_views ON movies(views DESC)",
		"CREATE INDEX IF NOT EXISTS idx_movies_title ON movies(title)",
		"CREATE INDEX IF NOT EXISTS idx_movies_popular ON movies(views DESC, rating DESC)",
		"CREATE INDEX IF NOT EXISTS idx_movies_year ON movies(EXTRACT(YEAR FROM release_date))",
	}

	for _, snippet := range expectedSnippets {
		if !strings.Contains(indexes, snippet) {
			t.Errorf("expected movie indexes migration to contain %q", snippet)
		}
	}
}

func TestMigratorCreateMovieActorsTable(t *testing.T) {
	migrator := &Migrator{}

	movieActorsTable := migrator.createMovieActorsTable()

	expectedSnippets := []string{
		"CREATE TABLE IF NOT EXISTS movie_actors",
		"movie_id VARCHAR(255) NOT NULL",
		"actor_id VARCHAR(255) NOT NULL",
		"actor_name VARCHAR(500) NOT NULL",
		"PRIMARY KEY (movie_id, actor_id)",
		"FOREIGN KEY (movie_id)",
		"REFERENCES movies(id)",
		"ON DELETE CASCADE",
	}

	for _, snippet := range expectedSnippets {
		if !strings.Contains(movieActorsTable, snippet) {
			t.Errorf("expected movie actors migration to contain %q", snippet)
		}
	}
}

func TestMigratorCreateMovieActorIndexes(t *testing.T) {
	migrator := &Migrator{}

	indexes := migrator.createMovieActorIndexes()

	expectedSnippets := []string{
		"CREATE INDEX IF NOT EXISTS idx_movie_actors_movie_id ON movie_actors(movie_id)",
		"CREATE INDEX IF NOT EXISTS idx_movie_actors_actor_id ON movie_actors(actor_id)",
		"CREATE INDEX IF NOT EXISTS idx_movie_actors_actor_name ON movie_actors(actor_name)",
	}

	for _, snippet := range expectedSnippets {
		if !strings.Contains(indexes, snippet) {
			t.Errorf("expected movie actor indexes migration to contain %q", snippet)
		}
	}
}
