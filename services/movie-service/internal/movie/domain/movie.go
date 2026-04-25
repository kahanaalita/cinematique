package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrEmptyMovieID       = errors.New("movie ID cannot be empty")
	ErrEmptyMovieTitle    = errors.New("movie title cannot be empty")
	ErrInvalidDuration    = errors.New("movie duration must be greater than 0")
	ErrInvalidRating      = errors.New("movie rating must be between 0 and 10")
	ErrInvalidReleaseDate = errors.New("invalid release date format")
	ErrActorAlreadyAdded  = errors.New("actor already added to movie")
	ErrInvalidRatingValue = errors.New("rating value must be between 0 and 10")
	ErrInvalidRatingCount = errors.New("rating count cannot be negative")
)

// Movie представляет агрегат фильма
type Movie struct {
	id          string
	title       string
	genre       string
	duration    *Duration
	rating      *Rating
	releaseDate time.Time
	views       int
	actors      []*MovieActor
}

// NewMovie создает новый фильм
func NewMovie(id, title, genre string, duration int, rating float64, releaseDateStr string) (*Movie, error) {
	if id == "" {
		return nil, ErrEmptyMovieID
	}

	if title == "" {
		return nil, ErrEmptyMovieTitle
	}

	durationObj, err := NewDuration(duration)
	if err != nil {
		return nil, fmt.Errorf("invalid duration: %w", err)
	}

	ratingObj, err := NewRating(rating, 1) // Start with 1 rating
	if err != nil {
		return nil, fmt.Errorf("invalid rating: %w", err)
	}

	releaseDate, err := time.Parse("2006-01-02", releaseDateStr)
	if err != nil {
		return nil, ErrInvalidReleaseDate
	}

	return &Movie{
		id:          id,
		title:       title,
		genre:       genre,
		duration:    durationObj,
		rating:      ratingObj,
		releaseDate: releaseDate,
		views:       0,
		actors:      make([]*MovieActor, 0),
	}, nil
}

func (m *Movie) ID() string             { return m.id }
func (m *Movie) Title() string          { return m.title }
func (m *Movie) Genre() string          { return m.genre }
func (m *Movie) Duration() *Duration    { return m.duration }
func (m *Movie) Rating() *Rating        { return m.rating }
func (m *Movie) ReleaseDate() time.Time { return m.releaseDate }
func (m *Movie) Views() int             { return m.views }
func (m *Movie) Actors() []*MovieActor  { return m.actors }

// UpdateRating обновляет рейтинг фильма
func (m *Movie) UpdateRating(newRating float64) error {
	if newRating < 0 || newRating > 10 {
		return ErrInvalidRating
	}

	m.rating = &Rating{value: newRating, count: m.rating.count}
	return nil
}

// IncrementViews увеличивает счетчик просмотров
func (m *Movie) IncrementViews() {
	m.views++
}

// AddActor добавляет актера в фильм
func (m *Movie) AddActor(actorID, actorName string) error {
	// Проверяем, существует ли уже актер
	for _, actor := range m.actors {
		if actor.ActorID() == actorID {
			return ErrActorAlreadyAdded
		}
	}

	actor := NewMovieActor(actorID, actorName, "")
	m.actors = append(m.actors, actor)
	return nil
}

// GetActorByID получает актера по ID
func (m *Movie) GetActorByID(actorID string) (*MovieActor, bool) {
	for _, actor := range m.actors {
		if actor.ActorID() == actorID {
			return actor, true
		}
	}
	return nil, false
}

// RemoveActor удаляет актера из фильма
func (m *Movie) RemoveActor(actorID string) bool {
	for i, actor := range m.actors {
		if actor.ActorID() == actorID {
			m.actors = append(m.actors[:i], m.actors[i+1:]...)
			return true
		}
	}
	return false
}

// Genre представляет объект-значение жанра фильма
type Genre struct {
	name string
}

// NewGenre создает новый жанр
func NewGenre(name string) *Genre {
	return &Genre{name: name}
}

func (g *Genre) Name() string { return g.name }

// Rating представляет объект-значение рейтинга фильма
type Rating struct {
	value float64
	count int
}

// NewRating создает новый рейтинг
func NewRating(value float64, count int) (*Rating, error) {
	if value < 0 || value > 10 {
		return nil, ErrInvalidRatingValue
	}

	if count < 0 {
		return nil, ErrInvalidRatingCount
	}

	return &Rating{
		value: value,
		count: count,
	}, nil
}

func (r *Rating) Value() float64 { return r.value }
func (r *Rating) Count() int     { return r.count }

// UpdateRating обновляет рейтинг с новыми значениями
func (r *Rating) UpdateRating(newValue float64, additionalCount int) error {
	if newValue < 0 || newValue > 10 {
		return ErrInvalidRatingValue
	}

	if additionalCount < 0 {
		return ErrInvalidRatingCount
	}

	// Вычисляем взвешенное среднее
	totalValue := r.value*float64(r.count) + newValue*float64(additionalCount)
	r.count += additionalCount
	r.value = totalValue / float64(r.count)

	return nil
}

// Duration представляет объект-значение продолжительности фильма
type Duration struct {
	minutes int
}

// NewDuration создает новую продолжительность
func NewDuration(minutes int) (*Duration, error) {
	if minutes <= 0 {
		return nil, ErrInvalidDuration
	}

	return &Duration{minutes: minutes}, nil
}

func (d *Duration) Minutes() int     { return d.minutes }
func (d *Duration) Hours() int       { return d.minutes / 60 }
func (d *Duration) MinutesPart() int { return d.minutes % 60 }

// String возвращает продолжительность в удобочитаемом формате
func (d *Duration) String() string {
	hours := d.Hours()
	minutes := d.MinutesPart()

	if hours > 0 && minutes > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dm", minutes)
}

// MovieActor представляет актера в фильме
type MovieActor struct {
	actorID   string
	actorName string
	role      string
}

// NewMovieActor создает нового актера фильма
func NewMovieActor(actorID, actorName, role string) *MovieActor {
	return &MovieActor{
		actorID:   actorID,
		actorName: actorName,
		role:      role,
	}
}

func (ma *MovieActor) ActorID() string   { return ma.actorID }
func (ma *MovieActor) ActorName() string { return ma.actorName }
func (ma *MovieActor) Role() string      { return ma.role }

// SetRole устанавливает роль актера в фильме
func (ma *MovieActor) SetRole(role string) {
	ma.role = role
}

// MovieFilter представляет фильтры для поиска фильмов
type MovieFilter struct {
	genres      []string
	yearRange   [2]int     // [min, max]
	ratingRange [2]float64 // [min, max]
}

// NewMovieFilter создает новый фильтр фильмов
func NewMovieFilter() *MovieFilter {
	return &MovieFilter{
		genres:      make([]string, 0),
		yearRange:   [2]int{0, 0},
		ratingRange: [2]float64{0, 0},
	}
}

// AddGenre добавляет фильтр по жанру
func (f *MovieFilter) AddGenre(genre string) {
	f.genres = append(f.genres, genre)
}

// SetYearRange устанавливает фильтр по диапазону годов
func (f *MovieFilter) SetYearRange(min, max int) error {
	if min > max {
		return errors.New("min year cannot be greater than max year")
	}
	f.yearRange = [2]int{min, max}
	return nil
}

// SetRatingRange устанавливает фильтр по диапазону рейтингов
func (f *MovieFilter) SetRatingRange(min, max float64) error {
	if min > max {
		return errors.New("min rating cannot be greater than max rating")
	}
	f.ratingRange = [2]float64{min, max}
	return nil
}

// Genres возвращает фильтр по жанрам
func (f *MovieFilter) Genres() []string {
	return f.genres
}

// YearRange возвращает фильтр по диапазону годов
func (f *MovieFilter) YearRange() [2]int {
	return f.yearRange
}

// RatingRange возвращает фильтр по диапазону рейтингов
func (f *MovieFilter) RatingRange() [2]float64 {
	return f.ratingRange
}

// HasGenreFilter проверяет, установлен ли фильтр по жанру
func (f *MovieFilter) HasGenreFilter() bool {
	return len(f.genres) > 0
}

// HasYearFilter проверяет, установлен ли фильтр по году
func (f *MovieFilter) HasYearFilter() bool {
	return f.yearRange[0] > 0 || f.yearRange[1] > 0
}

// HasRatingFilter проверяет, установлен ли фильтр по рейтингу
func (f *MovieFilter) HasRatingFilter() bool {
	return f.ratingRange[0] > 0 || f.ratingRange[1] > 0
}

// MovieSearch представляет критерии поиска фильмов
type MovieSearch struct {
	query     string
	genre     string
	year      int
	minRating float64
	sortBy    string // "title", "rating", "year", "views"
	sortDesc  bool
	page      int
	pageSize  int
}

// NewMovieSearch создает новые критерии поиска фильмов
func NewMovieSearch(query string) *MovieSearch {
	return &MovieSearch{
		query:    query,
		sortBy:   "title", // default sort
		sortDesc: false,
		page:     1,
		pageSize: 20,
	}
}

func (ms *MovieSearch) Query() string      { return ms.query }
func (ms *MovieSearch) Genre() string      { return ms.genre }
func (ms *MovieSearch) Year() int          { return ms.year }
func (ms *MovieSearch) MinRating() float64 { return ms.minRating }
func (ms *MovieSearch) SortBy() string     { return ms.sortBy }
func (ms *MovieSearch) SortDesc() bool     { return ms.sortDesc }
func (ms *MovieSearch) Page() int          { return ms.page }
func (ms *MovieSearch) PageSize() int      { return ms.pageSize }

// SetGenre устанавливает фильтр по жанру
func (ms *MovieSearch) SetGenre(genre string) {
	ms.genre = genre
}

// SetYear устанавливает фильтр по году
func (ms *MovieSearch) SetYear(year int) {
	ms.year = year
}

// SetMinRating устанавливает фильтр по минимальному рейтингу
func (ms *MovieSearch) SetMinRating(rating float64) {
	ms.minRating = rating
}

// SetSort устанавливает критерии сортировки
func (ms *MovieSearch) SetSort(sortBy string, desc bool) {
	ms.sortBy = sortBy
	ms.sortDesc = desc
}

// SetPagination устанавливает пагинацию
func (ms *MovieSearch) SetPagination(page, pageSize int) error {
	if page <= 0 {
		return errors.New("page must be greater than 0")
	}
	if pageSize <= 0 || pageSize > 100 {
		return errors.New("page size must be between 1 and 100")
	}
	ms.page = page
	ms.pageSize = pageSize
	return nil
}

// Validate проверяет критерии поиска
func (ms *MovieSearch) Validate() error {
	validSortFields := []string{"title", "rating", "year", "views"}
	isValidSort := false
	for _, field := range validSortFields {
		if ms.sortBy == field {
			isValidSort = true
			break
		}
	}
	if !isValidSort {
		return fmt.Errorf("invalid sort field: %s", ms.sortBy)
	}

	if ms.minRating < 0 || ms.minRating > 10 {
		return ErrInvalidRatingValue
	}

	return nil
}

// BuildQuery создает строку поискового запроса для логирования/отладки
func (ms *MovieSearch) BuildQuery() string {
	var parts []string

	if ms.query != "" {
		parts = append(parts, fmt.Sprintf("q=%s", ms.query))
	}

	if ms.genre != "" {
		parts = append(parts, fmt.Sprintf("genre=%s", ms.genre))
	}

	if ms.year > 0 {
		parts = append(parts, fmt.Sprintf("year=%d", ms.year))
	}

	if ms.minRating > 0 {
		parts = append(parts, fmt.Sprintf("min_rating=%.1f", ms.minRating))
	}

	sortOrder := "asc"
	if ms.sortDesc {
		sortOrder = "desc"
	}
	parts = append(parts, fmt.Sprintf("sort=%s:%s", ms.sortBy, sortOrder))

	parts = append(parts, fmt.Sprintf("page=%d", ms.page))
	parts = append(parts, fmt.Sprintf("size=%d", ms.pageSize))

	return strings.Join(parts, "&")
}
