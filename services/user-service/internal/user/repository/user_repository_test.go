package repository

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"cinematique/services/user-service/internal/user/domain"

	"github.com/google/uuid"
)

// MockUserRepository implements UserRepository interface for testing
type MockUserRepository struct {
	mu           sync.RWMutex
	users        map[string]*domain.User
	watchHistory map[uuid.UUID][]*domain.WatchHistoryEntry // userID -> entries
	favorites    map[uuid.UUID]map[string]bool             // userID -> movieID -> exists
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:        make(map[string]*domain.User),
		watchHistory: make(map[uuid.UUID][]*domain.WatchHistoryEntry),
		favorites:    make(map[uuid.UUID]map[string]bool),
	}
}

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.users[user.GetID()] = user
	return nil
}

func (m *MockUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	user, exists := m.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, user := range m.users {
		if user.GetEmail() == email {
			return user, nil
		}
	}
	return nil, domain.ErrEmptyEmail // Reuse existing error
}

func (m *MockUserRepository) Update(ctx context.Context, user *domain.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.users[user.GetID()]; !exists {
		return errors.New("user not found")
	}
	m.users[user.GetID()] = user
	return nil
}

func (m *MockUserRepository) Delete(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.users[id]; !exists {
		return errors.New("user not found")
	}
	delete(m.users, id)
	return nil
}

func (m *MockUserRepository) List(ctx context.Context, page, pageSize int) ([]*domain.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var users []*domain.User
	count := 0
	start := (page - 1) * pageSize

	for _, user := range m.users {
		if count >= start && len(users) < pageSize {
			users = append(users, user)
		}
		count++
	}
	return users, nil
}

// New methods for extended functionality

func (m *MockUserRepository) GetWatchHistory(ctx context.Context, userID uuid.UUID, page, size int) ([]*domain.WatchHistoryEntry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	entries, exists := m.watchHistory[userID]
	if !exists {
		return []*domain.WatchHistoryEntry{}, nil
	}

	// Apply pagination
	if size <= 0 {
		size = 10
	}
	if page <= 0 {
		page = 1
	}
	start := (page - 1) * size
	if start >= len(entries) {
		return []*domain.WatchHistoryEntry{}, nil
	}
	end := start + size
	if end > len(entries) {
		end = len(entries)
	}

	// Return a copy to avoid mutation
	result := make([]*domain.WatchHistoryEntry, end-start)
	for i := start; i < end; i++ {
		entry := *entries[i]
		result[i-start] = &entry
	}

	return result, nil
}

func (m *MockUserRepository) AddToWatchHistory(ctx context.Context, userID uuid.UUID, input domain.WatchHistoryEntryInput) (*domain.WatchHistoryEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Create new entry
	entry := &domain.WatchHistoryEntry{
		MovieID:   input.MovieID,
		Runtime:   input.Runtime,
		Progress:  input.Progress,
		WatchedAt: time.Now(),
		UserID:    userID,
	}

	// Get existing entries for this user
	entries, exists := m.watchHistory[userID]
	if !exists {
		entries = []*domain.WatchHistoryEntry{}
		m.watchHistory[userID] = entries
	}

	// Check for duplicate and update or insert
	foundIndex := -1
	for i, existing := range entries {
		if existing.MovieID == input.MovieID {
			foundIndex = i
			break
		}
	}

	if foundIndex >= 0 {
		// Update existing entry
		entry.WatchedAt = time.Now() // Fresh timestamp
		entries[foundIndex] = entry
		// Move to front (most recent)
		entries = append([]*domain.WatchHistoryEntry{entry}, append(entries[:foundIndex], entries[foundIndex+1:]...)...)
	} else {
		// Insert at front
		entries = append([]*domain.WatchHistoryEntry{entry}, entries...)
	}

	// Apply capacity limit (default 50)
	if len(entries) > 50 {
		entries = entries[:50]
	}

	m.watchHistory[userID] = entries
	return entry, nil
}

func (m *MockUserRepository) GetFavorites(ctx context.Context, userID uuid.UUID, page, size int) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	userFavorites, exists := m.favorites[userID]
	if !exists {
		return []string{}, nil
	}

	// Extract movie IDs
	var movieIDs []string
	for movieID := range userFavorites {
		movieIDs = append(movieIDs, movieID)
	}

	// Apply pagination
	if size <= 0 {
		size = 10
	}
	if page <= 0 {
		page = 1
	}
	start := (page - 1) * size
	if start >= len(movieIDs) {
		return []string{}, nil
	}
	end := start + size
	if end > len(movieIDs) {
		end = len(movieIDs)
	}

	return movieIDs[start:end], nil
}

func (m *MockUserRepository) AddToFavorites(ctx context.Context, userID uuid.UUID, movieID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	userFavorites, exists := m.favorites[userID]
	if !exists {
		userFavorites = make(map[string]bool)
		m.favorites[userID] = userFavorites
	}

	userFavorites[movieID] = true
	return nil
}

func (m *MockUserRepository) RemoveFromFavorites(ctx context.Context, userID uuid.UUID, movieID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	userFavorites, exists := m.favorites[userID]
	if !exists {
		return nil // Nothing to remove
	}

	delete(userFavorites, movieID)
	return nil
}

func TestUserRepository_Create(t *testing.T) {
	// Mock implementation
	repo := NewMockUserRepository()

	validUUID := "550e8400-e29b-41d4-a716-446655440000"
	user, err := domain.NewUser(validUUID, "john@example.com", "password123", "John", "Doe")
	Assert(t).NoError(err)
	Assert(t).NotNil(user)

	err = repo.Create(context.Background(), user)
	Assert(t).NoError(err)

	// Verify user was created
	retrieved, err := repo.GetByID(context.Background(), validUUID)
	Assert(t).NoError(err)
	Assert(t).NotNil(retrieved)
	Assert(t).Equal(validUUID, retrieved.GetID())
}

func TestUserRepository_GetByID(t *testing.T) {
	repo := NewMockUserRepository()

	validUUID := "550e8400-e29b-41d4-a716-446655440000"
	user, err := domain.NewUser(validUUID, "john@example.com", "password123", "John", "Doe")
	Assert(t).NoError(err)
	Assert(t).NotNil(user)

	// Create user first
	err = repo.Create(context.Background(), user)
	Assert(t).NoError(err)

	// Get by ID
	retrieved, err := repo.GetByID(context.Background(), validUUID)
	Assert(t).NoError(err)
	Assert(t).NotNil(retrieved)
	Assert(t).Equal(validUUID, retrieved.GetID())
	Assert(t).Equal("john@example.com", retrieved.GetEmail())
}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	repo := NewMockUserRepository()

	nonExistentID := "550e8400-e29b-41d4-a716-446655440001"

	user, err := repo.GetByID(context.Background(), nonExistentID)
	Assert(t).Error(err)
	Assert(t).Nil(user)
	Assert(t).Contains(err.Error(), "user not found")
}

func TestUserRepository_GetByEmail(t *testing.T) {
	repo := NewMockUserRepository()

	validUUID := "550e8400-e29b-41d4-a716-446655440000"
	user, err := domain.NewUser(validUUID, "john@example.com", "password123", "John", "Doe")
	Assert(t).NoError(err)
	Assert(t).NotNil(user)

	// Create user first
	err = repo.Create(context.Background(), user)
	Assert(t).NoError(err)

	// Get by email
	retrieved, err := repo.GetByEmail(context.Background(), "john@example.com")
	Assert(t).NoError(err)
	Assert(t).NotNil(retrieved)
	Assert(t).Equal(validUUID, retrieved.GetID())
	Assert(t).Equal("john@example.com", retrieved.GetEmail())
}

func TestUserRepository_Update(t *testing.T) {
	repo := NewMockUserRepository()

	validUUID := "550e8400-e29b-41d4-a716-446655440000"
	user, err := domain.NewUser(validUUID, "john@example.com", "password123", "John", "Doe")
	Assert(t).NoError(err)
	Assert(t).NotNil(user)

	// Create user first
	err = repo.Create(context.Background(), user)
	Assert(t).NoError(err)

	// Update user
	err = repo.Update(context.Background(), user)
	Assert(t).NoError(err)

	// Verify update
	retrieved, err := repo.GetByID(context.Background(), validUUID)
	Assert(t).NoError(err)
	Assert(t).NotNil(retrieved)
	Assert(t).Equal(validUUID, retrieved.GetID())
}

func TestUserRepository_Delete(t *testing.T) {
	repo := NewMockUserRepository()

	validUUID := "550e8400-e29b-41d4-a716-446655440000"
	user, err := domain.NewUser(validUUID, "john@example.com", "password123", "John", "Doe")
	Assert(t).NoError(err)
	Assert(t).NotNil(user)

	// Create user first
	err = repo.Create(context.Background(), user)
	Assert(t).NoError(err)

	// Delete user
	err = repo.Delete(context.Background(), validUUID)
	Assert(t).NoError(err)

	// Verify deletion
	deletedUser, err := repo.GetByID(context.Background(), validUUID)
	Assert(t).Error(err)
	Assert(t).Nil(deletedUser)
	Assert(t).Contains(err.Error(), "user not found")
}

func TestUserRepository_List(t *testing.T) {
	repo := NewMockUserRepository()

	// Create multiple users
	users := []struct {
		id    string
		email string
	}{
		{"550e8400-e29b-41d4-a716-446655440000", "john@example.com"},
		{"550e8400-e29b-41d4-a716-446655440001", "jane@example.com"},
		{"550e8400-e29b-41d4-a716-446655440002", "bob@example.com"},
	}

	for _, u := range users {
		user, err := domain.NewUser(u.id, u.email, "password123", "Test", "User")
		Assert(t).NoError(err)
		Assert(t).NotNil(user)

		err = repo.Create(context.Background(), user)
		Assert(t).NoError(err)
	}

	// List all users
	allUsers, err := repo.List(context.Background(), 1, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(3, len(allUsers))

	// List with pagination
	pagedUsers, err := repo.List(context.Background(), 1, 2)
	Assert(t).NoError(err)
	Assert(t).Equal(2, len(pagedUsers))
}

// RED tests for new repository functionality

func TestUserRepository_UpdateProfile(t *testing.T) {
	repo := NewMockUserRepository()

	userID := uuid.New().String()
	user, err := domain.NewUser(userID, "john@example.com", "password123", "John", "Doe")
	Assert(t).NoError(err)
	Assert(t).NotNil(user)

	err = repo.Create(context.Background(), user)
	Assert(t).NoError(err)

	// Update profile fields
	user.FirstName = "Jonathan"
	user.LastName = "Doe-Smith"
	user.AvatarURL = "https://example.com/avatar.jpg"

	err = repo.Update(context.Background(), user)
	Assert(t).NoError(err)

	// Verify updates
	updated, err := repo.GetByID(context.Background(), userID)
	Assert(t).NoError(err)
	Assert(t).Equal("Jonathan", updated.GetFirstName())
	Assert(t).Equal("Doe-Smith", updated.GetLastName())
	Assert(t).Equal("https://example.com/avatar.jpg", updated.AvatarURL)
}

func TestUserRepository_UpdateProfile_UserNotFound(t *testing.T) {
	repo := NewMockUserRepository()

	userID := uuid.New().String()
	user, err := domain.NewUser(userID, "john@example.com", "password123", "John", "Doe")
	Assert(t).NoError(err)
	Assert(t).NotNil(user)

	// Try to update without creating first
	err = repo.Update(context.Background(), user)
	Assert(t).Error(err)
	Assert(t).Contains(err.Error(), "user not found")
}

func TestUserRepository_GetWatchHistory_Empty(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()

	entries, err := repo.GetWatchHistory(context.Background(), userID, 1, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(0, len(entries))
}

func TestUserRepository_AddToWatchHistory_NewEntry(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()

	input := domain.WatchHistoryEntryInput{
		MovieID:  "movie-123",
		Runtime:  120,
		Progress: 0.75,
	}

	entry, err := repo.AddToWatchHistory(context.Background(), userID, input)
	Assert(t).NoError(err)
	Assert(t).NotNil(entry)
	Assert(t).Equal("movie-123", entry.MovieID)
	Assert(t).Equal(userID, entry.UserID)
	Assert(t).Equal(0.75, entry.Progress)
	Assert(t).Equal(120, entry.Runtime)

	// Verify entry is retrievable
	entries, err := repo.GetWatchHistory(context.Background(), userID, 1, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(1, len(entries))
	Assert(t).Equal("movie-123", entries[0].MovieID)
}

func TestUserRepository_AddToWatchHistory_DuplicateUpdates(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()

	// Add initial entry
	input1 := domain.WatchHistoryEntryInput{
		MovieID:  "movie-123",
		Runtime:  120,
		Progress: 0.3,
	}

	entry1, err := repo.AddToWatchHistory(context.Background(), userID, input1)
	Assert(t).NoError(err)
	Assert(t).Equal(0.3, entry1.Progress)

	// Update same movie with higher progress
	input2 := domain.WatchHistoryEntryInput{
		MovieID:  "movie-123",
		Runtime:  120,
		Progress: 0.9,
	}

	entry2, err := repo.AddToWatchHistory(context.Background(), userID, input2)
	Assert(t).NoError(err)
	Assert(t).Equal(0.9, entry2.Progress)
	Assert(t).True(entry2.WatchedAt.After(entry1.WatchedAt))

	// Should still have only one entry
	entries, err := repo.GetWatchHistory(context.Background(), userID, 1, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(1, len(entries))
	Assert(t).Equal(0.9, entries[0].Progress)
}

func TestUserRepository_GetWatchHistory_Pagination(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()

	// Add 5 entries
	for i := 0; i < 5; i++ {
		input := domain.WatchHistoryEntryInput{
			MovieID:  fmt.Sprintf("movie-%d", i),
			Runtime:  100 + i,
			Progress: 0.5,
		}
		_, err := repo.AddToWatchHistory(context.Background(), userID, input)
		Assert(t).NoError(err)
	}

	// Get first page
	page1, err := repo.GetWatchHistory(context.Background(), userID, 1, 2)
	Assert(t).NoError(err)
	Assert(t).Equal(2, len(page1))
	Assert(t).Equal("movie-4", page1[0].MovieID) // Most recent first
	Assert(t).Equal("movie-3", page1[1].MovieID)

	// Get second page
	page2, err := repo.GetWatchHistory(context.Background(), userID, 2, 2)
	Assert(t).NoError(err)
	Assert(t).Equal(2, len(page2))
	Assert(t).Equal("movie-2", page2[0].MovieID)
	Assert(t).Equal("movie-1", page2[1].MovieID)
}

func TestUserRepository_AddToFavorites_NewFavorite(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()
	movieID := "movie-123"

	err := repo.AddToFavorites(context.Background(), userID, movieID)
	Assert(t).NoError(err)

	// Verify it's in favorites
	favorites, err := repo.GetFavorites(context.Background(), userID, 1, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(1, len(favorites))
	Assert(t).Equal(movieID, favorites[0])
}

func TestUserRepository_AddToFavorites_DuplicateIgnored(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()
	movieID := "movie-123"

	// Add first time
	err := repo.AddToFavorites(context.Background(), userID, movieID)
	Assert(t).NoError(err)

	// Add second time - should not create duplicate
	err = repo.AddToFavorites(context.Background(), userID, movieID)
	Assert(t).NoError(err)

	// Should still have only one entry
	favorites, err := repo.GetFavorites(context.Background(), userID, 1, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(1, len(favorites))
	Assert(t).Equal(movieID, favorites[0])
}

func TestUserRepository_RemoveFromFavorites_Exists(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()
	movieID := "movie-123"

	// Add to favorites first
	err := repo.AddToFavorites(context.Background(), userID, movieID)
	Assert(t).NoError(err)

	// Verify it exists
	favorites, err := repo.GetFavorites(context.Background(), userID, 1, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(1, len(favorites))

	// Remove from favorites
	err = repo.RemoveFromFavorites(context.Background(), userID, movieID)
	Assert(t).NoError(err)

	// Verify it's removed
	favorites, err = repo.GetFavorites(context.Background(), userID, 1, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(0, len(favorites))
}

func TestUserRepository_RemoveFromFavorites_NotExists(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()
	movieID := "movie-123"

	// Try to remove non-existent favorite - should not error
	err := repo.RemoveFromFavorites(context.Background(), userID, movieID)
	Assert(t).NoError(err)

	// Should still be empty
	favorites, err := repo.GetFavorites(context.Background(), userID, 1, 10)
	Assert(t).NoError(err)
	Assert(t).Equal(0, len(favorites))
}

func TestUserRepository_GetFavorites_Pagination(t *testing.T) {
	repo := NewMockUserRepository()
	userID := uuid.New()

	// Add 5 favorites
	for i := 0; i < 5; i++ {
		movieID := fmt.Sprintf("movie-%d", i)
		err := repo.AddToFavorites(context.Background(), userID, movieID)
		Assert(t).NoError(err)
	}

	// Get first page
	page1, err := repo.GetFavorites(context.Background(), userID, 1, 2)
	Assert(t).NoError(err)
	Assert(t).Equal(2, len(page1))
	expectedMovies := []string{"movie-0", "movie-1", "movie-2", "movie-3", "movie-4"}
	Assert(t).ContainsSlice(expectedMovies, page1[0])
	Assert(t).ContainsSlice(expectedMovies, page1[1])

	// Get second page
	page2, err := repo.GetFavorites(context.Background(), userID, 2, 2)
	Assert(t).NoError(err)
	Assert(t).Equal(2, len(page2))
	Assert(t).ContainsSlice(expectedMovies, page2[0])
	Assert(t).ContainsSlice(expectedMovies, page2[1])
}
