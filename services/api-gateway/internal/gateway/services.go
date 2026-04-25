package gateway

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"go.uber.org/zap"

	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"
)

// Services holds all downstream service clients
type Services struct {
	userService           *UserService
	recommendationService *RecommendationService
	authService           *AuthService
	movieService          *MovieService
	actorService          *ActorService
	searchService         *SearchService
	analyticsService      *AnalyticsService
	kafkaProducer         *messaging.Producer
	config                *config.ServiceConfig
}

// NewServices creates new service clients
func NewServices(cfg *config.ServiceConfig, kafkaProducer *messaging.Producer) *Services {
	return &Services{
		userService:           NewUserService(cfg, kafkaProducer),
		recommendationService: NewRecommendationService(cfg, kafkaProducer),
		authService:           NewAuthService(cfg, kafkaProducer),
		movieService:          NewMovieService(cfg, kafkaProducer),
		actorService:          NewActorService(cfg, kafkaProducer),
		searchService:         NewSearchService(cfg, kafkaProducer),
		analyticsService:      NewAnalyticsService(cfg, kafkaProducer),
		kafkaProducer:         kafkaProducer,
		config:                cfg,
	}
}

// GetUserService returns user service client
func (s *Services) GetUserService() *UserService {
	return s.userService
}

// GetRecommendationService returns recommendation service client
func (s *Services) GetRecommendationService() *RecommendationService {
	return s.recommendationService
}

// GetAuthService returns auth service client
func (s *Services) GetAuthService() *AuthService {
	return s.authService
}

// GetMovieService returns movie service client
func (s *Services) GetMovieService() *MovieService {
	return s.movieService
}

// GetActorService returns actor service client
func (s *Services) GetActorService() *ActorService {
	return s.actorService
}

// GetSearchService returns search service client
func (s *Services) GetSearchService() *SearchService {
	return s.searchService
}

// GetAnalyticsService returns analytics service client
func (s *Services) GetAnalyticsService() *AnalyticsService {
	return s.analyticsService
}

// ServiceClient represents a generic service client
type ServiceClient struct {
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
}

// NewServiceClient creates a new service client
func NewServiceClient(baseURL string, timeout time.Duration) *ServiceClient {
	return &ServiceClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		timeout: timeout,
	}
}

// Forward proxies an HTTP request to a downstream service.
func (c *ServiceClient) Forward(ctx context.Context, method, path string, query url.Values, body io.Reader, headers http.Header) (*http.Response, error) {
	targetURL := c.baseURL + path
	if encoded := query.Encode(); encoded != "" {
		targetURL += "?" + encoded
	}

	req, err := http.NewRequestWithContext(ctx, method, targetURL, body)
	if err != nil {
		return nil, err
	}

	for key, values := range headers {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	return c.httpClient.Do(req)
}

// UserService handles communication with User Service
type UserService struct {
	*ServiceClient
	kafkaProducer *messaging.Producer
}

// RecommendationService handles communication with Recommendation Service
type RecommendationService struct {
	*ServiceClient
	kafkaProducer *messaging.Producer
}

// AuthService handles communication with Auth Service
type AuthService struct {
	*ServiceClient
	kafkaProducer *messaging.Producer
}

// MovieService handles communication with Movie Service
type MovieService struct {
	*ServiceClient
	kafkaProducer *messaging.Producer
}

// ActorService handles communication with Actor Service
type ActorService struct {
	*ServiceClient
	kafkaProducer *messaging.Producer
}

// SearchService handles communication with Search Service
type SearchService struct {
	*ServiceClient
	kafkaProducer *messaging.Producer
}

// AnalyticsService handles communication with Analytics Service
type AnalyticsService struct {
	*ServiceClient
	kafkaProducer *messaging.Producer
}

// NewUserService creates a new user service client
func NewUserService(cfg *config.ServiceConfig, kafkaProducer *messaging.Producer) *UserService {
	userServiceURL := serviceURLFromEnv("USER_SERVICE_URL", fmt.Sprintf("http://user-service:%d", cfg.HTTP.Port))
	return &UserService{
		ServiceClient: NewServiceClient(userServiceURL, 30*time.Second),
		kafkaProducer: kafkaProducer,
	}
}

// NewRecommendationService creates a new recommendation service client
func NewRecommendationService(cfg *config.ServiceConfig, kafkaProducer *messaging.Producer) *RecommendationService {
	recommendationServiceURL := serviceURLFromEnv("RECOMMENDATION_SERVICE_URL", fmt.Sprintf("http://recommendation-service:%d", cfg.HTTP.Port))
	return &RecommendationService{
		ServiceClient: NewServiceClient(recommendationServiceURL, 30*time.Second),
		kafkaProducer: kafkaProducer,
	}
}

// NewAuthService creates a new auth service client
func NewAuthService(cfg *config.ServiceConfig, kafkaProducer *messaging.Producer) *AuthService {
	authServiceURL := serviceURLFromEnv("AUTH_SERVICE_URL", fmt.Sprintf("http://auth-service:%d", cfg.HTTP.Port))
	return &AuthService{
		ServiceClient: NewServiceClient(authServiceURL, 30*time.Second),
		kafkaProducer: kafkaProducer,
	}
}

// NewMovieService creates a new movie service client
func NewMovieService(cfg *config.ServiceConfig, kafkaProducer *messaging.Producer) *MovieService {
	movieServiceURL := serviceURLFromEnv("MOVIE_SERVICE_URL", fmt.Sprintf("http://movie-service:%d", cfg.HTTP.Port))
	return &MovieService{
		ServiceClient: NewServiceClient(movieServiceURL, 30*time.Second),
		kafkaProducer: kafkaProducer,
	}
}

// NewActorService creates a new actor service client
func NewActorService(cfg *config.ServiceConfig, kafkaProducer *messaging.Producer) *ActorService {
	actorServiceURL := serviceURLFromEnv("ACTOR_SERVICE_URL", fmt.Sprintf("http://actor-service:%d", cfg.HTTP.Port))
	return &ActorService{
		ServiceClient: NewServiceClient(actorServiceURL, 30*time.Second),
		kafkaProducer: kafkaProducer,
	}
}

// NewSearchService creates a new search service client
func NewSearchService(cfg *config.ServiceConfig, kafkaProducer *messaging.Producer) *SearchService {
	searchServiceURL := serviceURLFromEnv("SEARCH_SERVICE_URL", fmt.Sprintf("http://search-service:%d", cfg.HTTP.Port))
	return &SearchService{
		ServiceClient: NewServiceClient(searchServiceURL, 30*time.Second),
		kafkaProducer: kafkaProducer,
	}
}

// NewAnalyticsService creates a new analytics service client
func NewAnalyticsService(cfg *config.ServiceConfig, kafkaProducer *messaging.Producer) *AnalyticsService {
	analyticsServiceURL := serviceURLFromEnv("ANALYTICS_SERVICE_URL", fmt.Sprintf("http://analytics-service:%d", cfg.HTTP.Port))
	return &AnalyticsService{
		ServiceClient: NewServiceClient(analyticsServiceURL, 30*time.Second),
		kafkaProducer: kafkaProducer,
	}
}

// HealthCheck checks health of all downstream services
func (s *Services) HealthCheck(ctx context.Context) map[string]bool {
	health := make(map[string]bool)

	if s.userService != nil {
		health["user_service"] = s.checkServiceHealth(ctx, s.userService.baseURL+"/health")
	}
	if s.recommendationService != nil {
		health["recommendation_service"] = s.checkServiceHealth(ctx, s.recommendationService.baseURL+"/api/v1/health")
	}
	if s.authService != nil {
		health["auth_service"] = s.checkServiceHealth(ctx, s.authService.baseURL+"/api/v1/health")
	}
	if s.movieService != nil {
		health["movie_service"] = s.checkServiceHealth(ctx, s.movieService.baseURL+"/health")
	}
	if s.actorService != nil {
		health["actor_service"] = s.checkServiceHealth(ctx, s.actorService.baseURL+"/health")
	}
	if s.searchService != nil {
		health["search_service"] = s.checkServiceHealth(ctx, s.searchService.baseURL+"/health")
	}
	if s.analyticsService != nil {
		health["analytics_service"] = s.checkServiceHealth(ctx, s.analyticsService.baseURL+"/health")
	}

	return health
}

// checkServiceHealth checks health of a single service
func (s *Services) checkServiceHealth(ctx context.Context, healthURL string) bool {
	client := &http.Client{Timeout: 5 * time.Second}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
	if err != nil {
		logger.GetLogger().Error("Failed to create health check request",
			zap.Error(err),
			zap.String("url", healthURL),
		)
		return false
	}

	resp, err := client.Do(req)
	if err != nil {
		logger.GetLogger().Error("Health check request failed",
			zap.Error(err),
			zap.String("url", healthURL),
		)
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

// SendEvent sends event to Kafka
func (s *Services) SendEvent(ctx context.Context, topic, key string, event interface{}) error {
	if s.kafkaProducer == nil {
		return fmt.Errorf("kafka producer not initialized")
	}

	return s.kafkaProducer.Publish(ctx, topic, key, event, nil)
}

func serviceURLFromEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
