package http

import (
	"github.com/gin-gonic/gin"
)

// Router configures HTTP routes for search service
type Router struct {
	searchHandler *SearchHandler
}

// NewRouter creates new HTTP router
func NewRouter(searchHandler *SearchHandler) *Router {
	return &Router{
		searchHandler: searchHandler,
	}
}

// SetupRoutes configures all HTTP routes
func (r *Router) SetupRoutes() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())

	// API versioning
	v1 := router.Group("/api/v1")
	{
		r.setupSearchRoutes(v1)
		r.setupIndexingRoutes(v1)
		r.setupManagementRoutes(v1)
	}

	// Health check
	router.GET("/health", r.searchHandler.Health)
	router.GET("/ready", r.searchHandler.Health)

	return router
}

// setupSearchRoutes configures search-related routes
func (r *Router) setupSearchRoutes(rg *gin.RouterGroup) {
	search := rg.Group("/search")
	{
		// Unified search
		search.POST("/", r.searchHandler.Search)

		// Specific searches
		search.POST("/movies", r.searchHandler.SearchMovies)
		search.POST("/actors", r.searchHandler.SearchActors)

		// Suggestions
		search.GET("/suggestions", r.searchHandler.GetSuggestions)
	}
}

// setupIndexingRoutes configures indexing routes
func (r *Router) setupIndexingRoutes(rg *gin.RouterGroup) {
	index := rg.Group("/index")
	{
		// Movie indexing
		index.POST("/movies", r.searchHandler.IndexMovie)
		index.PUT("/movies/:id", r.searchHandler.UpdateMovie)
		index.DELETE("/movies/:id", r.searchHandler.DeleteMovie)

		// Actor indexing
		index.POST("/actors", r.searchHandler.IndexActor)
		index.PUT("/actors/:id", r.searchHandler.UpdateActor)
		index.DELETE("/actors/:id", r.searchHandler.DeleteActor)
	}
}

// setupManagementRoutes configures management routes
func (r *Router) setupManagementRoutes(rg *gin.RouterGroup) {
	management := rg.Group("/admin")
	{
		// Admin-only routes (would need authentication middleware)
		management.POST("/reindex", r.searchHandler.ReindexAll)
		management.DELETE("/clear", r.searchHandler.ClearIndex)
		management.GET("/stats", r.searchHandler.GetIndexStats)
	}
}

// corsMiddleware configures CORS headers
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
