package search

import (
	"context"
	"errors"
)

// MockSearchRepository for testing
type MockSearchRepository struct {
	shouldFail  bool
	movies      []MovieSearchResult
	actors      []ActorSearchResult
	suggestions []Suggestion
}

func NewMockSearchRepository(shouldFail bool) *MockSearchRepository {
	return &MockSearchRepository{
		shouldFail:  shouldFail,
		movies:      []MovieSearchResult{},
		actors:      []ActorSearchResult{},
		suggestions: []Suggestion{},
	}
}

func (m *MockSearchRepository) SearchMovies(ctx context.Context, query string, filters SearchFilters) ([]MovieSearchResult, int64, error) {
	if m.shouldFail {
		return nil, 0, errors.New("not implemented")
	}

	// Return mock data
	if query == "matrix" {
		return []MovieSearchResult{
			{
				Movie: Movie{
					ID:          "movie-123",
					Title:       "The Matrix",
					Description: "A computer hacker learns about the true nature of reality",
					Genre:       "Sci-Fi",
					Year:        1999,
					Rating:      8.7,
				},
				Score:      1.0,
				Highlights: []string{"<em>Matrix</em>"},
			},
		}, 1, nil
	}

	return []MovieSearchResult{}, 0, nil
}

func (m *MockSearchRepository) SearchActors(ctx context.Context, query string, filters SearchFilters) ([]ActorSearchResult, int64, error) {
	if m.shouldFail {
		return nil, 0, errors.New("not implemented")
	}

	// Return mock data
	if query == "keanu" {
		return []ActorSearchResult{
			{
				Actor: Actor{
					ID:          "actor-123",
					Name:        "Keanu Reeves",
					Biography:   "Canadian actor",
					BirthYear:   1964,
					Nationality: "Canadian",
				},
				Score:      0.8,
				Highlights: []string{"<em>Keanu</em>"},
			},
		}, 1, nil
	}

	return []ActorSearchResult{}, 0, nil
}

func (m *MockSearchRepository) GetSuggestions(ctx context.Context, query string, suggestionType string) ([]Suggestion, error) {
	if m.shouldFail {
		return nil, errors.New("not implemented")
	}

	// Return mock suggestions
	if query == "mat" && suggestionType == "movie" {
		return []Suggestion{
			{
				Text:  "Matrix",
				Type:  "movie",
				Count: 5,
			},
			{
				Text:  "Match Point",
				Type:  "movie",
				Count: 2,
			},
		}, nil
	}

	return []Suggestion{}, nil
}

func (m *MockSearchRepository) IndexMovie(ctx context.Context, movie *Movie) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchRepository) UpdateMovie(ctx context.Context, movie *Movie) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchRepository) DeleteMovie(ctx context.Context, movieID string) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchRepository) IndexActor(ctx context.Context, actor *Actor) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchRepository) UpdateActor(ctx context.Context, actor *Actor) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchRepository) DeleteActor(ctx context.Context, actorID string) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchRepository) BulkIndexMovies(ctx context.Context, movies []Movie) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchRepository) BulkIndexActors(ctx context.Context, actors []Actor) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

// MockSearchService for testing
type MockSearchService struct {
	shouldFail bool
}

func NewMockSearchService(shouldFail bool) *MockSearchService {
	return &MockSearchService{
		shouldFail: shouldFail,
	}
}

func (m *MockSearchService) Search(ctx context.Context, request *SearchRequest) (*SearchResponse, error) {
	if m.shouldFail {
		return nil, errors.New("not implemented")
	}

	// Return mock response
	return &SearchResponse{
		Movies: []MovieSearchResult{
			{
				Movie: Movie{
					ID:    "movie-123",
					Title: "The Matrix",
				},
				Score:      1.0,
				Highlights: []string{"<em>Matrix</em>"},
			},
		},
		Actors: []ActorSearchResult{
			{
				Actor: Actor{
					ID:   "actor-123",
					Name: "Keanu Reeves",
				},
				Score:      0.8,
				Highlights: []string{"<em>Keanu</em>"},
			},
		},
		Total: 2,
		Took:  25,
	}, nil
}

func (m *MockSearchService) IndexMovie(ctx context.Context, movie *Movie) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchService) IndexActor(ctx context.Context, actor *Actor) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchService) UpdateMovie(ctx context.Context, movie *Movie) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchService) UpdateActor(ctx context.Context, actor *Actor) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchService) DeleteMovie(ctx context.Context, movieID string) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchService) DeleteActor(ctx context.Context, actorID string) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}

func (m *MockSearchService) GetSuggestions(ctx context.Context, query string, limit int) ([]Suggestion, error) {
	if m.shouldFail {
		return nil, errors.New("not implemented")
	}

	return []Suggestion{
		{
			Text:  "Matrix",
			Type:  "movie",
			Count: 5,
		},
	}, nil
}

func (m *MockSearchService) HealthCheck(ctx context.Context) error {
	if m.shouldFail {
		return errors.New("not implemented")
	}
	return nil
}
