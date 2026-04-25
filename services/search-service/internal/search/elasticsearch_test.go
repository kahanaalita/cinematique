package search

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestElasticsearchClient_NewClient(t *testing.T) {
	// Red Phase: Test Elasticsearch client creation
	config := &ElasticsearchConfig{
		Addresses: []string{"http://localhost:9200"},
		Username:  "elastic",
		Password:  "password",
	}

	client, err := NewElasticsearchClient(config)

	// In real implementation, this would fail without ES running
	// For TDD, we expect this to fail initially
	require.Error(t, err)
	assert.Nil(t, client)
	assert.Contains(t, err.Error(), "connection failed")
}

func TestElasticsearchClient_CreateIndex(t *testing.T) {
	// Red Phase: Test index creation
	client := &ElasticsearchClient{} // Will be properly initialized

	ctx := context.Background()
	indexName := "movies"
	mapping := map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"title": map[string]interface{}{
					"type": "text",
					"fields": map[string]interface{}{
						"keyword": map[string]interface{}{
							"type": "keyword",
						},
					},
				},
				"description": map[string]interface{}{
					"type": "text",
				},
				"genre": map[string]interface{}{
					"type": "keyword",
				},
				"year": map[string]interface{}{
					"type": "integer",
				},
				"rating": map[string]interface{}{
					"type": "float",
				},
			},
		},
	}

	err := client.CreateIndex(ctx, indexName, mapping)

	// Should fail initially
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "client not initialized")
}

func TestElasticsearchClient_IndexDocument(t *testing.T) {
	// Red Phase: Test document indexing
	client := &ElasticsearchClient{}

	ctx := context.Background()
	indexName := "movies"
	docID := "movie-123"
	document := map[string]interface{}{
		"title":       "The Matrix",
		"description": "A computer hacker learns about the true nature of reality",
		"genre":       "Sci-Fi",
		"year":        1999,
		"rating":      8.7,
	}

	err := client.IndexDocument(ctx, indexName, docID, document)

	// Should fail initially
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "client not initialized")
}

func TestElasticsearchClient_SearchDocuments(t *testing.T) {
	// Red Phase: Test document search
	client := &ElasticsearchClient{}

	ctx := context.Background()
	indexName := "movies"
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  "matrix",
				"fields": []string{"title^3", "description"},
			},
		},
		"from": 0,
		"size": 10,
	}

	result, err := client.SearchDocuments(ctx, indexName, query)

	// Should fail initially
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "client not initialized")
}

func TestElasticsearchClient_UpdateDocument(t *testing.T) {
	// Red Phase: Test document update
	client := &ElasticsearchClient{}

	ctx := context.Background()
	indexName := "movies"
	docID := "movie-123"
	update := map[string]interface{}{
		"doc": map[string]interface{}{
			"rating": 8.8,
		},
	}

	err := client.UpdateDocument(ctx, indexName, docID, update)

	// Should fail initially
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "client not initialized")
}

func TestElasticsearchClient_DeleteDocument(t *testing.T) {
	// Red Phase: Test document deletion
	client := &ElasticsearchClient{}

	ctx := context.Background()
	indexName := "movies"
	docID := "movie-123"

	err := client.DeleteDocument(ctx, indexName, docID)

	// Should fail initially
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "client not initialized")
}

func TestElasticsearchClient_BulkIndex(t *testing.T) {
	// Red Phase: Test bulk indexing
	client := &ElasticsearchClient{}

	ctx := context.Background()
	indexName := "movies"
	documents := []map[string]interface{}{
		{
			"title":       "The Matrix",
			"description": "A computer hacker learns about the true nature of reality",
			"genre":       "Sci-Fi",
			"year":        1999,
			"rating":      8.7,
		},
		{
			"title":       "Inception",
			"description": "A thief who steals corporate secrets through dream-sharing",
			"genre":       "Sci-Fi",
			"year":        2010,
			"rating":      8.8,
		},
	}

	err := client.BulkIndex(ctx, indexName, documents)

	// Should fail initially
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "client not initialized")
}

func TestElasticsearchClient_HealthCheck(t *testing.T) {
	// Red Phase: Test health check
	client := &ElasticsearchClient{}

	ctx := context.Background()

	healthy, err := client.HealthCheck(ctx)

	// Should fail initially
	assert.Error(t, err)
	assert.False(t, healthy)
	assert.Contains(t, err.Error(), "client not initialized")
}

func TestSearchRepository_MovieSearch(t *testing.T) {
	// Red Phase: Test movie search repository
	repo := &SearchRepository{}

	ctx := context.Background()
	query := "matrix"
	filters := SearchFilters{
		Genres: []string{"Sci-Fi"},
		Years:  []int{1990, 2000},
		Limit:  10,
		Offset: 0,
	}

	result, _, err := repo.SearchMovies(ctx, query, filters)

	// Should fail initially
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "elasticsearch client not initialized")
}

func TestSearchRepository_ActorSearch(t *testing.T) {
	// Red Phase: Test actor search repository
	repo := &SearchRepository{}

	ctx := context.Background()
	query := "keanu reeves"
	filters := SearchFilters{
		Limit:  10,
		Offset: 0,
	}

	result, _, err := repo.SearchActors(ctx, query, filters)

	// Should fail initially
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "elasticsearch client not initialized")
}

func TestSearchRepository_Suggestions(t *testing.T) {
	// Red Phase: Test search suggestions
	repo := &SearchRepository{}

	ctx := context.Background()
	query := "mat"
	suggestionType := "movie"

	suggestions, err := repo.GetSuggestions(ctx, query, suggestionType)

	// Should fail initially
	assert.Error(t, err)
	assert.Nil(t, suggestions)
	assert.Contains(t, err.Error(), "elasticsearch client not initialized")
}

func TestSearchService_IndexMovie(t *testing.T) {
	// Red Phase: Test movie indexing service
	service := &SearchService{}

	ctx := context.Background()
	movie := &Movie{
		ID:          "movie-123",
		Title:       "The Matrix",
		Description: "A computer hacker learns about the true nature of reality",
		Genre:       "Sci-Fi",
		Year:        1999,
		Rating:      8.7,
	}

	err := service.IndexMovie(ctx, movie)

	// Should fail initially
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "search repository not initialized")
}

func TestSearchService_IndexActor(t *testing.T) {
	// Red Phase: Test actor indexing service
	service := &SearchService{}

	ctx := context.Background()
	actor := &Actor{
		ID:          "actor-123",
		Name:        "Keanu Reeves",
		Biography:   "Canadian actor",
		BirthYear:   1964,
		Nationality: "Canadian",
	}

	err := service.IndexActor(ctx, actor)

	// Should fail initially
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "search repository not initialized")
}

func TestSearchService_Search(t *testing.T) {
	// Red Phase: Test unified search service
	service := &SearchService{}

	ctx := context.Background()
	request := &SearchRequest{
		Query: "matrix",
		Filters: SearchFilters{
			Limit:  10,
			Offset: 0,
		},
	}

	result, err := service.Search(ctx, request)

	// Should fail initially
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "search repository not initialized")
}
