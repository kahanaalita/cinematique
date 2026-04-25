package search

import (
	"time"
)

// ElasticsearchConfig represents Elasticsearch connection configuration
type ElasticsearchConfig struct {
	Addresses   []string `json:"addresses"`
	Username    string   `json:"username"`
	Password    string   `json:"password"`
	IndexPrefix string   `json:"index_prefix"`
}

// ElasticsearchClient represents Elasticsearch client wrapper
// type ElasticsearchClient struct {
// 	config *ElasticsearchConfig
// 	// client will be added in implementation
// }

// SearchResult represents search result from Elasticsearch
type SearchResult struct {
	Total int64                    `json:"total"`
	Hits  []map[string]interface{} `json:"hits"`
	Took  int                      `json:"took"`
}

// SearchFilters represents search filters
type SearchFilters struct {
	Genres    []string  `json:"genres"`
	Years     []int     `json:"years"`
	Ratings   []float64 `json:"ratings"`
	Languages []string  `json:"languages"`
	Limit     int       `json:"limit"`
	Offset    int       `json:"offset"`
	SortBy    string    `json:"sort_by"`
	SortOrder string    `json:"sort_order"`
}

// Movie represents movie document for Elasticsearch
type Movie struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Genre       string    `json:"genre"`
	Year        int       `json:"year"`
	Rating      float64   `json:"rating"`
	Duration    int       `json:"duration"`
	Director    string    `json:"director"`
	Actors      []string  `json:"actors"`
	Languages   []string  `json:"languages"`
	ReleaseDate time.Time `json:"release_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Actor represents actor document for Elasticsearch
type Actor struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Biography   string    `json:"biography"`
	BirthYear   int       `json:"birth_year"`
	DeathYear   *int      `json:"death_year,omitempty"`
	Nationality string    `json:"nationality"`
	Movies      []string  `json:"movies"`
	Awards      []string  `json:"awards"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SearchRequest represents unified search request
type SearchRequest struct {
	Query        string        `json:"query"`
	Type         string        `json:"type"` // "all", "movies", "actors"
	Filters      SearchFilters `json:"filters"`
	Aggregations []string      `json:"aggregations"`
}

// SearchResponse represents unified search response
type SearchResponse struct {
	Movies       []MovieSearchResult    `json:"movies"`
	Actors       []ActorSearchResult    `json:"actors"`
	Total        int64                  `json:"total"`
	Took         int                    `json:"took"`
	Aggregations map[string]interface{} `json:"aggregations,omitempty"`
}

// MovieSearchResult represents movie search result with highlights
type MovieSearchResult struct {
	Movie      Movie    `json:"movie"`
	Score      float64  `json:"score"`
	Highlights []string `json:"highlights"`
}

// ActorSearchResult represents actor search result with highlights
type ActorSearchResult struct {
	Actor      Actor    `json:"actor"`
	Score      float64  `json:"score"`
	Highlights []string `json:"highlights"`
}

// Suggestion represents search suggestion
type Suggestion struct {
	Text  string `json:"text"`
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

// SearchRepository represents search repository interface
// type SearchRepository interface {
// 	SearchMovies(ctx context.Context, query string, filters SearchFilters) ([]MovieSearchResult, int64, error)
// 	SearchActors(ctx context.Context, query string, filters SearchFilters) ([]ActorSearchResult, int64, error)
// 	GetSuggestions(ctx context.Context, query string, suggestionType string) ([]Suggestion, error)
// 	IndexMovie(ctx context.Context, movie *Movie) error
// 	UpdateMovie(ctx context.Context, movie *Movie) error
// 	DeleteMovie(ctx context.Context, movieID string) error
// 	IndexActor(ctx context.Context, actor *Actor) error
// 	UpdateActor(ctx context.Context, actor *Actor) error
// 	DeleteActor(ctx context.Context, actorID string) error
// 	BulkIndexMovies(ctx context.Context, movies []Movie) error
// 	BulkIndexActors(ctx context.Context, actors []Actor) error
// }

// SearchService represents search service interface
// type SearchService interface {
// 	Search(ctx context.Context, request *SearchRequest) (*SearchResponse, error)
// 	IndexMovie(ctx context.Context, movie *Movie) error
// 	IndexActor(ctx context.Context, actor *Actor) error
// 	UpdateMovie(ctx context.Context, movie *Movie) error
// 	UpdateActor(ctx context.Context, actor *Actor) error
// 	DeleteMovie(ctx context.Context, movieID string) error
// 	DeleteActor(ctx context.Context, actorID string) error
// 	GetSuggestions(ctx context.Context, query string, limit int) ([]Suggestion, error)
// 	HealthCheck(ctx context.Context) error
// }
