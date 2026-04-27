package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"cinematique/services/search-service/internal/search/domain"
	"cinematique/services/search-service/internal/search/service"
	sharedkafka "cinematique/shared/pkg/kafka"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"

	"go.uber.org/zap"
)

// SearchEventHandler handles Kafka events for search indexing
type SearchEventHandler struct {
	searchService service.SearchService
}

// NewSearchEventHandler creates a new search event handler
func NewSearchEventHandler(searchService service.SearchService) *SearchEventHandler {
	return &SearchEventHandler{
		searchService: searchService,
	}
}

// MovieEvent represents a movie-related event
type MovieEvent struct {
	EventID   string                 `json:"event_id"`
	EventType string                 `json:"event_type"`
	Type      string                 `json:"type"`
	MovieID   string                 `json:"movie_id"`
	Timestamp interface{}            `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// ActorEvent represents an actor-related event
type ActorEvent struct {
	EventID   string                 `json:"event_id"`
	EventType string                 `json:"event_type"`
	Type      string                 `json:"type"`
	ActorID   string                 `json:"actor_id"`
	Timestamp interface{}            `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// ConsumerInterface определяет интерфейс для consumer
type ConsumerInterface interface {
	RegisterHandler(topic string, handler messaging.MessageHandler)
}

// RegisterHandlers registers event handlers with the Kafka consumer
func (h *SearchEventHandler) RegisterHandlers(consumer ConsumerInterface) {
	// Register movie events handler
	consumer.RegisterHandler("movie-events", h.handleMovieEvent)
	consumer.RegisterHandler("movie-views", h.handleMovieEvent)

	// Register actor events handler
	consumer.RegisterHandler(sharedkafka.TopicActorUpdates, h.handleActorEvent)
}

// handleMovieEvent processes movie-related events
func (h *SearchEventHandler) handleMovieEvent(ctx context.Context, msg *messaging.Message) error {
	var event MovieEvent
	messageBytes, ok := msg.Value.([]byte)
	if !ok {
		logger.GetLogger().Error("Invalid message format: expected []byte")
		return fmt.Errorf("invalid message format")
	}

	if err := json.Unmarshal(messageBytes, &event); err != nil {
		logger.GetLogger().Error("Failed to unmarshal movie event",
			zap.Error(err),
			zap.ByteString("message", messageBytes))
		return fmt.Errorf("failed to unmarshal movie event: %w", err)
	}

	var rawEvent map[string]interface{}
	if err := json.Unmarshal(messageBytes, &rawEvent); err == nil {
		event.Data = h.normalizeEventData(event.Data, rawEvent)
	}

	logger.GetLogger().Info("Processing movie event",
		zap.String("event_id", event.EventID),
		zap.String("event_type", h.movieEventType(&event)),
		zap.String("movie_id", event.MovieID))

	switch h.movieEventType(&event) {
	case "movie_created", "movie_updated", "movie-created", "movie-updated":
		return h.handleMovieUpsert(ctx, &event)
	case "movie_deleted", "movie-deleted":
		return h.handleMovieDelete(ctx, &event)
	case "movie_view_incremented", "movie-view":
		return h.handleMovieViewIncrement(ctx, &event)
	case "movie_rating_updated":
		return h.handleMovieRatingUpdate(ctx, &event)
	default:
		logger.GetLogger().Warn("Unknown movie event type",
			zap.String("event_type", h.movieEventType(&event)))
		return nil
	}
}

// handleActorEvent processes actor-related events
func (h *SearchEventHandler) handleActorEvent(ctx context.Context, msg *messaging.Message) error {
	var event ActorEvent
	messageBytes, ok := msg.Value.([]byte)
	if !ok {
		logger.GetLogger().Error("Invalid message format: expected []byte")
		return fmt.Errorf("invalid message format")
	}

	if err := json.Unmarshal(messageBytes, &event); err != nil {
		logger.GetLogger().Error("Failed to unmarshal actor event",
			zap.Error(err),
			zap.ByteString("message", messageBytes))
		return fmt.Errorf("failed to unmarshal actor event: %w", err)
	}

	var rawEvent map[string]interface{}
	if err := json.Unmarshal(messageBytes, &rawEvent); err == nil {
		event.Data = h.normalizeEventData(event.Data, rawEvent)
	}

	logger.GetLogger().Info("Processing actor event",
		zap.String("event_id", event.EventID),
		zap.String("event_type", h.actorEventType(&event)),
		zap.String("actor_id", event.ActorID))

	switch h.actorEventType(&event) {
	case "actor_created", "actor_updated", "actor-created", "actor-updated", "actor-movies-updated":
		return h.handleActorUpsert(ctx, &event)
	case "actor_deleted", "actor-deleted":
		return h.handleActorDelete(ctx, &event)
	default:
		logger.GetLogger().Warn("Unknown actor event type",
			zap.String("event_type", h.actorEventType(&event)))
		return nil
	}
}

// handleMovieUpsert handles movie creation and update events
func (h *SearchEventHandler) handleMovieUpsert(ctx context.Context, event *MovieEvent) error {
	// Extract movie data from event
	movieData, err := h.extractMovieData(event.Data)
	if err != nil {
		return fmt.Errorf("failed to extract movie data: %w", err)
	}

	movie := domain.NewMovieItem(
		event.MovieID,
		movieData.Title,
		movieData.Year,
		movieData.Genre,
		movieData.Rating,
	)

	if err := h.searchService.IndexMovie(ctx, movie); err != nil {
		logger.GetLogger().Error("Failed to index movie from event",
			zap.Error(err),
			zap.String("movie_id", event.MovieID),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to index movie: %w", err)
	}

	logger.GetLogger().Info("Movie indexed from event",
		zap.String("movie_id", event.MovieID),
		zap.String("event_type", h.movieEventType(event)))

	return nil
}

// handleMovieDelete handles movie deletion events
func (h *SearchEventHandler) handleMovieDelete(ctx context.Context, event *MovieEvent) error {
	if err := h.searchService.DeleteMovie(ctx, event.MovieID); err != nil {
		logger.GetLogger().Error("Failed to delete movie from search index",
			zap.Error(err),
			zap.String("movie_id", event.MovieID),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to delete movie: %w", err)
	}

	logger.GetLogger().Info("Movie deleted from search index",
		zap.String("movie_id", event.MovieID))

	return nil
}

// handleMovieViewIncrement handles movie view increment events
func (h *SearchEventHandler) handleMovieViewIncrement(ctx context.Context, event *MovieEvent) error {
	views := h.extractViews(event.Data)
	if views == nil {
		logger.GetLogger().Debug("Movie view event has no explicit views count",
			zap.String("movie_id", event.MovieID),
			zap.String("event_id", event.EventID))
		return nil
	}

	if err := h.searchService.UpdateMovieMetrics(ctx, event.MovieID, views, nil); err != nil {
		if isMissingIndexedMovieError(err) {
			logger.GetLogger().Warn("Skipping movie view metrics update for missing search document",
				zap.Error(err),
				zap.String("movie_id", event.MovieID),
				zap.String("event_id", event.EventID))
			return nil
		}
		return fmt.Errorf("failed to update movie views: %w", err)
	}

	return nil
}

// handleMovieRatingUpdate handles movie rating update events
func (h *SearchEventHandler) handleMovieRatingUpdate(ctx context.Context, event *MovieEvent) error {
	rating := h.extractRating(event.Data)
	if rating == nil {
		logger.GetLogger().Debug("Movie rating event has no explicit rating value",
			zap.String("movie_id", event.MovieID),
			zap.String("event_id", event.EventID))
		return nil
	}

	if err := h.searchService.UpdateMovieMetrics(ctx, event.MovieID, nil, rating); err != nil {
		return fmt.Errorf("failed to update movie rating: %w", err)
	}

	return nil
}

// handleActorUpsert handles actor creation and update events
func (h *SearchEventHandler) handleActorUpsert(ctx context.Context, event *ActorEvent) error {
	// Extract actor data from event
	actorData, err := h.extractActorData(event.Data)
	if err != nil {
		return fmt.Errorf("failed to extract actor data: %w", err)
	}

	birthDate := time.Unix(actorData.BirthDate, 0)
	actor := domain.NewActorItem(
		event.ActorID,
		actorData.Name,
		birthDate,
		actorData.Biography,
	)

	if err := h.searchService.IndexActor(ctx, actor); err != nil {
		logger.GetLogger().Error("Failed to index actor from event",
			zap.Error(err),
			zap.String("actor_id", event.ActorID),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to index actor: %w", err)
	}

	logger.GetLogger().Info("Actor indexed from event",
		zap.String("actor_id", event.ActorID),
		zap.String("event_type", h.actorEventType(event)))

	return nil
}

// handleActorDelete handles actor deletion events
func (h *SearchEventHandler) handleActorDelete(ctx context.Context, event *ActorEvent) error {
	if err := h.searchService.DeleteActor(ctx, event.ActorID); err != nil {
		logger.GetLogger().Error("Failed to delete actor from search index",
			zap.Error(err),
			zap.String("actor_id", event.ActorID),
			zap.String("event_id", event.EventID))
		return fmt.Errorf("failed to delete actor: %w", err)
	}

	logger.GetLogger().Info("Actor deleted from search index",
		zap.String("actor_id", event.ActorID))

	return nil
}

// Helper structs and methods

type MovieData struct {
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Genre       string              `json:"genre"`
	Year        int                 `json:"year"`
	Rating      float64             `json:"rating"`
	Duration    int                 `json:"duration"`
	Views       int                 `json:"views"`
	Actors      []domain.MovieActor `json:"actors"`
	CreatedAt   int64               `json:"created_at"`
	UpdatedAt   int64               `json:"updated_at"`
}

type ActorData struct {
	Name      string              `json:"name"`
	Biography string              `json:"biography"`
	BirthDate int64               `json:"birth_date"`
	Movies    []domain.ActorMovie `json:"movies"`
	CreatedAt int64               `json:"created_at"`
	UpdatedAt int64               `json:"updated_at"`
}

func (h *SearchEventHandler) extractMovieData(data map[string]interface{}) (*MovieData, error) {
	movieData := &MovieData{}

	// Extract basic fields with type assertions
	if title, ok := data["title"].(string); ok {
		movieData.Title = title
	}

	if description, ok := data["description"].(string); ok {
		movieData.Description = description
	}

	if genre, ok := data["genre"].(string); ok {
		movieData.Genre = genre
	}

	if year, ok := data["year"].(float64); ok {
		movieData.Year = int(year)
	}

	if rating, ok := data["rating"].(float64); ok {
		movieData.Rating = rating
	}

	if duration, ok := data["duration"].(float64); ok {
		movieData.Duration = int(duration)
	}

	if views, ok := data["views"].(float64); ok {
		movieData.Views = int(views)
	}

	if createdAt, ok := data["created_at"].(float64); ok {
		movieData.CreatedAt = int64(createdAt)
	}

	if updatedAt, ok := data["updated_at"].(float64); ok {
		movieData.UpdatedAt = int64(updatedAt)
	}

	// Extract actors array
	if actorsArray, ok := data["actors"].([]interface{}); ok {
		for _, actorInterface := range actorsArray {
			if actorMap, ok := actorInterface.(map[string]interface{}); ok {
				actor := domain.MovieActor{}
				if id, ok := actorMap["id"].(string); ok {
					actor.ID = id
				}
				if name, ok := actorMap["name"].(string); ok {
					actor.Name = name
				}
				if role, ok := actorMap["role"].(string); ok {
					actor.Role = role
				}
				movieData.Actors = append(movieData.Actors, actor)
			}
		}
	}

	return movieData, nil
}

func (h *SearchEventHandler) extractActorData(data map[string]interface{}) (*ActorData, error) {
	actorData := &ActorData{}

	// Extract basic fields with type assertions
	if name, ok := data["name"].(string); ok {
		actorData.Name = name
	}
	if actorName, ok := data["actor_name"].(string); ok && actorData.Name == "" {
		actorData.Name = actorName
	}

	if biography, ok := data["biography"].(string); ok {
		actorData.Biography = biography
	}

	if birthDate, ok := data["birth_date"].(float64); ok {
		actorData.BirthDate = int64(birthDate)
	}
	if birthDate, ok := data["birth_date"].(string); ok && actorData.BirthDate == 0 {
		if parsed, err := time.Parse(time.RFC3339, birthDate); err == nil {
			actorData.BirthDate = parsed.Unix()
		}
	}

	if createdAt, ok := data["created_at"].(float64); ok {
		actorData.CreatedAt = int64(createdAt)
	}

	if updatedAt, ok := data["updated_at"].(float64); ok {
		actorData.UpdatedAt = int64(updatedAt)
	}

	// Extract movies array
	if moviesArray, ok := data["movies"].([]interface{}); ok {
		for _, movieInterface := range moviesArray {
			if movieMap, ok := movieInterface.(map[string]interface{}); ok {
				movie := domain.ActorMovie{}
				if id, ok := movieMap["id"].(string); ok {
					movie.ID = id
				}
				if title, ok := movieMap["title"].(string); ok {
					movie.Title = title
				}
				if year, ok := movieMap["year"].(float64); ok {
					movie.Year = int(year)
				}
				actorData.Movies = append(actorData.Movies, movie)
			}
		}
	}

	return actorData, nil
}

func (h *SearchEventHandler) movieEventType(event *MovieEvent) string {
	if event.EventType != "" {
		return event.EventType
	}
	return event.Type
}

func (h *SearchEventHandler) actorEventType(event *ActorEvent) string {
	if event.EventType != "" {
		return event.EventType
	}
	return event.Type
}

func (h *SearchEventHandler) normalizeEventData(current map[string]interface{}, raw map[string]interface{}) map[string]interface{} {
	if len(current) > 0 {
		return current
	}

	data := make(map[string]interface{}, len(raw))
	for key, value := range raw {
		switch key {
		case "event_id", "event_type", "type", "movie_id", "actor_id", "timestamp", "data":
			continue
		default:
			data[key] = value
		}
	}

	return data
}

func (h *SearchEventHandler) extractViews(data map[string]interface{}) *int {
	if views, ok := data["views"].(float64); ok {
		value := int(views)
		return &value
	}
	if views, ok := data["view_count"].(float64); ok {
		value := int(views)
		return &value
	}
	return nil
}

func (h *SearchEventHandler) extractRating(data map[string]interface{}) *float64 {
	if rating, ok := data["rating"].(float64); ok {
		return &rating
	}
	if rating, ok := data["average_rating"].(float64); ok {
		return &rating
	}
	return nil
}

func isMissingIndexedMovieError(err error) bool {
	if err == nil {
		return false
	}

	return strings.Contains(err.Error(), "404 Not Found")
}
