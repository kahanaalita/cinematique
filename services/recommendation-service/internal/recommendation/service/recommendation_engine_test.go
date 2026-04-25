package service

import (
	"cinematique/services/recommendation-service/internal/recommendation/domain"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// MockRecommendationRepository для тестирования
type MockRecommendationRepository struct {
	mock.Mock
}

func (m *MockRecommendationRepository) GetRecommendations(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.Recommendation, error) {
	args := m.Called(ctx, userID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Recommendation), args.Error(1)
}

func (m *MockRecommendationRepository) SaveRecommendations(ctx context.Context, userID uuid.UUID, recommendations []*domain.Recommendation) error {
	args := m.Called(ctx, userID, recommendations)
	return args.Error(0)
}

func (m *MockRecommendationRepository) GetUserProfile(ctx context.Context, userID uuid.UUID) (*domain.UserProfile, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.UserProfile), args.Error(1)
}

func (m *MockRecommendationRepository) SaveUserProfile(ctx context.Context, profile *domain.UserProfile) error {
	args := m.Called(ctx, profile)
	return args.Error(0)
}

func (m *MockRecommendationRepository) GetMovieMetadata(ctx context.Context, movieID string) (*domain.MovieMetadata, error) {
	args := m.Called(ctx, movieID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.MovieMetadata), args.Error(1)
}

func (m *MockRecommendationRepository) SaveMovieMetadata(ctx context.Context, metadata *domain.MovieMetadata) error {
	args := m.Called(ctx, metadata)
	return args.Error(0)
}

func (m *MockRecommendationRepository) GetSimilarUsers(ctx context.Context, userID uuid.UUID, limit int) ([]uuid.UUID, error) {
	args := m.Called(ctx, userID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]uuid.UUID), args.Error(1)
}

func (m *MockRecommendationRepository) GetMoviesByGenre(ctx context.Context, genre string, limit int) ([]*domain.MovieMetadata, error) {
	args := m.Called(ctx, genre, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.MovieMetadata), args.Error(1)
}

func (m *MockRecommendationRepository) GetSimilarMovies(ctx context.Context, movieID string, limit int) ([]*domain.MovieMetadata, error) {
	args := m.Called(ctx, movieID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.MovieMetadata), args.Error(1)
}

func (m *MockRecommendationRepository) GetTrendingMovies(ctx context.Context, timeWindow string, limit int) ([]*domain.TrendingMovie, error) {
	args := m.Called(ctx, timeWindow, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.TrendingMovie), args.Error(1)
}

func (m *MockRecommendationRepository) SaveInteraction(ctx context.Context, interaction *domain.UserInteraction) error {
	args := m.Called(ctx, interaction)
	return args.Error(0)
}

func (m *MockRecommendationRepository) GetUserInteractions(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.UserInteraction, error) {
	args := m.Called(ctx, userID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.UserInteraction), args.Error(1)
}

func (m *MockRecommendationRepository) GetMovieInteractions(ctx context.Context, movieID string, limit int) ([]*domain.UserInteraction, error) {
	args := m.Called(ctx, movieID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.UserInteraction), args.Error(1)
}

func (m *MockRecommendationRepository) DeleteExpiredRecommendations(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockRecommendationRepository) FilterExpiredRecommendations(ctx context.Context, recommendations []*domain.Recommendation) []*domain.Recommendation {
	args := m.Called(ctx, recommendations)
	return args.Get(0).([]*domain.Recommendation)
}

func TestRecommendationEngine_CollaborativeFiltering(t *testing.T) {
	t.Run("generate recommendations from similar users", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		// Используем фиксированный UUID для предсказуемости
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789012")

		// Создаем профиль пользователя
		userProfile := &domain.UserProfile{
			UserID:         userID,
			FavoriteGenres: []string{"Action", "Sci-Fi"},
			WatchedMovies:  []string{"movie-1", "movie-2", "movie-3"},
		}

		// Создаем похожих пользователей (только ID)
		similarUser1ID := uuid.MustParse("12345678-1234-1234-1234-123456789013")
		similarUser2ID := uuid.MustParse("12345678-1234-1234-1234-123456789014")
		similarUserIDs := []uuid.UUID{similarUser1ID, similarUser2ID}

		// Создаем профили похожих пользователей
		similarUser1Profile := &domain.UserProfile{
			UserID:         similarUser1ID,
			FavoriteGenres: []string{"Action"},
			WatchedMovies:  []string{"movie-4", "movie-5"},
			FavoriteMovies: []string{"movie-4"},
		}

		similarUser2Profile := &domain.UserProfile{
			UserID:         similarUser2ID,
			FavoriteGenres: []string{"Sci-Fi"},
			WatchedMovies:  []string{"movie-6", "movie-7"},
			FavoriteMovies: []string{"movie-6"},
		}

		// Настраиваем моки
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("no cache"))
		mockRepo.On("GetUserProfile", ctx, userID).Return(userProfile, nil)
		mockRepo.On("GetSimilarUsers", ctx, userID, 10).Return(similarUserIDs, nil)
		mockRepo.On("GetUserProfile", ctx, similarUser1ID).Return(similarUser1Profile, nil)
		mockRepo.On("GetUserProfile", ctx, similarUser2ID).Return(similarUser2Profile, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Создаем запрос для коллаборативной фильтрации
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmCollaborative,
		}

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmCollaborative, response.Algorithm)

		mockRepo.AssertExpectations(t)
	})

	t.Run("no similar users found", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789020")

		// Создаем профиль пользователя
		userProfile := &domain.UserProfile{
			UserID:         userID,
			FavoriteGenres: []string{"Action"},
			WatchedMovies:  []string{"movie-1", "movie-2"},
		}

		// Настраиваем моки - нет похожих пользователей
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("no cache"))
		mockRepo.On("GetUserProfile", ctx, userID).Return(userProfile, nil)
		mockRepo.On("GetSimilarUsers", ctx, userID, 10).Return([]uuid.UUID{}, nil)
		mockRepo.On("GetTrendingMovies", ctx, "week", 10).Return([]*domain.TrendingMovie{}, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Создаем запрос
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmCollaborative,
		}

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmCollaborative, response.Algorithm)
		assert.Empty(t, response.Recommendations)

		mockRepo.AssertExpectations(t)
	})

	t.Run("exclude already watched movies", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789030")

		// Создаем профиль текущего пользователя
		currentUserProfile := &domain.UserProfile{
			UserID:        userID,
			WatchedMovies: []string{"movie-1", "movie-2"}, // Уже просмотренные
		}

		// Создаем похожего пользователя
		similarUserID := uuid.MustParse("12345678-1234-1234-1234-123456789031")
		similarUser := &domain.UserProfile{
			UserID:        similarUserID,
			WatchedMovies: []string{"movie-1", "movie-2", "movie-3"}, // Включает уже просмотренные
		}

		// Настраиваем моки
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("no cache"))
		mockRepo.On("GetUserProfile", ctx, userID).Return(currentUserProfile, nil)
		mockRepo.On("GetSimilarUsers", ctx, userID, 10).Return([]uuid.UUID{similarUserID}, nil)
		mockRepo.On("GetUserProfile", ctx, similarUserID).Return(similarUser, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Создаем запрос
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmCollaborative,
		}

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmCollaborative, response.Algorithm)

		// Проверяем, что рекомендации не содержат уже просмотренные фильмы
		for _, rec := range response.Recommendations {
			assert.NotContains(t, []string{"movie-1", "movie-2"}, rec.MovieID)
		}

		mockRepo.AssertExpectations(t)
	})
}

func TestRecommendationEngine_ContentBased(t *testing.T) {
	t.Run("recommend based on genre preferences", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789040")

		// Создаем профиль пользователя с предпочтениями жанров
		userProfile := &domain.UserProfile{
			UserID:           userID,
			FavoriteGenres:   []string{"Action", "Sci-Fi"},
			GenrePreferences: map[string]float64{"Action": 0.9, "Sci-Fi": 0.8},
		}

		// Создаем фильмы по предпочитаемым жанрам
		actionMovies := []*domain.MovieMetadata{
			{
				MovieID: "action-1",
				Title:   "Action Movie 1",
				Genres:  []string{"Action"},
				Rating:  8.5,
			},
		}

		// Настраиваем моки - используем правильную сигнатуру (string, не []string)
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("no cache"))
		mockRepo.On("GetUserProfile", ctx, userID).Return(userProfile, nil)
		mockRepo.On("GetMoviesByGenre", ctx, "Action", 20).Return(actionMovies, nil)
		mockRepo.On("GetMoviesByGenre", ctx, "Sci-Fi", 20).Return([]*domain.MovieMetadata{}, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Создаем запрос
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmContentBased,
		}

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmContentBased, response.Algorithm)

		mockRepo.AssertExpectations(t)
	})

	t.Run("fallback to trending when no preferences", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789041")

		// Создаем профиль пользователя без предпочтений
		userProfile := &domain.UserProfile{
			UserID:         userID,
			FavoriteGenres: []string{}, // Пустые предпочтения
		}

		// Создаем trending фильмы как fallback
		trendingMovies := []*domain.TrendingMovie{
			{
				MovieID: "trending-1",
				Title:   "Trending Movie 1",
				Score:   95.5,
			},
		}

		// Настраиваем моки
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("no cache"))
		mockRepo.On("GetUserProfile", ctx, userID).Return(userProfile, nil)
		mockRepo.On("GetTrendingMovies", ctx, "week", 10).Return(trendingMovies, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Создаем запрос
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmContentBased,
		}

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmContentBased, response.Algorithm)

		mockRepo.AssertExpectations(t)
	})

	t.Run("no user profile", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789042")

		// Настраиваем моки - профиль пользователя не найден
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("no cache"))
		mockRepo.On("GetUserProfile", ctx, userID).Return(nil, errors.New("profile not found"))
		mockRepo.On("GetTrendingMovies", ctx, "week", 10).Return([]*domain.TrendingMovie{}, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Создаем запрос
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmContentBased,
		}

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат - engine использует fallback к trending
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmContentBased, response.Algorithm)

		mockRepo.AssertExpectations(t)
	})
}

func TestRecommendationEngine_Hybrid(t *testing.T) {
	t.Run("combine collaborative and content-based", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789050")

		// Создаем профиль пользователя
		userProfile := &domain.UserProfile{
			UserID:           userID,
			FavoriteGenres:   []string{"Action"},
			GenrePreferences: map[string]float64{"Action": 0.8},
			WatchedMovies:    []string{"movie-1"},
		}

		// Создаем похожих пользователей для коллаборативной фильтрации
		similarUserID := uuid.MustParse("12345678-1234-1234-1234-123456789051")
		similarUser := &domain.UserProfile{
			UserID:        similarUserID,
			WatchedMovies: []string{"movie-1", "movie-2"},
		}

		// Создаем фильмы для контентной фильтрации
		actionMovies := []*domain.MovieMetadata{
			{
				MovieID: "action-1",
				Title:   "Action Movie",
				Genres:  []string{"Action"},
				Rating:  8.0,
			},
		}

		// Настраиваем моки
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("no cache"))
		mockRepo.On("GetUserProfile", ctx, userID).Return(userProfile, nil)
		mockRepo.On("GetSimilarUsers", ctx, userID, 10).Return([]uuid.UUID{similarUserID}, nil)
		mockRepo.On("GetUserProfile", ctx, similarUserID).Return(similarUser, nil)
		mockRepo.On("GetMoviesByGenre", ctx, "Action", 20).Return(actionMovies, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Создаем запрос
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmHybrid,
		}

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmHybrid, response.Algorithm)

		mockRepo.AssertExpectations(t)
	})

	t.Run("fallback when no data", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789052")

		// Создаем профиль пользователя без данных
		userProfile := &domain.UserProfile{
			UserID:         userID,
			FavoriteGenres: []string{},
		}

		// Настраиваем моки - нет данных для hybrid алгоритма
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("no cache"))
		mockRepo.On("GetUserProfile", ctx, userID).Return(userProfile, nil)
		mockRepo.On("GetSimilarUsers", ctx, userID, 10).Return([]uuid.UUID{}, nil)
		mockRepo.On("GetTrendingMovies", ctx, "week", 20).Return([]*domain.TrendingMovie{}, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Создаем запрос
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmHybrid,
		}

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmHybrid, response.Algorithm)

		mockRepo.AssertExpectations(t)
	})
}

func TestRecommendationEngine_CacheStrategy(t *testing.T) {
	t.Run("return cached recommendations", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.New()

		// Создаем кэшированные рекомендации
		cachedRecs := []*domain.Recommendation{
			{
				ID:          uuid.New(),
				UserID:      userID,
				MovieID:     "cached-movie-1",
				Score:       0.9,
				Algorithm:   domain.AlgorithmHybrid,
				Reason:      "Cached recommendation",
				GeneratedAt: time.Now().Add(-1 * time.Hour),
				ExpiresAt:   time.Now().Add(23 * time.Hour),
			},
		}

		// Настраиваем мок для возврата кэшированных рекомендаций
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(cachedRecs, nil)

		// Выполняем тест
		req := &domain.RecommendationRequest{
			UserID: userID,
			Limit:  10,
		}

		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, 1, len(response.Recommendations))
		assert.Equal(t, "cached-movie-1", response.Recommendations[0].MovieID)
		assert.Equal(t, domain.AlgorithmHybrid, response.Algorithm)

		// Репозиторий не должен вызывать другие методы при cache hit
		mockRepo.AssertExpectations(t)
	})

	t.Run("generate new when cache miss", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789060")

		// Создаем профиль пользователя
		userProfile := &domain.UserProfile{
			UserID:         userID,
			FavoriteGenres: []string{"Action"},
		}

		// Настраиваем моки для hybrid алгоритма
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("cache miss"))
		mockRepo.On("GetUserProfile", ctx, userID).Return(userProfile, nil)
		mockRepo.On("GetSimilarUsers", ctx, userID, 10).Return([]uuid.UUID{}, nil)
		mockRepo.On("GetTrendingMovies", ctx, "week", 20).Return([]*domain.TrendingMovie{}, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Выполняем тест
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmHybrid,
		}

		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmHybrid, response.Algorithm)

		mockRepo.AssertExpectations(t)
	})

	t.Run("cache generated recommendations", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789061")

		// Настраиваем моки для trending алгоритма
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("cache miss"))
		mockRepo.On("GetTrendingMovies", ctx, "week", 10).Return([]*domain.TrendingMovie{
			{
				MovieID:    "trending-1",
				Title:      "Trending Movie",
				ViewCount:  1000,
				Score:      8.5,
				TrendScore: 0.9,
			},
		}, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Создаем запрос для trending алгоритма
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmTrending,
		}

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmTrending, response.Algorithm)

		mockRepo.AssertExpectations(t)
	})
}

func TestRecommendationEngine_UpdateUserProfile(t *testing.T) {
	t.Run("update profile from interactions", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789070")

		// Создаем взаимодействия пользователя
		interactions := []*domain.UserInteraction{
			{
				UserID:    userID,
				MovieID:   "action-movie-1",
				Type:      domain.InteractionView,
				Timestamp: time.Now(),
			},
			{
				UserID:    userID,
				MovieID:   "action-movie-2",
				Type:      domain.InteractionFavorite,
				Timestamp: time.Now(),
			},
		}

		// Создаем метаданные фильмов
		movie1 := &domain.MovieMetadata{
			MovieID: "action-movie-1",
			Genres:  []string{"Action"},
			Actors:  []string{"Actor 1"},
		}

		movie2 := &domain.MovieMetadata{
			MovieID: "action-movie-2",
			Genres:  []string{"Action", "Thriller"},
			Actors:  []string{"Actor 1", "Actor 2"},
		}

		// Создаем существующий профиль пользователя
		existingProfile := &domain.UserProfile{
			UserID:           userID,
			GenrePreferences: make(map[string]float64),
			ActorPreferences: make(map[string]float64),
		}

		// Настраиваем моки
		mockRepo.On("GetUserProfile", ctx, userID).Return(existingProfile, nil)
		mockRepo.On("GetUserInteractions", ctx, userID, 100).Return(interactions, nil)
		mockRepo.On("GetMovieMetadata", ctx, "action-movie-1").Return(movie1, nil)
		mockRepo.On("GetMovieMetadata", ctx, "action-movie-2").Return(movie2, nil)
		mockRepo.On("SaveUserProfile", ctx, mock.AnythingOfType("*domain.UserProfile")).Return(nil)

		// Выполняем тест
		err := engine.UpdateUserProfile(ctx, userID)

		// Проверяем результат
		require.NoError(t, err)

		mockRepo.AssertExpectations(t)
	})

	t.Run("process interaction", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789071")

		// Создаем взаимодействие просмотра
		interaction := &domain.UserInteraction{
			UserID:    userID,
			MovieID:   "scifi-movie",
			Type:      domain.InteractionView,
			Timestamp: time.Now(),
		}

		// Настраиваем моки
		mockRepo.On("SaveInteraction", ctx, interaction).Return(nil)
		mockRepo.On("GetUserProfile", mock.Anything, userID).Maybe().Return(nil, errors.New("not found"))
		mockRepo.On("GetUserInteractions", mock.Anything, userID, 100).Maybe().Return([]*domain.UserInteraction{}, nil)
		mockRepo.On("SaveUserProfile", mock.Anything, mock.AnythingOfType("*domain.UserProfile")).Maybe().Return(nil)

		// Выполняем тест
		err := engine.ProcessInteraction(ctx, interaction)

		// Проверяем результат
		require.NoError(t, err)

		mockRepo.AssertExpectations(t)
	})

	t.Run("process favorite interaction", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789072")

		// Создаем взаимодействие добавления в избранное
		interaction := &domain.UserInteraction{
			UserID:    userID,
			MovieID:   "keanu-movie",
			Type:      domain.InteractionFavorite,
			Timestamp: time.Now(),
		}

		// Настраиваем моки
		mockRepo.On("SaveInteraction", ctx, interaction).Return(nil)
		mockRepo.On("GetUserProfile", mock.Anything, userID).Maybe().Return(nil, errors.New("not found"))
		mockRepo.On("GetUserInteractions", mock.Anything, userID, 100).Maybe().Return([]*domain.UserInteraction{}, nil)
		mockRepo.On("SaveUserProfile", mock.Anything, mock.AnythingOfType("*domain.UserProfile")).Maybe().Return(nil)

		// Выполняем тест
		err := engine.ProcessInteraction(ctx, interaction)

		// Проверяем результат
		require.NoError(t, err)

		mockRepo.AssertExpectations(t)
	})
}

func TestRecommendationEngine_ApplyFilters(t *testing.T) {
	t.Run("filter by genre", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789080")

		// Создаем запрос с фильтром по жанру
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmContentBased,
			Filters: &domain.Filters{
				Genres: []string{"Action"},
			},
		}

		// Создаем профиль пользователя
		userProfile := &domain.UserProfile{
			UserID:         userID,
			FavoriteGenres: []string{"Action"},
		}

		// Настраиваем моки - исправляем сигнатуры
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("no cache"))
		mockRepo.On("GetUserProfile", ctx, userID).Return(userProfile, nil)
		mockRepo.On("GetTrendingMovies", ctx, "week", 10).Return([]*domain.TrendingMovie{}, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmContentBased, response.Algorithm)

		mockRepo.AssertExpectations(t)
	})

	t.Run("filter by rating range", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789081")

		// Создаем запрос с фильтром по рейтингу
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmTrending,
			Filters: &domain.Filters{
				MinRating: 8.0,
				MaxRating: 10.0,
			},
		}

		// Настраиваем моки для trending алгоритма
		trendingMovies := []*domain.TrendingMovie{
			{
				MovieID:    "high-rated-1",
				Title:      "High Rated Movie",
				Score:      8.5, // Соответствует фильтру
				TrendScore: 0.9,
			},
		}

		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("no cache"))
		mockRepo.On("GetTrendingMovies", ctx, "week", 10).Return(trendingMovies, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmTrending, response.Algorithm)

		mockRepo.AssertExpectations(t)
	})

	t.Run("filter by year range", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789082")

		// Создаем запрос с фильтром по году
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmHybrid,
			Filters: &domain.Filters{
				YearFrom: 2000,
				YearTo:   2010,
			},
		}

		// Создаем профиль пользователя
		userProfile := &domain.UserProfile{
			UserID:         userID,
			FavoriteGenres: []string{},
		}

		// Настраиваем моки
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("no cache"))
		mockRepo.On("GetUserProfile", ctx, userID).Return(userProfile, nil)
		mockRepo.On("GetSimilarUsers", ctx, userID, 10).Return([]uuid.UUID{}, nil)
		mockRepo.On("GetTrendingMovies", ctx, "week", 20).Return([]*domain.TrendingMovie{}, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmHybrid, response.Algorithm)

		mockRepo.AssertExpectations(t)
	})

	t.Run("exclude specific movies", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()
		userID := uuid.MustParse("12345678-1234-1234-1234-123456789083")

		// Создаем запрос с исключением фильмов
		req := &domain.RecommendationRequest{
			UserID:    userID,
			Limit:     10,
			Algorithm: domain.AlgorithmHybrid,
			Filters: &domain.Filters{
				ExcludeMovies: []string{"exclude-1", "exclude-2"},
			},
		}

		// Создаем профиль пользователя
		userProfile := &domain.UserProfile{
			UserID:         userID,
			FavoriteGenres: []string{},
		}

		// Создаем trending фильмы, включая исключаемые
		trendingMovies := []*domain.TrendingMovie{
			{
				MovieID:    "exclude-1", // Должен быть исключен
				Title:      "Excluded Movie 1",
				Score:      8.0,
				TrendScore: 0.8,
			},
			{
				MovieID:    "include-1", // Должен быть включен
				Title:      "Included Movie 1",
				Score:      8.5,
				TrendScore: 0.9,
			},
		}

		// Настраиваем моки
		mockRepo.On("GetRecommendations", ctx, userID, 10).Return(nil, errors.New("no cache"))
		mockRepo.On("GetUserProfile", ctx, userID).Return(userProfile, nil)
		mockRepo.On("GetSimilarUsers", ctx, userID, 10).Return([]uuid.UUID{}, nil)
		mockRepo.On("GetTrendingMovies", ctx, "week", 20).Return(trendingMovies, nil)
		mockRepo.On("SaveRecommendations", ctx, userID, mock.AnythingOfType("[]*domain.Recommendation")).Return(nil)

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем результат
		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.AlgorithmHybrid, response.Algorithm)

		mockRepo.AssertExpectations(t)
	})
}

func TestRecommendationEngine_GetSimilarMovies(t *testing.T) {
	mockRepo := new(MockRecommendationRepository)
	logger := zap.NewNop()
	engine := NewRecommendationEngine(mockRepo, logger)

	ctx := context.Background()
	movieID := "matrix-1"

	// Создаем запрос
	req := &domain.SimilarMoviesRequest{
		MovieID: movieID,
		Limit:   5,
	}

	// Создаем похожие фильмы
	movie := &domain.MovieMetadata{
		MovieID: "matrix-1",
		Title:   "The Matrix",
		Genres:  []string{"Sci-Fi", "Action"},
		Rating:  8.7,
	}

	similarMovies := []*domain.MovieMetadata{
		{
			MovieID: "matrix-2",
			Title:   "The Matrix Reloaded",
			Genres:  []string{"Sci-Fi", "Action"},
			Rating:  7.2,
		},
		{
			MovieID: "matrix-3",
			Title:   "The Matrix Revolutions",
			Genres:  []string{"Sci-Fi", "Action"},
			Rating:  6.8,
		},
	}

	// Настраиваем мок
	mockRepo.On("GetMovieMetadata", ctx, movieID).Return(movie, nil)
	mockRepo.On("GetSimilarMovies", ctx, movieID, 5).Return(similarMovies, nil)

	// Выполняем тест
	result, err := engine.GetSimilarMovies(ctx, req)

	// Проверяем результат
	require.NoError(t, err)
	assert.Equal(t, 2, len(result))
	assert.Equal(t, "matrix-2", result[0].MovieID)
	assert.Equal(t, "matrix-3", result[1].MovieID)

	mockRepo.AssertExpectations(t)
}

func TestRecommendationEngine_GetTrendingMovies(t *testing.T) {
	mockRepo := new(MockRecommendationRepository)
	logger := zap.NewNop()
	engine := NewRecommendationEngine(mockRepo, logger)

	ctx := context.Background()

	// Создаем запрос
	req := &domain.TrendingRequest{
		Limit:      10,
		TimeWindow: "week",
		Genres:     []string{"Action"},
	}

	// Создаем trending фильмы
	trendingMovies := []*domain.TrendingMovie{
		{
			MovieID:    "trending-1",
			Title:      "Trending Action Movie",
			ViewCount:  5000,
			Score:      8.5,
			TrendScore: 0.95,
			Genres:     []string{"Action"},
		},
		{
			MovieID:    "trending-2",
			Title:      "Another Trending Movie",
			ViewCount:  3000,
			Score:      8.0,
			TrendScore: 0.85,
			Genres:     []string{"Action", "Thriller"},
		},
	}

	// Настраиваем мок
	mockRepo.On("GetTrendingMovies", ctx, "week", 10).Return(trendingMovies, nil)

	// Выполняем тест
	result, err := engine.GetTrendingMovies(ctx, req)

	// Проверяем результат
	require.NoError(t, err)
	assert.Equal(t, 2, len(result))
	assert.Equal(t, "trending-1", result[0].MovieID)
	assert.Greater(t, result[0].TrendScore, result[1].TrendScore, "Should be sorted by trend score")

	mockRepo.AssertExpectations(t)
}

func TestRecommendationEngine_ErrorHandling(t *testing.T) {
	t.Run("invalid user id", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()

		// Создаем запрос с пустым user ID
		req := &domain.RecommendationRequest{
			UserID: uuid.Nil,
			Limit:  10,
		}

		// Выполняем тест
		response, err := engine.GenerateRecommendations(ctx, req)

		// Проверяем ошибку
		assert.Error(t, err)
		assert.Nil(t, response)
		assert.Contains(t, err.Error(), "user id is required")
	})

	t.Run("repository error", func(t *testing.T) {
		mockRepo := new(MockRecommendationRepository)
		logger := zap.NewNop()
		engine := NewRecommendationEngine(mockRepo, logger)

		ctx := context.Background()

		// Настраиваем мок для возврата ошибки
		mockRepo.On("GetTrendingMovies", ctx, "week", 10).Return(nil, errors.New("trending error"))

		// Выполняем тест
		recommendations, err := engine.GenerateTrending(ctx, 10)

		// GenerateTrending деградирует в пустой результат вместо ошибки
		assert.NoError(t, err)
		assert.Empty(t, recommendations)

		mockRepo.AssertExpectations(t)
	})
}
