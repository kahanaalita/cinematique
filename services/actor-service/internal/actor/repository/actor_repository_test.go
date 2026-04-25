package repository

import (
	"context"
	"testing"
	"time"

	"cinematique/services/actor-service/internal/actor/domain"
)

// Mock repository for testing interface
type MockActorRepository struct {
	actors map[string]*domain.Actor
}

func NewMockActorRepository() *MockActorRepository {
	return &MockActorRepository{
		actors: make(map[string]*domain.Actor),
	}
}

func (m *MockActorRepository) Create(ctx context.Context, actor *domain.Actor) error {
	if _, exists := m.actors[actor.ID()]; exists {
		return domain.ErrMovieAlreadyAdded // Using existing error for duplicate
	}
	m.actors[actor.ID()] = actor
	return nil
}

func (m *MockActorRepository) GetByID(ctx context.Context, id string) (*domain.Actor, error) {
	actor, exists := m.actors[id]
	if !exists {
		return nil, domain.ErrEmptyActorID // Using existing error for not found
	}
	return actor, nil
}

func (m *MockActorRepository) GetByName(ctx context.Context, name string) ([]*domain.Actor, error) {
	var actors []*domain.Actor
	for _, actor := range m.actors {
		if actor.Name() == name {
			actors = append(actors, actor)
		}
	}
	return actors, nil
}

func (m *MockActorRepository) Update(ctx context.Context, actor *domain.Actor) error {
	if _, exists := m.actors[actor.ID()]; !exists {
		return domain.ErrEmptyActorID // Using existing error for not found
	}
	m.actors[actor.ID()] = actor
	return nil
}

func (m *MockActorRepository) Delete(ctx context.Context, id string) error {
	if _, exists := m.actors[id]; !exists {
		return domain.ErrEmptyActorID // Using existing error for not found
	}
	delete(m.actors, id)
	return nil
}

func (m *MockActorRepository) List(ctx context.Context, limit, offset int) ([]*domain.Actor, error) {
	var actors []*domain.Actor
	count := 0
	for _, actor := range m.actors {
		if count >= offset && len(actors) < limit {
			actors = append(actors, actor)
		}
		count++
	}
	return actors, nil
}

func TestActorRepository_Create(t *testing.T) {
	repo := NewMockActorRepository()
	ctx := context.Background()

	actor, err := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}

	// Тест successful creation
	err = repo.Create(ctx, actor)
	if err != nil {
		t.Errorf("Expected no error creating actor, got %v", err)
	}

	// Тест duplicate creation
	err = repo.Create(ctx, actor)
	if err == nil {
		t.Error("Expected error for duplicate actor, got nil")
	}
}

func TestActorRepository_GetByID(t *testing.T) {
	repo := NewMockActorRepository()
	ctx := context.Background()

	actor, err := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}

	// Тест getting non-existent actor
	_, err = repo.GetByID(ctx, "non-existent")
	if err == nil {
		t.Error("Expected error for non-existent actor, got nil")
	}

	// Create actor
	err = repo.Create(ctx, actor)
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}

	// Тест getting existing actor
	retrieved, err := repo.GetByID(ctx, "123")
	if err != nil {
		t.Errorf("Expected no error getting actor, got %v", err)
	}
	if retrieved.ID() != "123" {
		t.Errorf("Expected actor ID '123', got '%s'", retrieved.ID())
	}
	if retrieved.Name() != "Tom Hanks" {
		t.Errorf("Expected actor name 'Tom Hanks', got '%s'", retrieved.Name())
	}
}

func TestActorRepository_GetByName(t *testing.T) {
	repo := NewMockActorRepository()
	ctx := context.Background()

	actor1, err := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}

	actor2, err := domain.NewActor("456", "Tom Cruise", "American actor", time.Date(1962, 7, 3, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}

	// Create actors
	err = repo.Create(ctx, actor1)
	if err != nil {
		t.Fatalf("Failed to create actor1: %v", err)
	}
	err = repo.Create(ctx, actor2)
	if err != nil {
		t.Fatalf("Failed to create actor2: %v", err)
	}

	// Тест getting by name
	actors, err := repo.GetByName(ctx, "Tom Hanks")
	if err != nil {
		t.Errorf("Expected no error getting actors by name, got %v", err)
	}
	if len(actors) != 1 {
		t.Errorf("Expected 1 actor, got %d", len(actors))
	}
	if actors[0].ID() != "123" {
		t.Errorf("Expected actor ID '123', got '%s'", actors[0].ID())
	}
}

func TestActorRepository_Update(t *testing.T) {
	repo := NewMockActorRepository()
	ctx := context.Background()

	actor, err := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}

	// Тест updating non-existent actor
	err = repo.Update(ctx, actor)
	if err == nil {
		t.Error("Expected error for non-existent actor, got nil")
	}

	// Create actor
	err = repo.Create(ctx, actor)
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}

	// Update actor (create new instance with updated data)
	updatedActor, err := domain.NewActor("123", "Tom Hanks", "Updated biography", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Failed to create updated actor: %v", err)
	}

	err = repo.Update(ctx, updatedActor)
	if err != nil {
		t.Errorf("Expected no error updating actor, got %v", err)
	}

	// Verify update
	retrieved, err := repo.GetByID(ctx, "123")
	if err != nil {
		t.Fatalf("Failed to get updated actor: %v", err)
	}
	if retrieved.Biography() != "Updated biography" {
		t.Errorf("Expected updated biography 'Updated biography', got '%s'", retrieved.Biography())
	}
}

func TestActorRepository_Delete(t *testing.T) {
	repo := NewMockActorRepository()
	ctx := context.Background()

	actor, err := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}

	// Тест deleting non-existent actor
	err = repo.Delete(ctx, "non-existent")
	if err == nil {
		t.Error("Expected error for non-existent actor, got nil")
	}

	// Create actor
	err = repo.Create(ctx, actor)
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}

	// Тест deleting existing actor
	err = repo.Delete(ctx, "123")
	if err != nil {
		t.Errorf("Expected no error deleting actor, got %v", err)
	}

	// Verify deletion
	_, err = repo.GetByID(ctx, "123")
	if err == nil {
		t.Error("Expected error getting deleted actor, got nil")
	}
}

func TestActorRepository_List(t *testing.T) {
	repo := NewMockActorRepository()
	ctx := context.Background()

	// Create multiple actors
	for i := 1; i <= 5; i++ {
		actor, err := domain.NewActor(string(rune(i+'0')), "Actor "+string(rune(i+'0')), "Biography", time.Date(1950+i, 1, 1, 0, 0, 0, 0, time.UTC))
		if err != nil {
			t.Fatalf("Failed to create actor %d: %v", i, err)
		}
		err = repo.Create(ctx, actor)
		if err != nil {
			t.Fatalf("Failed to create actor %d: %v", i, err)
		}
	}

	// Тест listing with limit and offset
	actors, err := repo.List(ctx, 3, 0)
	if err != nil {
		t.Errorf("Expected no error listing actors, got %v", err)
	}
	if len(actors) != 3 {
		t.Errorf("Expected 3 actors, got %d", len(actors))
	}

	// Тест listing with offset
	actors, err = repo.List(ctx, 3, 2)
	if err != nil {
		t.Errorf("Expected no error listing actors with offset, got %v", err)
	}
	if len(actors) != 3 {
		t.Errorf("Expected 3 actors with offset, got %d", len(actors))
	}
}
