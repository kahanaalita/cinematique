package domain

import (
	"testing"
	"time"
)

func TestSearchQuery_NewSearchQuery(t *testing.T) {
	query, err := NewSearchQuery("Forrest Gump", "movie", 1, 20)
	if err != nil {
		t.Fatalf("Expected no error creating search query, got %v", err)
	}

	if query == nil {
		t.Fatal("Expected search query, got nil")
	}

	if query.Query() != "Forrest Gump" {
		t.Errorf("Expected query 'Forrest Gump', got '%s'", query.Query())
	}

	if query.Type() != "movie" {
		t.Errorf("Expected type 'movie', got '%s'", query.Type())
	}

	if query.Page() != 1 {
		t.Errorf("Expected page 1, got %d", query.Page())
	}

	if query.PageSize() != 20 {
		t.Errorf("Expected page size 20, got %d", query.PageSize())
	}
}

func TestSearchQuery_EmptyQuery(t *testing.T) {
	query, err := NewSearchQuery("", "movie", 1, 20)
	if err == nil {
		t.Error("Expected error for empty query, got nil")
	}

	if query != nil {
		t.Error("Expected nil query, got query")
	}

	if err.Error() != "search query cannot be empty" {
		t.Errorf("Expected 'search query cannot be empty', got '%s'", err.Error())
	}
}

func TestSearchQuery_InvalidType(t *testing.T) {
	query, err := NewSearchQuery("Forrest Gump", "invalid", 1, 20)
	if err == nil {
		t.Error("Expected error for invalid type, got nil")
	}

	if query != nil {
		t.Error("Expected nil query, got query")
	}

	if err.Error() != "invalid search type: invalid" {
		t.Errorf("Expected 'invalid search type: invalid', got '%s'", err.Error())
	}
}

func TestSearchQuery_InvalidPage(t *testing.T) {
	query, err := NewSearchQuery("Forrest Gump", "movie", 0, 20)
	if err == nil {
		t.Error("Expected error for invalid page, got nil")
	}

	if query != nil {
		t.Error("Expected nil query, got query")
	}

	if err.Error() != "page must be greater than 0" {
		t.Errorf("Expected 'page must be greater than 0', got '%s'", err.Error())
	}
}

func TestSearchQuery_InvalidPageSize(t *testing.T) {
	query, err := NewSearchQuery("Forrest Gump", "movie", 1, 0)
	if err == nil {
		t.Error("Expected error for invalid page size, got nil")
	}

	if query != nil {
		t.Error("Expected nil query, got query")
	}

	if err.Error() != "page size must be between 1 and 100" {
		t.Errorf("Expected 'page size must be between 1 and 100', got '%s'", err.Error())
	}
}

func TestSearchResult_NewSearchResult(t *testing.T) {
	items := []SearchItem{
		NewMovieItem("movie1", "Forrest Gump", 1994, "Drama", 8.8),
		NewMovieItem("movie2", "The Shawshank Redemption", 1994, "Drama", 9.3),
	}

	result := NewSearchResult(items, 2, 1, 20, "Forrest Gump")

	if result.Total() != 2 {
		t.Errorf("Expected total 2, got %d", result.Total())
	}

	if result.Page() != 1 {
		t.Errorf("Expected page 1, got %d", result.Page())
	}

	if result.PageSize() != 20 {
		t.Errorf("Expected page size 20, got %d", result.PageSize())
	}

	if result.Query() != "Forrest Gump" {
		t.Errorf("Expected query 'Forrest Gump', got '%s'", result.Query())
	}

	items_result := result.Items()
	if len(items_result) != 2 {
		t.Errorf("Expected 2 items, got %d", len(items_result))
	}

	if items_result[0].ID() != "movie1" {
		t.Errorf("Expected first item ID 'movie1', got '%s'", items_result[0].ID())
	}
}

func TestSearchResult_EmptyItems(t *testing.T) {
	result := NewSearchResult([]SearchItem{}, 0, 1, 20, "test")

	if result.Total() != 0 {
		t.Errorf("Expected total 0, got %d", result.Total())
	}

	items := result.Items()
	if len(items) != 0 {
		t.Errorf("Expected 0 items, got %d", len(items))
	}
}

func TestMovieItem_NewMovieItem(t *testing.T) {
	item := NewMovieItem("movie1", "Forrest Gump", 1994, "Drama", 8.8)

	if item.ID() != "movie1" {
		t.Errorf("Expected ID 'movie1', got '%s'", item.ID())
	}

	if item.Title() != "Forrest Gump" {
		t.Errorf("Expected title 'Forrest Gump', got '%s'", item.Title())
	}

	if item.Year() != 1994 {
		t.Errorf("Expected year 1994, got %d", item.Year())
	}

	if item.Type() != "movie" {
		t.Errorf("Expected type 'movie', got '%s'", item.Type())
	}

	if item.Rating() != 8.8 {
		t.Errorf("Expected rating 8.8, got %f", item.Rating())
	}
}

func TestMovieItem_EmptyID(t *testing.T) {
	item := NewMovieItem("", "Forrest Gump", 1994, "Drama", 8.8)

	if item.ID() != "" {
		t.Errorf("Expected empty ID, got '%s'", item.ID())
	}
}

func TestActorItem_NewActorItem(t *testing.T) {
	item := NewActorItem("actor1", "Tom Hanks", time.Date(1956, 7, 9, 0, 0, 0, 0, time.UTC), "American actor")

	if item.ID() != "actor1" {
		t.Errorf("Expected ID 'actor1', got '%s'", item.ID())
	}

	if item.Name() != "Tom Hanks" {
		t.Errorf("Expected name 'Tom Hanks', got '%s'", item.Name())
	}

	if item.Type() != "actor" {
		t.Errorf("Expected type 'actor', got '%s'", item.Type())
	}

	if item.BirthDate().Year() != 1956 {
		t.Errorf("Expected birth year 1956, got %d", item.BirthDate().Year())
	}
}

func TestSearchFilter_NewSearchFilter(t *testing.T) {
	filter := NewSearchFilter()

	filter.AddGenre("Drama")
	filter.AddGenre("Comedy")
	filter.SetYearRange(1990, 2000)
	filter.SetRatingRange(7.0, 9.0)

	genres := filter.Genres()
	if len(genres) != 2 {
		t.Errorf("Expected 2 genres, got %d", len(genres))
	}

	if genres[0] != "Drama" {
		t.Errorf("Expected first genre 'Drama', got '%s'", genres[0])
	}

	minYear, maxYear := filter.YearRange()
	if minYear != 1990 {
		t.Errorf("Expected min year 1990, got %d", minYear)
	}

	if maxYear != 2000 {
		t.Errorf("Expected max year 2000, got %d", maxYear)
	}

	minRating, maxRating := filter.RatingRange()
	if minRating != 7.0 {
		t.Errorf("Expected min rating 7.0, got %f", minRating)
	}

	if maxRating != 9.0 {
		t.Errorf("Expected max rating 9.0, got %f", maxRating)
	}
}

func TestSearchFilter_EmptyFilter(t *testing.T) {
	filter := NewSearchFilter()

	genres := filter.Genres()
	if len(genres) != 0 {
		t.Errorf("Expected 0 genres, got %d", len(genres))
	}

	minYear, maxYear := filter.YearRange()
	if minYear != 0 || maxYear != 0 {
		t.Errorf("Expected year range 0,0, got %d,%d", minYear, maxYear)
	}

	minRating, maxRating := filter.RatingRange()
	if minRating != 0.0 || maxRating != 0.0 {
		t.Errorf("Expected rating range 0.0,0.0, got %f,%f", minRating, maxRating)
	}
}

func TestSearchFilter_InvalidYearRange(t *testing.T) {
	filter := NewSearchFilter()

	err := filter.SetYearRange(2000, 1990) // Invalid: min > max
	if err == nil {
		t.Error("Expected error for invalid year range, got nil")
	}

	if err.Error() != "min year cannot be greater than max year" {
		t.Errorf("Expected 'min year cannot be greater than max year', got '%s'", err.Error())
	}
}

func TestSearchFilter_InvalidRatingRange(t *testing.T) {
	filter := NewSearchFilter()

	err := filter.SetRatingRange(9.0, 7.0) // Invalid: min > max
	if err == nil {
		t.Error("Expected error for invalid rating range, got nil")
	}

	if err.Error() != "min rating cannot be greater than max rating" {
		t.Errorf("Expected 'min rating cannot be greater than max rating', got '%s'", err.Error())
	}
}

func TestSearchSuggestion_NewSearchSuggestion(t *testing.T) {
	suggestion := NewSearchSuggestion("Forrest Gump", "movie", 1000)

	if suggestion.Text() != "Forrest Gump" {
		t.Errorf("Expected text 'Forrest Gump', got '%s'", suggestion.Text())
	}

	if suggestion.Type() != "movie" {
		t.Errorf("Expected type 'movie', got '%s'", suggestion.Type())
	}

	if suggestion.Score() != 1000 {
		t.Errorf("Expected score 1000, got %d", suggestion.Score())
	}
}

func TestSearchSuggestion_EmptyText(t *testing.T) {
	suggestion := NewSearchSuggestion("", "movie", 1000)

	if suggestion.Text() != "" {
		t.Errorf("Expected empty text, got '%s'", suggestion.Text())
	}
}

func TestSearchAggregation_NewSearchAggregation(t *testing.T) {
	aggregation := NewSearchAggregation("genres")

	aggregation.AddBucket("Drama", 100)
	aggregation.AddBucket("Comedy", 50)
	aggregation.AddBucket("Action", 75)

	if aggregation.Name() != "genres" {
		t.Errorf("Expected name 'genres', got '%s'", aggregation.Name())
	}

	buckets := aggregation.Buckets()
	if len(buckets) != 3 {
		t.Errorf("Expected 3 buckets, got %d", len(buckets))
	}

	if buckets[0].Key() != "Drama" {
		t.Errorf("Expected first bucket key 'Drama', got '%s'", buckets[0].Key())
	}

	if buckets[0].Count() != 100 {
		t.Errorf("Expected first bucket count 100, got %d", buckets[0].Count())
	}
}

func TestAggregationBucket_NewAggregationBucket(t *testing.T) {
	bucket := NewAggregationBucket("Drama", 100)

	if bucket.Key() != "Drama" {
		t.Errorf("Expected key 'Drama', got '%s'", bucket.Key())
	}

	if bucket.Count() != 100 {
		t.Errorf("Expected count 100, got %d", bucket.Count())
	}
}
