package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"cinematique/services/analytics-service/internal/analytics/domain"
	"cinematique/services/analytics-service/internal/analytics/service"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"

	"go.uber.org/zap"
)

// AnalyticsEventHandler handles Kafka events for analytics
type AnalyticsEventHandler struct {
	analyticsService service.AnalyticsService
}

// NewAnalyticsEventHandler creates a new analytics event handler
func NewAnalyticsEventHandler(analyticsService service.AnalyticsService) *AnalyticsEventHandler {
	return &AnalyticsEventHandler{
		analyticsService: analyticsService,
	}
}

// RegisterHandlers registers event handlers with the Kafka consumer
func (h *AnalyticsEventHandler) RegisterHandlers(consumer messaging.Consumer) {
	// Register movie events handler
	consumer.RegisterHandler("movie-events", h.handleMovieEvent)
	consumer.RegisterHandler("movie-views", h.handleMovieEvent)

	// Register user events handler
	consumer.RegisterHandler("user-events", h.handleUserEvent)

	// Register recommendation events handler
	consumer.RegisterHandler("recommendation-events", h.handleRecommendationEvent)

	// Register rating events handler
	consumer.RegisterHandler("rating-events", h.handleRatingEvent)

	// Register favorite events handler
	consumer.RegisterHandler("favorite-events", h.handleFavoriteEvent)

	// Register search events handler
	consumer.RegisterHandler("search-events", h.handleSearchEvent)
}

// MovieEvent represents a movie-related event
type MovieEvent struct {
	EventID   string                 `json:"event_id"`
	EventType string                 `json:"event_type"`
	Type      string                 `json:"type"`
	MovieID   string                 `json:"movie_id"`
	UserID    string                 `json:"user_id,omitempty"`
	Timestamp interface{}            `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// UserEvent represents a user-related event
type UserEvent struct {
	EventID   string                 `json:"event_id"`
	EventType string                 `json:"event_type"`
	UserID    string                 `json:"user_id"`
	SessionID string                 `json:"session_id"`
	Timestamp int64                  `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// RecommendationEvent represents a recommendation-related event
type RecommendationEvent struct {
	EventID          string                 `json:"event_id"`
	EventType        string                 `json:"event_type"`
	UserID           string                 `json:"user_id,omitempty"`
	RecommendationID string                 `json:"recommendation_id"`
	ContentType      string                 `json:"content_type"`
	ContentID        string                 `json:"content_id"`
	Timestamp        int64                  `json:"timestamp"`
	Data             map[string]interface{} `json:"data"`
}

// RatingEvent represents a rating-related event
type RatingEvent struct {
	EventID   string                 `json:"event_id"`
	EventType string                 `json:"event_type"`
	UserID    string                 `json:"user_id,omitempty"`
	MovieID   string                 `json:"movie_id"`
	Rating    float64                `json:"rating"`
	Timestamp int64                  `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// FavoriteEvent represents a favorite-related event
type FavoriteEvent struct {
	EventID   string                 `json:"event_id"`
	EventType string                 `json:"event_type"`
	Type      string                 `json:"type"`
	UserID    string                 `json:"user_id,omitempty"`
	MovieID   string                 `json:"movie_id"`
	Timestamp interface{}            `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// SearchEvent represents a search-related event
type SearchEvent struct {
	EventID   string                 `json:"event_id"`
	EventType string                 `json:"event_type"`
	UserID    string                 `json:"user_id,omitempty"`
	Query     string                 `json:"query"`
	Timestamp int64                  `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// handleMovieEvent processes movie-related events
func (h *AnalyticsEventHandler) handleMovieEvent(ctx context.Context, msg *messaging.Message) error {
	// Extract message value as bytes
	var messageBytes []byte
	switch v := msg.Value.(type) {
	case []byte:
		messageBytes = v
	case string:
		messageBytes = []byte(v)
	default:
		messageBytes, _ = json.Marshal(v)
	}

	var event MovieEvent
	if err := json.Unmarshal(messageBytes, &event); err != nil {
		logger.GetLogger().Error("Failed to unmarshal movie event",
			zap.Error(err),
			zap.ByteString("message", messageBytes))
		return fmt.Errorf("failed to unmarshal movie event: %w", err)
	}
	event.Data = h.normalizeEventData(event.Data, messageBytes)

	logger.GetLogger().Info("Processing movie event",
		zap.String("event_id", event.EventID),
		zap.String("event_type", h.movieEventType(&event)),
		zap.String("movie_id", event.MovieID))

	switch h.movieEventType(&event) {
	case "movie_viewed", "movie-view":
		return h.handleMovieViewedEvent(ctx, &event)
	case "movie_completed":
		return h.handleMovieCompletedEvent(ctx, &event)
	case "movie_created", "movie_updated", "movie-created", "movie-updated":
		// These events don't require analytics processing
		return nil
	default:
		logger.GetLogger().Warn("Unknown movie event type",
			zap.String("event_type", h.movieEventType(&event)))
		return nil
	}
}

// handleUserEvent processes user-related events
func (h *AnalyticsEventHandler) handleUserEvent(ctx context.Context, msg *messaging.Message) error {
	var messageBytes []byte
	switch v := msg.Value.(type) {
	case []byte:
		messageBytes = v
	case string:
		messageBytes = []byte(v)
	default:
		messageBytes, _ = json.Marshal(v)
	}

	var event UserEvent
	if err := json.Unmarshal(messageBytes, &event); err != nil {
		logger.GetLogger().Error("Failed to unmarshal user event",
			zap.Error(err),
			zap.ByteString("message", messageBytes))
		return fmt.Errorf("failed to unmarshal user event: %w", err)
	}

	logger.GetLogger().Info("Processing user event",
		zap.String("event_id", event.EventID),
		zap.String("event_type", event.EventType),
		zap.String("user_id", event.UserID))

	switch event.EventType {
	case "user_login", "user_logout", "user_session_started", "user_session_ended":
		return h.handleUserSessionEvent(ctx, &event)
	case "user_registered":
		// Registration events might be tracked separately
		return nil
	default:
		logger.GetLogger().Warn("Unknown user event type",
			zap.String("event_type", event.EventType))
		return nil
	}
}

// handleRecommendationEvent processes recommendation-related events
func (h *AnalyticsEventHandler) handleRecommendationEvent(ctx context.Context, msg *messaging.Message) error {
	var messageBytes []byte
	switch v := msg.Value.(type) {
	case []byte:
		messageBytes = v
	case string:
		messageBytes = []byte(v)
	default:
		messageBytes, _ = json.Marshal(v)
	}

	var event RecommendationEvent
	if err := json.Unmarshal(messageBytes, &event); err != nil {
		logger.GetLogger().Error("Failed to unmarshal recommendation event",
			zap.Error(err),
			zap.ByteString("message", messageBytes))
		return fmt.Errorf("failed to unmarshal recommendation event: %w", err)
	}

	logger.GetLogger().Info("Processing recommendation event",
		zap.String("event_id", event.EventID),
		zap.String("event_type", event.EventType),
		zap.String("recommendation_id", event.RecommendationID))

	switch event.EventType {
	case "recommendation_clicked", "recommendation_viewed", "recommendation_dismissed":
		return h.handleRecommendationInteractionEvent(ctx, &event)
	default:
		logger.GetLogger().Warn("Unknown recommendation event type",
			zap.String("event_type", event.EventType))
		return nil
	}
}

// handleRatingEvent processes rating-related events
func (h *AnalyticsEventHandler) handleRatingEvent(ctx context.Context, msg *messaging.Message) error {
	var messageBytes []byte
	switch v := msg.Value.(type) {
	case []byte:
		messageBytes = v
	case string:
		messageBytes = []byte(v)
	default:
		messageBytes, _ = json.Marshal(v)
	}

	var event RatingEvent
	if err := json.Unmarshal(messageBytes, &event); err != nil {
		logger.GetLogger().Error("Failed to unmarshal rating event",
			zap.Error(err),
			zap.ByteString("message", messageBytes))
		return fmt.Errorf("failed to unmarshal rating event: %w", err)
	}

	logger.GetLogger().Info("Processing rating event",
		zap.String("event_id", event.EventID),
		zap.String("event_type", event.EventType),
		zap.String("movie_id", event.MovieID))

	switch event.EventType {
	case "rating_given", "rating_updated", "rating_deleted":
		return h.handleRatingChangeEvent(ctx, &event)
	default:
		logger.GetLogger().Warn("Unknown rating event type",
			zap.String("event_type", event.EventType))
		return nil
	}
}

// handleFavoriteEvent processes favorite-related events
func (h *AnalyticsEventHandler) handleFavoriteEvent(ctx context.Context, msg *messaging.Message) error {
	var messageBytes []byte
	switch v := msg.Value.(type) {
	case []byte:
		messageBytes = v
	case string:
		messageBytes = []byte(v)
	default:
		messageBytes, _ = json.Marshal(v)
	}

	var event FavoriteEvent
	if err := json.Unmarshal(messageBytes, &event); err != nil {
		logger.GetLogger().Error("Failed to unmarshal favorite event",
			zap.Error(err),
			zap.ByteString("message", messageBytes))
		return fmt.Errorf("failed to unmarshal favorite event: %w", err)
	}
	event.Data = h.normalizeEventData(event.Data, messageBytes)

	logger.GetLogger().Info("Processing favorite event",
		zap.String("event_id", event.EventID),
		zap.String("event_type", event.EventType),
		zap.String("movie_id", event.MovieID))

	switch h.favoriteEventType(&event) {
	case "favorite_added", "favorite_removed", "favorite_add", "favorite_remove":
		return h.handleFavoriteChangeEvent(ctx, &event)
	default:
		logger.GetLogger().Warn("Unknown favorite event type",
			zap.String("event_type", h.favoriteEventType(&event)))
		return nil
	}
}

// handleSearchEvent processes search-related events
func (h *AnalyticsEventHandler) handleSearchEvent(ctx context.Context, msg *messaging.Message) error {
	var messageBytes []byte
	switch v := msg.Value.(type) {
	case []byte:
		messageBytes = v
	case string:
		messageBytes = []byte(v)
	default:
		messageBytes, _ = json.Marshal(v)
	}

	var event SearchEvent
	if err := json.Unmarshal(messageBytes, &event); err != nil {
		logger.GetLogger().Error("Failed to unmarshal search event",
			zap.Error(err),
			zap.ByteString("message", messageBytes))
		return fmt.Errorf("failed to unmarshal search event: %w", err)
	}

	logger.GetLogger().Info("Processing search event",
		zap.String("event_id", event.EventID),
		zap.String("event_type", event.EventType),
		zap.String("query", event.Query))

	switch event.EventType {
	case "search_performed", "search_result_clicked":
		return h.handleSearchInteractionEvent(ctx, &event)
	default:
		logger.GetLogger().Warn("Unknown search event type",
			zap.String("event_type", event.EventType))
		return nil
	}
}

// Specific event handlers

func (h *AnalyticsEventHandler) handleMovieViewedEvent(ctx context.Context, event *MovieEvent) error {
	// Extract view data from event
	viewData := h.extractViewData(event.Data)

	analyticsEvent := domain.NewMovieViewEvent(
		event.UserID,
		event.MovieID,
		viewData.IPAddress,
		viewData.UserAgent,
		viewData.Quality,
		viewData.DeviceType,
		viewData.Duration,
		viewData.Completed,
	)

	if err := h.analyticsService.ProcessMovieView(ctx, analyticsEvent); err != nil {
		return fmt.Errorf("failed to process movie view event: %w", err)
	}

	logger.GetLogger().Info("Movie view event processed",
		zap.String("event_id", event.EventID),
		zap.String("movie_id", event.MovieID))

	return nil
}

func (h *AnalyticsEventHandler) handleMovieCompletedEvent(ctx context.Context, event *MovieEvent) error {
	viewData := h.extractViewData(event.Data)

	analyticsEvent := domain.NewMovieViewEvent(
		event.UserID,
		event.MovieID,
		viewData.IPAddress,
		viewData.UserAgent,
		viewData.Quality,
		viewData.DeviceType,
		viewData.Duration,
		true,
	)

	if err := h.analyticsService.ProcessMovieView(ctx, analyticsEvent); err != nil {
		return fmt.Errorf("failed to process movie completed event: %w", err)
	}

	logger.GetLogger().Info("Movie completion event processed",
		zap.String("event_id", event.EventID),
		zap.String("movie_id", event.MovieID))

	return nil
}

func (h *AnalyticsEventHandler) handleUserSessionEvent(ctx context.Context, event *UserEvent) error {
	// Extract session data from event
	sessionData := h.extractSessionData(event.Data)

	analyticsEvent := domain.NewUserSessionEvent(
		event.UserID,
		event.SessionID,
		event.EventType,
		sessionData.IPAddress,
		sessionData.UserAgent,
		sessionData.Referrer,
		sessionData.Page,
	)

	if sessionData.Duration > 0 {
		analyticsEvent.Duration = sessionData.Duration
	}

	if err := h.analyticsService.ProcessUserSession(ctx, analyticsEvent); err != nil {
		return fmt.Errorf("failed to process user session event: %w", err)
	}

	logger.GetLogger().Info("User session event processed",
		zap.String("event_id", event.EventID),
		zap.String("user_id", event.UserID))

	return nil
}

func (h *AnalyticsEventHandler) handleRecommendationInteractionEvent(ctx context.Context, event *RecommendationEvent) error {
	// Extract recommendation data from event
	recData := h.extractRecommendationData(event.Data)

	analyticsEvent := domain.NewRecommendationEvent(
		event.UserID,
		event.RecommendationID,
		event.ContentType,
		event.ContentID,
		event.EventType,
		recData.IPAddress,
		recData.UserAgent,
		recData.Algorithm,
	)

	if err := h.analyticsService.ProcessRecommendation(ctx, analyticsEvent); err != nil {
		return fmt.Errorf("failed to process recommendation event: %w", err)
	}

	logger.GetLogger().Info("Recommendation event processed",
		zap.String("event_id", event.EventID),
		zap.String("recommendation_id", event.RecommendationID))

	return nil
}

func (h *AnalyticsEventHandler) handleRatingChangeEvent(ctx context.Context, event *RatingEvent) error {
	// Extract rating data from event
	ratingData := h.extractRatingData(event.Data)

	analyticsEvent := domain.NewRatingEvent(
		event.UserID,
		event.MovieID,
		ratingData.IPAddress,
		ratingData.UserAgent,
		event.Rating,
		ratingData.PreviousRating,
	)

	if err := h.analyticsService.ProcessRating(ctx, analyticsEvent); err != nil {
		return fmt.Errorf("failed to process rating event: %w", err)
	}

	logger.GetLogger().Info("Rating event processed",
		zap.String("event_id", event.EventID),
		zap.String("movie_id", event.MovieID))

	return nil
}

func (h *AnalyticsEventHandler) handleFavoriteChangeEvent(ctx context.Context, event *FavoriteEvent) error {
	// Extract favorite data from event
	favoriteData := h.extractFavoriteData(event.Data)

	analyticsEvent := domain.NewFavoriteEvent(
		event.UserID,
		event.MovieID,
		h.favoriteEventType(event),
		favoriteData.IPAddress,
		favoriteData.UserAgent,
	)

	if err := h.analyticsService.ProcessFavorite(ctx, analyticsEvent); err != nil {
		return fmt.Errorf("failed to process favorite event: %w", err)
	}

	logger.GetLogger().Info("Favorite event processed",
		zap.String("event_id", event.EventID),
		zap.String("movie_id", event.MovieID))

	return nil
}

func (h *AnalyticsEventHandler) handleSearchInteractionEvent(ctx context.Context, event *SearchEvent) error {
	// Extract search data from event
	searchData := h.extractSearchData(event.Data)

	analyticsEvent := domain.NewMovieSearchEvent(
		event.UserID,
		event.Query,
		searchData.IPAddress,
		searchData.UserAgent,
		searchData.Filters,
		searchData.Results,
		searchData.Clicked,
	)

	if err := h.analyticsService.ProcessMovieSearch(ctx, analyticsEvent); err != nil {
		return fmt.Errorf("failed to process search event: %w", err)
	}

	logger.GetLogger().Info("Search event processed",
		zap.String("event_id", event.EventID),
		zap.String("query", event.Query))

	return nil
}

func (h *AnalyticsEventHandler) movieEventType(event *MovieEvent) string {
	if event.EventType != "" {
		return event.EventType
	}
	return event.Type
}

func (h *AnalyticsEventHandler) favoriteEventType(event *FavoriteEvent) string {
	if event.EventType != "" {
		return event.EventType
	}
	return event.Type
}

func (h *AnalyticsEventHandler) normalizeEventData(current map[string]interface{}, messageBytes []byte) map[string]interface{} {
	if len(current) > 0 {
		return current
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(messageBytes, &raw); err != nil {
		return current
	}

	data := make(map[string]interface{}, len(raw))
	for key, value := range raw {
		switch key {
		case "event_id", "event_type", "type", "movie_id", "user_id", "timestamp", "data":
			continue
		default:
			data[key] = value
		}
	}

	return data
}

// Helper structs and functions

type ViewData struct {
	IPAddress  string `json:"ip_address"`
	UserAgent  string `json:"user_agent"`
	Quality    string `json:"quality"`
	DeviceType string `json:"device_type"`
	Duration   int    `json:"duration"`
	Completed  bool   `json:"completed"`
}

type SessionData struct {
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
	Referrer  string `json:"referrer"`
	Page      string `json:"page"`
	Duration  int    `json:"duration"`
}

type RecommendationData struct {
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
	Algorithm string `json:"algorithm"`
}

type RatingData struct {
	IPAddress      string  `json:"ip_address"`
	UserAgent      string  `json:"user_agent"`
	PreviousRating float64 `json:"previous_rating"`
}

type FavoriteData struct {
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
}

type SearchData struct {
	IPAddress string                 `json:"ip_address"`
	UserAgent string                 `json:"user_agent"`
	Filters   map[string]interface{} `json:"filters"`
	Results   int                    `json:"results"`
	Clicked   string                 `json:"clicked"`
}

func (h *AnalyticsEventHandler) extractViewData(data map[string]interface{}) ViewData {
	viewData := ViewData{}

	if ipAddress, ok := data["ip_address"].(string); ok {
		viewData.IPAddress = ipAddress
	}

	if userAgent, ok := data["user_agent"].(string); ok {
		viewData.UserAgent = userAgent
	}

	if quality, ok := data["quality"].(string); ok {
		viewData.Quality = quality
	}

	if deviceType, ok := data["device_type"].(string); ok {
		viewData.DeviceType = deviceType
	}

	if duration, ok := data["duration"].(float64); ok {
		viewData.Duration = int(duration)
	}

	if completed, ok := data["completed"].(bool); ok {
		viewData.Completed = completed
	}

	return viewData
}

func (h *AnalyticsEventHandler) extractSessionData(data map[string]interface{}) SessionData {
	sessionData := SessionData{}

	if ipAddress, ok := data["ip_address"].(string); ok {
		sessionData.IPAddress = ipAddress
	}

	if userAgent, ok := data["user_agent"].(string); ok {
		sessionData.UserAgent = userAgent
	}

	if referrer, ok := data["referrer"].(string); ok {
		sessionData.Referrer = referrer
	}

	if page, ok := data["page"].(string); ok {
		sessionData.Page = page
	}

	if duration, ok := data["duration"].(float64); ok {
		sessionData.Duration = int(duration)
	}

	return sessionData
}

func (h *AnalyticsEventHandler) extractRecommendationData(data map[string]interface{}) RecommendationData {
	recData := RecommendationData{}

	if ipAddress, ok := data["ip_address"].(string); ok {
		recData.IPAddress = ipAddress
	}

	if userAgent, ok := data["user_agent"].(string); ok {
		recData.UserAgent = userAgent
	}

	if algorithm, ok := data["algorithm"].(string); ok {
		recData.Algorithm = algorithm
	}

	return recData
}

func (h *AnalyticsEventHandler) extractRatingData(data map[string]interface{}) RatingData {
	ratingData := RatingData{}

	if ipAddress, ok := data["ip_address"].(string); ok {
		ratingData.IPAddress = ipAddress
	}

	if userAgent, ok := data["user_agent"].(string); ok {
		ratingData.UserAgent = userAgent
	}

	if previousRating, ok := data["previous_rating"].(float64); ok {
		ratingData.PreviousRating = previousRating
	}

	return ratingData
}

func (h *AnalyticsEventHandler) extractFavoriteData(data map[string]interface{}) FavoriteData {
	favoriteData := FavoriteData{}

	if ipAddress, ok := data["ip_address"].(string); ok {
		favoriteData.IPAddress = ipAddress
	}

	if userAgent, ok := data["user_agent"].(string); ok {
		favoriteData.UserAgent = userAgent
	}

	return favoriteData
}

func (h *AnalyticsEventHandler) extractSearchData(data map[string]interface{}) SearchData {
	searchData := SearchData{}

	if ipAddress, ok := data["ip_address"].(string); ok {
		searchData.IPAddress = ipAddress
	}

	if userAgent, ok := data["user_agent"].(string); ok {
		searchData.UserAgent = userAgent
	}

	if filters, ok := data["filters"].(map[string]interface{}); ok {
		searchData.Filters = filters
	}

	if results, ok := data["results"].(float64); ok {
		searchData.Results = int(results)
	}

	if clicked, ok := data["clicked"].(string); ok {
		searchData.Clicked = clicked
	}

	return searchData
}
