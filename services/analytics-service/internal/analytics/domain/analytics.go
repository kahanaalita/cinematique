package domain

import (
	"fmt"
	"math/rand"
	"time"
)

// EventType represents different types of analytics events
type EventType string

const (
	EventTypeMovieView           EventType = "movie_view"
	EventTypeMovieSearch         EventType = "movie_search"
	EventTypeUserLogin           EventType = "user_login"
	EventTypeUserLogout          EventType = "user_logout"
	EventTypePageView            EventType = "page_view"
	EventTypeRecommendationClick EventType = "recommendation_click"
	EventTypeRatingGiven         EventType = "rating_given"
	EventTypeFavoriteAdd         EventType = "favorite_add"
	EventTypeFavoriteRemove      EventType = "favorite_remove"
)

// AnalyticsEvent represents an analytics event
type AnalyticsEvent struct {
	EventID    string                 `json:"event_id"`
	EventType  EventType              `json:"event_type"`
	UserID     string                 `json:"user_id,omitempty"`
	SessionID  string                 `json:"session_id"`
	Timestamp  time.Time              `json:"timestamp"`
	IPAddress  string                 `json:"ip_address"`
	UserAgent  string                 `json:"user_agent"`
	Properties map[string]interface{} `json:"properties"`
	Metadata   map[string]string      `json:"metadata"`
}

// MovieViewEvent represents a movie view event
type MovieViewEvent struct {
	EventID    string    `json:"event_id"`
	UserID     string    `json:"user_id,omitempty"`
	MovieID    string    `json:"movie_id"`
	Timestamp  time.Time `json:"timestamp"`
	Duration   int       `json:"duration"`  // View duration in seconds
	Completed  bool      `json:"completed"` // Whether the movie was completed
	Quality    string    `json:"quality"`   // Video quality
	DeviceType string    `json:"device_type"`
	IPAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
}

// MovieSearchEvent represents a movie search event
type MovieSearchEvent struct {
	EventID   string                 `json:"event_id"`
	UserID    string                 `json:"user_id,omitempty"`
	Query     string                 `json:"query"`
	Filters   map[string]interface{} `json:"filters,omitempty"`
	Results   int                    `json:"results"`           // Number of search results
	Clicked   string                 `json:"clicked,omitempty"` // ID of clicked result
	Timestamp time.Time              `json:"timestamp"`
	IPAddress string                 `json:"ip_address"`
	UserAgent string                 `json:"user_agent"`
}

// UserSessionEvent represents user session events
type UserSessionEvent struct {
	EventID   string    `json:"event_id"`
	UserID    string    `json:"user_id"`
	SessionID string    `json:"session_id"`
	EventType EventType `json:"event_type"` // login, logout, page_view
	Timestamp time.Time `json:"timestamp"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	Referrer  string    `json:"referrer,omitempty"`
	Page      string    `json:"page,omitempty"`
	Duration  int       `json:"duration,omitempty"` // Session duration in seconds
}

// RecommendationEvent represents recommendation interaction events
type RecommendationEvent struct {
	EventID          string    `json:"event_id"`
	UserID           string    `json:"user_id,omitempty"`
	RecommendationID string    `json:"recommendation_id"`
	ContentType      string    `json:"content_type"` // movie, actor
	ContentID        string    `json:"content_id"`
	EventType        EventType `json:"event_type"` // click, view, dismiss
	Timestamp        time.Time `json:"timestamp"`
	IPAddress        string    `json:"ip_address"`
	UserAgent        string    `json:"user_agent"`
	Algorithm        string    `json:"algorithm,omitempty"` // Recommendation algorithm used
}

// RatingEvent represents rating events
type RatingEvent struct {
	EventID        string    `json:"event_id"`
	UserID         string    `json:"user_id,omitempty"`
	MovieID        string    `json:"movie_id"`
	Rating         float64   `json:"rating"`
	PreviousRating *float64  `json:"previous_rating,omitempty"`
	Timestamp      time.Time `json:"timestamp"`
	IPAddress      string    `json:"ip_address"`
	UserAgent      string    `json:"user_agent"`
}

// FavoriteEvent represents favorite events
type FavoriteEvent struct {
	EventID   string    `json:"event_id"`
	UserID    string    `json:"user_id,omitempty"`
	MovieID   string    `json:"movie_id"`
	EventType EventType `json:"event_type"` // add, remove
	Timestamp time.Time `json:"timestamp"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
}

// MovieStats represents movie statistics
type MovieStats struct {
	MovieID         string    `json:"movie_id"`
	Title           string    `json:"title"`
	TotalViews      int64     `json:"total_views"`
	UniqueViews     int64     `json:"unique_views"`
	AverageViewTime float64   `json:"average_view_time"`
	CompletionRate  float64   `json:"completion_rate"`
	TotalRatings    int64     `json:"total_ratings"`
	AverageRating   float64   `json:"average_rating"`
	TotalFavorites  int64     `json:"total_favorites"`
	LastViewed      time.Time `json:"last_viewed"`
	DailyViews      []int64   `json:"daily_views"`   // Last 30 days
	WeeklyViews     []int64   `json:"weekly_views"`  // Last 12 weeks
	MonthlyViews    []int64   `json:"monthly_views"` // Last 12 months
}

// UserStats represents user statistics
type UserStats struct {
	UserID             string           `json:"user_id"`
	Username           string           `json:"username"`
	TotalSessions      int64            `json:"total_sessions"`
	TotalViewTime      int64            `json:"total_view_time"` // Total time in seconds
	MoviesWatched      int64            `json:"movies_watched"`
	AverageSessionTime float64          `json:"average_session_time"`
	LastActivity       time.Time        `json:"last_activity"`
	PreferredGenres    []string         `json:"preferred_genres"`
	WatchTimeByGenre   map[string]int64 `json:"watch_time_by_genre"`
	RatingsGiven       int64            `json:"ratings_given"`
	FavoritesCount     int64            `json:"favorites_count"`
	RegistrationDate   time.Time        `json:"registration_date"`
}

// TrendingMovie represents a trending movie
type TrendingMovie struct {
	MovieID     string    `json:"movie_id"`
	Title       string    `json:"title"`
	Score       float64   `json:"score"` // Trending score
	Views24h    int64     `json:"views_24h"`
	Views7d     int64     `json:"views_7d"`
	GrowthRate  float64   `json:"growth_rate"` // Percentage growth
	LastUpdated time.Time `json:"last_updated"`
}

// PopularGenre represents a popular genre
type PopularGenre struct {
	Genre         string    `json:"genre"`
	TotalViews    int64     `json:"total_views"`
	UniqueUsers   int64     `json:"unique_users"`
	AverageRating float64   `json:"average_rating"`
	LastUpdated   time.Time `json:"last_updated"`
}

// AnalyticsQuery represents a query for analytics data
type AnalyticsQuery struct {
	Metric     string                 `json:"metric"`      // views, ratings, favorites, etc.
	EntityType string                 `json:"entity_type"` // movie, user, genre, etc.
	EntityID   string                 `json:"entity_id,omitempty"`
	StartDate  time.Time              `json:"start_date"`
	EndDate    time.Time              `json:"end_date"`
	Filters    map[string]interface{} `json:"filters,omitempty"`
	GroupBy    []string               `json:"group_by,omitempty"`
	OrderBy    string                 `json:"order_by,omitempty"`
	Limit      int                    `json:"limit,omitempty"`
	Offset     int                    `json:"offset,omitempty"`
}

// AnalyticsResult represents the result of an analytics query
type AnalyticsResult struct {
	Query     AnalyticsQuery `json:"query"`
	Data      []interface{}  `json:"data"`
	Total     int64          `json:"total"`
	HasMore   bool           `json:"has_more"`
	QueryTime time.Duration  `json:"query_time"`
	Cached    bool           `json:"cached"`
}

// ReportRequest represents a request for generating reports
type ReportRequest struct {
	ReportType string                 `json:"report_type"` // daily, weekly, monthly, custom
	StartDate  time.Time              `json:"start_date"`
	EndDate    time.Time              `json:"end_date"`
	Metrics    []string               `json:"metrics"`
	Filters    map[string]interface{} `json:"filters,omitempty"`
	Format     string                 `json:"format"` // json, csv, pdf
	Email      string                 `json:"email,omitempty"`
}

// Report represents a generated report
type Report struct {
	ReportID    string    `json:"report_id"`
	ReportType  string    `json:"report_type"`
	GeneratedAt time.Time `json:"generated_at"`
	GeneratedBy string    `json:"generated_by"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Metrics     []string  `json:"metrics"`
	Data        []byte    `json:"data"` // Serialized report data
	Format      string    `json:"format"`
	FileSize    int64     `json:"file_size"`
	Status      string    `json:"status"` // generating, completed, failed
	ExpiresAt   time.Time `json:"expires_at"`
}

// TimeRange represents a time range for analytics queries
type TimeRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Common time ranges
var (
	TimeRangeLast24h = TimeRange{
		Start: time.Now().Add(-24 * time.Hour),
		End:   time.Now(),
	}
	TimeRangeLast7d = TimeRange{
		Start: time.Now().Add(-7 * 24 * time.Hour),
		End:   time.Now(),
	}
	TimeRangeLast30d = TimeRange{
		Start: time.Now().Add(-30 * 24 * time.Hour),
		End:   time.Now(),
	}
	TimeRangeLast90d = TimeRange{
		Start: time.Now().Add(-90 * 24 * time.Hour),
		End:   time.Now(),
	}
)

// NewAnalyticsEvent creates a new analytics event
func NewAnalyticsEvent(eventType EventType, userID, sessionID, ipAddress, userAgent string) *AnalyticsEvent {
	return &AnalyticsEvent{
		EventID:    generateEventID(),
		EventType:  eventType,
		UserID:     userID,
		SessionID:  sessionID,
		Timestamp:  time.Now(),
		IPAddress:  ipAddress,
		UserAgent:  userAgent,
		Properties: make(map[string]interface{}),
		Metadata:   make(map[string]string),
	}
}

// NewMovieViewEvent creates a new movie view event
func NewMovieViewEvent(userID, movieID, ipAddress, userAgent, quality, deviceType string, duration int, completed bool) *MovieViewEvent {
	return &MovieViewEvent{
		EventID:    generateEventID(),
		UserID:     userID,
		MovieID:    movieID,
		Timestamp:  time.Now(),
		Duration:   duration,
		Completed:  completed,
		Quality:    quality,
		DeviceType: deviceType,
		IPAddress:  ipAddress,
		UserAgent:  userAgent,
	}
}

// NewMovieSearchEvent creates a new movie search event
func NewMovieSearchEvent(userID, query, ipAddress, userAgent string, filters map[string]interface{}, results int, clicked string) *MovieSearchEvent {
	return &MovieSearchEvent{
		EventID:   generateEventID(),
		UserID:    userID,
		Query:     query,
		Filters:   filters,
		Results:   results,
		Clicked:   clicked,
		Timestamp: time.Now(),
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}
}

// NewUserSessionEvent creates a new user session event
func NewUserSessionEvent(userID, sessionID, eventType, ipAddress, userAgent, referrer, page string) *UserSessionEvent {
	return &UserSessionEvent{
		EventID:   generateEventID(),
		UserID:    userID,
		SessionID: sessionID,
		EventType: EventType(eventType),
		Timestamp: time.Now(),
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Referrer:  referrer,
		Page:      page,
	}
}

// NewRecommendationEvent creates a new recommendation event
func NewRecommendationEvent(userID, recommendationID, contentType, contentID, eventType, ipAddress, userAgent, algorithm string) *RecommendationEvent {
	return &RecommendationEvent{
		EventID:          generateEventID(),
		UserID:           userID,
		RecommendationID: recommendationID,
		ContentType:      contentType,
		ContentID:        contentID,
		EventType:        EventType(eventType),
		Timestamp:        time.Now(),
		IPAddress:        ipAddress,
		UserAgent:        userAgent,
		Algorithm:        algorithm,
	}
}

// NewRatingEvent creates a new rating event
func NewRatingEvent(userID, movieID, ipAddress, userAgent string, rating, previousRating float64) *RatingEvent {
	return &RatingEvent{
		EventID:        generateEventID(),
		UserID:         userID,
		MovieID:        movieID,
		Rating:         rating,
		PreviousRating: &previousRating,
		Timestamp:      time.Now(),
		IPAddress:      ipAddress,
		UserAgent:      userAgent,
	}
}

// NewFavoriteEvent creates a new favorite event
func NewFavoriteEvent(userID, movieID, eventType, ipAddress, userAgent string) *FavoriteEvent {
	return &FavoriteEvent{
		EventID:   generateEventID(),
		UserID:    userID,
		MovieID:   movieID,
		EventType: EventType(eventType),
		Timestamp: time.Now(),
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}
}

// Helper function to generate unique event IDs
func generateEventID() string {
	// In a real implementation, you would use UUID or similar
	return fmt.Sprintf("evt_%d_%d", time.Now().UnixNano(), rand.Intn(10000))
}

// AddProperty adds a property to an analytics event
func (e *AnalyticsEvent) AddProperty(key string, value interface{}) {
	if e.Properties == nil {
		e.Properties = make(map[string]interface{})
	}
	e.Properties[key] = value
}

// AddMetadata adds metadata to an analytics event
func (e *AnalyticsEvent) AddMetadata(key, value string) {
	if e.Metadata == nil {
		e.Metadata = make(map[string]string)
	}
	e.Metadata[key] = value
}

// Является валидным checks if the analytics event is valid
func (e *AnalyticsEvent) IsValid() bool {
	return e.EventID != "" && e.EventType != "" && e.Timestamp.IsZero() == false
}

// Является валидным checks if the movie view event is valid
func (e *MovieViewEvent) IsValid() bool {
	return e.EventID != "" && e.MovieID != "" && e.Timestamp.IsZero() == false
}

// Является валидным checks if the movie search event is valid
func (e *MovieSearchEvent) IsValid() bool {
	return e.EventID != "" && e.Query != "" && e.Timestamp.IsZero() == false
}

// Является валидным checks if the user session event is valid
func (e *UserSessionEvent) IsValid() bool {
	return e.EventID != "" && e.UserID != "" && e.SessionID != "" && e.Timestamp.IsZero() == false
}

// Является валидным checks if the recommendation event is valid
func (e *RecommendationEvent) IsValid() bool {
	return e.EventID != "" && e.ContentID != "" && e.ContentType != "" && e.Timestamp.IsZero() == false
}

// Является валидным checks if the rating event is valid
func (e *RatingEvent) IsValid() bool {
	return e.EventID != "" && e.MovieID != "" && e.Rating >= 0 && e.Rating <= 10 && e.Timestamp.IsZero() == false
}

// Является валидным checks if the favorite event is valid
func (e *FavoriteEvent) IsValid() bool {
	return e.EventID != "" && e.MovieID != "" && (e.EventType == EventTypeFavoriteAdd || e.EventType == EventTypeFavoriteRemove) && e.Timestamp.IsZero() == false
}
