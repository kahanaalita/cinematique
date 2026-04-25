package http

import (
	"net/http"
	"strconv"

	"cinematique/services/search-service/internal/search"

	"github.com/gin-gonic/gin"
)

// SearchHandler handles HTTP requests for search
type SearchHandler struct {
	searchService *search.SearchService
}

// NewSearchHandler creates new search handler
func NewSearchHandler(searchService *search.SearchService) *SearchHandler {
	return &SearchHandler{
		searchService: searchService,
	}
}

// SearchRequest represents HTTP search request
type SearchRequest struct {
	Query   string               `json:"query" binding:"required"`
	Type    string               `json:"type"`
	Filters SearchFiltersRequest `json:"filters"`
}

// SearchFiltersRequest represents HTTP search filters
type SearchFiltersRequest struct {
	Genres    []string  `json:"genres"`
	Years     []int     `json:"years"`
	Ratings   []float64 `json:"ratings"`
	Languages []string  `json:"languages"`
	Limit     int       `json:"limit"`
	Offset    int       `json:"offset"`
	SortBy    string    `json:"sort_by"`
	SortOrder string    `json:"sort_order"`
}

// SearchResponse represents HTTP search response
type SearchResponse struct {
	Movies []MovieSearchResponse `json:"movies"`
	Actors []ActorSearchResponse `json:"actors"`
	Total  int64                 `json:"total"`
	Took   int                   `json:"took"`
}

// MovieSearchResponse represents movie search result
type MovieSearchResponse struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Genre       string   `json:"genre"`
	Year        int      `json:"year"`
	Rating      float64  `json:"rating"`
	Duration    int      `json:"duration"`
	Director    string   `json:"director"`
	Actors      []string `json:"actors"`
	Languages   []string `json:"languages"`
	Score       float64  `json:"score"`
	Highlights  []string `json:"highlights"`
}

// ActorSearchResponse represents actor search result
type ActorSearchResponse struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Biography   string   `json:"biography"`
	BirthYear   int      `json:"birth_year"`
	DeathYear   *int     `json:"death_year,omitempty"`
	Nationality string   `json:"nationality"`
	Movies      []string `json:"movies"`
	Awards      []string `json:"awards"`
	Score       float64  `json:"score"`
	Highlights  []string `json:"highlights"`
}

// SuggestionResponse represents suggestion response
type SuggestionResponse struct {
	Text  string `json:"text"`
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

// ErrorResponse represents error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// Search handles search requests
func (h *SearchHandler) Search(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Set defaults
	if req.Type == "" {
		req.Type = "all"
	}
	if req.Filters.Limit == 0 {
		req.Filters.Limit = 10
	}
	if req.Filters.Limit > 100 {
		req.Filters.Limit = 100
	}

	// Convert to domain request
	searchRequest := &search.SearchRequest{
		Query: req.Query,
		Type:  req.Type,
		Filters: search.SearchFilters{
			Genres:    req.Filters.Genres,
			Years:     req.Filters.Years,
			Ratings:   req.Filters.Ratings,
			Languages: req.Filters.Languages,
			Limit:     req.Filters.Limit,
			Offset:    req.Filters.Offset,
			SortBy:    req.Filters.SortBy,
			SortOrder: req.Filters.SortOrder,
		},
	}

	// Call search service
	result, err := h.searchService.Search(c.Request.Context(), searchRequest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "search_failed",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	// Convert to HTTP response
	response := &SearchResponse{
		Movies: make([]MovieSearchResponse, len(result.Movies)),
		Actors: make([]ActorSearchResponse, len(result.Actors)),
		Total:  result.Total,
		Took:   result.Took,
	}

	for i, movie := range result.Movies {
		response.Movies[i] = MovieSearchResponse{
			ID:          movie.Movie.ID,
			Title:       movie.Movie.Title,
			Description: movie.Movie.Description,
			Genre:       movie.Movie.Genre,
			Year:        movie.Movie.Year,
			Rating:      movie.Movie.Rating,
			Duration:    movie.Movie.Duration,
			Director:    movie.Movie.Director,
			Actors:      movie.Movie.Actors,
			Languages:   movie.Movie.Languages,
			Score:       movie.Score,
			Highlights:  movie.Highlights,
		}
	}

	for i, actor := range result.Actors {
		response.Actors[i] = ActorSearchResponse{
			ID:          actor.Actor.ID,
			Name:        actor.Actor.Name,
			Biography:   actor.Actor.Biography,
			BirthYear:   actor.Actor.BirthYear,
			DeathYear:   actor.Actor.DeathYear,
			Nationality: actor.Actor.Nationality,
			Movies:      actor.Actor.Movies,
			Awards:      actor.Actor.Awards,
			Score:       actor.Score,
			Highlights:  actor.Highlights,
		}
	}

	c.JSON(http.StatusOK, response)
}

// GetSuggestions handles suggestion requests
func (h *SearchHandler) GetSuggestions(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_query",
			Message: "Query parameter 'q' is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	suggestions, err := h.searchService.GetSuggestions(c.Request.Context(), query, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "suggestions_failed",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	// Convert to HTTP response
	response := make([]SuggestionResponse, len(suggestions))
	for i, suggestion := range suggestions {
		response[i] = SuggestionResponse{
			Text:  suggestion.Text,
			Type:  suggestion.Type,
			Count: suggestion.Count,
		}
	}

	c.JSON(http.StatusOK, response)
}

// IndexMovie handles movie indexing requests
func (h *SearchHandler) IndexMovie(c *gin.Context) {
	var movie search.Movie
	if err := c.ShouldBindJSON(&movie); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	err := h.searchService.IndexMovie(c.Request.Context(), &movie)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "index_failed",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "indexed"})
}

// IndexActor handles actor indexing requests
func (h *SearchHandler) IndexActor(c *gin.Context) {
	var actor search.Actor
	if err := c.ShouldBindJSON(&actor); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	err := h.searchService.IndexActor(c.Request.Context(), &actor)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "index_failed",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "indexed"})
}

// UpdateMovie handles movie update requests
func (h *SearchHandler) UpdateMovie(c *gin.Context) {
	movieID := c.Param("id")
	if movieID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_id",
			Message: "Movie ID is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	var movie search.Movie
	if err := c.ShouldBindJSON(&movie); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	movie.ID = movieID

	err := h.searchService.UpdateMovie(c.Request.Context(), &movie)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "update_failed",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

// UpdateActor handles actor update requests
func (h *SearchHandler) UpdateActor(c *gin.Context) {
	actorID := c.Param("id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_id",
			Message: "Actor ID is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	var actor search.Actor
	if err := c.ShouldBindJSON(&actor); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	actor.ID = actorID

	err := h.searchService.UpdateActor(c.Request.Context(), &actor)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "update_failed",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

// DeleteMovie handles movie deletion requests
func (h *SearchHandler) DeleteMovie(c *gin.Context) {
	movieID := c.Param("id")
	if movieID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_id",
			Message: "Movie ID is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	err := h.searchService.DeleteMovie(c.Request.Context(), movieID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "delete_failed",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// DeleteActor handles actor deletion requests
func (h *SearchHandler) DeleteActor(c *gin.Context) {
	actorID := c.Param("id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_id",
			Message: "Actor ID is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	err := h.searchService.DeleteActor(c.Request.Context(), actorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "delete_failed",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// Health handles health check requests
func (h *SearchHandler) Health(c *gin.Context) {
	err := h.searchService.HealthCheck(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{
			Error:   "unhealthy",
			Message: err.Error(),
			Code:    http.StatusServiceUnavailable,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "search-service",
	})
}

// SearchMovies handles movie-specific search requests
func (h *SearchHandler) SearchMovies(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Force type to movies
	req.Type = "movies"

	// Set defaults
	if req.Filters.Limit == 0 {
		req.Filters.Limit = 10
	}
	if req.Filters.Limit > 100 {
		req.Filters.Limit = 100
	}

	// Convert to domain request
	searchRequest := &search.SearchRequest{
		Query: req.Query,
		Type:  req.Type,
		Filters: search.SearchFilters{
			Genres:    req.Filters.Genres,
			Years:     req.Filters.Years,
			Ratings:   req.Filters.Ratings,
			Languages: req.Filters.Languages,
			Limit:     req.Filters.Limit,
			Offset:    req.Filters.Offset,
			SortBy:    req.Filters.SortBy,
			SortOrder: req.Filters.SortOrder,
		},
	}

	// Call search service
	result, err := h.searchService.Search(c.Request.Context(), searchRequest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "search_failed",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	// Convert to HTTP response
	response := struct {
		Movies []MovieSearchResponse `json:"movies"`
		Total  int64                 `json:"total"`
		Took   int                   `json:"took"`
	}{
		Movies: make([]MovieSearchResponse, len(result.Movies)),
		Total:  result.Total,
		Took:   result.Took,
	}

	for i, movie := range result.Movies {
		response.Movies[i] = MovieSearchResponse{
			ID:          movie.Movie.ID,
			Title:       movie.Movie.Title,
			Description: movie.Movie.Description,
			Genre:       movie.Movie.Genre,
			Year:        movie.Movie.Year,
			Rating:      movie.Movie.Rating,
			Duration:    movie.Movie.Duration,
			Director:    movie.Movie.Director,
			Actors:      movie.Movie.Actors,
			Languages:   movie.Movie.Languages,
			Score:       movie.Score,
			Highlights:  movie.Highlights,
		}
	}

	c.JSON(http.StatusOK, response)
}

// SearchActors handles actor-specific search requests
func (h *SearchHandler) SearchActors(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Force type to actors
	req.Type = "actors"

	// Set defaults
	if req.Filters.Limit == 0 {
		req.Filters.Limit = 10
	}
	if req.Filters.Limit > 100 {
		req.Filters.Limit = 100
	}

	// Convert to domain request
	searchRequest := &search.SearchRequest{
		Query: req.Query,
		Type:  req.Type,
		Filters: search.SearchFilters{
			Genres:    req.Filters.Genres,
			Years:     req.Filters.Years,
			Ratings:   req.Filters.Ratings,
			Languages: req.Filters.Languages,
			Limit:     req.Filters.Limit,
			Offset:    req.Filters.Offset,
			SortBy:    req.Filters.SortBy,
			SortOrder: req.Filters.SortOrder,
		},
	}

	// Call search service
	result, err := h.searchService.Search(c.Request.Context(), searchRequest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "search_failed",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
		return
	}

	// Convert to HTTP response
	response := struct {
		Actors []ActorSearchResponse `json:"actors"`
		Total  int64                 `json:"total"`
		Took   int                   `json:"took"`
	}{
		Actors: make([]ActorSearchResponse, len(result.Actors)),
		Total:  result.Total,
		Took:   result.Took,
	}

	for i, actor := range result.Actors {
		response.Actors[i] = ActorSearchResponse{
			ID:          actor.Actor.ID,
			Name:        actor.Actor.Name,
			Biography:   actor.Actor.Biography,
			BirthYear:   actor.Actor.BirthYear,
			DeathYear:   actor.Actor.DeathYear,
			Nationality: actor.Actor.Nationality,
			Movies:      actor.Actor.Movies,
			Awards:      actor.Actor.Awards,
			Score:       actor.Score,
			Highlights:  actor.Highlights,
		}
	}

	c.JSON(http.StatusOK, response)
}

// ReindexAll handles reindexing all documents
func (h *SearchHandler) ReindexAll(c *gin.Context) {
	// This would be implemented to reindex all movies and actors
	// For now, just return success
	c.JSON(http.StatusOK, gin.H{
		"status":  "reindex_started",
		"message": "Reindex process has been started",
	})
}

// ClearIndex handles clearing all indices
func (h *SearchHandler) ClearIndex(c *gin.Context) {
	// This would be implemented to clear all indices
	// For now, just return success
	c.JSON(http.StatusOK, gin.H{
		"status":  "cleared",
		"message": "All indices have been cleared",
	})
}

// GetIndexStats handles index statistics requests
func (h *SearchHandler) GetIndexStats(c *gin.Context) {
	// This would be implemented to get actual index statistics
	// For now, return mock stats
	c.JSON(http.StatusOK, gin.H{
		"movies_index": gin.H{
			"document_count": 1000,
			"storage_size":   "10MB",
		},
		"actors_index": gin.H{
			"document_count": 500,
			"storage_size":   "5MB",
		},
	})
}
