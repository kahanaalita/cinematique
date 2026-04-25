package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"cinematique/services/user-service/internal/user/domain"
)

// MockWatchHistoryRepository для тестирования
type MockWatchHistoryRepository struct {
	mock.Mock
}

func (m *MockWatchHistoryRepository) AddToHistory(ctx context.Context, userID uuid.UUID, movieID string, progress float64) error {
	args := m.Called(ctx, userID, movieID, progress)
	return args.Error(0)
}

func (m *MockWatchHistoryRepository) GetHistory(ctx context.Context, userID uuid.UUID, offset, limit int) ([]*domain.WatchHistoryEntry, error) {
	args := m.Called(ctx, userID, offset, limit)
	return args.Get(0).([]*domain.WatchHistoryEntry), args.Error(1)
}

func (m *MockWatchHistoryRepository) GetHistoryByMovieID(ctx context.Context, userID uuid.UUID, movieID string) (*domain.WatchHistoryEntry, error) {
	args := m.Called(ctx, userID, movieID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.WatchHistoryEntry), args.Error(1)
}

func (m *MockWatchHistoryRepository) DeleteFromHistory(ctx context.Context, userID uuid.UUID, movieID string) error {
	args := m.Called(ctx, userID, movieID)
	return args.Error(0)
}

func (m *MockWatchHistoryRepository) ClearHistory(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func TestWatchHistoryRepository_AddToHistory(t *testing.T) {
	ctx := context.Background()

	t.Run("successful add to history", func(t *testing.T) {
		mockRepo := new(MockWatchHistoryRepository)
		userID := uuid.New()
		movieID := "movie-123"
		progress := 0.5

		mockRepo.On("AddToHistory", ctx, userID, movieID, progress).Return(nil).Once()

		err := mockRepo.AddToHistory(ctx, userID, movieID, progress)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("update existing entry", func(t *testing.T) {
		mockRepo := new(MockWatchHistoryRepository)
		userID := uuid.New()
		movieID := "movie-123"
		progress := 0.8

		mockRepo.On("AddToHistory", ctx, userID, movieID, progress).Return(nil).Once()

		err := mockRepo.AddToHistory(ctx, userID, movieID, progress)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestWatchHistoryRepository_GetHistory(t *testing.T) {
	ctx := context.Background()

	t.Run("get paginated history", func(t *testing.T) {
		mockRepo := new(MockWatchHistoryRepository)
		userID := uuid.New()

		expectedHistory := []*domain.WatchHistoryEntry{
			{
				UserID:    userID,
				MovieID:   "movie-1",
				Progress:  0.5,
				WatchedAt: time.Now(),
			},
			{
				UserID:    userID,
				MovieID:   "movie-2",
				Progress:  1.0,
				WatchedAt: time.Now(),
			},
		}

		mockRepo.On("GetHistory", ctx, userID, 0, 10).Return(expectedHistory, nil).Once()

		history, err := mockRepo.GetHistory(ctx, userID, 0, 10)

		assert.NoError(t, err)
		assert.Len(t, history, 2)
		assert.Equal(t, "movie-1", history[0].MovieID)
		assert.Equal(t, 0.5, history[0].Progress)
		mockRepo.AssertExpectations(t)
	})

	t.Run("empty history", func(t *testing.T) {
		mockRepo := new(MockWatchHistoryRepository)
		userID := uuid.New()

		mockRepo.On("GetHistory", ctx, userID, 0, 10).Return([]*domain.WatchHistoryEntry{}, nil).Once()

		history, err := mockRepo.GetHistory(ctx, userID, 0, 10)

		assert.NoError(t, err)
		assert.Len(t, history, 0)
		mockRepo.AssertExpectations(t)
	})
}

func TestWatchHistoryRepository_GetHistoryByMovieID(t *testing.T) {
	ctx := context.Background()

	t.Run("entry found", func(t *testing.T) {
		mockRepo := new(MockWatchHistoryRepository)
		userID := uuid.New()
		movieID := "movie-123"

		expectedEntry := &domain.WatchHistoryEntry{
			UserID:    userID,
			MovieID:   movieID,
			Progress:  0.75,
			WatchedAt: time.Now(),
		}

		mockRepo.On("GetHistoryByMovieID", ctx, userID, movieID).Return(expectedEntry, nil).Once()

		entry, err := mockRepo.GetHistoryByMovieID(ctx, userID, movieID)

		assert.NoError(t, err)
		assert.NotNil(t, entry)
		assert.Equal(t, movieID, entry.MovieID)
		assert.Equal(t, 0.75, entry.Progress)
		mockRepo.AssertExpectations(t)
	})

	t.Run("entry not found", func(t *testing.T) {
		mockRepo := new(MockWatchHistoryRepository)
		userID := uuid.New()
		movieID := "movie-123"

		mockRepo.On("GetHistoryByMovieID", ctx, userID, movieID).Return(nil, domain.ErrFavoriteNotFound).Once()

		entry, err := mockRepo.GetHistoryByMovieID(ctx, userID, movieID)

		assert.Error(t, err)
		assert.Nil(t, entry)
		assert.Equal(t, domain.ErrFavoriteNotFound, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestWatchHistoryRepository_DeleteFromHistory(t *testing.T) {
	ctx := context.Background()

	t.Run("successful delete", func(t *testing.T) {
		mockRepo := new(MockWatchHistoryRepository)
		userID := uuid.New()
		movieID := "movie-123"

		mockRepo.On("DeleteFromHistory", ctx, userID, movieID).Return(nil).Once()

		err := mockRepo.DeleteFromHistory(ctx, userID, movieID)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("entry not found", func(t *testing.T) {
		mockRepo := new(MockWatchHistoryRepository)
		userID := uuid.New()
		movieID := "movie-123"

		mockRepo.On("DeleteFromHistory", ctx, userID, movieID).Return(domain.ErrFavoriteNotFound).Once()

		err := mockRepo.DeleteFromHistory(ctx, userID, movieID)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrFavoriteNotFound, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestWatchHistoryRepository_ClearHistory(t *testing.T) {
	ctx := context.Background()

	t.Run("clear all history", func(t *testing.T) {
		mockRepo := new(MockWatchHistoryRepository)
		userID := uuid.New()

		mockRepo.On("ClearHistory", ctx, userID).Return(nil).Once()

		err := mockRepo.ClearHistory(ctx, userID)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})
}
