package http

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"cinematique/services/actor-service/internal/actor/domain"
	"cinematique/services/actor-service/internal/actor/service"
	"cinematique/shared/pkg/logger"
	"go.uber.org/zap"
)

// ActorService interface for handlers
type ActorService interface {
	CreateActor(ctx context.Context, req *service.CreateActorRequest) (*domain.Actor, error)
	GetActorByID(ctx context.Context, id string) (*domain.Actor, error)
	SearchActors(ctx context.Context, query string) ([]*domain.Actor, error)
	AddMovieToActor(ctx context.Context, req *service.AddMovieRequest) error
	GetPopularActors(ctx context.Context, limit int) ([]*domain.Actor, error)
	UpdateActor(ctx context.Context, req *service.UpdateActorRequest) (*domain.Actor, error)
	DeleteActor(ctx context.Context, id string) error
	ListActors(ctx context.Context, limit, offset int) ([]*domain.Actor, error)
}

type ActorEventPublisher interface {
	PublishActorCreated(ctx context.Context, actor *domain.Actor) error
	PublishActorUpdated(ctx context.Context, actor *domain.Actor) error
	PublishActorDeleted(ctx context.Context, actorID string) error
}

// ActorHandler handles HTTP requests for actors
type ActorHandler struct {
	service        ActorService
	eventPublisher ActorEventPublisher
}

func NewActorHandler(service ActorService, eventPublisher ActorEventPublisher) *ActorHandler {
	return &ActorHandler{
		service:        service,
		eventPublisher: eventPublisher,
	}
}

// ErrorResponse represents error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
}

// ActorResponse represents actor response
type ActorResponse struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Biography string      `json:"biography"`
	BirthDate string      `json:"birth_date"`
	Movies    []MovieResp `json:"movies,omitempty"`
}

// MovieResp represents movie response
type MovieResp struct {
	MovieID string `json:"movie_id"`
	Title   string `json:"title"`
	Year    int    `json:"year"`
}

// CreateActorRequest represents request to create actor
type CreateActorRequest struct {
	Name      string `json:"name"`
	Biography string `json:"biography"`
	BirthDate string `json:"birth_date"`
}

// UpdateActorRequest represents request to update actor
type UpdateActorRequest struct {
	Name      string `json:"name"`
	Biography string `json:"biography"`
	BirthDate string `json:"birth_date"`
}

// AddMovieRequest represents request to add movie to actor
type AddMovieRequest struct {
	MovieID    string `json:"movie_id"`
	MovieTitle string `json:"movie_title"`
	Year       int    `json:"year"`
	Role       string `json:"role"`
}

// ActorsResponse represents list of actors response
type ActorsResponse struct {
	Actors []ActorResponse `json:"actors"`
	Total  int             `json:"total"`
}

// MoviesResponse represents list of movies response
type MoviesResponse struct {
	Movies []MovieResp `json:"movies"`
	Total  int         `json:"total"`
}

// CreateActor handles POST /api/v1/actors
func (h *ActorHandler) CreateActor(c *gin.Context) {
	var req CreateActorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "message": err.Error()})
		return
	}

	// Validate request
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
		return
	}

	if req.Biography == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Biography is required"})
		return
	}

	birthDate, err := time.Parse(time.RFC3339, req.BirthDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid birth_date format, use RFC3339", "message": err.Error()})
		return
	}

	// Generate ID (in real app, use UUID)
	id := generateID()

	createReq := &service.CreateActorRequest{
		ID:        id,
		Name:      req.Name,
		Biography: req.Biography,
		BirthDate: birthDate,
	}

	actor, err := h.service.CreateActor(c.Request.Context(), createReq)
	if err != nil {
		if err.Error() == "actor name cannot be empty" || err.Error() == "actor id cannot be empty" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid actor data", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create actor", "message": err.Error()})
		return
	}

	if h.eventPublisher != nil {
		if err := h.eventPublisher.PublishActorCreated(c.Request.Context(), actor); err != nil {
			logger.GetLogger().Warn("Не удалось опубликовать событие создания актера",
				zap.String("actor_id", actor.ID()),
				zap.Error(err),
			)
		}
	}

	c.JSON(http.StatusCreated, h.actorToResponse(actor))
}

// GetActor handles GET /api/v1/actors/:id
func (h *ActorHandler) GetActor(c *gin.Context) {
	actorID := c.Param("id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Actor ID is required"})
		return
	}

	actor, err := h.service.GetActorByID(c.Request.Context(), actorID)
	if err != nil {
		if err == service.ErrActorNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Actor not found", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get actor", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, h.actorToResponse(actor))
}

// ListActors handles GET /api/v1/actors
func (h *ActorHandler) ListActors(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	actors, err := h.service.ListActors(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list actors", "message": err.Error()})
		return
	}

	response := ActorsResponse{
		Actors: h.actorsToResponse(actors),
		Total:  len(actors),
	}

	c.JSON(http.StatusOK, response)
}

// SearchActors handles GET /api/v1/actors/search
func (h *ActorHandler) SearchActors(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Search query is required"})
		return
	}

	actors, err := h.service.SearchActors(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search actors", "message": err.Error()})
		return
	}

	response := ActorsResponse{
		Actors: h.actorsToResponse(actors),
		Total:  len(actors),
	}

	c.JSON(http.StatusOK, response)
}

// UpdateActor handles PUT /api/v1/actors/:id
func (h *ActorHandler) UpdateActor(c *gin.Context) {
	actorID := c.Param("id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Actor ID is required"})
		return
	}

	var req UpdateActorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "message": err.Error()})
		return
	}

	// Validate request
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
		return
	}

	birthDate, err := time.Parse(time.RFC3339, req.BirthDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid birth_date format, use RFC3339", "message": err.Error()})
		return
	}

	updateReq := &service.UpdateActorRequest{
		ID:        actorID,
		Name:      req.Name,
		Biography: req.Biography,
		BirthDate: birthDate,
	}

	actor, err := h.service.UpdateActor(c.Request.Context(), updateReq)
	if err != nil {
		if err == service.ErrActorNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Actor not found", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update actor", "message": err.Error()})
		return
	}

	if h.eventPublisher != nil {
		if err := h.eventPublisher.PublishActorUpdated(c.Request.Context(), actor); err != nil {
			logger.GetLogger().Warn("Не удалось опубликовать событие обновления актера",
				zap.String("actor_id", actor.ID()),
				zap.Error(err),
			)
		}
	}

	c.JSON(http.StatusOK, h.actorToResponse(actor))
}

// DeleteActor handles DELETE /api/v1/actors/:id
func (h *ActorHandler) DeleteActor(c *gin.Context) {
	actorID := c.Param("id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Actor ID is required"})
		return
	}

	actor, err := h.service.GetActorByID(c.Request.Context(), actorID)
	if err != nil {
		if err == service.ErrActorNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Actor not found", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get actor", "message": err.Error()})
		return
	}

	err = h.service.DeleteActor(c.Request.Context(), actorID)
	if err != nil {
		if err == service.ErrActorNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Actor not found", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete actor", "message": err.Error()})
		return
	}

	if h.eventPublisher != nil {
		if err := h.eventPublisher.PublishActorDeleted(c.Request.Context(), actor.ID()); err != nil {
			logger.GetLogger().Warn("Не удалось опубликовать событие удаления актера",
				zap.String("actor_id", actor.ID()),
				zap.Error(err),
			)
		}
	}

	c.JSON(http.StatusNoContent, nil)
}

// GetPopularActors handles GET /api/v1/actors/popular
func (h *ActorHandler) GetPopularActors(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	actors, err := h.service.GetPopularActors(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get popular actors", "message": err.Error()})
		return
	}

	response := ActorsResponse{
		Actors: h.actorsToResponse(actors),
		Total:  len(actors),
	}

	c.JSON(http.StatusOK, response)
}

// AddMovieToActor handles POST /api/v1/actors/:id/movies
func (h *ActorHandler) AddMovieToActor(c *gin.Context) {
	actorID := c.Param("id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Actor ID is required"})
		return
	}

	var req AddMovieRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "message": err.Error()})
		return
	}

	// Validate request
	if req.MovieID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Movie ID is required"})
		return
	}

	if req.MovieTitle == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Movie title is required"})
		return
	}

	if req.Year <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid year is required"})
		return
	}

	addReq := &service.AddMovieRequest{
		ActorID:    actorID,
		MovieID:    req.MovieID,
		MovieTitle: req.MovieTitle,
		Year:       req.Year,
		Role:       req.Role,
	}

	err := h.service.AddMovieToActor(c.Request.Context(), addReq)
	if err != nil {
		if err == service.ErrActorNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Actor not found", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add movie to actor", "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, nil)
}

// GetActorMovies handles GET /api/v1/actors/:id/movies
func (h *ActorHandler) GetActorMovies(c *gin.Context) {
	actorID := c.Param("id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Actor ID is required"})
		return
	}

	actor, err := h.service.GetActorByID(c.Request.Context(), actorID)
	if err != nil {
		if err == service.ErrActorNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Actor not found", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get actor", "message": err.Error()})
		return
	}

	movies := h.moviesToResponse(actor.Filmography().Movies())
	response := MoviesResponse{
		Movies: movies,
		Total:  len(movies),
	}

	c.JSON(http.StatusOK, response)
}

// Helper methods

func (h *ActorHandler) actorToResponse(actor *domain.Actor) ActorResponse {
	return ActorResponse{
		ID:        actor.ID(),
		Name:      actor.Name(),
		Biography: actor.Biography(),
		BirthDate: actor.BirthDate().Format(time.RFC3339),
		Movies:    h.moviesToResponse(actor.Filmography().Movies()),
	}
}

func (h *ActorHandler) actorsToResponse(actors []*domain.Actor) []ActorResponse {
	responses := make([]ActorResponse, len(actors))
	for i, actor := range actors {
		responses[i] = h.actorToResponse(actor)
	}
	return responses
}

func (h *ActorHandler) moviesToResponse(movies []domain.MovieEntry) []MovieResp {
	responses := make([]MovieResp, len(movies))
	for i, movie := range movies {
		responses[i] = MovieResp{
			MovieID: movie.MovieID,
			Title:   movie.Title,
			Year:    movie.Year,
		}
	}
	return responses
}

// Simple ID generator (in production, use proper UUID)
func generateID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}

// RegisterRoutes регистрирует маршруты для actor handler
func (h *ActorHandler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1/actors")
	{
		api.GET("", h.ListActors)
		api.POST("", h.CreateActor)
		api.GET("/popular", h.GetPopularActors)
		api.GET("/search", h.SearchActors)
		api.GET("/:id", h.GetActor)
		api.PUT("/:id", h.UpdateActor)
		api.DELETE("/:id", h.DeleteActor)
		api.POST("/:id/movies", h.AddMovieToActor)
		api.GET("/:id/movies", h.GetActorMovies)
	}
}
