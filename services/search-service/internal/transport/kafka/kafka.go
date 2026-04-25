package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"cinematique/services/search-service/internal/search"
)

// NewMovieEventHandler creates new movie event handler
func NewMovieEventHandler(searchService SearchServiceInterface) *MovieEventHandler {
	return &MovieEventHandler{
		searchService: searchService,
	}
}

// HandleMovieCreated handles movie creation event
func (h *MovieEventHandler) HandleMovieCreated(ctx context.Context, event *MovieEvent) error {
	if h.searchService == nil {
		return errors.New("search service not initialized")
	}

	if event.Data.ID == "" {
		return errors.New("movie ID cannot be empty")
	}

	if event.Data.Title == "" {
		return errors.New("movie title cannot be empty")
	}

	// Convert event data to search Movie
	movie := &search.Movie{
		ID:          event.Data.ID,
		Title:       event.Data.Title,
		Description: event.Data.Description,
		Genre:       event.Data.Genre,
		Year:        event.Data.Year,
		Rating:      event.Data.Rating,
		Duration:    event.Data.Duration,
		Director:    event.Data.Director,
		Actors:      event.Data.Actors,
		Languages:   event.Data.Languages,
		ReleaseDate: event.Data.ReleaseDate,
		CreatedAt:   event.Timestamp,
		UpdatedAt:   event.Timestamp,
	}

	log.Printf("Indexing movie: %s", movie.Title)
	return h.searchService.IndexMovie(ctx, movie)
}

// HandleMovieUpdated handles movie update event
func (h *MovieEventHandler) HandleMovieUpdated(ctx context.Context, event *MovieEvent) error {
	if h.searchService == nil {
		return errors.New("search service not initialized")
	}

	if event.Data.ID == "" {
		return errors.New("movie ID cannot be empty")
	}

	if event.Data.Title == "" {
		return errors.New("movie title cannot be empty")
	}

	// Convert event data to search Movie
	movie := &search.Movie{
		ID:          event.Data.ID,
		Title:       event.Data.Title,
		Description: event.Data.Description,
		Genre:       event.Data.Genre,
		Year:        event.Data.Year,
		Rating:      event.Data.Rating,
		Duration:    event.Data.Duration,
		Director:    event.Data.Director,
		Actors:      event.Data.Actors,
		Languages:   event.Data.Languages,
		ReleaseDate: event.Data.ReleaseDate,
		UpdatedAt:   event.Timestamp,
	}

	log.Printf("Updating movie: %s", movie.Title)
	return h.searchService.UpdateMovie(ctx, movie)
}

// HandleMovieDeleted handles movie deletion event
func (h *MovieEventHandler) HandleMovieDeleted(ctx context.Context, event *MovieEvent) error {
	if h.searchService == nil {
		return errors.New("search service not initialized")
	}

	if event.Data.ID == "" {
		return errors.New("movie ID cannot be empty")
	}

	log.Printf("Deleting movie with ID: %s", event.Data.ID)
	return h.searchService.DeleteMovie(ctx, event.Data.ID)
}

// NewActorEventHandler creates new actor event handler
func NewActorEventHandler(searchService SearchServiceInterface) *ActorEventHandler {
	return &ActorEventHandler{
		searchService: searchService,
	}
}

// HandleActorCreated handles actor creation event
func (h *ActorEventHandler) HandleActorCreated(ctx context.Context, event *ActorEvent) error {
	if h.searchService == nil {
		return errors.New("search service not initialized")
	}

	if event.Data.ID == "" {
		return errors.New("actor ID cannot be empty")
	}

	if event.Data.Name == "" {
		return errors.New("actor name cannot be empty")
	}

	// Convert event data to search Actor
	actor := &search.Actor{
		ID:          event.Data.ID,
		Name:        event.Data.Name,
		Biography:   event.Data.Biography,
		BirthYear:   event.Data.BirthYear,
		DeathYear:   event.Data.DeathYear,
		Nationality: event.Data.Nationality,
		Movies:      event.Data.Movies,
		Awards:      event.Data.Awards,
		CreatedAt:   event.Timestamp,
		UpdatedAt:   event.Timestamp,
	}

	log.Printf("Indexing actor: %s", actor.Name)
	return h.searchService.IndexActor(ctx, actor)
}

// HandleActorUpdated handles actor update event
func (h *ActorEventHandler) HandleActorUpdated(ctx context.Context, event *ActorEvent) error {
	if h.searchService == nil {
		return errors.New("search service not initialized")
	}

	if event.Data.ID == "" {
		return errors.New("actor ID cannot be empty")
	}

	if event.Data.Name == "" {
		return errors.New("actor name cannot be empty")
	}

	// Convert event data to search Actor
	actor := &search.Actor{
		ID:          event.Data.ID,
		Name:        event.Data.Name,
		Biography:   event.Data.Biography,
		BirthYear:   event.Data.BirthYear,
		DeathYear:   event.Data.DeathYear,
		Nationality: event.Data.Nationality,
		Movies:      event.Data.Movies,
		Awards:      event.Data.Awards,
		UpdatedAt:   event.Timestamp,
	}

	log.Printf("Updating actor: %s", actor.Name)
	return h.searchService.UpdateActor(ctx, actor)
}

// HandleActorDeleted handles actor deletion event
func (h *ActorEventHandler) HandleActorDeleted(ctx context.Context, event *ActorEvent) error {
	if h.searchService == nil {
		return errors.New("search service not initialized")
	}

	if event.Data.ID == "" {
		return errors.New("actor ID cannot be empty")
	}

	log.Printf("Deleting actor with ID: %s", event.Data.ID)
	return h.searchService.DeleteActor(ctx, event.Data.ID)
}

// NewEventProcessor creates new event processor
func NewEventProcessor(movieHandler *MovieEventHandler, actorHandler *ActorEventHandler) *EventProcessor {
	return &EventProcessor{
		movieHandler: movieHandler,
		actorHandler: actorHandler,
	}
}

// ProcessMovieEvent processes movie-related Kafka event
func (p *EventProcessor) ProcessMovieEvent(ctx context.Context, event *KafkaEvent) error {
	if p.movieHandler == nil {
		return errors.New("movie handler not initialized")
	}

	if event == nil {
		return errors.New("event cannot be nil")
	}

	if event.Value == nil {
		return errors.New("event value cannot be nil")
	}

	// Парсинг события
	var movieEvent MovieEvent
	if err := json.Unmarshal(event.Value, &movieEvent); err != nil {
		return fmt.Errorf("failed to parse movie event: %w", err)
	}

	// Handle event based on type
	switch movieEvent.Type {
	case "movie.created":
		return p.movieHandler.HandleMovieCreated(ctx, &movieEvent)
	case "movie.updated":
		return p.movieHandler.HandleMovieUpdated(ctx, &movieEvent)
	case "movie.deleted":
		return p.movieHandler.HandleMovieDeleted(ctx, &movieEvent)
	default:
		return fmt.Errorf("unknown movie event type: %s", movieEvent.Type)
	}
}

// ProcessActorEvent processes actor-related Kafka event
func (p *EventProcessor) ProcessActorEvent(ctx context.Context, event *KafkaEvent) error {
	if p.actorHandler == nil {
		return errors.New("actor handler not initialized")
	}

	if event == nil {
		return errors.New("event cannot be nil")
	}

	if event.Value == nil {
		return errors.New("event value cannot be nil")
	}

	// Парсинг события
	var actorEvent ActorEvent
	if err := json.Unmarshal(event.Value, &actorEvent); err != nil {
		return fmt.Errorf("failed to parse actor event: %w", err)
	}

	// Handle event based on type
	switch actorEvent.Type {
	case "actor.created":
		return p.actorHandler.HandleActorCreated(ctx, &actorEvent)
	case "actor.updated":
		return p.actorHandler.HandleActorUpdated(ctx, &actorEvent)
	case "actor.deleted":
		return p.actorHandler.HandleActorDeleted(ctx, &actorEvent)
	default:
		return fmt.Errorf("unknown actor event type: %s", actorEvent.Type)
	}
}

// NewKafkaConsumer creates new Kafka consumer
func NewKafkaConsumer(brokers []string, topics []string, groupID string, processor *EventProcessor) *KafkaConsumer {
	return &KafkaConsumer{
		brokers:   brokers,
		topics:    topics,
		groupID:   groupID,
		processor: *processor,
		running:   false,
	}
}

// Start запускает consuming Kafka messages
func (c *KafkaConsumer) Start(ctx context.Context) error {
	if c.running {
		return errors.New("consumer is already running")
	}

	if len(c.brokers) == 0 {
		return errors.New("at least one broker is required")
	}

	if len(c.topics) == 0 {
		return errors.New("at least one topic is required")
	}

	if c.groupID == "" {
		return errors.New("group ID cannot be empty")
	}

	c.running = true
	log.Printf("Starting Kafka consumer for topics: %v", c.topics)

	// In a real implementation, this would:
	// 1. Connect to Kafka brokers
	// 2. Create consumer with group ID
	// 3. Subscribe to topics
	// 4. Start consuming messages in a loop
	// 5. Process each message using the processor

	// For TDD demonstration, we'll simulate message consumption
	go func() {
		for c.running {
			select {
			case <-ctx.Done():
				c.running = false
				return
			default:
				// Simulate message processing
				time.Sleep(1 * time.Second)
				log.Printf("Kafka consumer running, topics: %v", c.topics)
			}
		}
	}()

	log.Printf("Kafka consumer started successfully")
	return nil
}

// Stop останавливает consuming Kafka messages
func (c *KafkaConsumer) Stop() error {
	if !c.running {
		return errors.New("consumer is not running")
	}

	c.running = false
	log.Printf("Stopping Kafka consumer")

	// In a real implementation, this would:
	// 1. Close the Kafka consumer
	// 2. Commit any pending offsets
	// 3. Clean up resources

	log.Printf("Kafka consumer stopped successfully")
	return nil
}

// IsRunning returns true if consumer is running
func (c *KafkaConsumer) IsRunning() bool {
	return c.running
}

// GetTopics returns the list of topics
func (c *KafkaConsumer) GetTopics() []string {
	return c.topics
}

// GetBrokers returns the list of brokers
func (c *KafkaConsumer) GetBrokers() []string {
	return c.brokers
}

// GetGroupID returns the consumer group ID
func (c *KafkaConsumer) GetGroupID() string {
	return c.groupID
}

// MockKafkaConsumer for testing
type MockKafkaConsumer struct {
	shouldFail bool
	messages   chan *KafkaEvent
	running    bool
	mu         sync.Mutex
}

func NewMockKafkaConsumer(shouldFail bool) *MockKafkaConsumer {
	return &MockKafkaConsumer{
		shouldFail: shouldFail,
		messages:   make(chan *KafkaEvent, 100),
		running:    false,
	}
}

func (m *MockKafkaConsumer) Start(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return errors.New("consumer is already running")
	}

	if m.shouldFail {
		return errors.New("failed to start mock consumer")
	}

	m.running = true
	log.Printf("Starting mock Kafka consumer")

	go func() {
		for m.running {
			select {
			case <-ctx.Done():
				m.running = false
				return
			case msg := <-m.messages:
				if msg != nil {
					log.Printf("Mock consumer received message: %s", msg.Key)
				}
			}
		}
	}()

	return nil
}

func (m *MockKafkaConsumer) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running {
		return errors.New("consumer is not running")
	}

	if m.shouldFail {
		return errors.New("failed to stop mock consumer")
	}

	m.running = false
	close(m.messages)
	log.Printf("Mock Kafka consumer stopped")

	return nil
}

func (m *MockKafkaConsumer) IsRunning() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.running
}

func (m *MockKafkaConsumer) SendMessage(msg *KafkaEvent) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running && m.messages != nil {
		m.messages <- msg
	}
}
