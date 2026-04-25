package kafka

import (
	"context"
	"errors"
	"fmt"
	"time"

	"cinematique/services/actor-service/internal/actor/domain"
	sharedkafka "cinematique/shared/pkg/kafka"
)

var (
	ErrActorCannotBeNil     = errors.New("actor cannot be nil")
	ErrActorIDCannotBeEmpty = errors.New("actor ID cannot be empty")
)

// KafkaProducer interface for publishing events
type KafkaProducer interface {
	Publish(ctx context.Context, topic string, key string, message interface{}) error
}

// ActorEventPublisher handles publishing actor-related events to Kafka
type ActorEventPublisher struct {
	producer KafkaProducer
	topic    string
}

func NewActorEventPublisher(producer KafkaProducer) *ActorEventPublisher {
	return &ActorEventPublisher{
		producer: producer,
		topic:    sharedkafka.TopicActorUpdates,
	}
}

// ActorEvent represents the structure of actor events
type ActorEvent struct {
	EventType  string                 `json:"event_type"`
	Timestamp  string                 `json:"timestamp"`
	ActorID    string                 `json:"actor_id,omitempty"`
	ActorName  string                 `json:"actor_name,omitempty"`
	Biography  string                 `json:"biography,omitempty"`
	BirthDate  string                 `json:"birth_date,omitempty"`
	MovieID    string                 `json:"movie_id,omitempty"`
	MovieTitle string                 `json:"movie_title,omitempty"`
	Year       int                    `json:"year,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// PublishActorCreated publishes an actor-created event
func (p *ActorEventPublisher) PublishActorCreated(ctx context.Context, actor *domain.Actor) error {
	if actor == nil {
		return ErrActorCannotBeNil
	}

	event := ActorEvent{
		EventType: "actor-created",
		Timestamp: time.Now().Format(time.RFC3339),
		ActorID:   actor.ID(),
		ActorName: actor.Name(),
		Biography: actor.Biography(),
		BirthDate: actor.BirthDate().Format(time.RFC3339),
		Metadata: map[string]interface{}{
			"source":  "actor-service",
			"version": "1.0",
		},
	}

	return p.producer.Publish(ctx, p.topic, actor.ID(), event)
}

// PublishActorUpdated publishes an actor-updated event
func (p *ActorEventPublisher) PublishActorUpdated(ctx context.Context, actor *domain.Actor) error {
	if actor == nil {
		return ErrActorCannotBeNil
	}

	event := ActorEvent{
		EventType: "actor-updated",
		Timestamp: time.Now().Format(time.RFC3339),
		ActorID:   actor.ID(),
		ActorName: actor.Name(),
		Biography: actor.Biography(),
		BirthDate: actor.BirthDate().Format(time.RFC3339),
		Metadata: map[string]interface{}{
			"source":       "actor-service",
			"version":      "1.0",
			"movies_count": len(actor.Filmography().Movies()),
		},
	}

	return p.producer.Publish(ctx, p.topic, actor.ID(), event)
}

// PublishActorDeleted publishes an actor-deleted event
func (p *ActorEventPublisher) PublishActorDeleted(ctx context.Context, actorID string) error {
	if actorID == "" {
		return ErrActorIDCannotBeEmpty
	}

	event := ActorEvent{
		EventType: "actor-deleted",
		Timestamp: time.Now().Format(time.RFC3339),
		ActorID:   actorID,
		Metadata: map[string]interface{}{
			"source":  "actor-service",
			"version": "1.0",
		},
	}

	return p.producer.Publish(ctx, p.topic, actorID, event)
}

// PublishMovieAddedToActor publishes a movie-added-to-actor event
func (p *ActorEventPublisher) PublishMovieAddedToActor(ctx context.Context, actor *domain.Actor, movieID, movieTitle string, year int) error {
	if actor == nil {
		return ErrActorCannotBeNil
	}

	if movieID == "" {
		return fmt.Errorf("movie ID cannot be empty")
	}

	if movieTitle == "" {
		return fmt.Errorf("movie title cannot be empty")
	}

	event := ActorEvent{
		EventType:  "movie-added-to-actor",
		Timestamp:  time.Now().Format(time.RFC3339),
		ActorID:    actor.ID(),
		ActorName:  actor.Name(),
		MovieID:    movieID,
		MovieTitle: movieTitle,
		Year:       year,
		Metadata: map[string]interface{}{
			"source":       "actor-service",
			"version":      "1.0",
			"total_movies": len(actor.Filmography().Movies()),
		},
	}

	return p.producer.Publish(ctx, p.topic, actor.ID(), event)
}

// PublishActorMoviesUpdated publishes an event when actor's filmography is significantly updated
func (p *ActorEventPublisher) PublishActorMoviesUpdated(ctx context.Context, actor *domain.Actor) error {
	if actor == nil {
		return ErrActorCannotBeNil
	}

	movies := actor.Filmography().Movies()
	movieList := make([]map[string]interface{}, len(movies))
	for i, movie := range movies {
		movieList[i] = map[string]interface{}{
			"movie_id": movie.MovieID,
			"title":    movie.Title,
			"year":     movie.Year,
		}
	}

	event := ActorEvent{
		EventType: "actor-movies-updated",
		Timestamp: time.Now().Format(time.RFC3339),
		ActorID:   actor.ID(),
		ActorName: actor.Name(),
		Metadata: map[string]interface{}{
			"source":       "actor-service",
			"version":      "1.0",
			"movies_count": len(movies),
			"movies":       movieList,
		},
	}

	return p.producer.Publish(ctx, p.topic, actor.ID(), event)
}

// PublishActorSearchEvent publishes an event when actor is searched
func (p *ActorEventPublisher) PublishActorSearchEvent(ctx context.Context, query string, resultsCount int) error {
	if query == "" {
		return fmt.Errorf("search query cannot be empty")
	}

	event := ActorEvent{
		EventType: "actor-searched",
		Timestamp: time.Now().Format(time.RFC3339),
		Metadata: map[string]interface{}{
			"source":        "actor-service",
			"version":       "1.0",
			"search_query":  query,
			"results_count": resultsCount,
		},
	}

	return p.producer.Publish(ctx, p.topic, "search", event)
}

// PublishActorViewEvent publishes an event when actor profile is viewed
func (p *ActorEventPublisher) PublishActorViewEvent(ctx context.Context, actorID string, userID string) error {
	if actorID == "" {
		return ErrActorIDCannotBeEmpty
	}

	event := ActorEvent{
		EventType: "actor-viewed",
		Timestamp: time.Now().Format(time.RFC3339),
		ActorID:   actorID,
		Metadata: map[string]interface{}{
			"source":    "actor-service",
			"version":   "1.0",
			"user_id":   userID,
			"viewed_at": time.Now().Format(time.RFC3339),
		},
	}

	return p.producer.Publish(ctx, p.topic, actorID, event)
}

// BatchPublisher for publishing multiple events efficiently
type BatchPublisher struct {
	producer      KafkaProducer
	topic         string
	batchSize     int
	flushInterval time.Duration
	events        []ActorEvent
}

func NewBatchPublisher(producer KafkaProducer, batchSize int, flushInterval time.Duration) *BatchPublisher {
	return &BatchPublisher{
		producer:      producer,
		topic:         sharedkafka.TopicActorUpdates,
		batchSize:     batchSize,
		flushInterval: flushInterval,
		events:        make([]ActorEvent, 0),
	}
}

// AddEvent adds an event to the batch
func (bp *BatchPublisher) AddEvent(event ActorEvent) {
	bp.events = append(bp.events, event)

	if len(bp.events) >= bp.batchSize {
		bp.Flush(context.Background())
	}
}

// Flush publishes all batched events
func (bp *BatchPublisher) Flush(ctx context.Context) error {
	if len(bp.events) == 0 {
		return nil
	}

	for _, event := range bp.events {
		key := event.ActorID
		if key == "" {
			key = "batch"
		}

		if err := bp.producer.Publish(ctx, bp.topic, key, event); err != nil {
			return fmt.Errorf("failed to publish batched event: %w", err)
		}
	}

	bp.events = make([]ActorEvent, 0)
	return nil
}

// Close flushes any remaining events
func (bp *BatchPublisher) Close(ctx context.Context) error {
	return bp.Flush(ctx)
}
