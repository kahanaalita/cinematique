package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cinematique/services/actor-service/internal/actor/domain"
	"cinematique/services/actor-service/internal/actor/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// Mock service for testing handlers
type MockActorService struct {
	actors map[string]*domain.Actor
}

type MockActorEventPublisher struct {
	created []string
	updated []string
	deleted []string
	err     error
}

func NewMockActorService() *MockActorService {
	return &MockActorService{
		actors: make(map[string]*domain.Actor),
	}
}

func (m *MockActorEventPublisher) PublishActorCreated(ctx context.Context, actor *domain.Actor) error {
	if m.err != nil {
		return m.err
	}
	m.created = append(m.created, actor.ID())
	return nil
}

func (m *MockActorEventPublisher) PublishActorUpdated(ctx context.Context, actor *domain.Actor) error {
	if m.err != nil {
		return m.err
	}
	m.updated = append(m.updated, actor.ID())
	return nil
}

func (m *MockActorEventPublisher) PublishActorDeleted(ctx context.Context, actorID string) error {
	if m.err != nil {
		return m.err
	}
	m.deleted = append(m.deleted, actorID)
	return nil
}

func (m *MockActorService) CreateActor(ctx context.Context, req *service.CreateActorRequest) (*domain.Actor, error) {
	actor, err := domain.NewActor(req.ID, req.Name, req.Biography, req.BirthDate)
	if err != nil {
		return nil, err
	}
	m.actors[actor.ID()] = actor
	return actor, nil
}

func (m *MockActorService) GetActorByID(ctx context.Context, id string) (*domain.Actor, error) {
	actor, exists := m.actors[id]
	if !exists {
		return nil, service.ErrActorNotFound
	}
	return actor, nil
}

func (m *MockActorService) SearchActors(ctx context.Context, query string) ([]*domain.Actor, error) {
	var actors []*domain.Actor
	for _, actor := range m.actors {
		if len(query) <= len(actor.Name()) && actor.Name()[:len(query)] == query {
			actors = append(actors, actor)
		}
	}
	return actors, nil
}

func (m *MockActorService) AddMovieToActor(ctx context.Context, req *service.AddMovieRequest) error {
	actor, exists := m.actors[req.ActorID]
	if !exists {
		return service.ErrActorNotFound
	}
	return actor.Filmography().AddMovie(req.MovieID, req.MovieTitle, req.Year)
}

func (m *MockActorService) GetPopularActors(ctx context.Context, limit int) ([]*domain.Actor, error) {
	var actors []*domain.Actor
	for _, actor := range m.actors {
		actors = append(actors, actor)
	}
	return actors, nil
}

func (m *MockActorService) UpdateActor(ctx context.Context, req *service.UpdateActorRequest) (*domain.Actor, error) {
	actor, exists := m.actors[req.ID]
	if !exists {
		return nil, service.ErrActorNotFound
	}

	updatedActor, err := domain.NewActor(req.ID, req.Name, req.Biography, req.BirthDate)
	if err != nil {
		return nil, err
	}

	// Copy filmography
	for _, movie := range actor.Filmography().Movies() {
		updatedActor.Filmography().AddMovie(movie.MovieID, movie.Title, movie.Year)
	}

	m.actors[req.ID] = updatedActor
	return updatedActor, nil
}

func (m *MockActorService) DeleteActor(ctx context.Context, id string) error {
	if _, exists := m.actors[id]; !exists {
		return service.ErrActorNotFound
	}
	delete(m.actors, id)
	return nil
}

func (m *MockActorService) ListActors(ctx context.Context, limit, offset int) ([]*domain.Actor, error) {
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

func TestActorHandler_CreateActor(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := NewMockActorService()
	publisher := &MockActorEventPublisher{}
	handler := NewActorHandler(mockService, publisher)

	reqBody := map[string]interface{}{
		"name":       "Tom Hanks",
		"biography":  "American actor and filmmaker",
		"birth_date": "1956-07-09T00:00:00Z",
	}

	body, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/v1/actors", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.CreateActor(c)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, "Tom Hanks", response["name"])
	assert.Equal(t, "American actor and filmmaker", response["biography"])
	assert.NotEmpty(t, response["id"])
	assert.Len(t, publisher.created, 1)
}

func TestActorHandler_CreateActor_InvalidData(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := NewMockActorService()
	handler := NewActorHandler(mockService, nil)

	reqBody := map[string]interface{}{
		"name":       "",
		"biography":  "American actor",
		"birth_date": "1956-07-09T00:00:00Z",
	}

	body, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/v1/actors", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.CreateActor(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.NotEmpty(t, response["error"])
}

func TestActorHandler_GetActor(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := NewMockActorService()
	handler := NewActorHandler(mockService, nil)

	// Create actor first
	actor, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	mockService.actors["123"] = actor

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/actors/123", nil)
	c.Params = gin.Params{gin.Param{Key: "id", Value: "123"}}

	handler.GetActor(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, "123", response["id"])
	assert.Equal(t, "Tom Hanks", response["name"])
}

func TestActorHandler_GetActor_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := NewMockActorService()
	handler := NewActorHandler(mockService, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/actors/non-existent", nil)
	c.Params = gin.Params{gin.Param{Key: "id", Value: "non-existent"}}

	handler.GetActor(c)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestActorHandler_ListActors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := NewMockActorService()
	handler := NewActorHandler(mockService, nil)

	// Create actors
	actor1, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	actor2, _ := domain.NewActor("456", "Will Smith", "American actor", time.Date(1968, 9, 25, 0, 0, 0, 0, time.UTC))

	mockService.actors["123"] = actor1
	mockService.actors["456"] = actor2

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/actors?limit=10&offset=0", nil)

	handler.ListActors(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	actors, ok := response["actors"].([]interface{})
	assert.True(t, ok)
	assert.Equal(t, 2, len(actors))
}

func TestActorHandler_SearchActors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := NewMockActorService()
	handler := NewActorHandler(mockService, nil)

	// Create actors
	actor1, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	actor2, _ := domain.NewActor("456", "Tom Cruise", "American actor", time.Date(1962, 7, 3, 0, 0, 0, 0, time.UTC))

	mockService.actors["123"] = actor1
	mockService.actors["456"] = actor2

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/actors/search?q=Tom", nil)

	handler.SearchActors(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	actors, ok := response["actors"].([]interface{})
	assert.True(t, ok)
	assert.Equal(t, 2, len(actors))
}

func TestActorHandler_UpdateActor(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := NewMockActorService()
	publisher := &MockActorEventPublisher{}
	handler := NewActorHandler(mockService, publisher)

	// Create actor first
	actor, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	mockService.actors["123"] = actor

	reqBody := map[string]interface{}{
		"name":       "Tom Hanks",
		"biography":  "Updated biography with more details",
		"birth_date": "1956-07-09T00:00:00Z",
	}

	body, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/api/v1/actors/123", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{gin.Param{Key: "id", Value: "123"}}

	handler.UpdateActor(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, "Updated biography with more details", response["biography"])
	assert.Equal(t, []string{"123"}, publisher.updated)
}

func TestActorHandler_DeleteActor(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := NewMockActorService()
	publisher := &MockActorEventPublisher{}
	handler := NewActorHandler(mockService, publisher)

	// Create actor first
	actor, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	mockService.actors["123"] = actor

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("DELETE", "/api/v1/actors/123", nil)
	c.Params = gin.Params{gin.Param{Key: "id", Value: "123"}}

	handler.DeleteActor(c)

	assert.Equal(t, http.StatusNoContent, w.Code)

	// Verify actor is deleted
	_, exists := mockService.actors["123"]
	assert.False(t, exists)
	assert.Equal(t, []string{"123"}, publisher.deleted)
}

func TestActorHandler_AddMovieToActor(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := NewMockActorService()
	handler := NewActorHandler(mockService, nil)

	// Create actor first
	actor, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	mockService.actors["123"] = actor

	reqBody := map[string]interface{}{
		"movie_id":    "movie1",
		"movie_title": "Forrest Gump",
		"year":        1994,
		"role":        "Forrest Gump",
	}

	body, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/v1/actors/123/movies", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{gin.Param{Key: "id", Value: "123"}}

	handler.AddMovieToActor(c)

	assert.Equal(t, http.StatusCreated, w.Code)

	// Verify movie was added
	updatedActor := mockService.actors["123"]
	movies := updatedActor.Filmography().Movies()
	assert.Equal(t, 1, len(movies))
	assert.Equal(t, "movie1", movies[0].MovieID)
}

func TestActorHandler_GetActorMovies(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := NewMockActorService()
	handler := NewActorHandler(mockService, nil)

	// Create actor with movies
	actor, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	actor.Filmography().AddMovie("movie1", "Forrest Gump", 1994)
	actor.Filmography().AddMovie("movie2", "Cast Away", 2000)
	mockService.actors["123"] = actor

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/actors/123/movies", nil)
	c.Params = gin.Params{gin.Param{Key: "id", Value: "123"}}

	handler.GetActorMovies(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	movies, ok := response["movies"].([]interface{})
	assert.True(t, ok)
	assert.Equal(t, 2, len(movies))
}

func TestActorHandler_GetPopularActors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := NewMockActorService()
	handler := NewActorHandler(mockService, nil)

	actor1, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	actor1.Filmography().AddMovie("movie1", "Forrest Gump", 1994)
	actor1.Filmography().AddMovie("movie2", "Cast Away", 2000)
	actor2, _ := domain.NewActor("456", "Will Smith", "American actor", time.Date(1968, 9, 25, 0, 0, 0, 0, time.UTC))
	actor2.Filmography().AddMovie("movie3", "Men in Black", 1997)

	mockService.actors["123"] = actor1
	mockService.actors["456"] = actor2

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/actors/popular?limit=1", nil)

	handler.GetPopularActors(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	actors, ok := response["actors"].([]interface{})
	assert.True(t, ok)
	assert.Equal(t, 2, len(actors))
}

func TestActorHandler_CreateActor_PublishErrorDoesNotBreakRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := NewMockActorService()
	publisher := &MockActorEventPublisher{err: errors.New("kafka unavailable")}
	handler := NewActorHandler(mockService, publisher)

	reqBody := map[string]interface{}{
		"name":       "Tom Hanks",
		"biography":  "American actor and filmmaker",
		"birth_date": "1956-07-09T00:00:00Z",
	}

	body, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/v1/actors", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.CreateActor(c)

	assert.Equal(t, http.StatusCreated, w.Code)
}
