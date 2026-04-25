package domain

import (
	"errors"
	"time"
)

var (
	ErrEmptyQuery         = errors.New("search query cannot be empty")
	ErrInvalidType        = errors.New("invalid search type")
	ErrInvalidPage        = errors.New("page must be greater than 0")
	ErrInvalidPageSize    = errors.New("page size must be between 1 and 100")
	ErrInvalidYearRange   = errors.New("min year cannot be greater than max year")
	ErrInvalidRatingRange = errors.New("min rating cannot be greater than max rating")
)

// SearchQuery represents a search query with filters
type SearchQuery struct {
	query      string
	searchType string
	page       int
	pageSize   int
	filters    *SearchFilter
}

// NewSearchQuery creates a new search query
func NewSearchQuery(query, searchType string, page, pageSize int) (*SearchQuery, error) {
	if query == "" {
		return nil, ErrEmptyQuery
	}

	validTypes := map[string]bool{
		"movie": true,
		"actor": true,
		"all":   true,
	}

	if !validTypes[searchType] {
		return nil, errors.New("invalid search type: " + searchType)
	}

	if page <= 0 {
		return nil, ErrInvalidPage
	}

	if pageSize <= 0 || pageSize > 100 {
		return nil, ErrInvalidPageSize
	}

	return &SearchQuery{
		query:      query,
		searchType: searchType,
		page:       page,
		pageSize:   pageSize,
		filters:    NewSearchFilter(),
	}, nil
}

func (q *SearchQuery) Query() string          { return q.query }
func (q *SearchQuery) Type() string           { return q.searchType }
func (q *SearchQuery) Page() int              { return q.page }
func (q *SearchQuery) PageSize() int          { return q.pageSize }
func (q *SearchQuery) Filters() *SearchFilter { return q.filters }

// SearchResult represents the result of a search
type SearchResult struct {
	items    []SearchItem
	total    int
	page     int
	pageSize int
	query    string
}

// NewSearchResult creates a new search result
func NewSearchResult(items []SearchItem, total, page, pageSize int, query string) *SearchResult {
	return &SearchResult{
		items:    items,
		total:    total,
		page:     page,
		pageSize: pageSize,
		query:    query,
	}
}

func (r *SearchResult) Items() []SearchItem { return r.items }
func (r *SearchResult) Total() int          { return r.total }
func (r *SearchResult) Page() int           { return r.page }
func (r *SearchResult) PageSize() int       { return r.pageSize }
func (r *SearchResult) Query() string       { return r.query }

// SearchItem represents an item in search results
type SearchItem interface {
	ID() string
	Type() string
	Score() float64
}

// MovieItem represents a movie in search results
type MovieItem struct {
	id     string
	title  string
	year   int
	genre  string
	rating float64
	score  float64
}

// NewMovieItem creates a new movie item
func NewMovieItem(id, title string, year int, genre string, rating float64) *MovieItem {
	return &MovieItem{
		id:     id,
		title:  title,
		year:   year,
		genre:  genre,
		rating: rating,
		score:  1.0, // Default score
	}
}

func (m *MovieItem) ID() string      { return m.id }
func (m *MovieItem) Title() string   { return m.title }
func (m *MovieItem) Year() int       { return m.year }
func (m *MovieItem) Genre() string   { return m.genre }
func (m *MovieItem) Rating() float64 { return m.rating }
func (m *MovieItem) Type() string    { return "movie" }
func (m *MovieItem) Score() float64  { return m.score }

// SetScore sets the relevance score
func (m *MovieItem) SetScore(score float64) {
	m.score = score
}

// ActorItem represents an actor in search results
type ActorItem struct {
	id        string
	name      string
	birthDate time.Time
	biography string
	score     float64
}

// NewActorItem creates a new actor item
func NewActorItem(id, name string, birthDate time.Time, biography string) *ActorItem {
	return &ActorItem{
		id:        id,
		name:      name,
		birthDate: birthDate,
		biography: biography,
		score:     1.0, // Default score
	}
}

func (a *ActorItem) ID() string           { return a.id }
func (a *ActorItem) Name() string         { return a.name }
func (a *ActorItem) BirthDate() time.Time { return a.birthDate }
func (a *ActorItem) Biography() string    { return a.biography }
func (a *ActorItem) Type() string         { return "actor" }
func (a *ActorItem) Score() float64       { return a.score }

// SetScore sets the relevance score
func (a *ActorItem) SetScore(score float64) {
	a.score = score
}

// SearchFilter represents filters for search
type SearchFilter struct {
	genres    []string
	minYear   int
	maxYear   int
	minRating float64
	maxRating float64
}

// NewSearchFilter creates a new search filter
func NewSearchFilter() *SearchFilter {
	return &SearchFilter{
		genres:    make([]string, 0),
		minYear:   0,
		maxYear:   0,
		minRating: 0.0,
		maxRating: 0.0,
	}
}

// AddGenre adds a genre filter
func (f *SearchFilter) AddGenre(genre string) {
	f.genres = append(f.genres, genre)
}

// Genres returns the genres filter
func (f *SearchFilter) Genres() []string {
	return f.genres
}

// SetYearRange sets the year range filter
func (f *SearchFilter) SetYearRange(minYear, maxYear int) error {
	if minYear > maxYear {
		return ErrInvalidYearRange
	}
	f.minYear = minYear
	f.maxYear = maxYear
	return nil
}

// YearRange returns the year range filter
func (f *SearchFilter) YearRange() (int, int) {
	return f.minYear, f.maxYear
}

// SetRatingRange sets the rating range filter
func (f *SearchFilter) SetRatingRange(minRating, maxRating float64) error {
	if minRating > maxRating {
		return ErrInvalidRatingRange
	}
	f.minRating = minRating
	f.maxRating = maxRating
	return nil
}

// RatingRange returns the rating range filter
func (f *SearchFilter) RatingRange() (float64, float64) {
	return f.minRating, f.maxRating
}

// HasYearRange checks if year range is set
func (f *SearchFilter) HasYearRange() bool {
	return f.minYear > 0 || f.maxYear > 0
}

// HasRatingRange checks if rating range is set
func (f *SearchFilter) HasRatingRange() bool {
	return f.minRating > 0 || f.maxRating > 0
}

// HasGenres checks if genres are set
func (f *SearchFilter) HasGenres() bool {
	return len(f.genres) > 0
}

// SearchSuggestion represents a search suggestion
type SearchSuggestion struct {
	text     string
	itemType string
	score    int
}

// NewSearchSuggestion creates a new search suggestion
func NewSearchSuggestion(text, itemType string, score int) *SearchSuggestion {
	return &SearchSuggestion{
		text:     text,
		itemType: itemType,
		score:    score,
	}
}

func (s *SearchSuggestion) Text() string { return s.text }
func (s *SearchSuggestion) Type() string { return s.itemType }
func (s *SearchSuggestion) Score() int   { return s.score }

// SearchAggregation represents search aggregations (facets)
type SearchAggregation struct {
	name    string
	buckets []*AggregationBucket
}

// NewSearchAggregation creates a new search aggregation
func NewSearchAggregation(name string) *SearchAggregation {
	return &SearchAggregation{
		name:    name,
		buckets: make([]*AggregationBucket, 0),
	}
}

// AddBucket adds a bucket to the aggregation
func (a *SearchAggregation) AddBucket(key string, count int) {
	bucket := NewAggregationBucket(key, count)
	a.buckets = append(a.buckets, bucket)
}

func (a *SearchAggregation) Name() string                  { return a.name }
func (a *SearchAggregation) Buckets() []*AggregationBucket { return a.buckets }

// AggregationBucket represents a bucket in aggregation
type AggregationBucket struct {
	key   string
	count int
}

// NewAggregationBucket creates a new aggregation bucket
func NewAggregationBucket(key string, count int) *AggregationBucket {
	return &AggregationBucket{
		key:   key,
		count: count,
	}
}

func (b *AggregationBucket) Key() string { return b.key }
func (b *AggregationBucket) Count() int  { return b.count }

// SearchMetrics represents search metrics and analytics
type SearchMetrics struct {
	query           string
	searchType      string
	resultsCount    int
	responseTime    time.Duration
	filtersApplied  bool
	suggestionsUsed bool
	timestamp       time.Time
}

// NewSearchMetrics creates new search metrics
func NewSearchMetrics(query, searchType string, resultsCount int, responseTime time.Duration) *SearchMetrics {
	return &SearchMetrics{
		query:           query,
		searchType:      searchType,
		resultsCount:    resultsCount,
		responseTime:    responseTime,
		filtersApplied:  false,
		suggestionsUsed: false,
		timestamp:       time.Now(),
	}
}

func (m *SearchMetrics) Query() string               { return m.query }
func (m *SearchMetrics) SearchType() string          { return m.searchType }
func (m *SearchMetrics) ResultsCount() int           { return m.resultsCount }
func (m *SearchMetrics) ResponseTime() time.Duration { return m.responseTime }
func (m *SearchMetrics) Timestamp() time.Time        { return m.timestamp }
func (m *SearchMetrics) FiltersApplied() bool        { return m.filtersApplied }
func (m *SearchMetrics) SuggestionsUsed() bool       { return m.suggestionsUsed }

// SetFiltersApplied sets whether filters were applied
func (m *SearchMetrics) SetFiltersApplied(applied bool) {
	m.filtersApplied = applied
}

// SetSuggestionsUsed sets whether suggestions were used
func (m *SearchMetrics) SetSuggestionsUsed(used bool) {
	m.suggestionsUsed = used
}

// MovieActor represents an actor in a movie
type MovieActor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// ActorMovie represents a movie in an actor's filmography
type ActorMovie struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Year  int    `json:"year"`
	Role  string `json:"role"`
}
