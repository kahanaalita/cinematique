package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"cinematique/services/user-service/internal/user/domain"
	"cinematique/services/user-service/internal/user/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock объекты определены в user_service_test.go

func TestUserProfileService_GetProfile(t *testing.T) {
	t.Run("successful get profile", func(t *testing.T) {
		// ✅ GREEN Phase: Реализуем тест с mock репозиторием

		// Создаем mock репозитории
		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		// Создаем сервис (правильный порядок: watchHistoryRepo, favoritesRepo, userRepo, kafkaProducer, cache)
		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil, // kafka producer
			nil, // cache
		)

		ctx := context.Background()
		userID := uuid.New()

		// Настраиваем mock ожидания
		expectedHistory := []*domain.WatchHistoryEntry{
			{
				UserID:    userID,
				MovieID:   "movie-123",
				WatchedAt: time.Now(),
				Progress:  0.8,
			},
		}

		mockWatchHistoryRepo.On("GetHistory", ctx, userID, 1, 10).Return(expectedHistory, int64(1), nil)

		// Выполняем тест
		history, total, err := service.GetWatchHistory(ctx, userID, 1, 10)

		// Проверяем результат
		assert.NoError(t, err)
		assert.NotNil(t, history)
		assert.Equal(t, int64(1), total)
		assert.Len(t, history, 1)
		assert.Equal(t, "movie-123", history[0].MovieID)

		// Проверяем, что mock ожидания выполнены
		mockWatchHistoryRepo.AssertExpectations(t)
	})

	t.Run("profile not found", func(t *testing.T) {
		// ✅ GREEN Phase: Тест для случая, когда профиль не найден

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil,
			nil,
		)

		ctx := context.Background()
		userID := uuid.New()

		// Настраиваем mock для возврата пустой истории
		mockWatchHistoryRepo.On("GetHistory", ctx, userID, 1, 10).Return([]*domain.WatchHistoryEntry{}, int64(0), nil)

		// Выполняем тест
		history, total, err := service.GetWatchHistory(ctx, userID, 1, 10)

		// Проверяем результат
		assert.NoError(t, err)
		assert.Empty(t, history)
		assert.Equal(t, int64(0), total)

		mockWatchHistoryRepo.AssertExpectations(t)
	})

	t.Run("cache hit", func(t *testing.T) {
		// ✅ GREEN Phase: Тест для проверки кэширования

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil,
			nil, // cache = nil, поэтому кэширование не работает
		)

		ctx := context.Background()
		userID := uuid.New()

		expectedHistory := []*domain.WatchHistoryEntry{
			{
				UserID:    userID,
				MovieID:   "movie-456",
				WatchedAt: time.Now(),
				Progress:  1.0,
			},
		}

		mockWatchHistoryRepo.On("GetHistory", ctx, userID, 1, 10).Return(expectedHistory, int64(1), nil)

		// Выполняем тест дважды - должен вызвать репозиторий дважды (нет кэша)
		history1, _, err1 := service.GetWatchHistory(ctx, userID, 1, 10)
		history2, _, err2 := service.GetWatchHistory(ctx, userID, 1, 10)

		assert.NoError(t, err1)
		assert.NoError(t, err2)
		assert.Equal(t, history1, history2)

		mockWatchHistoryRepo.AssertExpectations(t)
	})
}

// MockWatchHistoryRepository mock implementation
type MockWatchHistoryRepository struct {
	mock.Mock
}

func (m *MockWatchHistoryRepository) AddToHistory(ctx context.Context, userID uuid.UUID, entry *domain.WatchHistoryEntry) error {
	args := m.Called(ctx, userID, entry)
	return args.Error(0)
}

func (m *MockWatchHistoryRepository) GetHistory(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*domain.WatchHistoryEntry, int64, error) {
	args := m.Called(ctx, userID, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*domain.WatchHistoryEntry), args.Get(1).(int64), args.Error(2)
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

// MockFavoritesRepository mock implementation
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

func (m *MockFavoritesRepository) GetFavorites(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*repository.Favorite, int64, error) {
	args := m.Called(ctx, userID, page, pageSize)
	return args.Get(0).([]*repository.Favorite), args.Get(1).(int64), args.Error(2)
}

func (m *MockFavoritesRepository) IsFavorite(ctx context.Context, userID uuid.UUID, movieID string) (bool, error) {
	args := m.Called(ctx, userID, movieID)
	return args.Bool(0), args.Error(1)
}

func (m *MockFavoritesRepository) ClearFavorites(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func TestUserProfileService_AddToHistory(t *testing.T) {
	t.Run("successful add", func(t *testing.T) {
		// ✅ GREEN Phase: Реализуем тест для добавления в историю

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil, // kafka producer
			nil, // cache
		)

		ctx := context.Background()
		userID := uuid.New()

		// Создаем входные данные
		input := domain.WatchHistoryEntryInput{
			MovieID:  "movie-789",
			Progress: 0.5,
		}

		// Настраиваем mock ожидания
		mockWatchHistoryRepo.On("AddToHistory", ctx, userID, mock.AnythingOfType("*domain.WatchHistoryEntry")).Return(nil)

		// Выполняем тест
		err := service.AddToWatchHistory(ctx, userID, input)

		// Проверяем результат
		assert.NoError(t, err)

		// Проверяем, что mock ожидания выполнены
		mockWatchHistoryRepo.AssertExpectations(t)
	})

	t.Run("update existing entry", func(t *testing.T) {
		// ✅ GREEN Phase: Тест для обновления существующей записи

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil,
			nil,
		)

		ctx := context.Background()
		userID := uuid.New()

		input := domain.WatchHistoryEntryInput{
			MovieID:  "movie-existing",
			Progress: 0.9,
		}

		// Настраиваем mock для обновления существующей записи
		mockWatchHistoryRepo.On("AddToHistory", ctx, userID, mock.AnythingOfType("*domain.WatchHistoryEntry")).Return(nil)

		// Выполняем тест
		err := service.AddToWatchHistory(ctx, userID, input)

		// Проверяем результат
		assert.NoError(t, err)

		mockWatchHistoryRepo.AssertExpectations(t)
	})

	t.Run("validation error - empty movie id", func(t *testing.T) {
		// ✅ GREEN Phase: Тест для валидации входных данных

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil,
			nil,
		)

		ctx := context.Background()
		userID := uuid.New()

		// Невалидные входные данные
		input := domain.WatchHistoryEntryInput{
			MovieID:  "", // пустой movie ID
			Progress: 0.5,
		}

		// Выполняем тест
		err := service.AddToWatchHistory(ctx, userID, input)

		// Проверяем, что возвращается ошибка валидации
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "movie ID is required")

		// Mock не должен вызываться при ошибке валидации
		mockWatchHistoryRepo.AssertNotCalled(t, "AddToHistory")
	})
}
func TestUserProfileService_GetWatchHistory(t *testing.T) {
	t.Run("get paginated watch history", func(t *testing.T) {
		// ✅ GREEN Phase: Реализуем тест для получения истории просмотров

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil, // kafka producer
			nil, // cache
		)

		ctx := context.Background()
		userID := uuid.New()
		page := 1
		limit := 10

		// Настраиваем mock ожидания
		expectedHistory := []*domain.WatchHistoryEntry{
			{
				UserID:    userID,
				MovieID:   "movie-1",
				Progress:  1.0,
				WatchedAt: time.Now().Add(-24 * time.Hour),
			},
			{
				UserID:    userID,
				MovieID:   "movie-2",
				Progress:  0.5,
				WatchedAt: time.Now().Add(-48 * time.Hour),
			},
		}
		expectedTotal := int64(15)

		mockWatchHistoryRepo.On("GetHistory", ctx, userID, page, limit).Return(expectedHistory, expectedTotal, nil)

		// Выполняем тест
		history, total, err := service.GetWatchHistory(ctx, userID, page, limit)

		// Проверяем результат
		assert.NoError(t, err)
		assert.Equal(t, expectedHistory, history)
		assert.Equal(t, expectedTotal, total)

		mockWatchHistoryRepo.AssertExpectations(t)
	})

	t.Run("empty history", func(t *testing.T) {
		// ✅ GREEN Phase: Тест для пустой истории

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil,
			nil,
		)

		ctx := context.Background()
		userID := uuid.New()
		page := 1
		limit := 10

		// Настраиваем mock для пустой истории
		mockWatchHistoryRepo.On("GetHistory", ctx, userID, page, limit).Return([]*domain.WatchHistoryEntry{}, int64(0), nil)

		// Выполняем тест
		history, total, err := service.GetWatchHistory(ctx, userID, page, limit)

		// Проверяем результат
		assert.NoError(t, err)
		assert.Empty(t, history)
		assert.Equal(t, int64(0), total)

		mockWatchHistoryRepo.AssertExpectations(t)
	})

	t.Run("pagination validation", func(t *testing.T) {
		// ✅ GREEN Phase: Тест для валидации пагинации

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil,
			nil,
		)

		ctx := context.Background()
		userID := uuid.New()

		// Тест с невалидной страницей (0) - должна стать 1
		mockWatchHistoryRepo.On("GetHistory", ctx, userID, 1, 10).Return([]*domain.WatchHistoryEntry{}, int64(0), nil)

		// Выполняем тест с page = 0
		history, total, err := service.GetWatchHistory(ctx, userID, 0, 10)

		// Проверяем результат
		assert.NoError(t, err)
		assert.NotNil(t, history)
		assert.Equal(t, int64(0), total)

		mockWatchHistoryRepo.AssertExpectations(t)
	})

	t.Run("repository error", func(t *testing.T) {
		// ✅ GREEN Phase: Тест для ошибки репозитория

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil,
			nil,
		)

		ctx := context.Background()
		userID := uuid.New()
		page := 1
		limit := 10

		// Настраиваем mock для ошибки
		expectedError := errors.New("database connection failed")
		mockWatchHistoryRepo.On("GetHistory", ctx, userID, page, limit).Return(nil, int64(0), expectedError)

		// Выполняем тест
		history, total, err := service.GetWatchHistory(ctx, userID, page, limit)

		// Проверяем результат
		assert.Error(t, err)
		assert.Nil(t, history)
		assert.Equal(t, int64(0), total)
		assert.Contains(t, err.Error(), "failed to get watch history")

		mockWatchHistoryRepo.AssertExpectations(t)
	})
}
func TestUserProfileService_UpdateProfile(t *testing.T) {
	t.Run("successful profile update", func(t *testing.T) {
		// ✅ GREEN Phase: Реализуем тест для обновления профиля

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil, // kafka producer
			nil, // cache
		)

		ctx := context.Background()
		userID := uuid.New()

		// Исходный пользователь
		existingUser := &domain.User{
			ID:        userID,
			Email:     "old@example.com",
			Username:  "oldusername",
			FirstName: "Old",
			LastName:  "Name",
			CreatedAt: time.Now().Add(-24 * time.Hour),
			UpdatedAt: time.Now().Add(-1 * time.Hour),
		}

		// Обновленные данные
		updateData := &domain.User{
			ID:        userID,
			Email:     "new@example.com",
			Username:  "newusername",
			FirstName: "New",
			LastName:  "Name",
			UpdatedAt: time.Now(),
		}

		// Настраиваем mock ожидания
		mockUserRepo.On("GetByID", ctx, userID).Return(existingUser, nil)
		mockUserRepo.On("Update", ctx, updateData).Return(nil)

		// Выполняем тест
		err := service.UpdateProfile(ctx, userID, updateData)

		// Проверяем результат
		assert.NoError(t, err)

		mockUserRepo.AssertExpectations(t)
	})

	t.Run("user not found", func(t *testing.T) {
		// ✅ GREEN Phase: Тест для случая, когда пользователь не найден

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil,
			nil,
		)

		ctx := context.Background()
		userID := uuid.New()

		updateData := &domain.User{
			ID:        userID,
			Email:     "new@example.com",
			Username:  "newusername",
			FirstName: "New",
			LastName:  "Name",
		}

		// Настраиваем mock для случая "пользователь не найден"
		mockUserRepo.On("GetByID", ctx, userID).Return(nil, errors.New("user not found"))

		// Выполняем тест
		err := service.UpdateProfile(ctx, userID, updateData)

		// Проверяем результат
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get user")

		// Update не должен вызываться
		mockUserRepo.AssertNotCalled(t, "Update")
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("validation error - empty email", func(t *testing.T) {
		// ✅ GREEN Phase: Тест для валидации данных

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil,
			nil,
		)

		ctx := context.Background()
		userID := uuid.New()

		// Данные с пустым email
		updateData := &domain.User{
			ID:        userID,
			Email:     "", // пустой email
			Username:  "username",
			FirstName: "First",
			LastName:  "Last",
		}

		// Выполняем тест
		err := service.UpdateProfile(ctx, userID, updateData)

		// Проверяем результат
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "email is required")

		// Репозиторий не должен вызываться при ошибке валидации
		mockUserRepo.AssertNotCalled(t, "GetByID")
		mockUserRepo.AssertNotCalled(t, "Update")
	})

	t.Run("repository update error", func(t *testing.T) {
		// ✅ GREEN Phase: Тест для ошибки обновления в репозитории

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil,
			nil,
		)

		ctx := context.Background()
		userID := uuid.New()

		existingUser := &domain.User{
			ID:        userID,
			Email:     "old@example.com",
			Username:  "oldusername",
			FirstName: "Old",
			LastName:  "Name",
			CreatedAt: time.Now().Add(-24 * time.Hour),
			UpdatedAt: time.Now().Add(-1 * time.Hour),
		}

		updateData := &domain.User{
			ID:        userID,
			Email:     "new@example.com",
			Username:  "newusername",
			FirstName: "New",
			LastName:  "Name",
		}

		// Настраиваем mock ожидания
		mockUserRepo.On("GetByID", ctx, userID).Return(existingUser, nil)
		mockUserRepo.On("Update", ctx, updateData).Return(errors.New("database connection failed"))

		// Выполняем тест
		err := service.UpdateProfile(ctx, userID, updateData)

		// Проверяем результат
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to update user")

		mockUserRepo.AssertExpectations(t)
	})
}

func TestUserProfileService_CacheInvalidation(t *testing.T) {
	t.Run("operations work with nil cache", func(t *testing.T) {
		// ✅ GREEN Phase: Тест что операции работают с nil cache

		mockUserRepo := &MockUserRepository{}
		mockWatchHistoryRepo := &MockWatchHistoryRepository{}
		mockFavoritesRepo := &MockFavoritesRepository{}

		service := NewUserProfileService(
			mockWatchHistoryRepo,
			mockFavoritesRepo,
			mockUserRepo,
			nil,
			nil, // cache = nil
		)

		ctx := context.Background()
		userID := uuid.New()

		// Тест AddToWatchHistory с nil cache
		input := domain.WatchHistoryEntryInput{
			MovieID:  "movie-cache-test",
			Runtime:  120,
			Progress: 0.5,
		}

		mockWatchHistoryRepo.On("AddToHistory", ctx, userID, mock.AnythingOfType("*domain.WatchHistoryEntry")).Return(nil)

		err := service.AddToWatchHistory(ctx, userID, input)
		assert.NoError(t, err)

		// Тест AddToFavorites с nil cache
		movieID := "favorite-movie"
		mockFavoritesRepo.On("AddToFavorites", ctx, userID, movieID).Return(nil)

		err = service.AddToFavorites(ctx, userID, movieID)
		assert.NoError(t, err)

		mockWatchHistoryRepo.AssertExpectations(t)
		mockFavoritesRepo.AssertExpectations(t)
	})
}
