package analytics

import (
	"context"
	"time"
)

// ClickHouseConfig represents ClickHouse connection configuration
type ClickHouseConfig struct {
	Hosts        []string `json:"hosts"`
	Port         int      `json:"port"`
	Database     string   `json:"database"`
	Username     string   `json:"username"`
	Password     string   `json:"password"`
	MaxOpenConns int      `json:"max_open_conns"`
	MaxIdleConns int      `json:"max_idle_conns"`
}

// ClickHouseClient represents ClickHouse client wrapper
type ClickHouseClient struct {
	config *ClickHouseConfig
	// In real implementation, this would hold actual ClickHouse client
	connected bool
}

// MovieView represents a movie viewing event
type MovieView struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	MovieID    string    `json:"movie_id"`
	ViewedAt   time.Time `json:"viewed_at"`
	Duration   int       `json:"duration"`    // in seconds
	Completed  bool      `json:"completed"`   // user watched to the end
	DeviceType string    `json:"device_type"` // web, mobile, tv
	IPAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
	Geo        GeoInfo   `json:"geo"`
}

// GeoInfo represents geographical information
type GeoInfo struct {
	Country   string  `json:"country"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
}

// ViewFilters represents filters for movie views
type ViewFilters struct {
	UserID     string    `json:"user_id,omitempty"`
	MovieID    string    `json:"movie_id,omitempty"`
	StartDate  time.Time `json:"start_date"`
	EndDate    time.Time `json:"end_date"`
	DeviceType string    `json:"device_type,omitempty"`
	Completed  *bool     `json:"completed,omitempty"`
	Limit      int       `json:"limit"`
	Offset     int       `json:"offset"`
}

// TopMovie represents movie in top rankings
type TopMovie struct {
	MovieID        string  `json:"movie_id"`
	Title          string  `json:"title"`
	Genre          string  `json:"genre"`
	Views          int64   `json:"views"`
	UniqueUsers    int64   `json:"unique_users"`
	AvgDuration    float64 `json:"avg_duration"`
	CompletionRate float64 `json:"completion_rate"`
	Rating         float64 `json:"rating"`
}

// TopMoviesFilters represents filters for top movies analytics
type TopMoviesFilters struct {
	StartDate  time.Time `json:"start_date"`
	EndDate    time.Time `json:"end_date"`
	Genre      string    `json:"genre,omitempty"`
	DeviceType string    `json:"device_type,omitempty"`
	Limit      int       `json:"limit"`
	Metric     string    `json:"metric"` // views, rating, duration, completion
}

// UserStats represents user viewing statistics
type UserStats struct {
	UserID          string    `json:"user_id"`
	TotalViews      int64     `json:"total_views"`
	UniqueMovies    int64     `json:"unique_movies"`
	TotalDuration   int64     `json:"total_duration"` // in seconds
	AvgSessionTime  float64   `json:"avg_session_time"`
	LastActive      time.Time `json:"last_active"`
	FavoriteGenres  []string  `json:"favorite_genres"`
	PreferredDevice string    `json:"preferred_device"`
	CompletionRate  float64   `json:"completion_rate"`
}

// GenreStats represents genre statistics
type GenreStats struct {
	Genre          string  `json:"genre"`
	Views          int64   `json:"views"`
	UniqueUsers    int64   `json:"unique_users"`
	AvgDuration    float64 `json:"avg_duration"`
	CompletionRate float64 `json:"completion_rate"`
	GrowthRate     float64 `json:"growth_rate"` // percentage change
}

// GenreStatsFilters represents filters for genre statistics
type GenreStatsFilters struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	Limit     int       `json:"limit"`
	OrderBy   string    `json:"order_by"` // views, growth, completion
}

// AnalyticsRequest represents analytics request
type AnalyticsRequest struct {
	Type      string                 `json:"type"` // top_movies, genre_stats, user_stats, trends
	StartDate time.Time              `json:"start_date"`
	EndDate   time.Time              `json:"end_date"`
	Filters   map[string]interface{} `json:"filters,omitempty"`
}

// AnalyticsResponse represents analytics response
type AnalyticsResponse struct {
	Type      string           `json:"type"`
	Data      interface{}      `json:"data"`
	Total     int64            `json:"total"`
	Generated time.Time        `json:"generated"`
	Metadata  ResponseMetadata `json:"metadata"`
}

// ResponseMetadata represents response metadata
type ResponseMetadata struct {
	QueryTime     time.Duration `json:"query_time"`
	CacheHit      bool          `json:"cache_hit"`
	DataFreshness time.Duration `json:"data_freshness"`
}

// UserAnalytics represents comprehensive user analytics
type UserAnalytics struct {
	UserStats       UserStats             `json:"user_stats"`
	RecentViews     []MovieView           `json:"recent_views"`
	TopMovies       []TopMovie            `json:"top_movies"`
	GenreStats      []GenreStats          `json:"genre_stats"`
	ViewingTrends   []ViewingTrend        `json:"viewing_trends"`
	Recommendations []MovieRecommendation `json:"recommendations"`
}

// ViewingTrend represents viewing trend over time
type ViewingTrend struct {
	Date         string `json:"date"`
	Views        int64  `json:"views"`
	Duration     int64  `json:"duration"`
	UniqueMovies int64  `json:"unique_movies"`
}

// MovieRecommendation represents movie recommendation
type MovieRecommendation struct {
	MovieID string  `json:"movie_id"`
	Title   string  `json:"title"`
	Genre   string  `json:"genre"`
	Score   float64 `json:"score"`
	Reason  string  `json:"reason"`
}

// AnalyticsRepository represents analytics repository interface
type AnalyticsRepository interface {
	RecordMovieView(ctx context.Context, view *MovieView) error
	GetMovieViews(ctx context.Context, filters ViewFilters) ([]MovieView, int64, error)
	GetTopMovies(ctx context.Context, filters TopMoviesFilters) ([]TopMovie, error)
	GetUserStats(ctx context.Context, userID string, period string) (*UserStats, error)
	GetGenreStats(ctx context.Context, filters GenreStatsFilters) ([]GenreStats, error)
	GetViewingTrends(ctx context.Context, filters TrendFilters) ([]ViewingTrend, error)
	GetUserRecommendations(ctx context.Context, userID string, limit int) ([]MovieRecommendation, error)
}

// TrendFilters represents filters for viewing trends
type TrendFilters struct {
	UserID      string    `json:"user_id,omitempty"`
	MovieID     string    `json:"movie_id,omitempty"`
	Genre       string    `json:"genre,omitempty"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Granularity string    `json:"granularity"` // hour, day, week, month
}

// Note: AnalyticsService interface moved to service/analytics_service.go
