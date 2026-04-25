package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestRecommendation_Scoring(t *testing.T) {
	t.Run("valid recommendation", func(t *testing.T) {
		userID := uuid.New()
		rec, err := NewRecommendation(userID, "movie-123", 0.85, AlgorithmHybrid, "Based on your preferences")

		assert.NoError(t, err)
		assert.NotNil(t, rec)
		assert.Equal(t, userID, rec.UserID)
		assert.Equal(t, "movie-123", rec.MovieID)
		assert.Equal(t, 0.85, rec.Score)
		assert.Equal(t, AlgorithmHybrid, rec.Algorithm)
		assert.False(t, rec.IsExpired())
	})

	t.Run("invalid score - too high", func(t *testing.T) {
		userID := uuid.New()
		rec, err := NewRecommendation(userID, "movie-123", 1.5, AlgorithmHybrid, "test")

		assert.Error(t, err)
		assert.Nil(t, rec)
		assert.Equal(t, ErrInvalidScore, err)
	})

	t.Run("invalid score - negative", func(t *testing.T) {
		userID := uuid.New()
		rec, err := NewRecommendation(userID, "movie-123", -0.1, AlgorithmHybrid, "test")

		assert.Error(t, err)
		assert.Nil(t, rec)
		assert.Equal(t, ErrInvalidScore, err)
	})

	t.Run("empty user id", func(t *testing.T) {
		rec, err := NewRecommendation(uuid.Nil, "movie-123", 0.5, AlgorithmHybrid, "test")

		assert.Error(t, err)
		assert.Nil(t, rec)
		assert.Equal(t, ErrEmptyUserID, err)
	})

	t.Run("empty movie id", func(t *testing.T) {
		userID := uuid.New()
		rec, err := NewRecommendation(userID, "", 0.5, AlgorithmHybrid, "test")

		assert.Error(t, err)
		assert.Nil(t, rec)
		assert.Equal(t, ErrEmptyMovieID, err)
	})
}

func TestUserProfile_BuildFromHistory(t *testing.T) {
	t.Run("create new profile", func(t *testing.T) {
		userID := uuid.New()
		profile := NewUserProfile(userID)

		assert.NotNil(t, profile)
		assert.Equal(t, userID, profile.UserID)
		assert.Empty(t, profile.WatchedMovies)
		assert.Empty(t, profile.FavoriteMovies)
		assert.NotNil(t, profile.GenrePreferences)
		assert.NotNil(t, profile.ActorPreferences)
	})

	t.Run("add watched movies", func(t *testing.T) {
		profile := NewUserProfile(uuid.New())
		profile.AddWatchedMovie("movie-1")
		profile.AddWatchedMovie("movie-2")
		profile.AddWatchedMovie("movie-1") // duplicate

		assert.Len(t, profile.WatchedMovies, 2)
		assert.Contains(t, profile.WatchedMovies, "movie-1")
		assert.Contains(t, profile.WatchedMovies, "movie-2")
	})

	t.Run("add favorite movies", func(t *testing.T) {
		profile := NewUserProfile(uuid.New())
		profile.AddFavoriteMovie("movie-1")
		profile.AddFavoriteMovie("movie-2")
		profile.AddFavoriteMovie("movie-1") // duplicate

		assert.Len(t, profile.FavoriteMovies, 2)
		assert.Contains(t, profile.FavoriteMovies, "movie-1")
		assert.Contains(t, profile.FavoriteMovies, "movie-2")
	})

	t.Run("update genre preferences", func(t *testing.T) {
		profile := NewUserProfile(uuid.New())
		profile.UpdateGenrePreference("sci-fi", 0.9)
		profile.UpdateGenrePreference("drama", 0.7)
		profile.UpdateGenrePreference("comedy", 0.5)

		assert.Equal(t, 0.9, profile.GenrePreferences["sci-fi"])
		assert.Equal(t, 0.7, profile.GenrePreferences["drama"])
		assert.Equal(t, 0.5, profile.GenrePreferences["comedy"])
	})

	t.Run("update actor preferences", func(t *testing.T) {
		profile := NewUserProfile(uuid.New())
		profile.UpdateActorPreference("actor-1", 0.8)
		profile.UpdateActorPreference("actor-2", 0.6)

		assert.Equal(t, 0.8, profile.ActorPreferences["actor-1"])
		assert.Equal(t, 0.6, profile.ActorPreferences["actor-2"])
	})

	t.Run("clamp weights to valid range", func(t *testing.T) {
		profile := NewUserProfile(uuid.New())
		profile.UpdateGenrePreference("sci-fi", 1.5) // too high
		profile.UpdateGenrePreference("drama", -0.1) // too low

		assert.Equal(t, 1.0, profile.GenrePreferences["sci-fi"])
		assert.Equal(t, 0.0, profile.GenrePreferences["drama"])
	})
}

func TestUserProfile_GetTopGenres(t *testing.T) {
	t.Run("get top 3 genres", func(t *testing.T) {
		profile := NewUserProfile(uuid.New())
		profile.UpdateGenrePreference("sci-fi", 0.9)
		profile.UpdateGenrePreference("drama", 0.7)
		profile.UpdateGenrePreference("comedy", 0.5)
		profile.UpdateGenrePreference("action", 0.3)

		topGenres := profile.GetTopGenres(3)

		assert.Len(t, topGenres, 3)
		assert.Equal(t, "sci-fi", topGenres[0])
		assert.Equal(t, "drama", topGenres[1])
		assert.Equal(t, "comedy", topGenres[2])
	})

	t.Run("empty preferences", func(t *testing.T) {
		profile := NewUserProfile(uuid.New())
		topGenres := profile.GetTopGenres(3)

		assert.Empty(t, topGenres)
	})
}

func TestUserProfile_CalculateSimilarity(t *testing.T) {
	t.Run("identical profiles", func(t *testing.T) {
		profile1 := NewUserProfile(uuid.New())
		profile1.UpdateGenrePreference("sci-fi", 0.9)
		profile1.UpdateGenrePreference("drama", 0.7)
		profile1.AddWatchedMovie("movie-1")
		profile1.AddWatchedMovie("movie-2")

		profile2 := NewUserProfile(uuid.New())
		profile2.UpdateGenrePreference("sci-fi", 0.9)
		profile2.UpdateGenrePreference("drama", 0.7)
		profile2.AddWatchedMovie("movie-1")
		profile2.AddWatchedMovie("movie-2")

		similarity := profile1.CalculateSimilarity(profile2)

		assert.Greater(t, similarity, 0.6) // Should be high (0.7 expected due to missing actor preferences)
	})

	t.Run("completely different profiles", func(t *testing.T) {
		profile1 := NewUserProfile(uuid.New())
		profile1.UpdateGenrePreference("sci-fi", 0.9)
		profile1.AddWatchedMovie("movie-1")

		profile2 := NewUserProfile(uuid.New())
		profile2.UpdateGenrePreference("comedy", 0.9)
		profile2.AddWatchedMovie("movie-2")

		similarity := profile1.CalculateSimilarity(profile2)

		assert.Less(t, similarity, 0.3) // Should be low
	})

	t.Run("partially similar profiles", func(t *testing.T) {
		profile1 := NewUserProfile(uuid.New())
		profile1.UpdateGenrePreference("sci-fi", 0.9)
		profile1.UpdateGenrePreference("drama", 0.7)
		profile1.AddWatchedMovie("movie-1")
		profile1.AddWatchedMovie("movie-2")

		profile2 := NewUserProfile(uuid.New())
		profile2.UpdateGenrePreference("sci-fi", 0.8)
		profile2.UpdateGenrePreference("comedy", 0.6)
		profile2.AddWatchedMovie("movie-1")
		profile2.AddWatchedMovie("movie-3")

		similarity := profile1.CalculateSimilarity(profile2)

		assert.Greater(t, similarity, 0.3)
		assert.Less(t, similarity, 0.8)
	})

	t.Run("nil profile", func(t *testing.T) {
		profile1 := NewUserProfile(uuid.New())
		similarity := profile1.CalculateSimilarity(nil)

		assert.Equal(t, 0.0, similarity)
	})
}

func TestCalculateMapSimilarity(t *testing.T) {
	t.Run("identical maps", func(t *testing.T) {
		map1 := map[string]float64{"a": 0.5, "b": 0.5}
		map2 := map[string]float64{"a": 0.5, "b": 0.5}

		similarity := calculateMapSimilarity(map1, map2)

		assert.InDelta(t, 1.0, similarity, 0.01)
	})

	t.Run("completely different maps", func(t *testing.T) {
		map1 := map[string]float64{"a": 0.5}
		map2 := map[string]float64{"b": 0.5}

		similarity := calculateMapSimilarity(map1, map2)

		assert.Equal(t, 0.0, similarity)
	})

	t.Run("empty maps", func(t *testing.T) {
		map1 := map[string]float64{}
		map2 := map[string]float64{"a": 0.5}

		similarity := calculateMapSimilarity(map1, map2)

		assert.Equal(t, 0.0, similarity)
	})
}

func TestCalculateListSimilarity(t *testing.T) {
	t.Run("identical lists", func(t *testing.T) {
		list1 := []string{"a", "b", "c"}
		list2 := []string{"a", "b", "c"}

		similarity := calculateListSimilarity(list1, list2)

		assert.Equal(t, 1.0, similarity)
	})

	t.Run("completely different lists", func(t *testing.T) {
		list1 := []string{"a", "b"}
		list2 := []string{"c", "d"}

		similarity := calculateListSimilarity(list1, list2)

		assert.Equal(t, 0.0, similarity)
	})

	t.Run("partial overlap", func(t *testing.T) {
		list1 := []string{"a", "b", "c"}
		list2 := []string{"b", "c", "d"}

		similarity := calculateListSimilarity(list1, list2)

		assert.InDelta(t, 0.5, similarity, 0.01) // 2 common / 4 total
	})

	t.Run("empty lists", func(t *testing.T) {
		list1 := []string{}
		list2 := []string{"a"}

		similarity := calculateListSimilarity(list1, list2)

		assert.Equal(t, 0.0, similarity)
	})
}
