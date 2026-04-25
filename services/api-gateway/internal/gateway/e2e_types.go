package gateway

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// E2ETestConfig represents E2E test configuration
type E2ETestConfig struct {
	BaseURL       string        `json:"base_url"`
	Timeout       time.Duration `json:"timeout"`
	RetryAttempts int           `json:"retry_attempts"`
	RetryDelay    time.Duration `json:"retry_delay"`
	TestUsers     []*TestUser   `json:"test_users,omitempty"`
	TestMovies    []*TestMovie  `json:"test_movies,omitempty"`
	ParallelTests int           `json:"parallel_tests"`
	ReportFormat  string        `json:"report_format"`
	OutputDir     string        `json:"output_dir"`
}

// E2ETestMetrics represents E2E test metrics
type E2ETestMetrics struct {
	TotalRuns       int64         `json:"total_runs"`
	SuccessfulRuns  int64         `json:"successful_runs"`
	FailedRuns      int64         `json:"failed_runs"`
	LastRun         time.Time     `json:"last_run"`
	TotalDuration   time.Duration `json:"total_duration"`
	AverageDuration time.Duration `json:"average_duration"`
}

// TestResult represents a single test result
type TestResult struct {
	Name      string        `json:"name"`
	StartTime time.Time     `json:"start_time"`
	EndTime   time.Time     `json:"end_time"`
	Duration  time.Duration `json:"duration"`
	Passed    bool          `json:"passed"`
	Skipped   bool          `json:"skipped"`
	Steps     []*TestStep   `json:"steps"`
	Error     string        `json:"error,omitempty"`
}

// TestStep represents a test step
type TestStep struct {
	Name       string        `json:"name"`
	StartTime  time.Time     `json:"start_time"`
	EndTime    time.Time     `json:"end_time"`
	Duration   time.Duration `json:"duration"`
	Passed     bool          `json:"passed"`
	Skipped    bool          `json:"skipped"`
	StatusCode int           `json:"status_code,omitempty"`
	Error      string        `json:"error,omitempty"`
}

// TestSuiteResult represents test suite results
type TestSuiteResult struct {
	StartTime time.Time     `json:"start_time"`
	EndTime   time.Time     `json:"end_time"`
	Duration  time.Duration `json:"duration"`
	Results   []*TestResult `json:"results"`
	Total     int           `json:"total"`
	Passed    int           `json:"passed"`
	Failed    int           `json:"failed"`
	Skipped   int           `json:"skipped"`
}

// TestUser represents a test user
type TestUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Token    string `json:"token,omitempty"`
}

// TestMovie represents a test movie
type TestMovie struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Genre       string    `json:"genre"`
	ReleaseDate time.Time `json:"release_date"`
	Duration    int       `json:"duration"`
	Rating      float64   `json:"rating"`
}

// UserData represents user registration data
type UserData struct {
	Username string      `json:"username"`
	Email    string      `json:"email"`
	Password string      `json:"password"`
	Profile  UserProfile `json:"profile"`
}

// UserProfile represents user profile information
type UserProfile struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Age       int    `json:"age"`
	Bio       string `json:"bio,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
}

// RegisterResult represents user registration result
type RegisterResult struct {
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	Token     string    `json:"token,omitempty"`
}

// LoginData represents user login data
type LoginData struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResult represents user login result
type LoginResult struct {
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// BrowseRequest represents movie browsing request
type BrowseRequest struct {
	Page     int    `json:"page"`
	Limit    int    `json:"limit"`
	Genre    string `json:"genre,omitempty"`
	SortBy   string `json:"sort_by,omitempty"`
	SortDesc bool   `json:"sort_desc,omitempty"`
}

// BrowseResult represents movie browsing result
type BrowseResult struct {
	Movies  []MovieSummary `json:"movies"`
	Page    int            `json:"page"`
	Limit   int            `json:"limit"`
	Total   int64          `json:"total"`
	HasMore bool           `json:"has_more"`
	Filters []Filter       `json:"filters,omitempty"`
}

// MovieSummary represents movie summary information
type MovieSummary struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Year        int       `json:"year"`
	Genres      []string  `json:"genres"`
	Rating      float64   `json:"rating"`
	PosterURL   string    `json:"poster_url,omitempty"`
	ReleaseDate time.Time `json:"release_date"`
}

// SearchRequest represents movie search request
type SearchRequest struct {
	Query string `json:"query"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}

// SearchResult represents movie search result
type SearchResult struct {
	Movies      []MovieSummary `json:"movies"`
	Page        int            `json:"page"`
	Limit       int            `json:"limit"`
	Total       int64          `json:"total"`
	Query       string         `json:"query"`
	Suggestions []string       `json:"suggestions,omitempty"`
}

// MovieDetails represents detailed movie information
type MovieDetails struct {
	ID            string         `json:"id"`
	Title         string         `json:"title"`
	Description   string         `json:"description"`
	Year          int            `json:"year"`
	Genres        []string       `json:"genres"`
	Director      string         `json:"director"`
	Actors        []string       `json:"actors"`
	Rating        float64        `json:"rating"`
	PosterURL     string         `json:"poster_url"`
	TrailerURL    string         `json:"trailer_url,omitempty"`
	ReleaseDate   time.Time      `json:"release_date"`
	Runtime       int            `json:"runtime"` // in minutes
	Reviews       []Review       `json:"reviews,omitempty"`
	SimilarMovies []MovieSummary `json:"similar_movies,omitempty"`
}

// ReviewRequest represents review request
type ReviewRequest struct {
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
	Sort  string `json:"sort,omitempty"` // newest, oldest, rating
}

// ReviewResult represents review result
type ReviewResult struct {
	Reviews []Review `json:"reviews"`
	Page    int      `json:"page"`
	Limit   int      `json:"limit"`
	Total   int64    `json:"total"`
	Average float64  `json:"average_rating"`
}

// Review represents a movie review
type Review struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Rating    int       `json:"rating"` // 1-5
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Helpful   int       `json:"helpful"`
}

// ReviewData represents review data for adding a review
type ReviewData struct {
	MovieID string `json:"movie_id"`
	Rating  int    `json:"rating"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// AddReviewResult represents add review result
type AddReviewResult struct {
	ReviewID string    `json:"review_id"`
	Created  time.Time `json:"created_at"`
}

// RecommendationRequest represents recommendation request
type RecommendationRequest struct {
	Type      string   `json:"type"` // personalized, trending, similar
	Limit     int      `json:"limit"`
	Genres    []string `json:"genres,omitempty"`
	MinRating float64  `json:"min_rating,omitempty"`
	MovieID   string   `json:"movie_id,omitempty"` // for similar movies
}

// RecommendationResult represents recommendation result
type RecommendationResult struct {
	Movies      []MovieSummary `json:"movies"`
	Type        string         `json:"type"`
	GeneratedAt time.Time      `json:"generated_at"`
	Reason      string         `json:"reason,omitempty"`
}

// UserPreferences represents user preferences
type UserPreferences struct {
	FavoriteGenres   []string `json:"favorite_genres"`
	DislikedGenres   []string `json:"disliked_genres"`
	PreferredDecades []string `json:"preferred_decades"`
	MinRating        float64  `json:"min_rating"`
	MaxRating        float64  `json:"max_rating"`
	Language         string   `json:"language,omitempty"`
}

// WatchlistRequest represents watchlist request
type WatchlistRequest struct {
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
	Sort  string `json:"sort,omitempty"` // added, title, rating
}

// WatchlistResult represents watchlist result
type WatchlistResult struct {
	Movies []MovieSummary `json:"movies"`
	Page   int            `json:"page"`
	Limit  int            `json:"limit"`
	Total  int64          `json:"total"`
}

// FavoritesRequest represents favorites request
type FavoritesRequest struct {
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
	Sort  string `json:"sort,omitempty"` // added, title, rating
}

// FavoritesResult represents favorites result
type FavoritesResult struct {
	Movies []MovieSummary `json:"movies"`
	Page   int            `json:"page"`
	Limit  int            `json:"limit"`
	Total  int64          `json:"total"`
}

// UserSettings represents user settings
type UserSettings struct {
	Language           string `json:"language"`
	Timezone           string `json:"timezone"`
	EmailNotifications bool   `json:"email_notifications"`
	PushNotifications  bool   `json:"push_notifications"`
	PrivacyProfile     bool   `json:"privacy_profile"`
	PrivacyWatchlist   bool   `json:"privacy_watchlist"`
	Theme              string `json:"theme"` // light, dark, auto
}

// ShareData represents movie sharing data
type ShareData struct {
	MovieID   string   `json:"movie_id"`
	Message   string   `json:"message"`
	Platforms []string `json:"platforms"` // twitter, facebook, whatsapp, email
}

// ShareResult represents share result
type ShareResult struct {
	ShareURL string    `json:"share_url"`
	SharedAt time.Time `json:"shared_at"`
}

// ActivityRequest represents user activity request
type ActivityRequest struct {
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
	Type  string `json:"type,omitempty"` // all, reviews, ratings, watchlist, favorites
}

// ActivityResult represents user activity result
type ActivityResult struct {
	Activities []Activity `json:"activities"`
	Page       int        `json:"page"`
	Limit      int        `json:"limit"`
	Total      int64      `json:"total"`
}

// Activity represents user activity
type Activity struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"` // review, rating, watchlist_add, favorite_add
	MovieID    string    `json:"movie_id,omitempty"`
	MovieTitle string    `json:"movie_title,omitempty"`
	Data       string    `json:"data,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// LoadTestConfig represents load test configuration
type LoadTestConfig struct {
	ConcurrentUsers int               `json:"concurrent_users"`
	RequestsPerUser int               `json:"requests_per_user"`
	TestDuration    time.Duration     `json:"test_duration"`
	RampUpTime      time.Duration     `json:"ramp_up_time"`
	TargetURL       string            `json:"target_url"`
	RequestType     string            `json:"request_type"` // GET, POST, PUT, DELETE
	Headers         map[string]string `json:"headers,omitempty"`
	Body            string            `json:"body,omitempty"`
}

// LoadTestResult represents load test result
type LoadTestResult struct {
	TotalRequests       int64         `json:"total_requests"`
	SuccessfulRequests  int64         `json:"successful_requests"`
	FailedRequests      int64         `json:"failed_requests"`
	AverageResponseTime time.Duration `json:"average_response_time"`
	MinResponseTime     time.Duration `json:"min_response_time"`
	MaxResponseTime     time.Duration `json:"max_response_time"`
	RequestsPerSecond   float64       `json:"requests_per_second"`
	ErrorRate           float64       `json:"error_rate"`
	TestDuration        time.Duration `json:"test_duration"`
	Errors              []ErrorInfo   `json:"errors,omitempty"`
}

// ErrorInfo represents error information
type ErrorInfo struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Count   int64  `json:"count"`
}

// Filter represents filter option
type Filter struct {
	Name   string   `json:"name"`
	Values []string `json:"values"`
}

// E2ETester represents the E2E testing interface
type E2ETester interface {
	RegisterUser(ctx context.Context, userData *UserData) (*RegisterResult, error)
	LoginUser(ctx context.Context, loginData *LoginData) (*LoginResult, error)
	BrowseMovies(ctx context.Context, request *BrowseRequest) (*BrowseResult, error)
	SearchMovies(ctx context.Context, request *SearchRequest) (*SearchResult, error)
	GetMovieDetails(ctx context.Context, movieID string) (*MovieDetails, error)
	GetMovieReviews(ctx context.Context, movieID string, request *ReviewRequest) (*ReviewResult, error)
	AddMovieReview(ctx context.Context, reviewData *ReviewData) (*AddReviewResult, error)
	GetRecommendations(ctx context.Context, userID string, request *RecommendationRequest) (*RecommendationResult, error)
	UpdateUserPreferences(ctx context.Context, userID string, preferences *UserPreferences) error
	AddToWatchlist(ctx context.Context, userID, movieID string) error
	GetWatchlist(ctx context.Context, userID string, request *WatchlistRequest) (*WatchlistResult, error)
	AddToFavorites(ctx context.Context, userID, movieID string) error
	GetFavorites(ctx context.Context, userID string, request *FavoritesRequest) (*FavoritesResult, error)
	GetUserProfile(ctx context.Context, userID string) (*UserProfile, error)
	UpdateUserProfile(ctx context.Context, userID string, profile *UserProfile) error
	GetUserSettings(ctx context.Context, userID string) (*UserSettings, error)
	FollowUser(ctx context.Context, userID, targetUserID string) error
	ShareMovie(ctx context.Context, userID string, shareData *ShareData) (*ShareResult, error)
	GetUserActivity(ctx context.Context, userID string, request *ActivityRequest) (*ActivityResult, error)
	RunLoadTest(ctx context.Context, config *LoadTestConfig) (*LoadTestResult, error)
}

// E2ETestManager represents the main E2E test manager
type E2ETestManager struct {
	tester  E2ETester
	config  *E2EConfig
	metrics *E2EMetrics
}

// E2EConfig represents E2E test configuration
type E2EConfig struct {
	BaseURL        string            `json:"base_url"`
	Timeout        time.Duration     `json:"timeout"`
	RetryAttempts  int               `json:"retry_attempts"`
	RetryDelay     time.Duration     `json:"retry_delay"`
	DefaultHeaders map[string]string `json:"default_headers"`
	TestUsers      []TestUser        `json:"test_users"`
	LoadTestConfig *LoadTestConfig   `json:"load_test_config,omitempty"`
}

// E2EMetrics represents E2E test metrics
type E2EMetrics struct {
	TotalTests      int64         `json:"total_tests"`
	PassedTests     int64         `json:"passed_tests"`
	FailedTests     int64         `json:"failed_tests"`
	SkippedTests    int64         `json:"skipped_tests"`
	TotalDuration   time.Duration `json:"total_duration"`
	AverageDuration time.Duration `json:"average_duration"`
	LastTestRun     time.Time     `json:"last_test_run"`
	LastError       string        `json:"last_error,omitempty"`
	LastErrorTime   time.Time     `json:"last_error_time,omitempty"`
}

// NewE2ETestManager creates a new E2E test manager
func NewE2ETestManager(tester E2ETester, config *E2EConfig) *E2ETestManager {
	return &E2ETestManager{
		tester: tester,
		config: config,
		metrics: &E2EMetrics{
			LastTestRun: time.Now(),
		},
	}
}

// RunUserJourneyTest runs complete user journey test
func (m *E2ETestManager) RunUserJourneyTest(ctx context.Context) error {
	if m.tester == nil {
		return errors.New("E2E tester not initialized")
	}

	start := time.Now()
	defer func() {
		m.metrics.TotalDuration += time.Since(start)
		m.metrics.TotalTests++
	}()

	// Тест user registration
	userData := &UserData{
		Username: fmt.Sprintf("testuser_%d", time.Now().Unix()),
		Email:    fmt.Sprintf("test%d@example.com", time.Now().Unix()),
		Password: "testpassword123",
		Profile: UserProfile{
			FirstName: "Test",
			LastName:  "User",
			Age:       25,
		},
	}

	registerResult, err := m.tester.RegisterUser(ctx, userData)
	if err != nil {
		m.metrics.FailedTests++
		m.metrics.LastError = err.Error()
		m.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("user registration failed: %w", err)
	}

	// Тест user login
	loginData := &LoginData{
		Username: userData.Username,
		Password: userData.Password,
	}

	loginResult, err := m.tester.LoginUser(ctx, loginData)
	if err != nil {
		m.metrics.FailedTests++
		m.metrics.LastError = err.Error()
		m.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("user login failed: %w", err)
	}

	// Тест movie browsing
	browseRequest := &BrowseRequest{
		Page:     1,
		Limit:    20,
		Genre:    "action",
		SortBy:   "popularity",
		SortDesc: true,
	}

	_, err = m.tester.BrowseMovies(ctx, browseRequest)
	if err != nil {
		m.metrics.FailedTests++
		m.metrics.LastError = err.Error()
		m.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("movie browsing failed: %w", err)
	}

	// Тест movie search
	searchRequest := &SearchRequest{
		Query: "action",
		Page:  1,
		Limit: 10,
	}

	_, err = m.tester.SearchMovies(ctx, searchRequest)
	if err != nil {
		m.metrics.FailedTests++
		m.metrics.LastError = err.Error()
		m.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("movie search failed: %w", err)
	}

	// If we have a registered user and movie from browse/search, test more features
	if registerResult != nil && loginResult != nil {
		// Тест recommendations
		recRequest := &RecommendationRequest{
			Type:  "personalized",
			Limit: 5,
		}

		_, err = m.tester.GetRecommendations(ctx, registerResult.UserID, recRequest)
		if err != nil {
			m.metrics.FailedTests++
			m.metrics.LastError = err.Error()
			m.metrics.LastErrorTime = time.Now()
			return fmt.Errorf("getting recommendations failed: %w", err)
		}

		// Тест user profile
		_, err = m.tester.GetUserProfile(ctx, registerResult.UserID)
		if err != nil {
			m.metrics.FailedTests++
			m.metrics.LastError = err.Error()
			m.metrics.LastErrorTime = time.Now()
			return fmt.Errorf("getting user profile failed: %w", err)
		}
	}

	m.metrics.PassedTests++
	m.metrics.LastTestRun = time.Now()
	return nil
}

// RunLoadTest runs load test
func (m *E2ETestManager) RunLoadTest(ctx context.Context, config *LoadTestConfig) (*LoadTestResult, error) {
	if m.tester == nil {
		return nil, errors.New("E2E tester not initialized")
	}

	return m.tester.RunLoadTest(ctx, config)
}

// GetMetrics returns E2E test metrics
func (m *E2ETestManager) GetMetrics() *E2EMetrics {
	if m.metrics.TotalTests > 0 {
		m.metrics.AverageDuration = m.metrics.TotalDuration / time.Duration(m.metrics.TotalTests)
	}
	return m.metrics
}
