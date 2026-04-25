package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"cinematique/services/actor-service/internal/actor/domain"
)

type PostgresActorRepository struct {
	db *sql.DB
}

func NewPostgresActorRepository(db *sql.DB) ActorRepository {
	return &PostgresActorRepository{
		db: db,
	}
}

func (r *PostgresActorRepository) Create(ctx context.Context, actor *domain.Actor) error {
	query := `
		INSERT INTO actors (id, name, biography, birth_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO NOTHING
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query,
		actor.ID(),
		actor.Name(),
		actor.Biography(),
		actor.BirthDate(),
		now,
		now,
	)

	if err != nil {
		return fmt.Errorf("failed to create actor: %w", err)
	}

	return nil
}

func (r *PostgresActorRepository) GetByID(ctx context.Context, id string) (*domain.Actor, error) {
	query := `
		SELECT id, name, biography, birth_date
		FROM actors
		WHERE id = $1
	`

	var actorID, name, biography string
	var birthDate time.Time

	err := r.db.QueryRowContext(ctx, query, id).Scan(&actorID, &name, &biography, &birthDate)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("actor not found: %s", id)
		}
		return nil, fmt.Errorf("failed to get actor by ID: %w", err)
	}

	actor, err := domain.NewActor(actorID, name, biography, birthDate)
	if err != nil {
		return nil, fmt.Errorf("failed to reconstruct actor: %w", err)
	}

	return actor, nil
}

func (r *PostgresActorRepository) GetByName(ctx context.Context, name string) ([]*domain.Actor, error) {
	query := `
		SELECT id, name, biography, birth_date
		FROM actors
		WHERE name = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, name)
	if err != nil {
		return nil, fmt.Errorf("failed to query actors by name: %w", err)
	}
	defer rows.Close()

	var actors []*domain.Actor

	for rows.Next() {
		var actorID, actorName, biography string
		var birthDate time.Time

		err := rows.Scan(&actorID, &actorName, &biography, &birthDate)
		if err != nil {
			return nil, fmt.Errorf("failed to scan actor row: %w", err)
		}

		actor, err := domain.NewActor(actorID, actorName, biography, birthDate)
		if err != nil {
			return nil, fmt.Errorf("failed to reconstruct actor: %w", err)
		}

		actors = append(actors, actor)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating actor rows: %w", err)
	}

	return actors, nil
}

func (r *PostgresActorRepository) Update(ctx context.Context, actor *domain.Actor) error {
	query := `
		UPDATE actors
		SET name = $2, biography = $3, birth_date = $4, updated_at = $5
		WHERE id = $1
	`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query,
		actor.ID(),
		actor.Name(),
		actor.Biography(),
		actor.BirthDate(),
		now,
	)

	if err != nil {
		return fmt.Errorf("failed to update actor: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("actor not found: %s", actor.ID())
	}

	return nil
}

func (r *PostgresActorRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM actors WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete actor: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("actor not found: %s", id)
	}

	return nil
}

func (r *PostgresActorRepository) List(ctx context.Context, limit, offset int) ([]*domain.Actor, error) {
	query := `
		SELECT id, name, biography, birth_date
		FROM actors
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list actors: %w", err)
	}
	defer rows.Close()

	var actors []*domain.Actor

	for rows.Next() {
		var actorID, name, biography string
		var birthDate time.Time

		err := rows.Scan(&actorID, &name, &biography, &birthDate)
		if err != nil {
			return nil, fmt.Errorf("failed to scan actor row: %w", err)
		}

		actor, err := domain.NewActor(actorID, name, biography, birthDate)
		if err != nil {
			return nil, fmt.Errorf("failed to reconstruct actor: %w", err)
		}

		actors = append(actors, actor)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating actor rows: %w", err)
	}

	return actors, nil
}
