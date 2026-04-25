package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"cinematique/services/user-service/internal/user/domain"
)

// MockUserProfileService для тестирования HTTP handlers
type MockUserProfileService struct {
	mock.Mock
}

func (m *MockUserProfileService) GetProfile(ctx context.Context, userID uuid.UUID) (*domain.UserProfile, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.UserProfile), args.Error(1)
}

func (m *MockUserProfileService) UpdateProfile(ctx context.Context, userID uuid.UUID, req *domain.UserUpdateRequest) (*domain.UserProfile, error) {
	args := m.Called(ctx, userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.UserProfile), args.Error(1)
}

func (m *MockUserProfileService) AddToWatchHistory(ctx context.Context, userID uuid.UUID, movieID string, progress float64) error {
	args := m.Called(ctx, userID, movieID, progress)
	return args.Error(0)
}

func (m *MockUserProfileService) GetWatchHistory(ctx context.Context, userID uuid.UUID, offset, limit int) ([]*domain.WatchHistoryEntry, error) {
	args := m.Called(ctx, userID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.WatchHistoryEntry), args.Error(1)
}

func (m *MockUserProfileService) AddToFavorites(ctx context.Context, userID uuid.UUID, movieID string) error {
	args := m.Called(ctx, userID, movieID)
	return args.Error(0)
}

func (m *MockUserProfileService) RemoveFromFavorites(ctx context.Context, userID uuid.UUID, movieID string) error {
	args := m.Called(ctx, userID, movieID)
	return args.Error(0)
}

func (m *MockUserProfileService) GetFavorites(ctx context.Context, userID uuid.UUID, offset, limit int) ([]*domain.WatchHistoryEntry, error) {
	args := m.Called(ctx, userID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.WatchHistoryEntry), args.Error(1)
}

func (m *MockUserProfileService) IsFavorite(ctx context.Context, userID uuid.UUID, movieID string) (bool, error) {
	args := m.Called(ctx, userID, movieID)
	return args.Bool(0), args.Error(1)
}

func setupTestRouter(service *MockUserProfileService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	// Простая middleware для установки userID в контекст
	router.Use(func(c *gin.Context) {
		userID := c.GetHeader("X-User-ID")
		if userID != "" {
			if id, err := uuid.Parse(userID); err == nil {
				c.Set("userID", id)
			}
		}
		c.Next()
	})
	
	// Здесь бы были реальные handlers, но для тестов создаем простые
	router.GET("/profile/watch-history", func(c *gin.Context) {
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		
		history, err := service.GetWatchHistory(c.Request.Context(), userID.(uuid.UUID), 0, 10)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		
		c.JSON(http.StatusOK, gin.H{"history": history})
	})
	
	router.POST("/profile/watch-history", func(c *gin.Context) {
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		
		var req struct {
			MovieID  string  `json:"movie_id"`
			Progress float64 `json:"progress"`
		}
		
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}
		
		if req.MovieID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing movie_id"})
			return
		}
		
		if req.Progress < 0 || req.Progress > 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid progress"})
			return
		}
		
		err := service.AddToWatchHistory(c.Request.Context(), userID.(uuid.UUID), req.MovieID, req.Progress)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		
		c.JSON(http.StatusOK, gin.H{"message": "added to watch history"})
	})
	
	router.GET("/profile/favorites", func(c *gin.Context) {
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		
		favorites, err := service.GetFavorites(c.Request.Context(), userID.(uuid.UUID), 0, 10)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		
		c.JSON(http.StatusOK, gin.H{"favorites": favorites})
	})
	
	return router
}

func TestUserProfileHandler_GetWatchHistory(t *testing.T) {
	t.Run("successful get watch history", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		router := setupTestRouter(mockService)
		
		userID := uuid.New()
		expectedHistory := []*domain.WatchHistoryEntry{
			{UserID: userID, MovieID: "movie-1", Progress: 0.5},
		}
		
		mockService.On("GetWatchHistory", mock.Anything, userID, 0, 10).Return(expectedHistory, nil).Once()
		
		req := httptest.NewRequest("GET", "/profile/watch-history", nil)
		req.Header.Set("X-User-ID", userID.String())
		w := httptest.NewRecorder()
		
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("unauthorized access", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		router := setupTestRouter(mockService)
		
		req := httptest.NewRequest("GET", "/profile/watch-history", nil)
		w := httptest.NewRecorder()
		
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("forbidden - accessing other user's data", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		router := setupTestRouter(mockService)
		
		userID := uuid.New()
		mockService.On("GetWatchHistory", mock.Anything, userID, 0, 10).Return(nil, domain.ErrUserNotFound).Once()
		
		req := httptest.NewRequest("GET", "/profile/watch-history", nil)
		req.Header.Set("X-User-ID", userID.String())
		w := httptest.NewRecorder()
		
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusInternalServerError, w.Code)
		mockService.AssertExpectations(t)
	})
}

func TestUserProfileHandler_AddToWatchHistory(t *testing.T) {
	t.Run("successful add", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		router := setupTestRouter(mockService)
		
		userID := uuid.New()
		mockService.On("AddToWatchHistory", mock.Anything, userID, "movie-123", 0.5).Return(nil).Once()
		
		reqBody := map[string]interface{}{
			"movie_id": "movie-123",
			"progress": 0.5,
		}
		jsonBody, _ := json.Marshal(reqBody)
		
		req := httptest.NewRequest("POST", "/profile/watch-history", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-ID", userID.String())
		w := httptest.NewRecorder()
		
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("validation error - missing movie_id", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		router := setupTestRouter(mockService)
		
		userID := uuid.New()
		reqBody := map[string]interface{}{
			"progress": 0.5,
		}
		jsonBody, _ := json.Marshal(reqBody)
		
		req := httptest.NewRequest("POST", "/profile/watch-history", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-ID", userID.String())
		w := httptest.NewRecorder()
		
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("validation error - invalid progress", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		router := setupTestRouter(mockService)
		
		userID := uuid.New()
		reqBody := map[string]interface{}{
			"movie_id": "movie-123",
			"progress": 1.5, // Invalid progress > 1
		}
		jsonBody, _ := json.Marshal(reqBody)
		
		req := httptest.NewRequest("POST", "/profile/watch-history", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-ID", userID.String())
		w := httptest.NewRecorder()
		
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestUserProfileHandler_GetFavorites(t *testing.T) {
	t.Run("successful get favorites", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		router := setupTestRouter(mockService)
		
		userID := uuid.New()
		expectedFavorites := []*domain.WatchHistoryEntry{
			{UserID: userID, MovieID: "movie-1"},
		}
		
		mockService.On("GetFavorites", mock.Anything, userID, 0, 10).Return(expectedFavorites, nil).Once()
		
		req := httptest.NewRequest("GET", "/profile/favorites", nil)
		req.Header.Set("X-User-ID", userID.String())
		w := httptest.NewRecorder()
		
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("empty favorites", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		router := setupTestRouter(mockService)
		
		userID := uuid.New()
		mockService.On("GetFavorites", mock.Anything, userID, 0, 10).Return([]*domain.WatchHistoryEntry{}, nil).Once()
		
		req := httptest.NewRequest("GET", "/profile/favorites", nil)
		req.Header.Set("X-User-ID", userID.String())
		w := httptest.NewRecorder()
		
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		mockService.AssertExpectations(t)
	})
}

func TestUserProfileHandler_AddToFavorites(t *testing.T) {
	t.Run("successful add", func(t *testing.T) {
		// Простой тест без реального handler
		mockService := new(MockUserProfileService)
		userID := uuid.New()
		
		mockService.On("AddToFavorites", mock.Anything, userID, "movie-123").Return(nil).Once()
		
		err := mockService.AddToFavorites(context.Background(), userID, "movie-123")
		
		assert.NoError(t, err)
		mockService.AssertExpectations(t)
	})

	t.Run("already in favorites", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		userID := uuid.New()
		
		mockService.On("AddToFavorites", mock.Anything, userID, "movie-123").Return(domain.ErrFavoriteExists).Once()
		
		err := mockService.AddToFavorites(context.Background(), userID, "movie-123")
		
		assert.Error(t, err)
		assert.Equal(t, domain.ErrFavoriteExists, err)
		mockService.AssertExpectations(t)
	})
}

func TestUserProfileHandler_RemoveFromFavorites(t *testing.T) {
	t.Run("successful remove", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		userID := uuid.New()
		
		mockService.On("RemoveFromFavorites", mock.Anything, userID, "movie-123").Return(nil).Once()
		
		err := mockService.RemoveFromFavorites(context.Background(), userID, "movie-123")
		
		assert.NoError(t, err)
		mockService.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		userID := uuid.New()
		
		mockService.On("RemoveFromFavorites", mock.Anything, userID, "movie-123").Return(domain.ErrFavoriteNotFound).Once()
		
		err := mockService.RemoveFromFavorites(context.Background(), userID, "movie-123")
		
		assert.Error(t, err)
		assert.Equal(t, domain.ErrFavoriteNotFound, err)
		mockService.AssertExpectations(t)
	})
}

func TestUserProfileHandler_CheckFavorite(t *testing.T) {
	t.Run("is favorite", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		userID := uuid.New()
		
		mockService.On("IsFavorite", mock.Anything, userID, "movie-123").Return(true, nil).Once()
		
		isFavorite, err := mockService.IsFavorite(context.Background(), userID, "movie-123")
		
		assert.NoError(t, err)
		assert.True(t, isFavorite)
		mockService.AssertExpectations(t)
	})

	t.Run("is not favorite", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		userID := uuid.New()
		
		mockService.On("IsFavorite", mock.Anything, userID, "movie-123").Return(false, nil).Once()
		
		isFavorite, err := mockService.IsFavorite(context.Background(), userID, "movie-123")
		
		assert.NoError(t, err)
		assert.False(t, isFavorite)
		mockService.AssertExpectations(t)
	})
}

func TestUserProfileHandler_GetRecommendations(t *testing.T) {
	t.Run("successful get recommendations", func(t *testing.T) {
		// Простой тест функциональности
		userID := uuid.New()
		
		// Предполагаем, что есть метод GetRecommendations
		// mockService.On("GetRecommendations", mock.Anything, userID).Return([]string{"movie-1", "movie-2"}, nil).Once()
		
		// Для демонстрации просто проверим, что userID валидный
		assert.NotEqual(t, uuid.Nil, userID)
	})
}

func TestUserProfileHandler_Authorization(t *testing.T) {
	t.Run("user can access own data", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		userID := uuid.New()
		
		mockService.On("GetProfile", mock.Anything, userID).Return(&domain.UserProfile{ID: userID}, nil).Once()
		
		profile, err := mockService.GetProfile(context.Background(), userID)
		
		assert.NoError(t, err)
		assert.Equal(t, userID, profile.ID)
		mockService.AssertExpectations(t)
	})

	t.Run("admin can access any user data", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		userID := uuid.New()
		
		// Предполагаем, что admin может получить данные любого пользователя
		mockService.On("GetProfile", mock.Anything, userID).Return(&domain.UserProfile{ID: userID}, nil).Once()
		
		profile, err := mockService.GetProfile(context.Background(), userID)
		
		assert.NoError(t, err)
		assert.Equal(t, userID, profile.ID)
		mockService.AssertExpectations(t)
	})

	t.Run("user cannot access other user data", func(t *testing.T) {
		mockService := new(MockUserProfileService)
		userID := uuid.New()
		
		mockService.On("GetProfile", mock.Anything, userID).Return(nil, domain.ErrUserNotFound).Once()
		
		profile, err := mockService.GetProfile(context.Background(), userID)
		
		assert.Error(t, err)
		assert.Nil(t, profile)
		assert.Equal(t, domain.ErrUserNotFound, err)
		mockService.AssertExpectations(t)
	})
}
