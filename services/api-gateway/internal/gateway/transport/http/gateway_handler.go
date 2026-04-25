package http

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"cinematique/services/api-gateway/internal/gateway"
	"cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/metrics"
)

// GatewayHandler handles HTTP requests for the API Gateway
type GatewayHandler struct {
	services         *gateway.Services
	jwtManager       *auth.JWTManager
	authMiddleware   *auth.AuthMiddleware
	metricsCollector *metrics.MetricsCollector
}

// NewGatewayHandler creates a new gateway handler
func NewGatewayHandler(
	services *gateway.Services,
	jwtManager *auth.JWTManager,
	authMiddleware *auth.AuthMiddleware,
	metricsCollector *metrics.MetricsCollector,
) *GatewayHandler {
	return &GatewayHandler{
		services:         services,
		jwtManager:       jwtManager,
		authMiddleware:   authMiddleware,
		metricsCollector: metricsCollector,
	}
}

// RegisterRoutes registers all gateway routes
func (h *GatewayHandler) RegisterRoutes(router *gin.Engine) {
	v1 := router.Group("/api/v1")
	{
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", h.RegisterUser)
			authGroup.POST("/login", h.LoginUser)
			authGroup.POST("/refresh", h.RefreshToken)
			authGroup.POST("/logout", h.LogoutUser)
			authGroup.POST("/forgot-password", h.ForgotPassword)
			authGroup.POST("/reset-password", h.ResetPassword)
			authGroup.GET("/verify-email/:token", h.VerifyEmail)
		}

		users := v1.Group("/users")
		users.Use(h.authMiddleware.RequireAuth())
		{
			users.GET("/profile", h.GetUserProfile)
			users.PUT("/profile", h.UpdateUserProfile)
			users.POST("/change-password", h.ChangePassword)
			users.DELETE("/account", h.DeleteAccount)
			users.GET("/activity", h.GetUserActivity)
		}

		adminUsers := v1.Group("/admin/users")
		adminUsers.Use(h.authMiddleware.RequireAuth())
		adminUsers.Use(h.authMiddleware.RequireRole("admin"))
		{
			adminUsers.GET("", h.ListUsers)
			adminUsers.GET("/:id", h.GetUserByID)
			adminUsers.PUT("/:id", h.UpdateUser)
			adminUsers.DELETE("/:id", h.DeleteUser)
			adminUsers.PUT("/:id/roles", h.UpdateUserRoles)
			adminUsers.PUT("/:id/status", h.UpdateUserStatus)
			adminUsers.GET("/stats", h.GetUserStats)
		}

		content := v1.Group("/content")
		{
			content.GET("/movies", h.ListMovies)
			content.GET("/movies/:id", h.GetMovie)
			content.GET("/movies/trending", h.GetTrendingMovies)
			content.GET("/movies/popular", h.GetPopularMovies)
			content.GET("/movies/upcoming", h.GetUpcomingMovies)
			content.GET("/movies/search", h.SearchMovies)

			content.GET("/tv-shows", h.ListTVShows)
			content.GET("/tv-shows/:id", h.GetTVShow)
			content.GET("/tv-shows/trending", h.GetTrendingTVShows)
			content.GET("/tv-shows/popular", h.GetPopularTVShows)

			content.GET("/genres", h.ListGenres)
			content.GET("/genres/:id", h.GetGenre)
			content.GET("/people", h.ListPeople)
			content.GET("/people/:id", h.GetPerson)
			content.GET("/discover", h.DiscoverContent)

			protectedContent := content.Group("")
			protectedContent.Use(h.authMiddleware.RequireAuth())
			{
				protectedContent.GET("/watchlist", h.GetUserWatchlist)
				protectedContent.POST("/watchlist", h.AddToWatchlist)
				protectedContent.PUT("/watchlist/:id", h.UpdateWatchlistItem)
				protectedContent.DELETE("/watchlist/:id", h.RemoveFromWatchlist)

				protectedContent.GET("/ratings", h.GetUserRatings)
				protectedContent.POST("/ratings", h.CreateRating)
				protectedContent.PUT("/ratings/:id", h.UpdateRating)
				protectedContent.DELETE("/ratings/:id", h.DeleteRating)

				protectedContent.GET("/my-recommendations", h.GetPersonalizedRecommendations)
				protectedContent.GET("/continue-watching", h.GetContinueWatching)
			}

			adminContent := content.Group("/admin")
			adminContent.Use(h.authMiddleware.RequireAuth())
			adminContent.Use(h.authMiddleware.RequireRole("admin"))
			{
				adminContent.POST("/movies", h.CreateMovie)
				adminContent.PUT("/movies/:id", h.UpdateMovie)
				adminContent.DELETE("/movies/:id", h.DeleteMovie)

				adminContent.POST("/tv-shows", h.CreateTVShow)
				adminContent.PUT("/tv-shows/:id", h.UpdateTVShow)
				adminContent.DELETE("/tv-shows/:id", h.DeleteTVShow)

				adminContent.POST("/genres", h.CreateGenre)
				adminContent.PUT("/genres/:id", h.UpdateGenre)
				adminContent.DELETE("/genres/:id", h.DeleteGenre)

				adminContent.POST("/people", h.CreatePerson)
				adminContent.PUT("/people/:id", h.UpdatePerson)
				adminContent.DELETE("/people/:id", h.DeletePerson)

				adminContent.GET("/stats", h.GetContentStats)
			}
		}

		recommendations := v1.Group("/recommendations")
		{
			recommendations.GET("/trending", h.GetTrendingContent)
			recommendations.GET("/popular", h.GetPopularContent)
			recommendations.GET("/similar/:content_id", h.GetSimilarContent)

			protectedRecs := recommendations.Group("")
			protectedRecs.Use(h.authMiddleware.RequireAuth())
			{
				protectedRecs.POST("/generate", h.GenerateRecommendations)
				protectedRecs.GET("/my", h.GetUserRecommendations)
				protectedRecs.POST("/:id/view", h.MarkRecommendationViewed)
				protectedRecs.POST("/:id/click", h.MarkRecommendationClicked)
				protectedRecs.POST("/feedback", h.AddRecommendationFeedback)

				protectedRecs.GET("/preferences", h.GetUserPreferences)
				protectedRecs.PUT("/preferences", h.UpdateUserPreferences)
			}

			adminRecs := recommendations.Group("/admin")
			adminRecs.Use(h.authMiddleware.RequireAuth())
			adminRecs.Use(h.authMiddleware.RequireRole("admin"))
			{
				adminRecs.GET("/stats", h.GetRecommendationStats)
				adminRecs.POST("/cleanup", h.CleanupExpiredRecommendations)
				adminRecs.GET("/models", h.GetMLModels)
				adminRecs.POST("/models", h.CreateMLModel)
				adminRecs.PUT("/models/:id", h.UpdateMLModel)
				adminRecs.DELETE("/models/:id", h.DeleteMLModel)
				adminRecs.POST("/models/:id/train", h.TrainMLModel)
			}
		}

		analyticsGroup := v1.Group("/analytics")
		{
			analyticsGroup.GET("/realtime", h.GetRealTimeAnalytics)
			analyticsGroup.GET("/realtime/users", h.GetLiveUserCount)
			analyticsGroup.GET("/realtime/movies", h.GetActiveMovies)
		}

		gatewayGroup := v1.Group("/gateway")
		gatewayGroup.Use(h.authMiddleware.RequireAuth())
		gatewayGroup.Use(h.authMiddleware.RequireRole("admin"))
		{
			gatewayGroup.GET("/services/health", h.GetServicesHealth)
			gatewayGroup.GET("/services/stats", h.GetServicesStats)
			gatewayGroup.POST("/services/restart/:service", h.RestartService)
			gatewayGroup.GET("/logs/:service", h.GetServiceLogs)
		}
	}
}

// HealthCheck checks the health of the gateway and downstream services
func (h *GatewayHandler) HealthCheck(c *gin.Context) {
	health := h.services.HealthCheck(c.Request.Context())

	allHealthy := true
	for _, healthy := range health {
		if !healthy {
			allHealthy = false
			break
		}
	}

	status := http.StatusOK
	if !allHealthy {
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, gin.H{
		"status":    "ok",
		"timestamp": time.Now(),
		"services":  health,
		"healthy":   allHealthy,
	})
}

// ReadinessCheck checks if the gateway is ready to serve traffic
func (h *GatewayHandler) ReadinessCheck(c *gin.Context) {
	health := h.services.HealthCheck(c.Request.Context())

	ready := false
	for _, healthy := range health {
		if healthy {
			ready = true
			break
		}
	}

	status := http.StatusOK
	if !ready {
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, gin.H{
		"status":    "ready",
		"timestamp": time.Now(),
		"ready":     ready,
		"services":  health,
	})
}

// MetricsEndpoint exposes Prometheus metrics
func (h *GatewayHandler) MetricsEndpoint(c *gin.Context) {
	if h.metricsCollector == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "metrics not available"})
		return
	}

	h.metricsCollector.GetMetricsHandler().ServeHTTP(c.Writer, c.Request)
}

func (h *GatewayHandler) RegisterUser(c *gin.Context) {
	h.proxyRequest(c, h.services.GetAuthService().ServiceClient, "/api/v1/auth/register")
}

func (h *GatewayHandler) LoginUser(c *gin.Context) {
	h.proxyRequest(c, h.services.GetAuthService().ServiceClient, "/api/v1/auth/login")
}

func (h *GatewayHandler) RefreshToken(c *gin.Context) {
	h.proxyRequest(c, h.services.GetAuthService().ServiceClient, "/api/v1/auth/refresh")
}

func (h *GatewayHandler) LogoutUser(c *gin.Context) {
	h.proxyRequest(c, h.services.GetAuthService().ServiceClient, "/api/v1/auth/logout")
}

func (h *GatewayHandler) ForgotPassword(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/forgot-password")
}

func (h *GatewayHandler) ResetPassword(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/reset-password")
}

func (h *GatewayHandler) VerifyEmail(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/verify-email", withQuery(c.Request.URL.Query(), "token", c.Param("token")))
}

func (h *GatewayHandler) GetUserProfile(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/me")
}

func (h *GatewayHandler) UpdateUserProfile(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/me")
}

func (h *GatewayHandler) ChangePassword(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/change-password")
}

func (h *GatewayHandler) DeleteAccount(c *gin.Context) {
	h.notImplemented(c, "delete account flow is not exposed by user-service yet")
}

func (h *GatewayHandler) GetUserActivity(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/activities")
}

func (h *GatewayHandler) ListUsers(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users")
}

func (h *GatewayHandler) GetUserByID(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/"+c.Param("id"))
}

func (h *GatewayHandler) UpdateUser(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/"+c.Param("id"))
}

func (h *GatewayHandler) DeleteUser(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/"+c.Param("id"))
}

func (h *GatewayHandler) UpdateUserRoles(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/"+c.Param("id")+"/roles")
}

func (h *GatewayHandler) UpdateUserStatus(c *gin.Context) {
	h.notImplemented(c, "status update requires activate/deactivate mapping")
}

func (h *GatewayHandler) GetUserStats(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/stats")
}

func (h *GatewayHandler) ListMovies(c *gin.Context) {
	h.proxyRequest(c, h.services.GetMovieService().ServiceClient, "/api/v1/movies")
}

func (h *GatewayHandler) GetMovie(c *gin.Context) {
	h.proxyRequest(c, h.services.GetMovieService().ServiceClient, "/api/v1/movies/"+c.Param("id"))
}

func (h *GatewayHandler) GetTrendingMovies(c *gin.Context) {
	h.proxyRequest(c, h.services.GetRecommendationService().ServiceClient, "/api/v1/recommendations/trending")
}

func (h *GatewayHandler) GetPopularMovies(c *gin.Context) {
	h.proxyRequest(c, h.services.GetMovieService().ServiceClient, "/api/v1/movies/popular")
}

func (h *GatewayHandler) GetUpcomingMovies(c *gin.Context) {
	h.notImplemented(c, "upcoming movies endpoint is not available in downstream services")
}

func (h *GatewayHandler) SearchMovies(c *gin.Context) {
	h.proxyRequest(c, h.services.GetSearchService().ServiceClient, "/api/v1/search/movies")
}

func (h *GatewayHandler) ListTVShows(c *gin.Context) {
	h.notImplemented(c, "tv show service is not implemented as a downstream service")
}

func (h *GatewayHandler) GetTVShow(c *gin.Context) {
	h.notImplemented(c, "tv show service is not implemented as a downstream service")
}

func (h *GatewayHandler) GetTrendingTVShows(c *gin.Context) {
	h.notImplemented(c, "tv show service is not implemented as a downstream service")
}

func (h *GatewayHandler) GetPopularTVShows(c *gin.Context) {
	h.notImplemented(c, "tv show service is not implemented as a downstream service")
}

func (h *GatewayHandler) ListGenres(c *gin.Context) {
	h.notImplemented(c, "genre listing endpoint is not exposed by downstream services")
}

func (h *GatewayHandler) GetGenre(c *gin.Context) {
	h.notImplemented(c, "genre endpoint is not exposed by downstream services")
}

func (h *GatewayHandler) ListPeople(c *gin.Context) {
	h.proxyRequest(c, h.services.GetActorService().ServiceClient, "/api/v1/actors")
}

func (h *GatewayHandler) GetPerson(c *gin.Context) {
	h.proxyRequest(c, h.services.GetActorService().ServiceClient, "/api/v1/actors/"+c.Param("id"))
}

func (h *GatewayHandler) DiscoverContent(c *gin.Context) {
	h.proxyRequest(c, h.services.GetSearchService().ServiceClient, "/api/v1/search")
}

func (h *GatewayHandler) GetUserWatchlist(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/"+h.getCurrentUserID(c)+"/favorites")
}

func (h *GatewayHandler) AddToWatchlist(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/"+h.getCurrentUserID(c)+"/favorites")
}

func (h *GatewayHandler) UpdateWatchlistItem(c *gin.Context) {
	h.notImplemented(c, "watchlist item update is not exposed by downstream services")
}

func (h *GatewayHandler) RemoveFromWatchlist(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/"+h.getCurrentUserID(c)+"/favorites/"+c.Param("id"))
}

func (h *GatewayHandler) GetUserRatings(c *gin.Context) {
	h.notImplemented(c, "ratings are not exposed by downstream services")
}

func (h *GatewayHandler) CreateRating(c *gin.Context) {
	h.notImplemented(c, "ratings are not exposed by downstream services")
}

func (h *GatewayHandler) UpdateRating(c *gin.Context) {
	h.notImplemented(c, "ratings are not exposed by downstream services")
}

func (h *GatewayHandler) DeleteRating(c *gin.Context) {
	h.notImplemented(c, "ratings are not exposed by downstream services")
}

func (h *GatewayHandler) GetPersonalizedRecommendations(c *gin.Context) {
	h.proxyRequest(c, h.services.GetRecommendationService().ServiceClient, "/api/v1/recommendations", withQuery(c.Request.URL.Query(), "user_id", h.getCurrentUserID(c)))
}

func (h *GatewayHandler) GetContinueWatching(c *gin.Context) {
	h.proxyRequest(c, h.services.GetUserService().ServiceClient, "/api/v1/users/"+h.getCurrentUserID(c)+"/history")
}

func (h *GatewayHandler) CreateMovie(c *gin.Context) {
	h.proxyRequest(c, h.services.GetMovieService().ServiceClient, "/api/v1/movies")
}

func (h *GatewayHandler) UpdateMovie(c *gin.Context) {
	h.proxyRequest(c, h.services.GetMovieService().ServiceClient, "/api/v1/movies/"+c.Param("id"))
}

func (h *GatewayHandler) DeleteMovie(c *gin.Context) {
	h.proxyRequest(c, h.services.GetMovieService().ServiceClient, "/api/v1/movies/"+c.Param("id"))
}

func (h *GatewayHandler) CreateTVShow(c *gin.Context) {
	h.notImplemented(c, "tv show service is not implemented as a downstream service")
}

func (h *GatewayHandler) UpdateTVShow(c *gin.Context) {
	h.notImplemented(c, "tv show service is not implemented as a downstream service")
}

func (h *GatewayHandler) DeleteTVShow(c *gin.Context) {
	h.notImplemented(c, "tv show service is not implemented as a downstream service")
}

func (h *GatewayHandler) CreateGenre(c *gin.Context) {
	h.notImplemented(c, "genre management is not exposed by downstream services")
}

func (h *GatewayHandler) UpdateGenre(c *gin.Context) {
	h.notImplemented(c, "genre management is not exposed by downstream services")
}

func (h *GatewayHandler) DeleteGenre(c *gin.Context) {
	h.notImplemented(c, "genre management is not exposed by downstream services")
}

func (h *GatewayHandler) CreatePerson(c *gin.Context) {
	h.proxyRequest(c, h.services.GetActorService().ServiceClient, "/api/v1/actors")
}

func (h *GatewayHandler) UpdatePerson(c *gin.Context) {
	h.proxyRequest(c, h.services.GetActorService().ServiceClient, "/api/v1/actors/"+c.Param("id"))
}

func (h *GatewayHandler) DeletePerson(c *gin.Context) {
	h.proxyRequest(c, h.services.GetActorService().ServiceClient, "/api/v1/actors/"+c.Param("id"))
}

func (h *GatewayHandler) GetContentStats(c *gin.Context) {
	h.proxyRequest(c, h.services.GetMovieService().ServiceClient, "/api/v1/movies/stats")
}

func (h *GatewayHandler) GetTrendingContent(c *gin.Context) {
	h.proxyRequest(c, h.services.GetRecommendationService().ServiceClient, "/api/v1/recommendations/trending")
}

func (h *GatewayHandler) GetPopularContent(c *gin.Context) {
	h.proxyRequest(c, h.services.GetMovieService().ServiceClient, "/api/v1/movies/popular")
}

func (h *GatewayHandler) GetSimilarContent(c *gin.Context) {
	h.proxyRequest(c, h.services.GetRecommendationService().ServiceClient, "/api/v1/recommendations/similar/"+c.Param("content_id"))
}

func (h *GatewayHandler) GenerateRecommendations(c *gin.Context) {
	h.proxyRequest(c, h.services.GetRecommendationService().ServiceClient, "/api/v1/interactions")
}

func (h *GatewayHandler) GetUserRecommendations(c *gin.Context) {
	h.proxyRequest(c, h.services.GetRecommendationService().ServiceClient, "/api/v1/recommendations", withQuery(c.Request.URL.Query(), "user_id", h.getCurrentUserID(c)))
}

func (h *GatewayHandler) MarkRecommendationViewed(c *gin.Context) {
	h.proxyRequest(c, h.services.GetRecommendationService().ServiceClient, "/api/v1/interactions")
}

func (h *GatewayHandler) MarkRecommendationClicked(c *gin.Context) {
	h.proxyRequest(c, h.services.GetRecommendationService().ServiceClient, "/api/v1/interactions")
}

func (h *GatewayHandler) AddRecommendationFeedback(c *gin.Context) {
	h.proxyRequest(c, h.services.GetRecommendationService().ServiceClient, "/api/v1/interactions")
}

func (h *GatewayHandler) GetUserPreferences(c *gin.Context) {
	h.notImplemented(c, "user preferences endpoint is not exposed by recommendation-service")
}

func (h *GatewayHandler) UpdateUserPreferences(c *gin.Context) {
	h.notImplemented(c, "user preferences endpoint is not exposed by recommendation-service")
}

func (h *GatewayHandler) GetRecommendationStats(c *gin.Context) {
	h.notImplemented(c, "recommendation stats endpoint is not exposed by recommendation-service")
}

func (h *GatewayHandler) GetRealTimeAnalytics(c *gin.Context) {
	h.proxyRequest(c, h.services.GetAnalyticsService().ServiceClient, "/api/v1/analytics/realtime")
}

func (h *GatewayHandler) GetLiveUserCount(c *gin.Context) {
	h.proxyRequest(c, h.services.GetAnalyticsService().ServiceClient, "/api/v1/analytics/realtime/users")
}

func (h *GatewayHandler) GetActiveMovies(c *gin.Context) {
	h.proxyRequest(c, h.services.GetAnalyticsService().ServiceClient, "/api/v1/analytics/realtime/movies")
}

func (h *GatewayHandler) CleanupExpiredRecommendations(c *gin.Context) {
	h.notImplemented(c, "recommendation cleanup endpoint is not exposed by recommendation-service")
}

func (h *GatewayHandler) GetMLModels(c *gin.Context) {
	h.notImplemented(c, "ml model management is not exposed by recommendation-service")
}

func (h *GatewayHandler) CreateMLModel(c *gin.Context) {
	h.notImplemented(c, "ml model management is not exposed by recommendation-service")
}

func (h *GatewayHandler) UpdateMLModel(c *gin.Context) {
	h.notImplemented(c, "ml model management is not exposed by recommendation-service")
}

func (h *GatewayHandler) DeleteMLModel(c *gin.Context) {
	h.notImplemented(c, "ml model management is not exposed by recommendation-service")
}

func (h *GatewayHandler) TrainMLModel(c *gin.Context) {
	h.notImplemented(c, "ml model management is not exposed by recommendation-service")
}

func (h *GatewayHandler) GetServicesHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"timestamp": time.Now(),
		"services":  h.services.HealthCheck(c.Request.Context()),
	})
}

func (h *GatewayHandler) GetServicesStats(c *gin.Context) {
	h.notImplemented(c, "service statistics collection is not implemented")
}

func (h *GatewayHandler) RestartService(c *gin.Context) {
	serviceName := c.Param("service")

	logger.GetLogger().Info("Service restart requested",
		zap.String("service", serviceName),
	)

	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   fmt.Sprintf("service %s restart is not implemented", serviceName),
		"service": serviceName,
	})
}

func (h *GatewayHandler) GetServiceLogs(c *gin.Context) {
	serviceName := c.Param("service")
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   fmt.Sprintf("service log retrieval for %s is not implemented", serviceName),
		"service": serviceName,
	})
}

func (h *GatewayHandler) getCurrentUserID(c *gin.Context) string {
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}

func (h *GatewayHandler) proxyRequest(c *gin.Context, client *gateway.ServiceClient, path string, queryOverride ...url.Values) {
	if client == nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "downstream service is not configured"})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(body))

	query := c.Request.URL.Query()
	if len(queryOverride) > 0 && queryOverride[0] != nil {
		query = queryOverride[0]
	}

	resp, err := client.Forward(c.Request.Context(), c.Request.Method, path, query, bytes.NewReader(body), h.forwardHeaders(c))
	if err != nil {
		logger.GetLogger().Error("Downstream proxy request failed",
			zap.Error(err),
			zap.String("path", path),
		)
		c.JSON(http.StatusBadGateway, gin.H{"error": "downstream service unavailable"})
		return
	}
	defer resp.Body.Close()

	h.copyResponseHeaders(c, resp.Header)
	c.Status(resp.StatusCode)
	_, _ = io.Copy(c.Writer, resp.Body)
}

func (h *GatewayHandler) forwardHeaders(c *gin.Context) http.Header {
	headers := make(http.Header)
	for key, values := range c.Request.Header {
		if strings.EqualFold(key, "Host") {
			continue
		}
		for _, value := range values {
			headers.Add(key, value)
		}
	}
	return headers
}

func (h *GatewayHandler) copyResponseHeaders(c *gin.Context, headers http.Header) {
	for key, values := range headers {
		if strings.EqualFold(key, "Content-Length") {
			continue
		}
		for _, value := range values {
			c.Writer.Header().Add(key, value)
		}
	}
}

func (h *GatewayHandler) notImplemented(c *gin.Context, message string) {
	c.JSON(http.StatusNotImplemented, gin.H{"error": message})
}

func withQuery(values url.Values, key, value string) url.Values {
	result := url.Values{}
	for k, existing := range values {
		for _, item := range existing {
			result.Add(k, item)
		}
	}
	if value != "" {
		result.Set(key, value)
	}
	return result
}
