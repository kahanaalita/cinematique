package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrEmptyUserID  = errors.New("user id cannot be empty")
	ErrEmptyMovieID = errors.New("movie id cannot be empty")
	ErrInvalidScore = errors.New("score must be between 0 and 1")
	ErrInvalidLimit = errors.New("limit must be greater than 0")
)

// Recommendation представляет рекомендацию фильма для пользователя
type Recommendation struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	MovieID     string    `json:"movie_id"`
	Score       float64   `json:"score"`     // 0.0 to 1.0
	Reason      string    `json:"reason"`    // Why this movie is recommended
	Algorithm   string    `json:"algorithm"` // Which algorithm generated this
	GeneratedAt time.Time `json:"generated_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// UserProfile представляет предпочтения и поведение пользователя для рекомендаций
type UserProfile struct {
	UserID           uuid.UUID          `json:"user_id"`
	FavoriteGenres   []string           `json:"favorite_genres"`
	WatchedMovies    []string           `json:"watched_movies"`
	FavoriteMovies   []string           `json:"favorite_movies"`
	GenrePreferences map[string]float64 `json:"genre_preferences"` // genre -> weight
	ActorPreferences map[string]float64 `json:"actor_preferences"` // actor -> weight
	LastUpdated      time.Time          `json:"last_updated"`
}

// MovieMetadata представляет информацию о фильме для рекомендаций
type MovieMetadata struct {
	MovieID     string   `json:"movie_id"`
	Title       string   `json:"title"`
	Genres      []string `json:"genres"`
	Actors      []string `json:"actors"`
	Director    string   `json:"director"`
	Year        int      `json:"year"`
	Rating      float64  `json:"rating"`
	Popularity  float64  `json:"popularity"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}

// RecommendationRequest представляет запрос на рекомендации
type RecommendationRequest struct {
	UserID    uuid.UUID `json:"user_id" validate:"required"`
	Limit     int       `json:"limit" validate:"min=1,max=50"`
	Algorithm string    `json:"algorithm,omitempty"` // collaborative, content-based, hybrid, trending
	Filters   *Filters  `json:"filters,omitempty"`
}

// Фильтрует represents filtering options for recommendations
type Filters struct {
	Genres        []string `json:"genres,omitempty"`
	MinRating     float64  `json:"min_rating,omitempty"`
	MaxRating     float64  `json:"max_rating,omitempty"`
	YearFrom      int      `json:"year_from,omitempty"`
	YearTo        int      `json:"year_to,omitempty"`
	ExcludeMovies []string `json:"exclude_movies,omitempty"`
}

// RecommendationResponse представляет ответ с рекомендациями
type RecommendationResponse struct {
	UserID          uuid.UUID         `json:"user_id"`
	Recommendations []*Recommendation `json:"recommendations"`
	Algorithm       string            `json:"algorithm"`
	GeneratedAt     time.Time         `json:"generated_at"`
	Count           int               `json:"count"`
}

// TrendingRequest представляет запрос на трендовые фильмы
type TrendingRequest struct {
	Limit      int      `json:"limit" validate:"min=1,max=100"`
	TimeWindow string   `json:"time_window"` // day, week, month
	Genres     []string `json:"genres,omitempty"`
}

// TrendingMovie представляет трендовый фильм
type TrendingMovie struct {
	MovieID    string   `json:"movie_id"`
	Title      string   `json:"title"`
	ViewCount  int64    `json:"view_count"`
	Score      float64  `json:"score"`
	TrendScore float64  `json:"trend_score"`
	Genres     []string `json:"genres"`
	Rating     float64  `json:"rating"`
}

// SimilarMoviesRequest представляет запрос на похожие фильмы
type SimilarMoviesRequest struct {
	MovieID string `json:"movie_id" validate:"required"`
	Limit   int    `json:"limit" validate:"min=1,max=50"`
}

// UserInteraction представляет взаимодействие пользователя с фильмами
type UserInteraction struct {
	UserID    uuid.UUID `json:"user_id"`
	MovieID   string    `json:"movie_id"`
	Type      string    `json:"type"`            // view, favorite, rating, search
	Value     float64   `json:"value,omitempty"` // rating value if type is rating
	Timestamp time.Time `json:"timestamp"`
}

// InteractionTypes определяет типы взаимодействий пользователя
const (
	InteractionView     = "view"
	InteractionFavorite = "favorite"
	InteractionRating   = "rating"
	InteractionSearch   = "search"
	InteractionComplete = "complete" // watched to completion
)

// AlgorithmTypes определяет типы алгоритмов рекомендаций
const (
	AlgorithmCollaborative = "collaborative"
	AlgorithmContentBased  = "content-based"
	AlgorithmHybrid        = "hybrid"
	AlgorithmTrending      = "trending"
	AlgorithmPersonalized  = "personalized"
)

// NewRecommendation создает новую рекомендацию
func NewRecommendation(userID uuid.UUID, movieID string, score float64, algorithm, reason string) (*Recommendation, error) {
	if userID == uuid.Nil {
		return nil, ErrEmptyUserID
	}
	if movieID == "" {
		return nil, ErrEmptyMovieID
	}
	if score < 0 || score > 1 {
		return nil, ErrInvalidScore
	}

	now := time.Now()
	return &Recommendation{
		ID:          uuid.New(),
		UserID:      userID,
		MovieID:     movieID,
		Score:       score,
		Reason:      reason,
		Algorithm:   algorithm,
		GeneratedAt: now,
		ExpiresAt:   now.Add(24 * time.Hour), // Рекомендации истекают через 24 часа
	}, nil
}

// IsExpired проверяет, истекла ли рекомендация
func (r *Recommendation) IsExpired() bool {
	return time.Now().After(r.ExpiresAt)
}

// NewUserProfile создает новый профиль пользователя
func NewUserProfile(userID uuid.UUID) *UserProfile {
	return &UserProfile{
		UserID:           userID,
		FavoriteGenres:   []string{},
		WatchedMovies:    []string{},
		FavoriteMovies:   []string{},
		GenrePreferences: make(map[string]float64),
		ActorPreferences: make(map[string]float64),
		LastUpdated:      time.Now(),
	}
}

// AddWatchedMovie добавляет фильм в список просмотренных
func (p *UserProfile) AddWatchedMovie(movieID string) {
	// Проверить, существует ли уже
	for _, id := range p.WatchedMovies {
		if id == movieID {
			return
		}
	}
	p.WatchedMovies = append(p.WatchedMovies, movieID)
	p.LastUpdated = time.Now()
}

// AddFavoriteMovie добавляет фильм в избранное
func (p *UserProfile) AddFavoriteMovie(movieID string) {
	// Проверить, существует ли уже
	for _, id := range p.FavoriteMovies {
		if id == movieID {
			return
		}
	}
	p.FavoriteMovies = append(p.FavoriteMovies, movieID)
	p.LastUpdated = time.Now()
}

// UpdateGenrePreference обновляет вес предпочтения жанра
func (p *UserProfile) UpdateGenrePreference(genre string, weight float64) {
	if weight < 0 {
		weight = 0
	}
	if weight > 1 {
		weight = 1
	}
	p.GenrePreferences[genre] = weight
	p.LastUpdated = time.Now()
}

// UpdateActorPreference обновляет вес предпочтения актера
func (p *UserProfile) UpdateActorPreference(actor string, weight float64) {
	if weight < 0 {
		weight = 0
	}
	if weight > 1 {
		weight = 1
	}
	p.ActorPreferences[actor] = weight
	p.LastUpdated = time.Now()
}

// GetTopGenres возвращает топ N предпочтительных жанров
func (p *UserProfile) GetTopGenres(n int) []string {
	if n <= 0 {
		n = 5
	}

	type genreWeight struct {
		genre  string
		weight float64
	}

	weights := make([]genreWeight, 0, len(p.GenrePreferences))
	for genre, weight := range p.GenrePreferences {
		weights = append(weights, genreWeight{genre, weight})
	}

	// Простая пузырьковая сортировка для маленьких списков
	for i := 0; i < len(weights); i++ {
		for j := i + 1; j < len(weights); j++ {
			if weights[j].weight > weights[i].weight {
				weights[i], weights[j] = weights[j], weights[i]
			}
		}
	}

	result := make([]string, 0, n)
	for i := 0; i < n && i < len(weights); i++ {
		result = append(result, weights[i].genre)
	}

	return result
}

// CalculateSimilarity рассчитывает схожесть между двумя профилями пользователей (0.0 до 1.0)
func (p *UserProfile) CalculateSimilarity(other *UserProfile) float64 {
	if other == nil {
		return 0.0
	}

	// Рассчитать схожесть по жанрам
	genreSimilarity := calculateMapSimilarity(p.GenrePreferences, other.GenrePreferences)

	// Рассчитать схожесть по актерам
	actorSimilarity := calculateMapSimilarity(p.ActorPreferences, other.ActorPreferences)

	// Рассчитать пересечение просмотренных фильмов
	watchedSimilarity := calculateListSimilarity(p.WatchedMovies, other.WatchedMovies)

	// Взвешенное среднее
	similarity := (genreSimilarity*0.4 + actorSimilarity*0.3 + watchedSimilarity*0.3)

	return similarity
}

// Вспомогательные функции

func calculateMapSimilarity(map1, map2 map[string]float64) float64 {
	if len(map1) == 0 || len(map2) == 0 {
		return 0.0
	}

	var dotProduct, norm1, norm2 float64

	for key, val1 := range map1 {
		norm1 += val1 * val1
		if val2, exists := map2[key]; exists {
			dotProduct += val1 * val2
		}
	}

	for _, val2 := range map2 {
		norm2 += val2 * val2
	}

	if norm1 == 0 || norm2 == 0 {
		return 0.0
	}

	// Косинусное подобие
	return dotProduct / (sqrt(norm1) * sqrt(norm2))
}

func calculateListSimilarity(list1, list2 []string) float64 {
	if len(list1) == 0 || len(list2) == 0 {
		return 0.0
	}

	set2 := make(map[string]bool)
	for _, item := range list2 {
		set2[item] = true
	}

	intersection := 0
	for _, item := range list1 {
		if set2[item] {
			intersection++
		}
	}

	union := len(list1) + len(list2) - intersection

	if union == 0 {
		return 0.0
	}

	// Подобие Жаккара
	return float64(intersection) / float64(union)
}

func sqrt(x float64) float64 {
	if x <= 0 {
		return 0
	}
	// Простой метод Ньютона для извлечения квадратного корня
	z := x
	for i := 0; i < 10; i++ {
		z = z - (z*z-x)/(2*z)
	}
	return z
}
