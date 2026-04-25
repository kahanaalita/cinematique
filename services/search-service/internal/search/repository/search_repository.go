package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"cinematique/services/search-service/internal/search/domain"
	"cinematique/shared/pkg/logger"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"go.uber.org/zap"
)

// SearchRepository interface for search operations
type SearchRepository interface {
	CreateIndices(ctx context.Context) error
	IndexMovie(ctx context.Context, movie *domain.MovieItem) error
	IndexActor(ctx context.Context, actor *domain.ActorItem) error
	UpdateMovieMetrics(ctx context.Context, movieID string, views *int, rating *float64) error
	SearchMovies(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error)
	SearchActors(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error)
	SearchAll(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error)
	GetSuggestions(ctx context.Context, query string, limit int) ([]string, error)
	DeleteMovie(ctx context.Context, movieID string) error
	DeleteActor(ctx context.Context, actorID string) error
	GetAggregations(ctx context.Context, query *domain.SearchQuery) (*domain.SearchAggregation, error)
}

// searchRepository implements SearchRepository
type searchRepository struct {
	client *elasticsearch.Client
}

// NewSearchRepository creates a new search repository
func NewSearchRepository(client *elasticsearch.Client) SearchRepository {
	return &searchRepository{
		client: client,
	}
}

// movieIndexMapping defines the Elasticsearch mapping for movies
const movieIndexMapping = `
{
	"mappings": {
		"properties": {
			"id": {"type": "keyword"},
			"title": {
				"type": "text",
				"fields": {
					"keyword": {"type": "keyword"},
					"suggest": {
						"type": "completion",
						"analyzer": "simple"
					}
				},
				"analyzer": "standard"
			},
			"description": {"type": "text", "analyzer": "standard"},
			"genre": {"type": "keyword"},
			"year": {"type": "integer"},
			"rating": {"type": "float"},
			"duration": {"type": "integer"},
			"actors": {
				"type": "nested",
				"properties": {
					"id": {"type": "keyword"},
					"name": {
						"type": "text",
						"fields": {
							"keyword": {"type": "keyword"}
						},
						"analyzer": "standard"
					}
				}
			},
			"views": {"type": "integer"},
			"created_at": {"type": "date"},
			"updated_at": {"type": "date"}
		}
	}
}
`

// actorIndexMapping defines the Elasticsearch mapping for actors
const actorIndexMapping = `
{
	"mappings": {
		"properties": {
			"id": {"type": "keyword"},
			"name": {
				"type": "text",
				"fields": {
					"keyword": {"type": "keyword"},
					"suggest": {
						"type": "completion",
						"analyzer": "simple"
					}
				},
				"analyzer": "standard"
			},
			"biography": {"type": "text", "analyzer": "standard"},
			"birth_date": {"type": "date"},
			"movies": {
				"type": "nested",
				"properties": {
					"id": {"type": "keyword"},
					"title": {"type": "text", "analyzer": "standard"},
					"year": {"type": "integer"}
				}
			},
			"created_at": {"type": "date"},
			"updated_at": {"type": "date"}
		}
	}
}
`

// CreateIndices creates Elasticsearch indices with proper mappings
func (r *searchRepository) CreateIndices(ctx context.Context) error {
	// Create movies index
	moviesReq := esapi.IndicesCreateRequest{
		Index: "movies",
		Body:  strings.NewReader(movieIndexMapping),
	}

	moviesRes, err := moviesReq.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to create movies index: %w", err)
	}
	defer moviesRes.Body.Close()

	if moviesRes.IsError() {
		return fmt.Errorf("movies index creation error: %s", moviesRes.Status())
	}

	// Create actors index
	actorsReq := esapi.IndicesCreateRequest{
		Index: "actors",
		Body:  strings.NewReader(actorIndexMapping),
	}

	actorsRes, err := actorsReq.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to create actors index: %w", err)
	}
	defer actorsRes.Body.Close()

	if actorsRes.IsError() {
		return fmt.Errorf("actors index creation error: %s", actorsRes.Status())
	}

	logger.GetLogger().Info("Elasticsearch indices created successfully")
	return nil
}

// IndexMovie indexes a movie document
func (r *searchRepository) IndexMovie(ctx context.Context, movie *domain.MovieItem) error {
	doc := map[string]interface{}{
		"id":     movie.ID(),
		"title":  movie.Title(),
		"genre":  movie.Genre(),
		"year":   movie.Year(),
		"rating": movie.Rating(),
		"score":  movie.Score(),
	}

	docBytes, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("failed to marshal movie document: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      "movies",
		DocumentID: movie.ID(),
		Body:       bytes.NewReader(docBytes),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to index movie: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("movie indexing error: %s", res.Status())
	}

	logger.GetLogger().Info("Movie indexed successfully",
		zap.String("movie_id", movie.ID()),
		zap.String("title", movie.Title()))

	return nil
}

// IndexActor indexes an actor document
func (r *searchRepository) IndexActor(ctx context.Context, actor *domain.ActorItem) error {
	doc := map[string]interface{}{
		"id":         actor.ID(),
		"name":       actor.Name(),
		"biography":  actor.Biography(),
		"birth_date": actor.BirthDate(),
		"score":      actor.Score(),
	}

	docBytes, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("failed to marshal actor document: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      "actors",
		DocumentID: actor.ID(),
		Body:       bytes.NewReader(docBytes),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to index actor: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("actor indexing error: %s", res.Status())
	}

	logger.GetLogger().Info("Actor indexed successfully",
		zap.String("actor_id", actor.ID()),
		zap.String("name", actor.Name()))

	return nil
}

// UpdateMovieMetrics updates mutable movie metrics without reindexing the full document.
func (r *searchRepository) UpdateMovieMetrics(ctx context.Context, movieID string, views *int, rating *float64) error {
	doc := map[string]interface{}{}
	if views != nil {
		doc["views"] = *views
	}
	if rating != nil {
		doc["rating"] = *rating
	}
	if len(doc) == 0 {
		return nil
	}

	body, err := json.Marshal(map[string]interface{}{"doc": doc})
	if err != nil {
		return fmt.Errorf("failed to marshal movie metrics update: %w", err)
	}

	req := esapi.UpdateRequest{
		Index:      "movies",
		DocumentID: movieID,
		Body:       bytes.NewReader(body),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to update movie metrics: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("movie metrics update error: %s", res.Status())
	}

	return nil
}

// SearchMovies searches for movies
func (r *searchRepository) SearchMovies(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	var queryBody map[string]interface{}

	// Build Elasticsearch query
	queryBody = r.buildMovieSearchQuery(query)

	queryBytes, err := json.Marshal(queryBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal search query: %w", err)
	}

	req := esapi.SearchRequest{
		Index: []string{"movies"},
		Body:  bytes.NewReader(queryBytes),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("failed to search movies: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("movie search error: %s", res.Status())
	}

	// Парсинг ответа
	var searchResponse map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&searchResponse); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	return r.parseSearchResponse(searchResponse, "movie")
}

// SearchActors searches for actors
func (r *searchRepository) SearchActors(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	queryBody := r.buildActorSearchQuery(query)

	queryBytes, err := json.Marshal(queryBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal search query: %w", err)
	}

	req := esapi.SearchRequest{
		Index: []string{"actors"},
		Body:  bytes.NewReader(queryBytes),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("failed to search actors: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("actor search error: %s", res.Status())
	}

	var searchResponse map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&searchResponse); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	return r.parseSearchResponse(searchResponse, "actor")
}

// SearchAll searches across all indices
func (r *searchRepository) SearchAll(ctx context.Context, query *domain.SearchQuery) (*domain.SearchResult, error) {
	queryBody := r.buildMultiSearchQuery(query)

	queryBytes, err := json.Marshal(queryBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal search query: %w", err)
	}

	req := esapi.SearchRequest{
		Index: []string{"movies", "actors"},
		Body:  bytes.NewReader(queryBytes),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("failed to search all: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("search error: %s", res.Status())
	}

	var searchResponse map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&searchResponse); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	return r.parseSearchResponse(searchResponse, "all")
}

// GetSuggestions returns autocomplete suggestions
func (r *searchRepository) GetSuggestions(ctx context.Context, query string, limit int) ([]string, error) {
	suggestQuery := map[string]interface{}{
		"suggest": map[string]interface{}{
			"title_suggest": map[string]interface{}{
				"prefix": query,
				"completion": map[string]interface{}{
					"field": "title.suggest",
					"size":  limit,
				},
			},
		},
	}

	queryBytes, err := json.Marshal(suggestQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal suggest query: %w", err)
	}

	req := esapi.SearchRequest{
		Index: []string{"movies", "actors"},
		Body:  bytes.NewReader(queryBytes),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("failed to get suggestions: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("suggestion error: %s", res.Status())
	}

	var suggestResponse map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&suggestResponse); err != nil {
		return nil, fmt.Errorf("failed to decode suggest response: %w", err)
	}

	var suggestions []string
	if suggest, ok := suggestResponse["suggest"].(map[string]interface{}); ok {
		if titleSuggest, ok := suggest["title_suggest"].([]interface{}); ok && len(titleSuggest) > 0 {
			if options, ok := titleSuggest[0].(map[string]interface{})["options"].([]interface{}); ok {
				for _, option := range options {
					if opt, ok := option.(map[string]interface{}); ok {
						if text, ok := opt["text"].(string); ok {
							suggestions = append(suggestions, text)
						}
					}
				}
			}
		}
	}

	return suggestions, nil
}

// DeleteMovie deletes a movie from the index
func (r *searchRepository) DeleteMovie(ctx context.Context, movieID string) error {
	req := esapi.DeleteRequest{
		Index:      "movies",
		DocumentID: movieID,
		Refresh:    "true",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to delete movie: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 404 {
		return fmt.Errorf("movie deletion error: %s", res.Status())
	}

	logger.GetLogger().Info("Movie deleted from search index",
		zap.String("movie_id", movieID))

	return nil
}

// DeleteActor deletes an actor from the index
func (r *searchRepository) DeleteActor(ctx context.Context, actorID string) error {
	req := esapi.DeleteRequest{
		Index:      "actors",
		DocumentID: actorID,
		Refresh:    "true",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to delete actor: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 404 {
		return fmt.Errorf("actor deletion error: %s", res.Status())
	}

	logger.GetLogger().Info("Actor deleted from search index",
		zap.String("actor_id", actorID))

	return nil
}

// GetAggregations returns aggregation results for faceted search
func (r *searchRepository) GetAggregations(ctx context.Context, query *domain.SearchQuery) (*domain.SearchAggregation, error) {
	queryBody := r.buildAggregationQuery(query)

	queryBytes, err := json.Marshal(queryBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal aggregation query: %w", err)
	}

	req := esapi.SearchRequest{
		Index: []string{"movies"},
		Body:  bytes.NewReader(queryBytes),
		Size:  esapi.IntPtr(0), // We only want aggregations
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("failed to get aggregations: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("aggregation error: %s", res.Status())
	}

	var aggResponse map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&aggResponse); err != nil {
		return nil, fmt.Errorf("failed to decode aggregation response: %w", err)
	}

	return r.parseAggregationResponse(aggResponse)
}

// Helper methods for building queries and parsing responses

func (r *searchRepository) buildMovieSearchQuery(query *domain.SearchQuery) map[string]interface{} {
	boolQuery := map[string]interface{}{
		"bool": map[string]interface{}{
			"must": []map[string]interface{}{
				{
					"multi_match": map[string]interface{}{
						"query":     query.Query(),
						"fields":    []string{"title^3", "description", "genre", "actors.name"},
						"type":      "best_fields",
						"fuzziness": "AUTO",
					},
				},
			},
		},
	}

	// Add filters
	if query.Filters() != nil {
		filters := []map[string]interface{}{}

		minYear, maxYear := query.Filters().YearRange()
		if minYear > 0 || maxYear > 0 {
			yearRange := map[string]interface{}{}
			if minYear > 0 {
				yearRange["gte"] = minYear
			}
			if maxYear > 0 {
				yearRange["lte"] = maxYear
			}
			filters = append(filters, map[string]interface{}{
				"range": map[string]interface{}{
					"year": yearRange,
				},
			})
		}

		minRating, maxRating := query.Filters().RatingRange()
		if minRating > 0 || maxRating > 0 {
			ratingRange := map[string]interface{}{}
			if minRating > 0 {
				ratingRange["gte"] = minRating
			}
			if maxRating > 0 {
				ratingRange["lte"] = maxRating
			}
			filters = append(filters, map[string]interface{}{
				"range": map[string]interface{}{
					"rating": ratingRange,
				},
			})
		}

		if query.Filters().HasGenres() {
			genres := query.Filters().Genres()
			filters = append(filters, map[string]interface{}{
				"terms": map[string]interface{}{
					"genre": genres,
				},
			})
		}

		if len(filters) > 0 {
			boolQuery["bool"].(map[string]interface{})["filter"] = filters
		}
	}

	searchQuery := map[string]interface{}{
		"query": boolQuery,
		"from":  (query.Page() - 1) * query.PageSize(),
		"size":  query.PageSize(),
		"sort": []map[string]interface{}{
			{"_score": map[string]interface{}{"order": "desc"}},
			{"rating": map[string]interface{}{"order": "desc"}},
		},
	}

	return searchQuery
}

func (r *searchRepository) buildActorSearchQuery(query *domain.SearchQuery) map[string]interface{} {
	boolQuery := map[string]interface{}{
		"bool": map[string]interface{}{
			"must": []map[string]interface{}{
				{
					"multi_match": map[string]interface{}{
						"query":     query.Query(),
						"fields":    []string{"name^3", "biography"},
						"type":      "best_fields",
						"fuzziness": "AUTO",
					},
				},
			},
		},
	}

	searchQuery := map[string]interface{}{
		"query": boolQuery,
		"from":  (query.Page() - 1) * query.PageSize(),
		"size":  query.PageSize(),
		"sort": []map[string]interface{}{
			{"_score": map[string]interface{}{"order": "desc"}},
		},
	}

	return searchQuery
}

func (r *searchRepository) buildMultiSearchQuery(query *domain.SearchQuery) map[string]interface{} {
	return map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":     query.Query(),
				"fields":    []string{"title^3", "name^3", "description", "biography", "genre"},
				"type":      "best_fields",
				"fuzziness": "AUTO",
			},
		},
		"from": (query.Page() - 1) * query.PageSize(),
		"size": query.PageSize(),
		"sort": []map[string]interface{}{
			{"_score": map[string]interface{}{"order": "desc"}},
		},
	}
}

func (r *searchRepository) buildAggregationQuery(query *domain.SearchQuery) map[string]interface{} {
	return map[string]interface{}{
		"query": map[string]interface{}{
			"match_all": map[string]interface{}{},
		},
		"aggs": map[string]interface{}{
			"genres": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "genre",
					"size":  50,
				},
			},
			"years": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "year",
					"size":  50,
					"order": map[string]interface{}{
						"_key": "desc",
					},
				},
			},
			"rating_ranges": map[string]interface{}{
				"range": map[string]interface{}{
					"field": "rating",
					"ranges": []map[string]interface{}{
						{"key": "0-2", "to": 2.0},
						{"key": "2-4", "from": 2.0, "to": 4.0},
						{"key": "4-6", "from": 4.0, "to": 6.0},
						{"key": "6-8", "from": 6.0, "to": 8.0},
						{"key": "8-10", "from": 8.0, "to": 10.0},
					},
				},
			},
		},
	}
}

func (r *searchRepository) parseSearchResponse(response map[string]interface{}, resultType string) (*domain.SearchResult, error) {
	hits, ok := response["hits"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid search response format")
	}

	total, ok := hits["total"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid total format")
	}

	totalValue, ok := total["value"].(float64)
	if !ok {
		return nil, fmt.Errorf("invalid total value format")
	}

	hitsList, ok := hits["hits"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid hits format")
	}

	var items []domain.SearchItem
	for _, hit := range hitsList {
		hitMap, ok := hit.(map[string]interface{})
		if !ok {
			continue
		}

		source, ok := hitMap["_source"].(map[string]interface{})
		if !ok {
			continue
		}

		score, _ := hitMap["_score"].(float64)

		// Determine document type and create appropriate item
		if _, hasTitle := source["title"]; hasTitle {
			// Movie item
			id, _ := source["id"].(string)
			title, _ := source["title"].(string)
			year, _ := source["year"].(float64)
			genre, _ := source["genre"].(string)
			rating, _ := source["rating"].(float64)

			movie := domain.NewMovieItem(id, title, int(year), genre, rating)
			movie.SetScore(score)
			items = append(items, movie)
		} else if _, hasName := source["name"]; hasName {
			// Actor item
			id, _ := source["id"].(string)
			name, _ := source["name"].(string)
			biography, _ := source["biography"].(string)
			birthDateStr, _ := source["birth_date"].(string)

			birthDate, _ := time.Parse(time.RFC3339, birthDateStr)
			actor := domain.NewActorItem(id, name, birthDate, biography)
			actor.SetScore(score)
			items = append(items, actor)
		}
	}

	result := domain.NewSearchResult(items, int(totalValue), 1, len(items), "")
	return result, nil
}

func (r *searchRepository) parseAggregationResponse(response map[string]interface{}) (*domain.SearchAggregation, error) {
	aggregations, ok := response["aggregations"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid aggregation response format")
	}

	result := domain.NewSearchAggregation("search_facets")

	// Парсинг агрегации жанров
	if genres, ok := aggregations["genres"].(map[string]interface{}); ok {
		if buckets, ok := genres["buckets"].([]interface{}); ok {
			for _, bucket := range buckets {
				if bucketMap, ok := bucket.(map[string]interface{}); ok {
					key, _ := bucketMap["key"].(string)
					docCount, _ := bucketMap["doc_count"].(float64)

					result.AddBucket("genre:"+key, int(docCount))
				}
			}
		}
	}

	// Парсинг агрегации лет
	if years, ok := aggregations["years"].(map[string]interface{}); ok {
		if buckets, ok := years["buckets"].([]interface{}); ok {
			for _, bucket := range buckets {
				if bucketMap, ok := bucket.(map[string]interface{}); ok {
					key, _ := bucketMap["key"].(string)
					docCount, _ := bucketMap["doc_count"].(float64)

					result.AddBucket("year:"+key, int(docCount))
				}
			}
		}
	}

	return result, nil
}
