package kafka

import (
	"context"
	"time"

	"cinematique/services/search-service/internal/search"
)

// KafkaEvent represents a Kafka message
type KafkaEvent struct {
	Topic string `json:"topic"`
	Key   string `json:"key"`
	Value []byte `json:"value"`
}

// MovieEvent represents movie-related event
type MovieEvent struct {
	Type      string         `json:"type"`
	Data      MovieEventData `json:"data"`
	Timestamp time.Time      `json:"timestamp"`
}

// MovieEventData contains movie event data
type MovieEventData struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Genre       string    `json:"genre"`
	Year        int       `json:"year"`
	Rating      float64   `json:"rating"`
	Duration    int       `json:"duration"`
	Director    string    `json:"director"`
	Actors      []string  `json:"actors"`
	Languages   []string  `json:"languages"`
	ReleaseDate time.Time `json:"release_date"`
}

// ActorEvent represents actor-related event
type ActorEvent struct {
	Type      string         `json:"type"`
	Data      ActorEventData `json:"data"`
	Timestamp time.Time      `json:"timestamp"`
}

// ActorEventData contains actor event data
type ActorEventData struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Biography   string   `json:"biography"`
	BirthYear   int      `json:"birth_year"`
	DeathYear   *int     `json:"death_year,omitempty"`
	Nationality string   `json:"nationality"`
	Movies      []string `json:"movies"`
	Awards      []string `json:"awards"`
}

// MovieEventHandler handles movie-related events
type MovieEventHandler struct {
	searchService SearchServiceInterface
}

// ActorEventHandler handles actor-related events
type ActorEventHandler struct {
	searchService SearchServiceInterface
}

// SearchServiceInterface defines the interface for search service
type SearchServiceInterface interface {
	Search(ctx context.Context, request *search.SearchRequest) (*search.SearchResponse, error)
	IndexMovie(ctx context.Context, movie *search.Movie) error
	IndexActor(ctx context.Context, actor *search.Actor) error
	UpdateMovie(ctx context.Context, movie *search.Movie) error
	UpdateActor(ctx context.Context, actor *search.Actor) error
	DeleteMovie(ctx context.Context, movieID string) error
	DeleteActor(ctx context.Context, actorID string) error
	GetSuggestions(ctx context.Context, query string, limit int) ([]search.Suggestion, error)
	HealthCheck(ctx context.Context) error
}

// EventProcessor processes all Kafka events
type EventProcessor struct {
	movieHandler *MovieEventHandler
	actorHandler *ActorEventHandler
}

// KafkaConsumer consumes Kafka messages
type KafkaConsumer struct {
	brokers   []string
	topics    []string
	groupID   string
	processor EventProcessor
	// In real implementation, this would hold actual Kafka consumer
	running bool
}
