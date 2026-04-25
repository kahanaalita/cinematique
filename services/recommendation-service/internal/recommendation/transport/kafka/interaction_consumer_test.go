package kafka

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"

	"cinematique/services/recommendation-service/internal/recommendation/domain"
	"cinematique/shared/pkg/messaging"
)

// MockRecommendationEngine is a mock implementation of RecommendationEngine
type MockRecommendationEngine struct {
	mock.Mock
}

func (m *MockRecommendationEngine) GenerateRecommendations(ctx context.Context, req *domain.RecommendationRequest) (*domain.RecommendationResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RecommendationResponse), args.Error(1)
}

func (m *MockRecommendationEngine) GenerateCollaborativeFiltering(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.Recommendation, error) {
	args := m.Called(ctx, userID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Recommendation), args.Error(1)
}

func (m *MockRecommendationEngine) GenerateContentBased(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.Recommendation, error) {
	args := m.Called(ctx, userID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Recommendation), args.Error(1)
}

func (m *MockRecommendationEngine) GenerateHybrid(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.Recommendation, error) {
	args := m.Called(ctx, userID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Recommendation), args.Error(1)
}

func (m *MockRecommendationEngine) GenerateTrending(ctx context.Context, limit int) ([]*domain.Recommendation, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Recommendation), args.Error(1)
}

func (m *MockRecommendationEngine) GetSimilarMovies(ctx context.Context, req *domain.SimilarMoviesRequest) ([]*domain.MovieMetadata, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.MovieMetadata), args.Error(1)
}

func (m *MockRecommendationEngine) GetTrendingMovies(ctx context.Context, req *domain.TrendingRequest) ([]*domain.TrendingMovie, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.TrendingMovie), args.Error(1)
}

func (m *MockRecommendationEngine) UpdateUserProfile(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockRecommendationEngine) ProcessInteraction(ctx context.Context, interaction *domain.UserInteraction) error {
	args := m.Called(ctx, interaction)
	return args.Error(0)
}

func TestInteractionConsumer_HandleUserInteraction(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	mockEngine := new(MockRecommendationEngine)
	consumer := NewInteractionConsumer(mockEngine, logger)

	userID := uuid.New()
	movieID := "movie-123"

	tests := []struct {
		name        string
		event       map[string]interface{}
		expectError bool
		setupMock   func()
	}{
		{
			name: "успешная обработка события просмотра",
			event: map[string]interface{}{
				"user_id":   userID.String(),
				"movie_id":  movieID,
				"type":      domain.InteractionView,
				"value":     0.0,
				"timestamp": time.Now(),
			},
			expectError: false,
			setupMock: func() {
				mockEngine.On("ProcessInteraction", mock.Anything, mock.MatchedBy(func(i *domain.UserInteraction) bool {
					return i.UserID == userID && i.MovieID == movieID && i.Type == domain.InteractionView
				})).Return(nil).Once()
			},
		},
		{
			name: "успешная обработка события добавления в избранное",
			event: map[string]interface{}{
				"user_id":   userID.String(),
				"movie_id":  movieID,
				"type":      domain.InteractionFavorite,
				"value":     1.0,
				"timestamp": time.Now(),
			},
			expectError: false,
			setupMock: func() {
				mockEngine.On("ProcessInteraction", mock.Anything, mock.MatchedBy(func(i *domain.UserInteraction) bool {
					return i.UserID == userID && i.MovieID == movieID && i.Type == domain.InteractionFavorite
				})).Return(nil).Once()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			messageBytes, _ := json.Marshal(tt.event)
			msg := &messaging.Message{
				Topic: "user-interactions",
				Value: messageBytes,
			}
			err := consumer.handleUserInteraction(context.Background(), msg)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockEngine.AssertExpectations(t)
		})
	}
}

