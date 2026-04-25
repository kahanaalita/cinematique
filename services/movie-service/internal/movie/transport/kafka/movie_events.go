package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"cinematique/services/movie-service/internal/movie/domain"
	"cinematique/shared/pkg/logger"

	"go.uber.org/zap"
)

// Message represents a Kafka message
type Message struct {
	Key     []byte
	Value   []byte
	Headers map[string]string
}

// Producer определяет интерфейс для Kafka продюсера сообщений
type Producer interface {
	Publish(ctx context.Context, topic string, message Message) error
	Close() error
}

// MovieEventPublisher публикует события фильмов в Kafka
type MovieEventPublisher struct {
	producer Producer
}

// NewMovieEventPublisher создает новый публикатор событий фильмов
func NewMovieEventPublisher(producer Producer) *MovieEventPublisher {
	return &MovieEventPublisher{
		producer: producer,
	}
}

// MovieEvent представляет payload события фильма
type MovieEvent struct {
	Type      string    `json:"type"`
	MovieID   string    `json:"movie_id"`
	Title     string    `json:"title"`
	Genre     string    `json:"genre"`
	Rating    float64   `json:"rating"`
	Views     int       `json:"views"`
	Timestamp time.Time `json:"timestamp"`
}

// MovieViewEvent представляет payload события просмотра фильма
type MovieViewEvent struct {
	Type      string    `json:"type"`
	MovieID   string    `json:"movie_id"`
	Views     int       `json:"views"`
	Timestamp time.Time `json:"timestamp"`
}

// PublishMovieCreated публикует событие создания фильма
func (p *MovieEventPublisher) PublishMovieCreated(ctx context.Context, movie *domain.Movie) error {
	if movie == nil {
		return errors.New("movie cannot be nil")
	}

	event := MovieEvent{
		Type:      "movie-created",
		MovieID:   movie.ID(),
		Title:     movie.Title(),
		Genre:     movie.Genre(),
		Rating:    movie.Rating().Value(),
		Views:     movie.Views(),
		Timestamp: time.Now(),
	}

	return p.publishMovieEvent(ctx, "movie-events", event, movie.ID())
}

// PublishMovieUpdated публикует событие обновления фильма
func (p *MovieEventPublisher) PublishMovieUpdated(ctx context.Context, movie *domain.Movie) error {
	if movie == nil {
		return errors.New("movie cannot be nil")
	}

	event := MovieEvent{
		Type:      "movie-updated",
		MovieID:   movie.ID(),
		Title:     movie.Title(),
		Genre:     movie.Genre(),
		Rating:    movie.Rating().Value(),
		Views:     movie.Views(),
		Timestamp: time.Now(),
	}

	return p.publishMovieEvent(ctx, "movie-events", event, movie.ID())
}

// PublishMovieDeleted публикует событие удаления фильма
func (p *MovieEventPublisher) PublishMovieDeleted(ctx context.Context, movieID, title string) error {
	if movieID == "" {
		return errors.New("movie ID cannot be empty")
	}
	if title == "" {
		return errors.New("movie title cannot be empty")
	}

	event := MovieEvent{
		Type:      "movie-deleted",
		MovieID:   movieID,
		Title:     title,
		Genre:     "",
		Rating:    0,
		Views:     0,
		Timestamp: time.Now(),
	}

	return p.publishMovieEvent(ctx, "movie-events", event, movieID)
}

// PublishMovieView публикует событие просмотра фильма
func (p *MovieEventPublisher) PublishMovieView(ctx context.Context, movieID string, views int) error {
	if movieID == "" {
		return errors.New("movie ID cannot be empty")
	}

	event := MovieViewEvent{
		Type:      "movie-view",
		MovieID:   movieID,
		Views:     views,
		Timestamp: time.Now(),
	}

	return p.publishViewEvent(ctx, "movie-views", event, movieID)
}

// publishMovieEvent публикует событие фильма в Kafka
func (p *MovieEventPublisher) publishMovieEvent(ctx context.Context, topic string, event MovieEvent, key string) error {
	// Serialize event to JSON
	eventJSON, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal movie event: %w", err)
	}

	// Create Kafka message
	message := Message{
		Key:   []byte(key),
		Value: eventJSON,
		Headers: map[string]string{
			"event_type":   event.Type,
			"source":       "movie-service",
			"content_type": "application/json",
			"timestamp":    event.Timestamp.Format(time.RFC3339),
		},
	}

	// Publish to Kafka
	err = p.producer.Publish(ctx, topic, message)
	if err != nil {
		return fmt.Errorf("failed to publish movie event to Kafka: %w", err)
	}

	return nil
}

// publishViewEvent публикует событие просмотра в Kafka
func (p *MovieEventPublisher) publishViewEvent(ctx context.Context, topic string, event MovieViewEvent, key string) error {
	// Serialize event to JSON
	eventJSON, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal view event: %w", err)
	}

	// Create Kafka message
	message := Message{
		Key:   []byte(key),
		Value: eventJSON,
		Headers: map[string]string{
			"event_type":   event.Type,
			"source":       "movie-service",
			"content_type": "application/json",
			"timestamp":    event.Timestamp.Format(time.RFC3339),
		},
	}

	// Publish to Kafka
	err = p.producer.Publish(ctx, topic, message)
	if err != nil {
		return fmt.Errorf("failed to publish view event to Kafka: %w", err)
	}

	return nil
}

// Close закрывает продюсер
func (p *MovieEventPublisher) Close() error {
	return p.producer.Close()
}

// MovieEventConsumer обрабатывает события фильмов от других сервисов
type MovieEventConsumer struct {
	producer Producer
}

// NewMovieEventConsumer создает новый потребитель событий фильмов
func NewMovieEventConsumer(producer Producer) *MovieEventConsumer {
	return &MovieEventConsumer{
		producer: producer,
	}
}

// HandleActorEvent обрабатывает события актеров от Actor Service
func (c *MovieEventConsumer) HandleActorEvent(ctx context.Context, event []byte) error {
	// This would handle actor-related events that affect movies
	// For example, when an actor is deleted, we might need to update movie records

	var actorEvent map[string]interface{}
	if err := json.Unmarshal(event, &actorEvent); err != nil {
		return fmt.Errorf("failed to unmarshal actor event: %w", err)
	}

	eventType, ok := actorEvent["type"].(string)
	if !ok {
		return errors.New("missing event type in actor event")
	}

	switch eventType {
	case "actor-deleted":
		actorID, ok := actorEvent["actor_id"].(string)
		if !ok {
			return errors.New("missing actor_id in actor-deleted event")
		}

		logger.GetLogger().Info("Actor deleted event received",
			zap.String("actor_id", actorID),
		)

	case "actor-updated":
		actorID, ok := actorEvent["actor_id"].(string)
		if !ok {
			return errors.New("missing actor_id in actor-updated event")
		}

		actorName, ok := actorEvent["name"].(string)
		if !ok {
			return errors.New("missing name in actor-updated event")
		}

		logger.GetLogger().Info("Actor updated event received",
			zap.String("actor_id", actorID),
			zap.String("name", actorName),
		)

	default:
		return fmt.Errorf("unsupported actor event type: %s", eventType)
	}

	return nil
}

// HandleSearchEvent handles search events from Search Service
func (c *MovieEventConsumer) HandleSearchEvent(ctx context.Context, event []byte) error {
	// This would handle search-related events
	// For example, when search index needs updates

	var searchEvent map[string]interface{}
	if err := json.Unmarshal(event, &searchEvent); err != nil {
		return fmt.Errorf("failed to unmarshal search event: %w", err)
	}

	eventType, ok := searchEvent["type"].(string)
	if !ok {
		return errors.New("missing event type in search event")
	}

	switch eventType {
	case "search-index-updated":
		logger.GetLogger().Info("Search index updated event received")

	default:
		return fmt.Errorf("unsupported search event type: %s", eventType)
	}

	return nil
}

// EventProcessor обрабатывает события из различных источников
type EventProcessor struct {
	moviePublisher *MovieEventPublisher
	actorConsumer  *MovieEventConsumer
	searchConsumer *MovieEventConsumer
}

// NewEventProcessor создает новый обработчик событий
func NewEventProcessor(producer Producer) *EventProcessor {
	return &EventProcessor{
		moviePublisher: NewMovieEventPublisher(producer),
		actorConsumer:  NewMovieEventConsumer(producer),
		searchConsumer: NewMovieEventConsumer(producer),
	}
}

// ProcessMovieCreated обрабатывает событие создания фильма
func (p *EventProcessor) ProcessMovieCreated(ctx context.Context, movie *domain.Movie) error {
	return p.moviePublisher.PublishMovieCreated(ctx, movie)
}

// ProcessMovieUpdated обрабатывает событие обновления фильма
func (p *EventProcessor) ProcessMovieUpdated(ctx context.Context, movie *domain.Movie) error {
	return p.moviePublisher.PublishMovieUpdated(ctx, movie)
}

// ProcessMovieDeleted обрабатывает событие удаления фильма
func (p *EventProcessor) ProcessMovieDeleted(ctx context.Context, movieID, title string) error {
	return p.moviePublisher.PublishMovieDeleted(ctx, movieID, title)
}

// ProcessMovieView обрабатывает событие просмотра фильма
func (p *EventProcessor) ProcessMovieView(ctx context.Context, movieID string, views int) error {
	return p.moviePublisher.PublishMovieView(ctx, movieID, views)
}

// ProcessActorEvent обрабатывает событие актера
func (p *EventProcessor) ProcessActorEvent(ctx context.Context, event []byte) error {
	return p.actorConsumer.HandleActorEvent(ctx, event)
}

// ProcessSearchEvent обрабатывает событие поиска
func (p *EventProcessor) ProcessSearchEvent(ctx context.Context, event []byte) error {
	return p.searchConsumer.HandleSearchEvent(ctx, event)
}

// Close закрывает все компоненты
func (p *EventProcessor) Close() error {
	return p.moviePublisher.Close()
}

// KafkaConfig содержит конфигурацию Kafka
type KafkaConfig struct {
	Brokers      []string
	TopicPrefix  string
	ProducerID   string
	Compression  string
	BatchSize    int
	LingerMS     int
	RetryBackoff time.Duration
	MaxRetries   int
}

// DefaultKafkaConfig возвращает конфигурацию Kafka по умолчанию
func DefaultKafkaConfig() *KafkaConfig {
	return &KafkaConfig{
		Brokers:      []string{"localhost:9092"},
		TopicPrefix:  "cinematique",
		ProducerID:   "movie-service",
		Compression:  "gzip",
		BatchSize:    1000,
		LingerMS:     10,
		RetryBackoff: 100 * time.Millisecond,
		MaxRetries:   3,
	}
}

// GetTopicName возвращает полное имя топика с префиксом
func (c *KafkaConfig) GetTopicName(topic string) string {
	if c.TopicPrefix == "" {
		return topic
	}
	return fmt.Sprintf("%s-%s", c.TopicPrefix, topic)
}
