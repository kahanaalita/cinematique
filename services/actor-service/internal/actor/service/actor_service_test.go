package service

import (
	"context"
	"testing"
	"time"

	"cinematique/services/actor-service/internal/actor/domain"
)

// Mock repository for testing service layer
type MockActorServiceRepository struct {
	actors map[string]*domain.Actor
}

func NewMockActorServiceRepository() *MockActorServiceRepository {
	return &MockActorServiceRepository{
		actors: make(map[string]*domain.Actor),
	}
}

func (m *MockActorServiceRepository) Create(ctx context.Context, actor *domain.Actor) error {
	m.actors[actor.ID()] = actor
	return nil
}

func (m *MockActorServiceRepository) GetByID(ctx context.Context, id string) (*domain.Actor, error) {
	actor, exists := m.actors[id]
	if !exists {
		return nil, domain.ErrEmptyActorID
	}
	return actor, nil
}

func (m *MockActorServiceRepository) GetByName(ctx context.Context, name string) ([]*domain.Actor, error) {
	var actors []*domain.Actor
	for _, actor := range m.actors {
		// Partial match for search functionality
		if len(name) <= len(actor.Name()) {
			if actor.Name()[:len(name)] == name {
				actors = append(actors, actor)
			}
		}
	}
	return actors, nil
}

func (m *MockActorServiceRepository) Update(ctx context.Context, actor *domain.Actor) error {
	m.actors[actor.ID()] = actor
	return nil
}

func (m *MockActorServiceRepository) Delete(ctx context.Context, id string) error {
	delete(m.actors, id)
	return nil
}

func (m *MockActorServiceRepository) List(ctx context.Context, limit, offset int) ([]*domain.Actor, error) {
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

// Mock cache for testing
type MockCache struct {
	data map[string]interface{}
}

func NewMockCache() *MockCache {
	return &MockCache{
		data: make(map[string]interface{}),
	}
}

func (m *MockCache) Get(key string) (interface{}, error) {
	val, exists := m.data[key]
	if !exists {
		return nil, ErrActorNotFound
	}
	return val, nil
}

func (m *MockCache) Set(key string, value interface{}, expiration time.Duration) error {
	m.data[key] = value
	return nil
}

func (m *MockCache) Delete(key string) error {
	delete(m.data, key)
	return nil
}

func TestActorService_CreateActor(t *testing.T) {
	repo := NewMockActorServiceRepository()
	cache := NewMockCache()
	service := NewActorService(repo, cache)
	ctx := context.Background()

	req := &CreateActorRequest{
		ID:        "123",
		Name:      "Tom Hanks",
		Biography: "American actor and filmmaker",
		BirthDate: time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC),
	}

	actor, err := service.CreateActor(ctx, req)
	if err != nil {
		t.Fatalf("Expected no error creating actor, got %v", err)
	}

	if actor == nil {
		t.Fatal("Expected actor, got nil")
	}

	if actor.ID() != "123" {
		t.Errorf("Expected ID '123', got '%s'", actor.ID())
	}

	if actor.Name() != "Tom Hanks" {
		t.Errorf("Expected name 'Tom Hanks', got '%s'", actor.Name())
	}
}

func TestActorService_CreateActor_InvalidData(t *testing.T) {
	repo := NewMockActorServiceRepository()
	cache := NewMockCache()
	service := NewActorService(repo, cache)
	ctx := context.Background()

	tests := []struct {
		name string
		req  *CreateActorRequest
		err  string
	}{
		{
			name: "empty name",
			req: &CreateActorRequest{
				ID:        "123",
				Name:      "",
				Biography: "American actor",
				BirthDate: time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC),
			},
			err: "actor name cannot be empty",
		},
		{
			name: "empty ID",
			req: &CreateActorRequest{
				ID:        "",
				Name:      "Tom Hanks",
				Biography: "American actor",
				BirthDate: time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC),
			},
			err: "actor id cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actor, err := service.CreateActor(ctx, tt.req)
			if err == nil {
				t.Error("Expected error, got nil")
			}
			if actor != nil {
				t.Error("Expected nil actor, got actor")
			}
		})
	}
}

func TestActorService_GetActorByID(t *testing.T) {
	repo := NewMockActorServiceRepository()
	cache := NewMockCache()
	service := NewActorService(repo, cache)
	ctx := context.Background()

	// Create actor first
	actor, err := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}
	repo.Create(ctx, actor)

	// Тест getting actor
	retrieved, err := service.GetActorByID(ctx, "123")
	if err != nil {
		t.Errorf("Expected no error getting actor, got %v", err)
	}

	if retrieved.ID() != "123" {
		t.Errorf("Expected ID '123', got '%s'", retrieved.ID())
	}

	if retrieved.Name() != "Tom Hanks" {
		t.Errorf("Expected name 'Tom Hanks', got '%s'", retrieved.Name())
	}
}

func TestActorService_GetActorByID_NotFound(t *testing.T) {
	repo := NewMockActorServiceRepository()
	cache := NewMockCache()
	service := NewActorService(repo, cache)
	ctx := context.Background()

	_, err := service.GetActorByID(ctx, "non-existent")
	if err == nil {
		t.Error("Expected error for non-existent actor, got nil")
	}
}

func TestActorService_SearchActors(t *testing.T) {
	repo := NewMockActorServiceRepository()
	cache := NewMockCache()
	service := NewActorService(repo, cache)
	ctx := context.Background()

	// Create actors
	actor1, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	actor2, _ := domain.NewActor("456", "Tom Cruise", "American actor", time.Date(1962, 7, 3, 0, 0, 0, 0, time.UTC))
	actor3, _ := domain.NewActor("789", "Will Smith", "American actor", time.Date(1968, 9, 25, 0, 0, 0, 0, time.UTC))

	repo.Create(ctx, actor1)
	repo.Create(ctx, actor2)
	repo.Create(ctx, actor3)

	// Тест search by name
	actors, err := service.SearchActors(ctx, "Tom")
	if err != nil {
		t.Errorf("Expected no error searching actors, got %v", err)
	}

	if len(actors) != 2 {
		t.Errorf("Expected 2 actors, got %d", len(actors))
	}

	// Тест search with limit
	actors, err = service.SearchActors(ctx, "Tom")
	if err != nil {
		t.Errorf("Expected no error searching actors with limit, got %v", err)
	}

	if len(actors) > 10 { // Default limit
		t.Errorf("Expected max 10 actors, got %d", len(actors))
	}
}

func TestActorService_AddMovieToActor(t *testing.T) {
	repo := NewMockActorServiceRepository()
	cache := NewMockCache()
	service := NewActorService(repo, cache)
	ctx := context.Background()

	// Create actor
	actor, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	repo.Create(ctx, actor)

	req := &AddMovieRequest{
		ActorID:    "123",
		MovieID:    "movie1",
		MovieTitle: "Forrest Gump",
		Year:       1994,
		Role:       "Forrest Gump",
	}

	err := service.AddMovieToActor(ctx, req)
	if err != nil {
		t.Errorf("Expected no error adding movie to actor, got %v", err)
	}

	// Verify movie was added
	updatedActor, err := service.GetActorByID(ctx, "123")
	if err != nil {
		t.Fatalf("Failed to get updated actor: %v", err)
	}

	movies := updatedActor.Filmography().Movies()
	if len(movies) != 1 {
		t.Errorf("Expected 1 movie in filmography, got %d", len(movies))
	}

	if movies[0].MovieID != "movie1" {
		t.Errorf("Expected movie ID 'movie1', got '%s'", movies[0].MovieID)
	}
}

func TestActorService_AddMovieToActor_NotFound(t *testing.T) {
	repo := NewMockActorServiceRepository()
	cache := NewMockCache()
	service := NewActorService(repo, cache)
	ctx := context.Background()

	req := &AddMovieRequest{
		ActorID:    "non-existent",
		MovieID:    "movie1",
		MovieTitle: "Forrest Gump",
		Year:       1994,
		Role:       "Forrest Gump",
	}

	err := service.AddMovieToActor(ctx, req)
	if err == nil {
		t.Error("Expected error for non-existent actor, got nil")
	}
}

func TestActorService_GetPopularActors(t *testing.T) {
	repo := NewMockActorServiceRepository()
	cache := NewMockCache()
	service := NewActorService(repo, cache)
	ctx := context.Background()

	// Create actors with different filmography sizes
	actor1, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	actor2, _ := domain.NewActor("456", "Will Smith", "American actor", time.Date(1968, 9, 25, 0, 0, 0, 0, time.UTC))

	// Add movies to actors
	actor1.Filmography().AddMovie("movie1", "Forrest Gump", 1994)
	actor1.Filmography().AddMovie("movie2", "Cast Away", 2000)
	actor1.Filmography().AddMovie("movie3", "The Green Mile", 1999)

	actor2.Filmography().AddMovie("movie4", "Men in Black", 1997)

	repo.Create(ctx, actor1)
	repo.Create(ctx, actor2)

	actors, err := service.GetPopularActors(ctx, 5)
	if err != nil {
		t.Errorf("Expected no error getting popular actors, got %v", err)
	}

	if len(actors) != 2 {
		t.Errorf("Expected 2 actors, got %d", len(actors))
	}

	// Tom Hanks should be first (more movies)
	if actors[0].ID() != "123" {
		t.Errorf("Expected Tom Hanks (ID: 123) to be first, got actor with ID: %s", actors[0].ID())
	}
}

func TestActorService_UpdateActor(t *testing.T) {
	repo := NewMockActorServiceRepository()
	cache := NewMockCache()
	service := NewActorService(repo, cache)
	ctx := context.Background()

	// Create actor
	actor, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	repo.Create(ctx, actor)

	req := &UpdateActorRequest{
		ID:        "123",
		Name:      "Tom Hanks",
		Biography: "Updated biography with more details",
		BirthDate: time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC),
	}

	updatedActor, err := service.UpdateActor(ctx, req)
	if err != nil {
		t.Errorf("Expected no error updating actor, got %v", err)
	}

	if updatedActor.Biography() != "Updated biography with more details" {
		t.Errorf("Expected updated biography, got '%s'", updatedActor.Biography())
	}
}
