package service

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"cinematique/services/recommendation-service/internal/recommendation/domain"
	"cinematique/services/recommendation-service/internal/recommendation/repository"
)

// RecommendationEngine interface defines recommendation engine operations
type RecommendationEngine interface {
	// Generate recommendations using different algorithms
	GenerateRecommendations(ctx context.Context, req *domain.RecommendationRequest) (*domain.RecommendationResponse, error)
	GenerateCollaborativeFiltering(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.Recommendation, error)
	GenerateContentBased(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.Recommendation, error)
	GenerateHybrid(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.Recommendation, error)
	GenerateTrending(ctx context.Context, limit int) ([]*domain.Recommendation, error)

	// Get similar movies
	GetSimilarMovies(ctx context.Context, req *domain.SimilarMoviesRequest) ([]*domain.MovieMetadata, error)

	// Get trending movies
	GetTrendingMovies(ctx context.Context, req *domain.TrendingRequest) ([]*domain.TrendingMovie, error)

	// Update user profile based on interactions
	UpdateUserProfile(ctx context.Context, userID uuid.UUID) error
	ProcessInteraction(ctx context.Context, interaction *domain.UserInteraction) error
}

// recommendationEngine implements RecommendationEngine
type recommendationEngine struct {
	repo   repository.RecommendationRepository
	logger *zap.Logger
}

// NewRecommendationEngine creates a new recommendation engine
func NewRecommendationEngine(repo repository.RecommendationRepository, logger *zap.Logger) RecommendationEngine {
	return &recommendationEngine{
		repo:   repo,
		logger: logger,
	}
}

// GenerateRecommendations generates recommendations based on algorithm type
func (e *recommendationEngine) GenerateRecommendations(ctx context.Context, req *domain.RecommendationRequest) (*domain.RecommendationResponse, error) {
	// Validate request
	if req.UserID == uuid.Nil {
		return nil, fmt.Errorf("user id is required")
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Limit > 50 {
		req.Limit = 50
	}

	// Check cache first
	cachedRecs, err := e.repo.GetRecommendations(ctx, req.UserID, req.Limit)
	if err == nil && len(cachedRecs) > 0 {
		e.logger.Info("Returning cached recommendations",
			zap.String("user_id", req.UserID.String()),
			zap.Int("count", len(cachedRecs)),
		)
		return &domain.RecommendationResponse{
			UserID:          req.UserID,
			Recommendations: cachedRecs,
			Algorithm:       cachedRecs[0].Algorithm,
			GeneratedAt:     cachedRecs[0].GeneratedAt,
			Count:           len(cachedRecs),
		}, nil
	}

	// Generate new recommendations based on algorithm
	var recommendations []*domain.Recommendation
	var algorithm string

	switch req.Algorithm {
	case domain.AlgorithmCollaborative:
		recommendations, err = e.GenerateCollaborativeFiltering(ctx, req.UserID, req.Limit)
		algorithm = domain.AlgorithmCollaborative
	case domain.AlgorithmContentBased:
		recommendations, err = e.GenerateContentBased(ctx, req.UserID, req.Limit)
		algorithm = domain.AlgorithmContentBased
	case domain.AlgorithmTrending:
		recommendations, err = e.GenerateTrending(ctx, req.Limit)
		algorithm = domain.AlgorithmTrending
	default:
		// Use hybrid by default
		recommendations, err = e.GenerateHybrid(ctx, req.UserID, req.Limit)
		algorithm = domain.AlgorithmHybrid
	}

	if err != nil {
		e.logger.Error("Failed to generate recommendations",
			zap.Error(err),
			zap.String("user_id", req.UserID.String()),
			zap.String("algorithm", algorithm),
		)
		return nil, fmt.Errorf("failed to generate recommendations: %w", err)
	}

	// Apply filters if provided
	if req.Filters != nil {
		recommendations = e.applyFilters(ctx, recommendations, req.Filters)
	}

	// Limit results
	if len(recommendations) > req.Limit {
		recommendations = recommendations[:req.Limit]
	}

	// Cache recommendations
	if err := e.repo.SaveRecommendations(ctx, req.UserID, recommendations); err != nil {
		e.logger.Error("Failed to cache recommendations",
			zap.Error(err),
			zap.String("user_id", req.UserID.String()),
		)
	}

	e.logger.Info("Generated recommendations",
		zap.String("user_id", req.UserID.String()),
		zap.String("algorithm", algorithm),
		zap.Int("count", len(recommendations)),
	)

	return &domain.RecommendationResponse{
		UserID:          req.UserID,
		Recommendations: recommendations,
		Algorithm:       algorithm,
		GeneratedAt:     time.Now(),
		Count:           len(recommendations),
	}, nil
}

// GenerateCollaborativeFiltering generates recommendations based on similar users
func (e *recommendationEngine) GenerateCollaborativeFiltering(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.Recommendation, error) {
	// Get user profile
	userProfile, err := e.repo.GetUserProfile(ctx, userID)
	if err != nil {
		// If no profile exists, return trending movies
		e.logger.Info("No user profile found, returning trending",
			zap.String("user_id", userID.String()),
		)
		return e.GenerateTrending(ctx, limit)
	}

	// Get similar users
	similarUsers, err := e.repo.GetSimilarUsers(ctx, userID, 10)
	if err != nil || len(similarUsers) == 0 {
		e.logger.Info("No similar users found",
			zap.String("user_id", userID.String()),
		)
		return e.GenerateContentBased(ctx, userID, limit)
	}

	// Collect movies watched by similar users but not by current user
	movieScores := make(map[string]float64)
	watchedSet := make(map[string]bool)
	for _, movieID := range userProfile.WatchedMovies {
		watchedSet[movieID] = true
	}

	for _, similarUserID := range similarUsers {
		similarProfile, err := e.repo.GetUserProfile(ctx, similarUserID)
		if err != nil {
			continue
		}

		// Calculate similarity weight
		similarity := userProfile.CalculateSimilarity(similarProfile)

		// Add movies from similar user with weighted score
		for _, movieID := range similarProfile.WatchedMovies {
			if !watchedSet[movieID] {
				movieScores[movieID] += similarity
			}
		}

		// Higher weight for favorite movies
		for _, movieID := range similarProfile.FavoriteMovies {
			if !watchedSet[movieID] {
				movieScores[movieID] += similarity * 1.5
			}
		}
	}

	// Convert to recommendations
	recommendations := make([]*domain.Recommendation, 0, len(movieScores))
	for movieID, score := range movieScores {
		// Normalize score to 0-1 range
		normalizedScore := score / float64(len(similarUsers))
		if normalizedScore > 1.0 {
			normalizedScore = 1.0
		}

		rec, err := domain.NewRecommendation(
			userID,
			movieID,
			normalizedScore,
			domain.AlgorithmCollaborative,
			"Users with similar taste enjoyed this",
		)
		if err != nil {
			continue
		}
		recommendations = append(recommendations, rec)
	}

	// Sort by score
	sort.Slice(recommendations, func(i, j int) bool {
		return recommendations[i].Score > recommendations[j].Score
	})

	// Limit results
	if len(recommendations) > limit {
		recommendations = recommendations[:limit]
	}

	return recommendations, nil
}

// GenerateContentBased generates recommendations based on user preferences
func (e *recommendationEngine) GenerateContentBased(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.Recommendation, error) {
	// Get user profile
	userProfile, err := e.repo.GetUserProfile(ctx, userID)
	if err != nil {
		e.logger.Info("No user profile found",
			zap.String("user_id", userID.String()),
		)
		return e.GenerateTrending(ctx, limit)
	}

	// Get top genres
	topGenres := userProfile.GetTopGenres(3)
	if len(topGenres) == 0 {
		return e.GenerateTrending(ctx, limit)
	}

	// Collect movies from preferred genres
	movieScores := make(map[string]float64)
	watchedSet := make(map[string]bool)
	for _, movieID := range userProfile.WatchedMovies {
		watchedSet[movieID] = true
	}

	for _, genre := range topGenres {
		movies, err := e.repo.GetMoviesByGenre(ctx, genre, 20)
		if err != nil {
			continue
		}

		genreWeight := userProfile.GenrePreferences[genre]

		for _, movie := range movies {
			if watchedSet[movie.MovieID] {
				continue
			}

			// Calculate score based on genre match and movie rating
			score := genreWeight * 0.7
			score += (movie.Rating / 10.0) * 0.3

			// Boost score if actors match preferences
			for _, actor := range movie.Actors {
				if actorWeight, exists := userProfile.ActorPreferences[actor]; exists {
					score += actorWeight * 0.2
				}
			}

			if score > movieScores[movie.MovieID] {
				movieScores[movie.MovieID] = score
			}
		}
	}

	// Convert to recommendations
	recommendations := make([]*domain.Recommendation, 0, len(movieScores))
	for movieID, score := range movieScores {
		// Normalize score
		if score > 1.0 {
			score = 1.0
		}

		rec, err := domain.NewRecommendation(
			userID,
			movieID,
			score,
			domain.AlgorithmContentBased,
			"Based on your favorite genres",
		)
		if err != nil {
			continue
		}
		recommendations = append(recommendations, rec)
	}

	// Sort by score
	sort.Slice(recommendations, func(i, j int) bool {
		return recommendations[i].Score > recommendations[j].Score
	})

	// Limit results
	if len(recommendations) > limit {
		recommendations = recommendations[:limit]
	}

	return recommendations, nil
}

// GenerateHybrid generates recommendations using hybrid approach
func (e *recommendationEngine) GenerateHybrid(ctx context.Context, userID uuid.UUID, limit int) ([]*domain.Recommendation, error) {
	// Get recommendations from both algorithms
	collaborative, err1 := e.GenerateCollaborativeFiltering(ctx, userID, limit*2)
	contentBased, err2 := e.GenerateContentBased(ctx, userID, limit*2)

	// If both fail, return trending
	if err1 != nil && err2 != nil {
		return e.GenerateTrending(ctx, limit)
	}

	// Combine recommendations with weighted scores
	movieScores := make(map[string]*domain.Recommendation)

	// Add collaborative filtering results (weight: 0.6)
	if err1 == nil {
		for _, rec := range collaborative {
			rec.Score = rec.Score * 0.6
			rec.Algorithm = domain.AlgorithmHybrid
			rec.Reason = "Recommended by similar users and your preferences"
			movieScores[rec.MovieID] = rec
		}
	}

	// Add content-based results (weight: 0.4)
	if err2 == nil {
		for _, rec := range contentBased {
			if existing, exists := movieScores[rec.MovieID]; exists {
				// Combine scores
				existing.Score += rec.Score * 0.4
			} else {
				rec.Score = rec.Score * 0.4
				rec.Algorithm = domain.AlgorithmHybrid
				rec.Reason = "Matches your taste"
				movieScores[rec.MovieID] = rec
			}
		}
	}

	// Convert to slice
	recommendations := make([]*domain.Recommendation, 0, len(movieScores))
	for _, rec := range movieScores {
		// Normalize score
		if rec.Score > 1.0 {
			rec.Score = 1.0
		}
		recommendations = append(recommendations, rec)
	}

	// Sort by score
	sort.Slice(recommendations, func(i, j int) bool {
		return recommendations[i].Score > recommendations[j].Score
	})

	// Limit results
	if len(recommendations) > limit {
		recommendations = recommendations[:limit]
	}

	return recommendations, nil
}

// GenerateTrending generates trending movie recommendations
func (e *recommendationEngine) GenerateTrending(ctx context.Context, limit int) ([]*domain.Recommendation, error) {
	// Get trending movies from repository
	trendingMovies, err := e.repo.GetTrendingMovies(ctx, "week", limit)
	if err != nil {
		e.logger.Error("Failed to get trending movies", zap.Error(err))
		return []*domain.Recommendation{}, nil
	}

	// Convert to recommendations
	recommendations := make([]*domain.Recommendation, 0, len(trendingMovies))
	for _, movie := range trendingMovies {
		rec, err := domain.NewRecommendation(
			uuid.Nil, // No specific user
			movie.MovieID,
			movie.TrendScore,
			domain.AlgorithmTrending,
			fmt.Sprintf("Trending now with %d views", movie.ViewCount),
		)
		if err != nil {
			continue
		}
		recommendations = append(recommendations, rec)
	}

	return recommendations, nil
}

// GetSimilarMovies returns movies similar to the given movie
func (e *recommendationEngine) GetSimilarMovies(ctx context.Context, req *domain.SimilarMoviesRequest) ([]*domain.MovieMetadata, error) {
	if req.MovieID == "" {
		return nil, fmt.Errorf("movie id is required")
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}

	// Get movie metadata
	movie, err := e.repo.GetMovieMetadata(ctx, req.MovieID)
	if err != nil {
		return nil, fmt.Errorf("movie not found")
	}

	// Get similar movies from repository
	similarMovies, err := e.repo.GetSimilarMovies(ctx, req.MovieID, req.Limit)
	if err != nil {
		e.logger.Error("Failed to get similar movies", zap.Error(err))

		// Fallback: get movies from same genres
		if len(movie.Genres) > 0 {
			similarMovies, _ = e.repo.GetMoviesByGenre(ctx, movie.Genres[0], req.Limit)
		}
	}

	return similarMovies, nil
}

// GetTrendingMovies returns trending movies
func (e *recommendationEngine) GetTrendingMovies(ctx context.Context, req *domain.TrendingRequest) ([]*domain.TrendingMovie, error) {
	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.TimeWindow == "" {
		req.TimeWindow = "week"
	}

	trendingMovies, err := e.repo.GetTrendingMovies(ctx, req.TimeWindow, req.Limit)
	if err != nil {
		e.logger.Error("Failed to get trending movies", zap.Error(err))
		return []*domain.TrendingMovie{}, nil
	}

	// Filter by genres if specified
	if len(req.Genres) > 0 {
		filtered := make([]*domain.TrendingMovie, 0)
		for _, movie := range trendingMovies {
			for _, genre := range req.Genres {
				if contains(movie.Genres, genre) {
					filtered = append(filtered, movie)
					break
				}
			}
		}
		trendingMovies = filtered
	}

	return trendingMovies, nil
}

// UpdateUserProfile updates user profile based on recent interactions
func (e *recommendationEngine) UpdateUserProfile(ctx context.Context, userID uuid.UUID) error {
	// Get existing profile or create new one
	profile, err := e.repo.GetUserProfile(ctx, userID)
	if err != nil {
		profile = domain.NewUserProfile(userID)
	}

	// Get recent interactions
	interactions, err := e.repo.GetUserInteractions(ctx, userID, 100)
	if err != nil {
		e.logger.Error("Failed to get user interactions", zap.Error(err))
		return err
	}

	// Update profile based on interactions
	for _, interaction := range interactions {
		// Get movie metadata
		movie, err := e.repo.GetMovieMetadata(ctx, interaction.MovieID)
		if err != nil {
			continue
		}

		// Update based on interaction type
		switch interaction.Type {
		case domain.InteractionView:
			profile.AddWatchedMovie(interaction.MovieID)
			// Update genre preferences
			for _, genre := range movie.Genres {
				currentWeight := profile.GenrePreferences[genre]
				profile.UpdateGenrePreference(genre, currentWeight+0.1)
			}

		case domain.InteractionFavorite:
			profile.AddFavoriteMovie(interaction.MovieID)
			// Stronger weight for favorites
			for _, genre := range movie.Genres {
				currentWeight := profile.GenrePreferences[genre]
				profile.UpdateGenrePreference(genre, currentWeight+0.3)
			}
			// Update actor preferences
			for _, actor := range movie.Actors {
				currentWeight := profile.ActorPreferences[actor]
				profile.UpdateActorPreference(actor, currentWeight+0.2)
			}

		case domain.InteractionComplete:
			// User watched to completion - strong signal
			for _, genre := range movie.Genres {
				currentWeight := profile.GenrePreferences[genre]
				profile.UpdateGenrePreference(genre, currentWeight+0.2)
			}
		}
	}

	// Save updated profile
	if err := e.repo.SaveUserProfile(ctx, profile); err != nil {
		e.logger.Error("Failed to save user profile", zap.Error(err))
		return err
	}

	e.logger.Info("Updated user profile",
		zap.String("user_id", userID.String()),
		zap.Int("interactions_processed", len(interactions)),
	)

	return nil
}

// ProcessInteraction processes a user interaction
func (e *recommendationEngine) ProcessInteraction(ctx context.Context, interaction *domain.UserInteraction) error {
	// Save interaction
	if err := e.repo.SaveInteraction(ctx, interaction); err != nil {
		e.logger.Error("Failed to save interaction", zap.Error(err))
		return err
	}

	// Update user profile asynchronously
	go func() {
		if err := e.UpdateUserProfile(context.Background(), interaction.UserID); err != nil {
			e.logger.Error("Failed to update user profile after interaction",
				zap.Error(err),
				zap.String("user_id", interaction.UserID.String()),
			)
		}
	}()

	return nil
}

// Helper functions

func (e *recommendationEngine) applyFilters(ctx context.Context, recommendations []*domain.Recommendation, filters *domain.Filters) []*domain.Recommendation {
	if filters == nil {
		return recommendations
	}

	filtered := make([]*domain.Recommendation, 0)

	// Create exclude set
	excludeSet := make(map[string]bool)
	for _, movieID := range filters.ExcludeMovies {
		excludeSet[movieID] = true
	}

	for _, rec := range recommendations {
		// Check if excluded
		if excludeSet[rec.MovieID] {
			continue
		}

		// Get movie metadata for filtering
		movie, err := e.repo.GetMovieMetadata(ctx, rec.MovieID)
		if err != nil {
			// If metadata not available, include by default
			filtered = append(filtered, rec)
			continue
		}

		// Apply genre filter
		if len(filters.Genres) > 0 {
			hasGenre := false
			for _, genre := range filters.Genres {
				if contains(movie.Genres, genre) {
					hasGenre = true
					break
				}
			}
			if !hasGenre {
				continue
			}
		}

		// Apply rating filter
		if filters.MinRating > 0 && movie.Rating < filters.MinRating {
			continue
		}
		if filters.MaxRating > 0 && movie.Rating > filters.MaxRating {
			continue
		}

		// Apply year filter
		if filters.YearFrom > 0 && movie.Year < filters.YearFrom {
			continue
		}
		if filters.YearTo > 0 && movie.Year > filters.YearTo {
			continue
		}

		filtered = append(filtered, rec)
	}

	return filtered
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
