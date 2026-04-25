package http

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"cinematique/services/movie-service/internal/movie/domain"
	"cinematique/services/movie-service/internal/movie/service"
	sharedauth "cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// MovieService interface defines the service methods
type MovieService interface {
	GetMovieByID(ctx context.Context, id string) (*domain.Movie, error)
	GetMovies(ctx context.Context, filter *domain.MovieFilter, sortBy string, desc bool, page, pageSize int) (*service.MovieListResult, error)
	SearchMovies(ctx context.Context, search *domain.MovieSearch) (*service.MovieListResult, error)
	CreateMovie(ctx context.Context, title, genre string, duration int, rating float64, releaseDate string) (*domain.Movie, error)
	UpdateMovie(ctx context.Context, id, title, genre string, duration int, rating float64) (*domain.Movie, error)
	DeleteMovie(ctx context.Context, id string) error
	IncrementMovieViews(ctx context.Context, id string) error
	GetPopularMovies(ctx context.Context, limit int) ([]*domain.Movie, error)
	GetMoviesByGenre(ctx context.Context, genre string, page, pageSize int) (*service.MovieListResult, error)
	GetMoviesByYear(ctx context.Context, year int, page, pageSize int) (*service.MovieListResult, error)
	AddActorToMovie(ctx context.Context, movieID, actorID, actorName, role string) error
	RemoveActorFromMovie(ctx context.Context, movieID, actorID string) error
	GetMovieStats(ctx context.Context) (interface{}, error)
	ValidateMovieData(title, genre string, duration int, rating float64, releaseDate string) error
}

// MovieEventPublisher defines movie event publishing operations.
type MovieEventPublisher interface {
	PublishMovieCreated(ctx context.Context, movie *domain.Movie) error
	PublishMovieUpdated(ctx context.Context, movie *domain.Movie) error
	PublishMovieDeleted(ctx context.Context, movieID, title string) error
	PublishMovieView(ctx context.Context, movieID string, views int) error
}

// MovieHandler handles HTTP requests for movies
type MovieHandler struct {
	service        MovieService
	authMiddleware *sharedauth.AuthMiddleware
	eventPublisher MovieEventPublisher
}

// NewMovieHandler creates a new movie handler
func NewMovieHandler(service MovieService, authMiddleware *sharedauth.AuthMiddleware, eventPublisher MovieEventPublisher) *MovieHandler {
	return &MovieHandler{
		service:        service,
		authMiddleware: authMiddleware,
		eventPublisher: eventPublisher,
	}
}

// Request/Response DTOs
type CreateMovieRequest struct {
	Title       string  `json:"title"`
	Genre       string  `json:"genre"`
	Duration    int     `json:"duration"`
	Rating      float64 `json:"rating"`
	ReleaseDate string  `json:"release_date"`
}

type UpdateMovieRequest struct {
	Title    string  `json:"title"`
	Genre    string  `json:"genre"`
	Duration int     `json:"duration"`
	Rating   float64 `json:"rating"`
}

type MovieResponse struct {
	ID          string                   `json:"id"`
	Title       string                   `json:"title"`
	Genre       string                   `json:"genre"`
	Duration    int                      `json:"duration"`
	Rating      float64                  `json:"rating"`
	ReleaseDate string                   `json:"release_date"`
	Views       int                      `json:"views"`
	Actors      []map[string]interface{} `json:"actors"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`
}

type MovieListResponse struct {
	Movies   []MovieResponse `json:"movies"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

type MovieActorsResponse struct {
	Actors []map[string]interface{} `json:"actors"`
	Total  int                      `json:"total"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code,omitempty"`
}

// GetMovies handles GET /api/v1/movies
func (h *MovieHandler) GetMovies(c *gin.Context) {
	// Парсинг параметров запроса
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	sortBy := c.DefaultQuery("sort_by", "title")
	sortDesc := c.DefaultQuery("sort_desc", "false") == "true"

	// Set defaults
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	// Парсинг фильтров
	filter := domain.NewMovieFilter()
	genres := c.QueryArray("genre")
	for _, genre := range genres {
		filter.AddGenre(genre)
	}

	yearMin, _ := strconv.Atoi(c.DefaultQuery("year_min", "0"))
	yearMax, _ := strconv.Atoi(c.DefaultQuery("year_max", "0"))
	if yearMin > 0 || yearMax > 0 {
		filter.SetYearRange(yearMin, yearMax)
	}

	ratingMin, _ := strconv.ParseFloat(c.DefaultQuery("rating_min", "0"), 64)
	ratingMax, _ := strconv.ParseFloat(c.DefaultQuery("rating_max", "0"), 64)
	if ratingMin > 0 || ratingMax > 0 {
		filter.SetRatingRange(ratingMin, ratingMax)
	}

	// Get movies
	result, err := h.service.GetMovies(c.Request.Context(), filter, sortBy, sortDesc, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get movies", "message": err.Error()})
		return
	}

	// Convert to response
	response := h.convertMovieListResult(result)
	c.JSON(http.StatusOK, response)
}

// GetMovieByID handles GET /api/v1/movies/:id
func (h *MovieHandler) GetMovieByID(c *gin.Context) {
	movieID := c.Param("id")
	if movieID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "movie ID is required"})
		return
	}

	// Get movie
	movie, err := h.service.GetMovieByID(c.Request.Context(), movieID)
	if err != nil {
		if err == service.ErrMovieNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "movie not found", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get movie", "message": err.Error()})
		return
	}

	// Increment views
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
			if err := h.service.IncrementMovieViews(ctx, movieID); err != nil {
				logger.GetLogger().Warn("Не удалось увеличить счетчик просмотров фильма",
					zap.String("movie_id", movieID),
					zap.Error(err),
				)
			return
		}

			if h.eventPublisher != nil {
				updatedMovie, err := h.service.GetMovieByID(ctx, movieID)
				if err != nil {
					logger.GetLogger().Warn("Не удалось получить фильм после увеличения счетчика просмотров",
						zap.String("movie_id", movieID),
						zap.Error(err),
					)
					return
				}

				if err := h.eventPublisher.PublishMovieView(ctx, movieID, updatedMovie.Views()); err != nil {
					logger.GetLogger().Warn("Не удалось опубликовать событие просмотра фильма",
						zap.String("movie_id", movieID),
						zap.Error(err),
					)
				}
		}
	}()

	// Convert to response
	response := h.convertMovieToResponse(movie)
	c.JSON(http.StatusOK, response)
}

// GetMovieActors handles GET /api/v1/movies/:id/actors
func (h *MovieHandler) GetMovieActors(c *gin.Context) {
	movieID := c.Param("id")
	if movieID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "movie ID is required"})
		return
	}

	movie, err := h.service.GetMovieByID(c.Request.Context(), movieID)
	if err != nil {
		if err == service.ErrMovieNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "movie not found", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get movie actors", "message": err.Error()})
		return
	}

	actors := make([]map[string]interface{}, len(movie.Actors()))
	for i, actor := range movie.Actors() {
		actors[i] = map[string]interface{}{
			"id":   actor.ActorID(),
			"name": actor.ActorName(),
			"role": actor.Role(),
		}
	}

	c.JSON(http.StatusOK, MovieActorsResponse{
		Actors: actors,
		Total:  len(actors),
	})
}

// CreateMovie handles POST /api/v1/movies
func (h *MovieHandler) CreateMovie(c *gin.Context) {
	var req CreateMovieRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "message": err.Error()})
		return
	}

	// Validate request
	if err := h.validateCreateMovieRequest(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid movie data", "message": err.Error()})
		return
	}

	// Create movie
	movie, err := h.service.CreateMovie(c.Request.Context(), req.Title, req.Genre, req.Duration, req.Rating, req.ReleaseDate)
	if err != nil {
		if err == service.ErrInvalidMovieData {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid movie data", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create movie", "message": err.Error()})
		return
	}

	// Convert to response
	if h.eventPublisher != nil {
		if err := h.eventPublisher.PublishMovieCreated(c.Request.Context(), movie); err != nil {
			logger.GetLogger().Warn("Не удалось опубликовать событие создания фильма",
				zap.String("movie_id", movie.ID()),
				zap.Error(err),
			)
		}
	}

	response := h.convertMovieToResponse(movie)
	c.JSON(http.StatusCreated, response)
}

// UpdateMovie handles PUT /api/v1/movies/:id
func (h *MovieHandler) UpdateMovie(c *gin.Context) {
	movieID := c.Param("id")
	if movieID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "movie ID is required"})
		return
	}

	var req UpdateMovieRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "message": err.Error()})
		return
	}

	// Validate request
	if err := h.validateUpdateMovieRequest(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid movie data", "message": err.Error()})
		return
	}

	// Update movie
	movie, err := h.service.UpdateMovie(c.Request.Context(), movieID, req.Title, req.Genre, req.Duration, req.Rating)
	if err != nil {
		if err == service.ErrMovieNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "movie not found", "message": err.Error()})
			return
		}
		if err == service.ErrInvalidMovieData {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid movie data", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update movie", "message": err.Error()})
		return
	}

	// Convert to response
	if h.eventPublisher != nil {
		if err := h.eventPublisher.PublishMovieUpdated(c.Request.Context(), movie); err != nil {
			logger.GetLogger().Warn("Не удалось опубликовать событие обновления фильма",
				zap.String("movie_id", movie.ID()),
				zap.Error(err),
			)
		}
	}

	response := h.convertMovieToResponse(movie)
	c.JSON(http.StatusOK, response)
}

// DeleteMovie handles DELETE /api/v1/movies/:id
func (h *MovieHandler) DeleteMovie(c *gin.Context) {
	movieID := c.Param("id")
	if movieID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "movie ID is required"})
		return
	}

	// Delete movie
	existingMovie, err := h.service.GetMovieByID(c.Request.Context(), movieID)
	if err != nil {
		if err == service.ErrMovieNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "movie not found", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get movie", "message": err.Error()})
		return
	}

	err = h.service.DeleteMovie(c.Request.Context(), movieID)
	if err != nil {
		if err == service.ErrMovieNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "movie not found", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete movie", "message": err.Error()})
		return
	}

	if h.eventPublisher != nil {
		if err := h.eventPublisher.PublishMovieDeleted(c.Request.Context(), movieID, existingMovie.Title()); err != nil {
			logger.GetLogger().Warn("Не удалось опубликовать событие удаления фильма",
				zap.String("movie_id", movieID),
				zap.Error(err),
			)
		}
	}

	c.Status(http.StatusNoContent)
}

// GetPopularMovies handles GET /api/v1/movies/popular
func (h *MovieHandler) GetPopularMovies(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	// Get popular movies
	movies, err := h.service.GetPopularMovies(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get popular movies", "message": err.Error()})
		return
	}

	// Convert to response
	response := h.convertMoviesToResponse(movies)
	c.JSON(http.StatusOK, response)
}

// GetMoviesByGenre handles GET /api/v1/movies/genres/:genre
func (h *MovieHandler) GetMoviesByGenre(c *gin.Context) {
	genre := c.Param("genre")
	if genre == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "genre is required"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	// Get movies by genre
	result, err := h.service.GetMoviesByGenre(c.Request.Context(), genre, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get movies by genre", "message": err.Error()})
		return
	}

	// Convert to response
	response := h.convertMovieListResult(result)
	c.JSON(http.StatusOK, response)
}

// GetMoviesByYear handles GET /api/v1/movies/years/:year
func (h *MovieHandler) GetMoviesByYear(c *gin.Context) {
	yearStr := c.Param("year")
	year, err := strconv.Atoi(yearStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid year", "message": err.Error()})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	// Get movies by year
	result, err := h.service.GetMoviesByYear(c.Request.Context(), year, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get movies by year", "message": err.Error()})
		return
	}

	// Convert to response
	response := h.convertMovieListResult(result)
	c.JSON(http.StatusOK, response)
}

// SearchMovies handles GET /api/v1/movies/search
func (h *MovieHandler) SearchMovies(c *gin.Context) {
	// Парсинг параметров запроса
	query := c.Query("q")
	genre := c.Query("genre")
	year, _ := strconv.Atoi(c.Query("year"))
	minRating, _ := strconv.ParseFloat(c.Query("min_rating"), 64)
	sortBy := c.DefaultQuery("sort_by", "title")
	sortDesc := c.DefaultQuery("sort_desc", "false") == "true"
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	// Set defaults
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	// Create search criteria
	search := domain.NewMovieSearch(query)
	search.SetGenre(genre)
	search.SetYear(year)
	search.SetMinRating(minRating)
	search.SetSort(sortBy, sortDesc)
	search.SetPagination(page, pageSize)

	// Validate search
	if err := search.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid search criteria", "message": err.Error()})
		return
	}

	// Search movies
	result, err := h.service.SearchMovies(c.Request.Context(), search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to search movies", "message": err.Error()})
		return
	}

	// Convert to response
	response := h.convertMovieListResult(result)
	c.JSON(http.StatusOK, response)
}

// GetMovieStats handles GET /api/v1/movies/stats
func (h *MovieHandler) GetMovieStats(c *gin.Context) {
	stats, err := h.service.GetMovieStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get movie stats", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// Helper methods

func (h *MovieHandler) validateCreateMovieRequest(req *CreateMovieRequest) error {
	if req.Title == "" {
		return fmt.Errorf("title is required")
	}
	if req.Genre == "" {
		return fmt.Errorf("genre is required")
	}
	if req.Duration <= 0 {
		return fmt.Errorf("duration must be greater than 0")
	}
	if req.Rating < 0 || req.Rating > 10 {
		return fmt.Errorf("rating must be between 0 and 10")
	}
	if req.ReleaseDate == "" {
		return fmt.Errorf("release date is required")
	}

	// Validate date format
	_, err := time.Parse("2006-01-02", req.ReleaseDate)
	if err != nil {
		return fmt.Errorf("invalid release date format, expected YYYY-MM-DD")
	}

	return nil
}

func (h *MovieHandler) validateUpdateMovieRequest(req *UpdateMovieRequest) error {
	if req.Title == "" {
		return fmt.Errorf("title is required")
	}
	if req.Genre == "" {
		return fmt.Errorf("genre is required")
	}
	if req.Duration <= 0 {
		return fmt.Errorf("duration must be greater than 0")
	}
	if req.Rating < 0 || req.Rating > 10 {
		return fmt.Errorf("rating must be between 0 and 10")
	}

	return nil
}

func (h *MovieHandler) convertMovieToResponse(movie *domain.Movie) MovieResponse {
	actors := make([]map[string]interface{}, len(movie.Actors()))
	for i, actor := range movie.Actors() {
		actors[i] = map[string]interface{}{
			"actor_id":   actor.ActorID(),
			"actor_name": actor.ActorName(),
			"role":       actor.Role(),
		}
	}

	return MovieResponse{
		ID:          movie.ID(),
		Title:       movie.Title(),
		Genre:       movie.Genre(),
		Duration:    movie.Duration().Minutes(),
		Rating:      movie.Rating().Value(),
		ReleaseDate: movie.ReleaseDate().Format("2006-01-02"),
		Views:       movie.Views(),
		Actors:      actors,
		CreatedAt:   time.Now(), // In real implementation, store timestamps
		UpdatedAt:   time.Now(),
	}
}

func (h *MovieHandler) convertMoviesToResponse(movies []*domain.Movie) []MovieResponse {
	response := make([]MovieResponse, len(movies))
	for i, movie := range movies {
		response[i] = h.convertMovieToResponse(movie)
	}
	return response
}

func (h *MovieHandler) convertMovieListResult(result *service.MovieListResult) MovieListResponse {
	return MovieListResponse{
		Movies:   h.convertMoviesToResponse(result.Movies),
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	}
}

// RegisterRoutes регистрирует маршруты для movie handler
func (h *MovieHandler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1/movies")
	{
		api.GET("", h.GetMovies)
		api.GET("/popular", h.GetPopularMovies)
		api.GET("/search", h.SearchMovies)
		api.GET("/stats", h.GetMovieStats)
		api.GET("/genres/:genre", h.GetMoviesByGenre)
		api.GET("/years/:year", h.GetMoviesByYear)
		api.GET("/:id/actors", h.GetMovieActors)
		api.GET("/:id", h.GetMovieByID)
	}

	admin := router.Group("/api/v1/movies")
	if h.authMiddleware != nil {
		admin.Use(h.authMiddleware.RequireRole("admin"))
	}
	{
		admin.POST("", h.CreateMovie)
		admin.PUT("/:id", h.UpdateMovie)
		admin.DELETE("/:id", h.DeleteMovie)
	}
}
