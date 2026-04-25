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
		m.createActorsTable(),
		m.createActorMoviesTable(),
		m.createIndexes(),
		m.createTriggers(),
	}

	for i, migration := range migrations {
		log.Printf("Running migration %d: %s", i+1, getMigrationName(i))

		if err := m.executeMigration(ctx, migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", i+1, err)
		}

		log.Printf("Migration %d completed successfully", i+1)
	}

	return nil
}

func (m *Migrator) executeMigration(ctx context.Context, query string) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit migration: %w", err)
	}

	return nil
}

func (m *Migrator) createActorsTable() string {
	return `
	CREATE TABLE IF NOT EXISTS actors (
		id VARCHAR(255) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		biography TEXT,
		birth_date TIMESTAMP,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);`
}

func (m *Migrator) createActorMoviesTable() string {
	return `
	CREATE TABLE IF NOT EXISTS actor_movies (
		actor_id VARCHAR(255) REFERENCES actors(id) ON DELETE CASCADE,
		movie_id VARCHAR(255) NOT NULL,
		role VARCHAR(100),
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (actor_id, movie_id)
	);`
}

func (m *Migrator) createIndexes() string {
	return `
	CREATE INDEX IF NOT EXISTS idx_actors_name ON actors(name);
	CREATE INDEX IF NOT EXISTS idx_actors_birth_date ON actors(birth_date);
	CREATE INDEX IF NOT EXISTS idx_actors_created_at ON actors(created_at);
	CREATE INDEX IF NOT EXISTS idx_actor_movies_actor_id ON actor_movies(actor_id);
	CREATE INDEX IF NOT EXISTS idx_actor_movies_movie_id ON actor_movies(movie_id);`
}

func (m *Migrator) createTriggers() string {
	return `
	CREATE OR REPLACE FUNCTION update_actors_updated_at_column()
	RETURNS TRIGGER AS $$
	BEGIN
		NEW.updated_at = CURRENT_TIMESTAMP;
		RETURN NEW;
	END;
	$$ language 'plpgsql';

	DROP TRIGGER IF EXISTS update_actors_updated_at ON actors;
	CREATE TRIGGER update_actors_updated_at 
		BEFORE UPDATE ON actors 
		FOR EACH ROW 
		EXECUTE FUNCTION update_actors_updated_at_column();`
}

func getMigrationName(index int) string {
	names := []string{
		"create_actors_table",
		"create_actor_movies_table",
		"create_indexes",
		"create_triggers",
	}
	if index < len(names) {
		return names[index]
	}
	return fmt.Sprintf("migration_%d", index+1)
}
