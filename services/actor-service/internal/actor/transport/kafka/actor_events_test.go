package kafka

import (
	"context"
	"testing"
	"time"

	"cinematique/services/actor-service/internal/actor/domain"
)

// Mock Kafka producer for testing
type MockKafkaProducer struct {
	messages []Message
}

func NewMockKafkaProducer() *MockKafkaProducer {
	return &MockKafkaProducer{
		messages: make([]Message, 0),
	}
}

func (m *MockKafkaProducer) Publish(ctx context.Context, topic string, key string, message interface{}) error {
	msg := Message{
		Topic:   topic,
		Key:     key,
		Message: message,
		Time:    time.Now(),
	}
	m.messages = append(m.messages, msg)
	return nil
}

func (m *MockKafkaProducer) GetMessages() []Message {
	return m.messages
}

func (m *MockKafkaProducer) Clear() {
	m.messages = make([]Message, 0)
}

type Message struct {
	Topic   string
	Key     string
	Message interface{}
	Time    time.Time
}

func TestActorEventPublisher_PublishActorCreated(t *testing.T) {
	producer := NewMockKafkaProducer()
	publisher := NewActorEventPublisher(producer)

	actor, err := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}

	err = publisher.PublishActorCreated(context.Background(), actor)
	if err != nil {
		t.Errorf("Expected no error publishing actor created event, got %v", err)
	}

	messages := producer.GetMessages()
	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}

	message := messages[0]
	if message.Topic != "actor-updates" {
		t.Errorf("Expected topic 'actor-updates', got '%s'", message.Topic)
	}

	if message.Key != "123" {
		t.Errorf("Expected key '123', got '%s'", message.Key)
	}

	// Verify message structure
	eventData, ok := message.Message.(ActorEvent)
	if !ok {
		t.Fatal("Expected message to be ActorEvent")
	}

	if eventData.EventType != "actor-created" {
		t.Errorf("Expected event_type 'actor-created', got '%v'", eventData.EventType)
	}

	if eventData.ActorID != "123" {
		t.Errorf("Expected actor_id '123', got '%v'", eventData.ActorID)
	}

	if eventData.ActorName != "Tom Hanks" {
		t.Errorf("Expected actor_name 'Tom Hanks', got '%v'", eventData.ActorName)
	}
}

func TestActorEventPublisher_PublishActorUpdated(t *testing.T) {
	producer := NewMockKafkaProducer()
	publisher := NewActorEventPublisher(producer)

	actor, err := domain.NewActor("123", "Tom Hanks", "Updated biography", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}

	err = publisher.PublishActorUpdated(context.Background(), actor)
	if err != nil {
		t.Errorf("Expected no error publishing actor updated event, got %v", err)
	}

	messages := producer.GetMessages()
	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}

	message := messages[0]
	if message.Topic != "actor-updates" {
		t.Errorf("Expected topic 'actor-updates', got '%s'", message.Topic)
	}

	eventData, ok := message.Message.(ActorEvent)
	if !ok {
		t.Fatal("Expected message to be ActorEvent")
	}

	if eventData.EventType != "actor-updated" {
		t.Errorf("Expected event_type 'actor-updated', got '%v'", eventData.EventType)
	}

	if eventData.ActorID != "123" {
		t.Errorf("Expected actor_id '123', got '%v'", eventData.ActorID)
	}

	if eventData.Biography != "Updated biography" {
		t.Errorf("Expected biography 'Updated biography', got '%v'", eventData.Biography)
	}
}

func TestActorEventPublisher_PublishActorDeleted(t *testing.T) {
	producer := NewMockKafkaProducer()
	publisher := NewActorEventPublisher(producer)

	err := publisher.PublishActorDeleted(context.Background(), "123")
	if err != nil {
		t.Errorf("Expected no error publishing actor deleted event, got %v", err)
	}

	messages := producer.GetMessages()
	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}

	message := messages[0]
	if message.Topic != "actor-updates" {
		t.Errorf("Expected topic 'actor-updates', got '%s'", message.Topic)
	}

	if message.Key != "123" {
		t.Errorf("Expected key '123', got '%s'", message.Key)
	}

	eventData, ok := message.Message.(ActorEvent)
	if !ok {
		t.Fatal("Expected message to be ActorEvent")
	}

	if eventData.EventType != "actor-deleted" {
		t.Errorf("Expected event_type 'actor-deleted', got '%v'", eventData.EventType)
	}

	if eventData.ActorID != "123" {
		t.Errorf("Expected actor_id '123', got '%v'", eventData.ActorID)
	}
}

func TestActorEventPublisher_PublishMovieAddedToActor(t *testing.T) {
	producer := NewMockKafkaProducer()
	publisher := NewActorEventPublisher(producer)

	actor, err := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Failed to create actor: %v", err)
	}

	actor.Filmography().AddMovie("movie1", "Forrest Gump", 1994)

	err = publisher.PublishMovieAddedToActor(context.Background(), actor, "movie1", "Forrest Gump", 1994)
	if err != nil {
		t.Errorf("Expected no error publishing movie added event, got %v", err)
	}

	messages := producer.GetMessages()
	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}

	message := messages[0]
	if message.Topic != "actor-updates" {
		t.Errorf("Expected topic 'actor-updates', got '%s'", message.Topic)
	}

	if message.Key != "123" {
		t.Errorf("Expected key '123', got '%s'", message.Key)
	}

	eventData, ok := message.Message.(ActorEvent)
	if !ok {
		t.Fatal("Expected message to be ActorEvent")
	}

	if eventData.EventType != "movie-added-to-actor" {
		t.Errorf("Expected event_type 'movie-added-to-actor', got '%v'", eventData.EventType)
	}

	if eventData.ActorID != "123" {
		t.Errorf("Expected actor_id '123', got '%v'", eventData.ActorID)
	}

	if eventData.MovieID != "movie1" {
		t.Errorf("Expected movie_id 'movie1', got '%v'", eventData.MovieID)
	}

	if eventData.MovieTitle != "Forrest Gump" {
		t.Errorf("Expected movie_title 'Forrest Gump', got '%v'", eventData.MovieTitle)
	}

	if eventData.Year != 1994 {
		t.Errorf("Expected year 1994, got %v", eventData.Year)
	}
}

func TestActorEventPublisher_PublishActorCreated_WithNilActor(t *testing.T) {
	producer := NewMockKafkaProducer()
	publisher := NewActorEventPublisher(producer)

	err := publisher.PublishActorCreated(context.Background(), nil)
	if err == nil {
		t.Error("Expected error for nil actor, got nil")
	}

	if err.Error() != "actor cannot be nil" {
		t.Errorf("Expected error 'actor cannot be nil', got '%s'", err.Error())
	}

	messages := producer.GetMessages()
	if len(messages) != 0 {
		t.Errorf("Expected 0 messages, got %d", len(messages))
	}
}

func TestActorEventPublisher_PublishActorUpdated_WithNilActor(t *testing.T) {
	producer := NewMockKafkaProducer()
	publisher := NewActorEventPublisher(producer)

	err := publisher.PublishActorUpdated(context.Background(), nil)
	if err == nil {
		t.Error("Expected error for nil actor, got nil")
	}

	if err.Error() != "actor cannot be nil" {
		t.Errorf("Expected error 'actor cannot be nil', got '%s'", err.Error())
	}
}

func TestActorEventPublisher_PublishActorDeleted_WithEmptyID(t *testing.T) {
	producer := NewMockKafkaProducer()
	publisher := NewActorEventPublisher(producer)

	err := publisher.PublishActorDeleted(context.Background(), "")
	if err == nil {
		t.Error("Expected error for empty actor ID, got nil")
	}

	if err.Error() != "actor ID cannot be empty" {
		t.Errorf("Expected error 'actor ID cannot be empty', got '%s'", err.Error())
	}
}

func TestActorEventPublisher_PublishMovieAddedToActor_WithNilActor(t *testing.T) {
	producer := NewMockKafkaProducer()
	publisher := NewActorEventPublisher(producer)

	err := publisher.PublishMovieAddedToActor(context.Background(), nil, "movie1", "Forrest Gump", 1994)
	if err == nil {
		t.Error("Expected error for nil actor, got nil")
	}

	if err.Error() != "actor cannot be nil" {
		t.Errorf("Expected error 'actor cannot be nil', got '%s'", err.Error())
	}
}

func TestActorEventPublisher_EventTimestamp(t *testing.T) {
	producer := NewMockKafkaProducer()
	publisher := NewActorEventPublisher(producer)

	actor, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))

	beforePublish := time.Now().Add(-time.Second) // Add 1 second buffer
	err := publisher.PublishActorCreated(context.Background(), actor)
	afterPublish := time.Now().Add(time.Second) // Add 1 second buffer

	if err != nil {
		t.Fatalf("Failed to publish actor created event: %v", err)
	}

	messages := producer.GetMessages()
	message := messages[0]

	eventData, ok := message.Message.(ActorEvent)
	if !ok {
		t.Fatal("Expected message to be ActorEvent")
	}

	timestampStr := eventData.Timestamp

	timestamp, err := time.Parse(time.RFC3339, timestampStr)
	if err != nil {
		t.Fatalf("Failed to parse timestamp: %v", err)
	}

	if timestamp.Before(beforePublish) || timestamp.After(afterPublish) {
		t.Errorf("Timestamp %v is not within expected range [%v, %v]", timestamp, beforePublish, afterPublish)
	}
}

func TestActorEventPublisher_MultipleEvents(t *testing.T) {
	producer := NewMockKafkaProducer()
	publisher := NewActorEventPublisher(producer)

	actor, _ := domain.NewActor("123", "Tom Hanks", "American actor", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC))

	// Publish multiple events
	publisher.PublishActorCreated(context.Background(), actor)
	publisher.PublishActorUpdated(context.Background(), actor)
	publisher.PublishMovieAddedToActor(context.Background(), actor, "movie1", "Forrest Gump", 1994)
	publisher.PublishActorDeleted(context.Background(), "123")

	messages := producer.GetMessages()
	if len(messages) != 4 {
		t.Errorf("Expected 4 messages, got %d", len(messages))
	}

	expectedEventTypes := []string{"actor-created", "actor-updated", "movie-added-to-actor", "actor-deleted"}
	for i, expectedType := range expectedEventTypes {
		eventData := messages[i].Message.(ActorEvent)
		if eventData.EventType != expectedType {
			t.Errorf("Expected event_type '%s' at index %d, got '%v'", expectedType, i, eventData.EventType)
		}
	}
}
