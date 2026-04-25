package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	defaultMinRating   = 0.0
	defaultMaxRating   = 10.0
	defaultLanguage    = "en"
	defaultHistorySize = 100
)

var (
	ErrInvalidMinRating  = errors.New("min rating must be between 0 and 10")
	ErrInvalidMaxRating  = errors.New("max rating must be between 0 and 10")
	ErrMinGreaterThanMax = errors.New("min rating cannot be greater than max rating")
	ErrEmptyMovieID      = errors.New("movie id cannot be empty")
	ErrInvalidProgress   = errors.New("progress must be between 0 and 1")
	ErrFavoriteExists    = errors.New("movie already in favorites")
	ErrFavoriteNotFound  = errors.New("movie not found in favorites")
)

// UserPreferencesInput представляет входные данные для создания предпочтений.
type UserPreferencesInput struct {
	FavoriteGenres       []string
	DislikedGenres       []string
	PreferredDecades     []string
	MinRating            float64
	MaxRating            float64
	Language             string
	NotificationsEnabled *bool
}

// UserPreferences представляет валидированные предпочтения пользователя.
type UserPreferences struct {
	FavoriteGenres       []string
	DislikedGenres       []string
	PreferredDecades     []string
	MinRating            float64
	MaxRating            float64
	Language             string
	NotificationsEnabled bool
}

// NewUserPreferences создает экземпляр предпочтений с валидацией/значениями по умолчанию.
func NewUserPreferences(input UserPreferencesInput) (*UserPreferences, error) {
	min := input.MinRating
	max := input.MaxRating
	if min == 0 {
		min = defaultMinRating
	}
	if max == 0 {
		max = defaultMaxRating
	}
	if min < defaultMinRating || min > defaultMaxRating {
		return nil, ErrInvalidMinRating
	}
	if max < defaultMinRating || max > defaultMaxRating {
		return nil, ErrInvalidMaxRating
	}
	if min > max {
		return nil, ErrMinGreaterThanMax
	}

	language := strings.TrimSpace(input.Language)
	if language == "" {
		language = defaultLanguage
	}

	notifications := true
	if input.NotificationsEnabled != nil {
		notifications = *input.NotificationsEnabled
	}

	favoriteGenres := append([]string{}, input.FavoriteGenres...)
	if favoriteGenres == nil {
		favoriteGenres = []string{}
	}
	dislikedGenres := append([]string{}, input.DislikedGenres...)
	if dislikedGenres == nil {
		dislikedGenres = []string{}
	}
	preferredDecades := append([]string{}, input.PreferredDecades...)
	if preferredDecades == nil {
		preferredDecades = []string{}
	}

	return &UserPreferences{
		FavoriteGenres:       favoriteGenres,
		DislikedGenres:       dislikedGenres,
		PreferredDecades:     preferredDecades,
		MinRating:            min,
		MaxRating:            max,
		Language:             language,
		NotificationsEnabled: notifications,
	}, nil
}

// WatchHistoryEntryInput представляет входные данные при добавлении записи просмотра.
type WatchHistoryEntryInput struct {
	MovieID  string
	Runtime  int
	Progress float64
}

// WatchHistoryEntry представляет сохраненную запись просмотра.
type WatchHistoryEntry struct {
	MovieID   string
	Runtime   int
	Progress  float64
	WatchedAt time.Time
	UserID    uuid.UUID
}

// WatchHistory хранит хронологические записи.
type WatchHistory struct {
	userID   uuid.UUID
	capacity int
	entries  []*WatchHistoryEntry
}

// NewWatchHistory создает новую историю просмотра с ограниченной емкостью.
func NewWatchHistory(userID uuid.UUID, capacity int) *WatchHistory {
	if capacity <= 0 {
		capacity = defaultHistorySize
	}
	return &WatchHistory{userID: userID, capacity: capacity}
}

// AddEntry добавляет или обновляет запись истории просмотра.
func (h *WatchHistory) AddEntry(input WatchHistoryEntryInput) (*WatchHistoryEntry, error) {
	if strings.TrimSpace(input.MovieID) == "" {
		return nil, ErrEmptyMovieID
	}
	if input.Progress < 0 || input.Progress > 1 {
		return nil, ErrInvalidProgress
	}

	var existingIdx = -1
	for i, entry := range h.entries {
		if entry.MovieID == input.MovieID {
			existingIdx = i
			break
		}
	}

	if existingIdx >= 0 {
		existing := h.entries[existingIdx]
		runtime := existing.Runtime
		if input.Runtime > 0 {
			runtime = input.Runtime
		}
		updated := &WatchHistoryEntry{
			MovieID:   existing.MovieID,
			Runtime:   runtime,
			Progress:  input.Progress,
			WatchedAt: time.Now().UTC(),
			UserID:    h.userID,
		}
		h.entries = append(h.entries[:existingIdx], h.entries[existingIdx+1:]...)
		h.entries = append([]*WatchHistoryEntry{updated}, h.entries...)
		return updated, nil
	}

	entry := &WatchHistoryEntry{
		MovieID:   input.MovieID,
		Runtime:   input.Runtime,
		Progress:  input.Progress,
		WatchedAt: time.Now().UTC(),
		UserID:    h.userID,
	}
	h.entries = append([]*WatchHistoryEntry{entry}, h.entries...)
	if len(h.entries) > h.capacity {
		h.entries = h.entries[:h.capacity]
	}
	return entry, nil
}

// GetEntries возвращает пагинированные записи от новых к старым.
func (h *WatchHistory) GetEntries(page, size int) []*WatchHistoryEntry {
	if size <= 0 {
		size = 10
	}
	if page <= 0 {
		page = 1
	}
	start := (page - 1) * size
	if start >= len(h.entries) {
		return []*WatchHistoryEntry{}
	}
	end := start + size
	if end > len(h.entries) {
		end = len(h.entries)
	}
	return cloneEntries(h.entries[start:end])
}

// Entries возвращает все записи истории.
func (h *WatchHistory) Entries() []*WatchHistoryEntry {
	return cloneEntries(h.entries)
}

func cloneEntries(src []*WatchHistoryEntry) []*WatchHistoryEntry {
	result := make([]*WatchHistoryEntry, len(src))
	for i, entry := range src {
		copyEntry := *entry
		result[i] = &copyEntry
	}
	return result
}

// Favorites поддерживает коллекцию избранных фильмов.
type Favorites struct {
	items map[string]time.Time
}

// NewFavorites создает коллекцию.
func NewFavorites() *Favorites {
	return &Favorites{items: make(map[string]time.Time)}
}

// AddMovie добавляет фильм, обеспечивая уникальность.
func (f *Favorites) AddMovie(movieID string) error {
	if strings.TrimSpace(movieID) == "" {
		return fmt.Errorf("movie id cannot be empty")
	}
	if _, exists := f.items[movieID]; exists {
		return ErrFavoriteExists
	}
	f.items[movieID] = time.Now().UTC()
	return nil
}

// RemoveMovie удаляет фильм из избранного.
func (f *Favorites) RemoveMovie(movieID string) error {
	if _, exists := f.items[movieID]; !exists {
		return ErrFavoriteNotFound
	}
	delete(f.items, movieID)
	return nil
}

// HasMovie проверяет, существует ли фильм в избранном.
func (f *Favorites) HasMovie(movieID string) bool {
	_, exists := f.items[movieID]
	return exists
}

// Count возвращает общее количество избранных.
func (f *Favorites) Count() int {
	return len(f.items)
}
