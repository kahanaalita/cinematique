package repository

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"cinematique/services/user-service/internal/user/domain"
)

// MockFavoritesRepository для тестирования
type MockFavoritesRepository struct {
	mock.Mock
}

func (m *MockFavoritesRepository) AddToFavorites(ctx context.Context, userID uuid.UUID, movieID string) error {
	args := m.Called(ctx, userID, movieID)
	return args.Error(0)
}

func (m *MockFavoritesRepository) RemoveFromFavorites(ctx context.Context, userID uuid.UUID, movieID string) error {
	args := m.Called(ctx, userID, movieID)
	return args.Error(0)
}

func (m *MockFavoritesRepository) GetFavorites(ctx context.Context, userID uuid.UUID, offset, limit int) ([]*domain.WatchHistoryEntry, error) {
	args := m.Called(ctx, userID, offset, limit)
	return args.Get(0).([]*domain.WatchHistoryEntry), args.Error(1)
}

func (m *MockFavoritesRepository) IsFavorite(ctx context.Context, userID uuid.UUID, movieID string) (bool, error) {
	args := m.Called(ctx, userID, movieID)
	return args.Bool(0), args.Error(1)
}

func (m *MockFavoritesRepository) ClearFavorites(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func TestFavoritesRepository_AddToFavorites(t *testing.T) {
	ctx := context.Background()

	t.Run("successful add", func(t *testing.T) {
		mockRepo := new(MockFavoritesRepository)
		userID := uuid.New()
		movieID := "movie-123"

		mockRepo.On("AddToFavorites", ctx, userID, movieID).Return(nil).Once()

		err := mockRepo.AddToFavorites(ctx, userID, movieID)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("duplicate add", func(t *testing.T) {
		mockRepo := new(MockFavoritesRepository)
		userID := uuid.New()
		movieID := "movie-123"

		mockRepo.On("AddToFavorites", ctx, userID, movieID).Return(domain.ErrFavoriteExists).Once()

		err := mockRepo.AddToFavorites(ctx, userID, movieID)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrFavoriteExists, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestFavoritesRepository_RemoveFromFavorites(t *testing.T) {
	ctx := context.Background()

	t.Run("successful remove", func(t *testing.T) {
		mockRepo := new(MockFavoritesRepository)
		userID := uuid.New()
		movieID := "movie-123"

		mockRepo.On("RemoveFromFavorites", ctx, userID, movieID).Return(nil).Once()

		err := mockRepo.RemoveFromFavorites(ctx, userID, movieID)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		mockRepo := new(MockFavoritesRepository)
		userID := uuid.New()
		movieID := "movie-123"

		mockRepo.On("RemoveFromFavorites", ctx, userID, movieID).Return(domain.ErrFavoriteNotFound).Once()

		err := mockRepo.RemoveFromFavorites(ctx, userID, movieID)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrFavoriteNotFound, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestFavoritesRepository_GetFavorites(t *testing.T) {
	ctx := context.Background()

	t.Run("get paginated favorites", func(t *testing.T) {
		mockRepo := new(MockFavoritesRepository)
		userID := uuid.New()

		expectedFavorites := []*domain.WatchHistoryEntry{
			{UserID: userID, MovieID: "movie-1"},
			{UserID: userID, MovieID: "movie-2"},
		}

		mockRepo.On("GetFavorites", ctx, userID, 0, 10).Return(expectedFavorites, nil).Once()

		favorites, err := mockRepo.GetFavorites(ctx, userID, 0, 10)

		assert.NoError(t, err)
		assert.Len(t, favorites, 2)
		assert.Equal(t, "movie-1", favorites[0].MovieID)
		mockRepo.AssertExpectations(t)
	})

	t.Run("empty favorites", func(t *testing.T) {
		mockRepo := new(MockFavoritesRepository)
		userID := uuid.New()

		mockRepo.On("GetFavorites", ctx, userID, 0, 10).Return([]*domain.WatchHistoryEntry{}, nil).Once()

		favorites, err := mockRepo.GetFavorites(ctx, userID, 0, 10)

		assert.NoError(t, err)
		assert.Len(t, favorites, 0)
		mockRepo.AssertExpectations(t)
	})
}

func TestFavoritesRepository_IsFavorite(t *testing.T) {
	ctx := context.Background()

	t.Run("is favorite", func(t *testing.T) {
		mockRepo := new(MockFavoritesRepository)
		userID := uuid.New()
		movieID := "movie-123"

		mockRepo.On("IsFavorite", ctx, userID, movieID).Return(true, nil).Once()

		isFavorite, err := mockRepo.IsFavorite(ctx, userID, movieID)

		assert.NoError(t, err)
		assert.True(t, isFavorite)
		mockRepo.AssertExpectations(t)
	})

	t.Run("is not favorite", func(t *testing.T) {
		mockRepo := new(MockFavoritesRepository)
		userID := uuid.New()
		movieID := "movie-123"

		mockRepo.On("IsFavorite", ctx, userID, movieID).Return(false, nil).Once()

		isFavorite, err := mockRepo.IsFavorite(ctx, userID, movieID)

		assert.NoError(t, err)
		assert.False(t, isFavorite)
		mockRepo.AssertExpectations(t)
	})
}

func TestFavoritesRepository_ClearFavorites(t *testing.T) {
	ctx := context.Background()

	t.Run("clear all favorites", func(t *testing.T) {
		mockRepo := new(MockFavoritesRepository)
		userID := uuid.New()

		mockRepo.On("ClearFavorites", ctx, userID).Return(nil).Once()

		err := mockRepo.ClearFavorites(ctx, userID)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})
}
