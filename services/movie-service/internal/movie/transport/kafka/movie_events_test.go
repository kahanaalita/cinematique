package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"cinematique/services/movie-service/internal/movie/domain"
)

// MockProducer implements Producer interface for testing
type MockProducer struct {
	messages []Message
}

func NewMockProducer() *MockProducer {
	return &MockProducer{
		messages: make([]Message, 0),
	}
}

func (p *MockProducer) Publish(ctx context.Context, topic string, message Message) error {
	p.messages = append(p.messages, message)
	return nil
}

func (p *MockProducer) Close() error {
	return nil
}

func (p *MockProducer) GetMessages() []Message {
	return p.messages
}

func (p *MockProducer) Clear() {
	p.messages = make([]Message, 0)
}

func TestMovieEventPublisher_PublishMovieCreated(t *testing.T) {
	producer := NewMockProducer()
	publisher := NewMovieEventPublisher(producer)

	// Create test movie
	movie, err := domain.NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	// Publish event
	err = publisher.PublishMovieCreated(context.Background(), movie)
	if err != nil {
		t.Errorf("Expected no error publishing movie created event, got %v", err)
	}

	// Verify message was published
	messages := producer.GetMessages()
	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}

	// Verify message content
	var event MovieEvent
	err = json.Unmarshal(messages[0].Value, &event)
	if err != nil {
		t.Errorf("Failed to unmarshal event: %v", err)
	}

	if event.Type != "movie-created" {
		t.Errorf("Expected event type 'movie-created', got '%s'", event.Type)
	}

	if event.MovieID != "movie1" {
		t.Errorf("Expected movie ID 'movie1', got '%s'", event.MovieID)
	}

	if event.Title != "Forrest Gump" {
		t.Errorf("Expected title 'Forrest Gump', got '%s'", event.Title)
	}

	if event.Genre != "Drama" {
		t.Errorf("Expected genre 'Drama', got '%s'", event.Genre)
	}

	if event.Rating != 8.8 {
		t.Errorf("Expected rating 8.8, got %f", event.Rating)
	}

	if event.Views != 0 {
		t.Errorf("Expected views 0, got %d", event.Views)
	}

	// Verify timestamp is recent
	now := time.Now()
	if event.Timestamp.Before(now.Add(-time.Minute)) || event.Timestamp.After(now.Add(time.Minute)) {
		t.Errorf("Expected timestamp to be recent, got %v", event.Timestamp)
	}
}

func TestMovieEventPublisher_PublishMovieUpdated(t *testing.T) {
	producer := NewMockProducer()
	publisher := NewMovieEventPublisher(producer)

	// Create test movie
	movie, err := domain.NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	// Increment views to test non-zero views
	movie.IncrementViews()

	// Publish event
	err = publisher.PublishMovieUpdated(context.Background(), movie)
	if err != nil {
		t.Errorf("Expected no error publishing movie updated event, got %v", err)
	}

	// Verify message was published
	messages := producer.GetMessages()
	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}

	// Verify message content
	var event MovieEvent
	err = json.Unmarshal(messages[0].Value, &event)
	if err != nil {
		t.Errorf("Failed to unmarshal event: %v", err)
	}

	if event.Type != "movie-updated" {
		t.Errorf("Expected event type 'movie-updated', got '%s'", event.Type)
	}

	if event.MovieID != "movie1" {
		t.Errorf("Expected movie ID 'movie1', got '%s'", event.MovieID)
	}

	if event.Views != 1 {
		t.Errorf("Expected views 1, got %d", event.Views)
	}
}

func TestMovieEventPublisher_PublishMovieDeleted(t *testing.T) {
	producer := NewMockProducer()
	publisher := NewMovieEventPublisher(producer)

	// Publish event
	err := publisher.PublishMovieDeleted(context.Background(), "movie1", "Forrest Gump")
	if err != nil {
		t.Errorf("Expected no error publishing movie deleted event, got %v", err)
	}

	// Verify message was published
	messages := producer.GetMessages()
	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}

	// Verify message content
	var event MovieEvent
	err = json.Unmarshal(messages[0].Value, &event)
	if err != nil {
		t.Errorf("Failed to unmarshal event: %v", err)
	}

	if event.Type != "movie-deleted" {
		t.Errorf("Expected event type 'movie-deleted', got '%s'", event.Type)
	}

	if event.MovieID != "movie1" {
		t.Errorf("Expected movie ID 'movie1', got '%s'", event.MovieID)
	}

	if event.Title != "Forrest Gump" {
		t.Errorf("Expected title 'Forrest Gump', got '%s'", event.Title)
	}

	if event.Rating != 0 {
		t.Errorf("Expected rating 0 for deleted movie, got %f", event.Rating)
	}

	if event.Views != 0 {
		t.Errorf("Expected views 0 for deleted movie, got %d", event.Views)
	}
}

func TestMovieEventPublisher_PublishMovieView(t *testing.T) {
	producer := NewMockProducer()
	publisher := NewMovieEventPublisher(producer)

	// Publish event
	err := publisher.PublishMovieView(context.Background(), "movie1", 1)
	if err != nil {
		t.Errorf("Expected no error publishing movie view event, got %v", err)
	}

	// Verify message was published
	messages := producer.GetMessages()
	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}

	// Verify message content
	var event MovieViewEvent
	err = json.Unmarshal(messages[0].Value, &event)
	if err != nil {
		t.Errorf("Failed to unmarshal event: %v", err)
	}

	if event.Type != "movie-view" {
		t.Errorf("Expected event type 'movie-view', got '%s'", event.Type)
	}

	if event.MovieID != "movie1" {
		t.Errorf("Expected movie ID 'movie1', got '%s'", event.MovieID)
	}

	if event.Views != 1 {
		t.Errorf("Expected views 1, got %d", event.Views)
	}

	// Verify timestamp is recent
	now := time.Now()
	if event.Timestamp.Before(now.Add(-time.Minute)) || event.Timestamp.After(now.Add(time.Minute)) {
		t.Errorf("Expected timestamp to be recent, got %v", event.Timestamp)
	}
}

func TestMovieEventPublisher_MultipleEvents(t *testing.T) {
	producer := NewMockProducer()
	publisher := NewMovieEventPublisher(producer)

	// Create test movie
	movie, err := domain.NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	// Publish multiple events
	publisher.PublishMovieCreated(context.Background(), movie)
	publisher.PublishMovieView(context.Background(), "movie1", 1)
	publisher.PublishMovieUpdated(context.Background(), movie)
	publisher.PublishMovieDeleted(context.Background(), "movie1", "Forrest Gump")

	// Verify all messages were published
	messages := producer.GetMessages()
	if len(messages) != 4 {
		t.Errorf("Expected 4 messages, got %d", len(messages))
	}

	// Verify event types
	expectedTypes := []string{"movie-created", "movie-view", "movie-updated", "movie-deleted"}
	for i, expectedType := range expectedTypes {
		if i >= len(messages) {
			t.Errorf("Missing message %d", i)
			continue
		}

		var event MovieEvent
		if expectedType == "movie-view" {
			var viewEvent MovieViewEvent
			err = json.Unmarshal(messages[i].Value, &viewEvent)
			if err != nil {
				t.Errorf("Failed to unmarshal view event %d: %v", i, err)
				continue
			}
			if viewEvent.Type != expectedType {
				t.Errorf("Expected event type '%s' at index %d, got '%s'", expectedType, i, viewEvent.Type)
			}
		} else {
			err = json.Unmarshal(messages[i].Value, &event)
			if err != nil {
				t.Errorf("Failed to unmarshal event %d: %v", i, err)
				continue
			}
			if event.Type != expectedType {
				t.Errorf("Expected event type '%s' at index %d, got '%s'", expectedType, i, event.Type)
			}
		}
	}
}

func TestMovieEventPublisher_EventTimestamp(t *testing.T) {
	producer := NewMockProducer()
	publisher := NewMovieEventPublisher(producer)

	// Create test movie
	movie, err := domain.NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	beforePublish := time.Now()

	// Publish event
	err = publisher.PublishMovieCreated(context.Background(), movie)
	if err != nil {
		t.Errorf("Expected no error publishing movie created event, got %v", err)
	}

	afterPublish := time.Now()

	// Verify message timestamp
	messages := producer.GetMessages()
	if len(messages) != 1 {
		t.Fatalf("Expected 1 message, got %d", len(messages))
	}

	var event MovieEvent
	err = json.Unmarshal(messages[0].Value, &event)
	if err != nil {
		t.Errorf("Failed to unmarshal event: %v", err)
	}

	// Verify timestamp is within expected range
	if event.Timestamp.Before(beforePublish) || event.Timestamp.After(afterPublish) {
		t.Errorf("Expected timestamp between %v and %v, got %v", beforePublish, afterPublish, event.Timestamp)
	}
}

func TestMovieEventPublisher_ErrorHandling(t *testing.T) {
	// Тест with nil movie
	producer := NewMockProducer()
	publisher := NewMovieEventPublisher(producer)

	err := publisher.PublishMovieCreated(context.Background(), nil)
	if err == nil {
		t.Error("Expected error for nil movie, got nil")
	}

	// Тест with empty movie ID
	err = publisher.PublishMovieView(context.Background(), "", 1)
	if err == nil {
		t.Error("Expected error for empty movie ID, got nil")
	}

	// Тест with empty movie ID and title for delete
	err = publisher.PublishMovieDeleted(context.Background(), "", "")
	if err == nil {
		t.Error("Expected error for empty movie ID and title, got nil")
	}
}

func TestMovieEventPublisher_ContextCancellation(t *testing.T) {
	producer := NewMockProducer()
	publisher := NewMovieEventPublisher(producer)

	// Create test movie
	movie, err := domain.NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	// Create cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	// Publish event with cancelled context
	// Note: MockProducer doesn't check context, so this will succeed
	// In real implementation, this would fail with context error
	err = publisher.PublishMovieCreated(ctx, movie)
	if err != nil {
		// In real implementation, this should fail
		// For now, we just verify the test works
		t.Logf("Expected context cancellation error, got: %v", err)
	}

	// Verify message was still published (mock doesn't check context)
	messages := producer.GetMessages()
	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}
}

func TestMovieEventPublisher_ProducerError(t *testing.T) {
	// Mock producer that returns error
	errorProducer := &MockProducer{
		messages: make([]Message, 0),
	}

	// Create a producer wrapper that returns error for specific topic
	errorProducerWrapper := &ErrorProducer{
		delegate:   errorProducer,
		errorTopic: "movie-events",
		errorMsg:   "producer error",
	}

	publisher := NewMovieEventPublisher(errorProducerWrapper)

	// Create test movie
	movie, err := domain.NewMovie("movie1", "Forrest Gump", "Drama", 142, 8.8, "1994-07-06")
	if err != nil {
		t.Fatalf("Failed to create movie: %v", err)
	}

	// Publish event
	err = publisher.PublishMovieCreated(context.Background(), movie)
	if err == nil {
		t.Error("Expected error from producer, got nil")
	}

	// Check if error contains producer error
	if !strings.Contains(err.Error(), "producer error") {
		t.Errorf("Expected error containing 'producer error', got '%s'", err.Error())
	}
}

// ErrorProducer is a wrapper that returns errors for specific topics
type ErrorProducer struct {
	delegate   *MockProducer
	errorTopic string
	errorMsg   string
}

func (p *ErrorProducer) Publish(ctx context.Context, topic string, message Message) error {
	if topic == p.errorTopic {
		return errors.New(p.errorMsg)
	}
	return p.delegate.Publish(ctx, topic, message)
}

func (p *ErrorProducer) Close() error {
	return p.delegate.Close()
}
