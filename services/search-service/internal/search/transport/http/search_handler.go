package http

import (
	"net/http"
	"strconv"
	"time"

	"cinematique/services/search-service/internal/search/domain"
	"cinematique/services/search-service/internal/search/service"
	"cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// SearchHandler handles HTTP requests for search
type SearchHandler struct {
	searchService service.SearchService
	authMiddleware *auth.AuthMiddleware
}

// NewSearchHandler creates a new search handler
func NewSearchHandler(searchService service.SearchService, authMiddleware *auth.AuthMiddleware) *SearchHandler {
	return &SearchHandler{
		searchService: searchService,
		authMiddleware: authMiddleware,
	}
}

// SearchRequest represents a search request
type SearchRequest struct {
	Query    string         `json:"q" binding:"required"`
	Type     string         `json:"type" binding:"omitempty,oneof=movie actor all"`
	Page     int            `json:"page" binding:"omitempty,min=1"`
	PageSize int            `json:"page_size" binding:"omitempty,min=1,max=100"`
	Filters  *SearchFilters `json:"filters,omitempty"`
}

// SearchFilters represents search filters
type SearchFilters struct {
	Genre     *string  `json:"genre,omitempty"`
	MinYear   *int     `json:"min_year,omitempty"`
	MaxYear   *int     `json:"max_year,omitempty"`
	MinRating *float64 `json:"min_rating,omitempty"`
	MaxRating *float64 `json:"max_rating,omitempty"`
}

// SearchResponse represents a search response
type SearchResponse struct {
	Items        []interface{}             `json:"items"`
	Total        int                       `json:"total"`
	Page         int                       `json:"page"`
	PageSize     int                       `json:"page_size"`
	Aggregations *domain.SearchAggregation `json:"aggregations,omitempty"`
}

// SuggestRequest represents a suggestion request
type SuggestRequest struct {
	Query string `json:"q" binding:"required"`
	Limit int    `json:"limit" binding:"omitempty,min=1,max=20"`
}

// SuggestResponse represents a suggestion response
type SuggestResponse struct {
	Suggestions []string `json:"suggestions"`
	Query       string   `json:"query"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// RegisterRoutes registers search routes
func (h *SearchHandler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1/search")
	{
		api.GET("", h.Search)
		api.GET("/movies", h.SearchMovies)
		api.GET("/actors", h.SearchActors)
		api.GET("/suggest", h.GetSuggestions)
		api.GET("/aggregations", h.GetAggregations)
	}

	// Admin routes
	admin := api.Group("/admin")
	if h.authMiddleware != nil {
		admin.Use(h.authMiddleware.RequireRole("admin"))
	}
	{
		admin.POST("/movies/:id", h.IndexMovie)
		admin.POST("/actors/:id", h.IndexActor)
		admin.DELETE("/movies/:id", h.DeleteMovie)
		admin.DELETE("/actors/:id", h.DeleteActor)
		admin.POST("/movies/batch", h.IndexMoviesBatch)
		admin.POST("/actors/batch", h.IndexActorsBatch)
	}
}

// Search handles general search across all content types
func (h *SearchHandler) Search(c *gin.Context) {
	// Парсинг параметров запроса
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_query",
			Message: "Query parameter 'q' is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Парсинг типа поиска
	searchType := c.DefaultQuery("type", "all")
	if searchType == "" {
		searchType = "all"
	}

	// Парсинг пагинации
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// Парсинг фильтров
	filters := h.parseFilters(c)

	// Create search query
	searchQuery, err := domain.NewSearchQuery(query, searchType, page, pageSize)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_query",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	if filters != nil {
		h.applyFilters(searchQuery, filters)
	}

	// Perform search
	var result *domain.SearchResult
	switch searchType {
	case "movie":
		result, err = h.searchService.SearchMovies(c.Request.Context(), searchQuery)
	case "actor":
		result, err = h.searchService.SearchActors(c.Request.Context(), searchQuery)
	default:
		result, err = h.searchService.SearchAll(c.Request.Context(), searchQuery)
	}

	if err != nil {
		logger.GetLogger().Error("Search failed",
			zap.Error(err),
			zap.String("query", query),
			zap.String("type", searchType))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "search_failed",
			Message: "Search operation failed",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	// Build response
	items := make([]interface{}, len(result.Items()))
	for i, item := range result.Items() {
		items[i] = item
	}

	response := SearchResponse{
		Items:    items,
		Total:    result.Total(),
		Page:     result.Page(),
		PageSize: result.PageSize(),
	}

	c.JSON(http.StatusOK, response)
}

// SearchMovies handles movie-specific search
func (h *SearchHandler) SearchMovies(c *gin.Context) {
	h.searchByType(c, "movie")
}

// SearchActors handles actor-specific search
func (h *SearchHandler) SearchActors(c *gin.Context) {
	h.searchByType(c, "actor")
}

// GetSuggestions handles autocomplete suggestions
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

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit < 1 || limit > 20 {
		limit = 10
	}

	suggestions, err := h.searchService.GetSuggestions(c.Request.Context(), query, limit)
	if err != nil {
		logger.GetLogger().Error("Failed to get suggestions",
			zap.Error(err),
			zap.String("query", query))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "suggestions_failed",
			Message: "Failed to get suggestions",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	response := SuggestResponse{
		Suggestions: suggestions,
		Query:       query,
	}

	c.JSON(http.StatusOK, response)
}

// GetAggregations handles faceted search aggregations
func (h *SearchHandler) GetAggregations(c *gin.Context) {
	// Create a dummy query for aggregations
	query, err := domain.NewSearchQuery("*", "all", 1, 0)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_query",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	aggregations, err := h.searchService.GetAggregations(c.Request.Context(), query)
	if err != nil {
		logger.GetLogger().Error("Failed to get aggregations",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "aggregations_failed",
			Message: "Failed to get aggregations",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, aggregations)
}

// IndexMovie indexes a movie document
func (h *SearchHandler) IndexMovie(c *gin.Context) {
	movieID := c.Param("id")
	if movieID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_id",
			Message: "Movie ID is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	var movieData struct {
		Title  string  `json:"title"`
		Year   int     `json:"year"`
		Genre  string  `json:"genre"`
		Rating float64 `json:"rating"`
	}
	if err := c.ShouldBindJSON(&movieData); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_json",
			Message: "Invalid movie data",
			Code:    http.StatusBadRequest,
		})
		return
	}

	movie := domain.NewMovieItem(movieID, movieData.Title, movieData.Year, movieData.Genre, movieData.Rating)

	if err := h.searchService.IndexMovie(c.Request.Context(), movie); err != nil {
		logger.GetLogger().Error("Failed to index movie",
			zap.Error(err),
			zap.String("movie_id", movieID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "index_failed",
			Message: "Failed to index movie",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "indexed", "movie_id": movieID})
}

// IndexActor indexes an actor document
func (h *SearchHandler) IndexActor(c *gin.Context) {
	actorID := c.Param("id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_id",
			Message: "Actor ID is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	var actorData struct {
		Name      string `json:"name"`
		BirthDate string `json:"birth_date"`
		Biography string `json:"biography"`
	}
	if err := c.ShouldBindJSON(&actorData); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_json",
			Message: "Invalid actor data",
			Code:    http.StatusBadRequest,
		})
		return
	}

	birthDate, _ := time.Parse("2006-01-02", actorData.BirthDate)
	actor := domain.NewActorItem(actorID, actorData.Name, birthDate, actorData.Biography)

	if err := h.searchService.IndexActor(c.Request.Context(), actor); err != nil {
		logger.GetLogger().Error("Failed to index actor",
			zap.Error(err),
			zap.String("actor_id", actorID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "index_failed",
			Message: "Failed to index actor",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "indexed", "actor_id": actorID})
}

// DeleteMovie deletes a movie from the search index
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

	if err := h.searchService.DeleteMovie(c.Request.Context(), movieID); err != nil {
		logger.GetLogger().Error("Failed to delete movie from search",
			zap.Error(err),
			zap.String("movie_id", movieID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "delete_failed",
			Message: "Failed to delete movie",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted", "movie_id": movieID})
}

// DeleteActor deletes an actor from the search index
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

	if err := h.searchService.DeleteActor(c.Request.Context(), actorID); err != nil {
		logger.GetLogger().Error("Failed to delete actor from search",
			zap.Error(err),
			zap.String("actor_id", actorID))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "delete_failed",
			Message: "Failed to delete actor",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted", "actor_id": actorID})
}

// IndexMoviesBatch indexes multiple movies
func (h *SearchHandler) IndexMoviesBatch(c *gin.Context) {
	var moviesData []struct {
		ID     string  `json:"id"`
		Title  string  `json:"title"`
		Year   int     `json:"year"`
		Genre  string  `json:"genre"`
		Rating float64 `json:"rating"`
	}
	if err := c.ShouldBindJSON(&moviesData); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_json",
			Message: "Invalid movies data",
			Code:    http.StatusBadRequest,
		})
		return
	}

	if len(moviesData) == 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "empty_batch",
			Message: "No movies provided",
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Convert to domain objects
	moviePointers := make([]*domain.MovieItem, len(moviesData))
	for i, data := range moviesData {
		moviePointers[i] = domain.NewMovieItem(data.ID, data.Title, data.Year, data.Genre, data.Rating)
	}

	if err := h.searchService.IndexMoviesBatch(c.Request.Context(), moviePointers); err != nil {
		logger.GetLogger().Error("Failed to index movies batch",
			zap.Error(err),
			zap.Int("movies_count", len(moviesData)))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "batch_index_failed",
			Message: "Failed to index movies batch",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":       "indexed",
		"movies_count": len(moviesData),
	})
}

// IndexActorsBatch indexes multiple actors
func (h *SearchHandler) IndexActorsBatch(c *gin.Context) {
	var actorsData []struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		BirthDate string `json:"birth_date"`
		Biography string `json:"biography"`
	}
	if err := c.ShouldBindJSON(&actorsData); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_json",
			Message: "Invalid actors data",
			Code:    http.StatusBadRequest,
		})
		return
	}

	if len(actorsData) == 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "empty_batch",
			Message: "No actors provided",
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Convert to domain objects
	actorPointers := make([]*domain.ActorItem, len(actorsData))
	for i, data := range actorsData {
		birthDate, _ := time.Parse("2006-01-02", data.BirthDate)
		actorPointers[i] = domain.NewActorItem(data.ID, data.Name, birthDate, data.Biography)
	}

	if err := h.searchService.IndexActorsBatch(c.Request.Context(), actorPointers); err != nil {
		logger.GetLogger().Error("Failed to index actors batch",
			zap.Error(err),
			zap.Int("actors_count", len(actorsData)))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "batch_index_failed",
			Message: "Failed to index actors batch",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":       "indexed",
		"actors_count": len(actorsData),
	})
}

// Helper methods

func (h *SearchHandler) searchByType(c *gin.Context, searchType string) {
	// Парсинг параметров запроса
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "missing_query",
			Message: "Query parameter 'q' is required",
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Парсинг пагинации
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// Парсинг фильтров
	filters := h.parseFilters(c)

	// Create search query
	searchQuery, err := domain.NewSearchQuery(query, searchType, page, pageSize)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_query",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	if filters != nil {
		h.applyFilters(searchQuery, filters)
	}

	// Perform search
	var result *domain.SearchResult
	if searchType == "movie" {
		result, err = h.searchService.SearchMovies(c.Request.Context(), searchQuery)
	} else {
		result, err = h.searchService.SearchActors(c.Request.Context(), searchQuery)
	}

	if err != nil {
		logger.GetLogger().Error("Search failed",
			zap.Error(err),
			zap.String("query", query),
			zap.String("type", searchType))

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "search_failed",
			Message: "Search operation failed",
			Code:    http.StatusInternalServerError,
		})
		return
	}

	// Build response
	items := make([]interface{}, len(result.Items()))
	for i, item := range result.Items() {
		items[i] = item
	}

	response := SearchResponse{
		Items:    items,
		Total:    result.Total(),
		Page:     result.Page(),
		PageSize: result.PageSize(),
	}

	c.JSON(http.StatusOK, response)
}

func (h *SearchHandler) parseFilters(c *gin.Context) *domain.SearchFilter {
	filters := domain.NewSearchFilter()
	hasFilters := false

	// Парсинг фильтра жанра
	if genre := c.Query("genre"); genre != "" {
		filters.AddGenre(genre)
		hasFilters = true
	}

	// Парсинг диапазона лет
	minYearStr := c.Query("min_year")
	maxYearStr := c.Query("max_year")
	if minYearStr != "" || maxYearStr != "" {
		minYear, _ := strconv.Atoi(minYearStr)
		maxYear, _ := strconv.Atoi(maxYearStr)
		if maxYear == 0 {
			maxYear = 9999
		}
		filters.SetYearRange(minYear, maxYear)
		hasFilters = true
	}

	// Парсинг диапазона рейтинга
	minRatingStr := c.Query("min_rating")
	maxRatingStr := c.Query("max_rating")
	if minRatingStr != "" || maxRatingStr != "" {
		minRating, _ := strconv.ParseFloat(minRatingStr, 64)
		maxRating, _ := strconv.ParseFloat(maxRatingStr, 64)
		if maxRating == 0 {
			maxRating = 10.0
		}
		filters.SetRatingRange(minRating, maxRating)
		hasFilters = true
	}

	// Return nil if no filters are set
	if !hasFilters {
		return nil
	}

	return filters
}

func (h *SearchHandler) applyFilters(query *domain.SearchQuery, filters *domain.SearchFilter) {
	// Filters are already part of the query through Filters() method
	// This is a placeholder for any additional filter application logic
}
