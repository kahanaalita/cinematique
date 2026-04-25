package repository

import (
	"context"

	"cinematique/services/actor-service/internal/actor/domain"
)

// ActorRepository defines the interface for actor data access operations
type ActorRepository interface {
	// Create saves a new actor to the database
	Create(ctx context.Context, actor *domain.Actor) error

	// GetByID retrieves an actor by their ID
	GetByID(ctx context.Context, id string) (*domain.Actor, error)

	// GetByName retrieves actors by their name
	GetByName(ctx context.Context, name string) ([]*domain.Actor, error)

	// Update обновляет an existing actor in the database
	Update(ctx context.Context, actor *domain.Actor) error

	// Delete removes an actor from the database
	Delete(ctx context.Context, id string) error

	// List retrieves a paginated list of actors
	List(ctx context.Context, limit, offset int) ([]*domain.Actor, error)
}
