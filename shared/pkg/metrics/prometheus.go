package metrics

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"

	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/logger"
)

// MetricsCollector handles Prometheus metrics collection
type MetricsCollector struct {
	config config.MonitoringConfig

	// HTTP metrics
	httpRequestsTotal   *prometheus.CounterVec
	httpRequestDuration *prometheus.HistogramVec
	httpRequestSize     *prometheus.HistogramVec
	httpResponseSize    *prometheus.HistogramVec

	// Database metrics
	dbConnectionsActive prometheus.Gauge
	dbConnectionsIdle   prometheus.Gauge
	dbQueryDuration     *prometheus.HistogramVec
	dbQueryErrors       *prometheus.CounterVec
	dbTransactionsTotal *prometheus.CounterVec

	// Cache metrics
	cacheHits              *prometheus.CounterVec
	cacheMisses            *prometheus.CounterVec
	cacheOperations        *prometheus.CounterVec
	cacheOperationDuration *prometheus.HistogramVec

	// Kafka metrics
	kafkaMessagesProduced  *prometheus.CounterVec
	kafkaMessagesConsumed  *prometheus.CounterVec
	kafkaMessageErrors     *prometheus.CounterVec
	kafkaConsumerLag       *prometheus.GaugeVec
	kafkaBrokerConnections prometheus.Gauge

	// Application metrics
	activeUsers    prometheus.Gauge
	totalUsers     prometheus.Gauge
	processingTime *prometheus.HistogramVec
	errorRate      *prometheus.CounterVec
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector(cfg config.MonitoringConfig) *MetricsCollector {
	mc := &MetricsCollector{
		config: cfg,
	}

	mc.registerMetrics()
	return mc
}

// registerMetrics registers all Prometheus metrics
func (mc *MetricsCollector) registerMetrics() {
	// HTTP metrics
	mc.httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   "cinematique",
			Subsystem:   "http",
			Name:        "requests_total",
			Help:        "Total number of HTTP requests",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
		[]string{"method", "path", "status_code", "user_agent"},
	)

	mc.httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace:   "cinematique",
			Subsystem:   "http",
			Name:        "request_duration_seconds",
			Help:        "HTTP request duration in seconds",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
			Buckets:     []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
		[]string{"method", "path", "status_code"},
	)

	mc.httpRequestSize = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace:   "cinematique",
			Subsystem:   "http",
			Name:        "request_size_bytes",
			Help:        "HTTP request size in bytes",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
			Buckets:     []float64{100, 500, 1000, 5000, 10000, 50000, 100000, 500000},
		},
		[]string{"method", "path"},
	)

	mc.httpResponseSize = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace:   "cinematique",
			Subsystem:   "http",
			Name:        "response_size_bytes",
			Help:        "HTTP response size in bytes",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
			Buckets:     []float64{100, 500, 1000, 5000, 10000, 50000, 100000, 500000},
		},
		[]string{"method", "path", "status_code"},
	)

	// Database metrics
	mc.dbConnectionsActive = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace:   "cinematique",
			Subsystem:   "database",
			Name:        "connections_active",
			Help:        "Number of active database connections",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
	)

	mc.dbConnectionsIdle = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace:   "cinematique",
			Subsystem:   "database",
			Name:        "connections_idle",
			Help:        "Number of idle database connections",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
	)

	mc.dbQueryDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace:   "cinematique",
			Subsystem:   "database",
			Name:        "query_duration_seconds",
			Help:        "Database query duration in seconds",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
			Buckets:     []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		},
		[]string{"operation", "table", "status"},
	)

	mc.dbQueryErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   "cinematique",
			Subsystem:   "database",
			Name:        "query_errors_total",
			Help:        "Total number of database query errors",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
		[]string{"operation", "table", "error_type"},
	)

	mc.dbTransactionsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   "cinematique",
			Subsystem:   "database",
			Name:        "transactions_total",
			Help:        "Total number of database transactions",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
		[]string{"operation", "status"},
	)

	// Cache metrics
	mc.cacheHits = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   "cinematique",
			Subsystem:   "cache",
			Name:        "hits_total",
			Help:        "Total number of cache hits",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
		[]string{"operation", "cache_type"},
	)

	mc.cacheMisses = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   "cinematique",
			Subsystem:   "cache",
			Name:        "misses_total",
			Help:        "Total number of cache misses",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
		[]string{"operation", "cache_type"},
	)

	mc.cacheOperations = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   "cinematique",
			Subsystem:   "cache",
			Name:        "operations_total",
			Help:        "Total number of cache operations",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
		[]string{"operation", "cache_type", "status"},
	)

	mc.cacheOperationDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace:   "cinematique",
			Subsystem:   "cache",
			Name:        "operation_duration_seconds",
			Help:        "Cache operation duration in seconds",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
			Buckets:     []float64{0.0001, 0.0005, 0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25},
		},
		[]string{"operation", "cache_type"},
	)

	// Kafka metrics
	mc.kafkaMessagesProduced = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   "cinematique",
			Subsystem:   "kafka",
			Name:        "messages_produced_total",
			Help:        "Total number of Kafka messages produced",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
		[]string{"topic", "status"},
	)

	mc.kafkaMessagesConsumed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   "cinematique",
			Subsystem:   "kafka",
			Name:        "messages_consumed_total",
			Help:        "Total number of Kafka messages consumed",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
		[]string{"topic", "status"},
	)

	mc.kafkaMessageErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   "cinematique",
			Subsystem:   "kafka",
			Name:        "message_errors_total",
			Help:        "Total number of Kafka message errors",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
		[]string{"topic", "error_type"},
	)

	mc.kafkaConsumerLag = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace:   "cinematique",
			Subsystem:   "kafka",
			Name:        "consumer_lag",
			Help:        "Kafka consumer lag in messages",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
		[]string{"topic", "consumer_group"},
	)

	mc.kafkaBrokerConnections = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace:   "cinematique",
			Subsystem:   "kafka",
			Name:        "broker_connections",
			Help:        "Number of active Kafka broker connections",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
	)

	// Application metrics
	mc.activeUsers = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace:   "cinematique",
			Subsystem:   "app",
			Name:        "active_users",
			Help:        "Number of currently active users",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
	)

	mc.totalUsers = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace:   "cinematique",
			Subsystem:   "app",
			Name:        "total_users",
			Help:        "Total number of registered users",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
	)

	mc.processingTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace:   "cinematique",
			Subsystem:   "app",
			Name:        "processing_duration_seconds",
			Help:        "Application processing time in seconds",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
			Buckets:     []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30},
		},
		[]string{"operation", "status"},
	)

	mc.errorRate = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   "cinematique",
			Subsystem:   "app",
			Name:        "errors_total",
			Help:        "Total number of application errors",
			ConstLabels: prometheus.Labels{"service": "cinematique"},
		},
		[]string{"error_type", "component"},
	)

	// Register all metrics with Prometheus
	prometheus.MustRegister(
		mc.httpRequestsTotal,
		mc.httpRequestDuration,
		mc.httpRequestSize,
		mc.httpResponseSize,
		mc.dbConnectionsActive,
		mc.dbConnectionsIdle,
		mc.dbQueryDuration,
		mc.dbQueryErrors,
		mc.dbTransactionsTotal,
		mc.cacheHits,
		mc.cacheMisses,
		mc.cacheOperations,
		mc.cacheOperationDuration,
		mc.kafkaMessagesProduced,
		mc.kafkaMessagesConsumed,
		mc.kafkaMessageErrors,
		mc.kafkaConsumerLag,
		mc.kafkaBrokerConnections,
		mc.activeUsers,
		mc.totalUsers,
		mc.processingTime,
		mc.errorRate,
	)

	logger.GetLogger().Info("Prometheus metrics registered")
}

// HTTPMetricsMiddleware creates middleware for HTTP metrics collection
func (mc *MetricsCollector) HTTPMetricsMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Create response writer wrapper to capture status code and size
			wrapped := &responseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK, // Default status code
			}

			// Process request
			next.ServeHTTP(wrapped, r)

			// Calculate duration
			duration := time.Since(start)

			// Record metrics
			mc.httpRequestsTotal.WithLabelValues(
				r.Method,
				r.URL.Path,
				http.StatusText(wrapped.statusCode),
				r.UserAgent(),
			).Inc()

			mc.httpRequestDuration.WithLabelValues(
				r.Method,
				r.URL.Path,
				http.StatusText(wrapped.statusCode),
			).Observe(duration.Seconds())

			mc.httpRequestSize.WithLabelValues(
				r.Method,
				r.URL.Path,
			).Observe(float64(r.ContentLength))

			mc.httpResponseSize.WithLabelValues(
				r.Method,
				r.URL.Path,
				http.StatusText(wrapped.statusCode),
			).Observe(float64(wrapped.size))
		})
	}
}

// RecordDatabaseMetrics records database-related metrics
func (mc *MetricsCollector) RecordDatabaseMetrics(activeConnections, idleConnections int, queryDuration time.Duration, operation, table, status string, err error) {
	mc.dbConnectionsActive.Set(float64(activeConnections))
	mc.dbConnectionsIdle.Set(float64(idleConnections))

	mc.dbQueryDuration.WithLabelValues(operation, table, status).Observe(queryDuration.Seconds())

	if err != nil {
		mc.dbQueryErrors.WithLabelValues(operation, table, "error").Inc()
	}
}

// RecordDatabaseTransaction records database transaction metrics
func (mc *MetricsCollector) RecordDatabaseTransaction(operation, status string) {
	mc.dbTransactionsTotal.WithLabelValues(operation, status).Inc()
}

// RecordCacheMetrics records cache-related metrics
func (mc *MetricsCollector) RecordCacheMetrics(operation, cacheType, status string, hit bool, duration time.Duration) {
	mc.cacheOperations.WithLabelValues(operation, cacheType, status).Inc()
	mc.cacheOperationDuration.WithLabelValues(operation, cacheType).Observe(duration.Seconds())

	if hit {
		mc.cacheHits.WithLabelValues(operation, cacheType).Inc()
	} else {
		mc.cacheMisses.WithLabelValues(operation, cacheType).Inc()
	}
}

// RecordKafkaMetrics records Kafka-related metrics
func (mc *MetricsCollector) RecordKafkaMetrics(topic, operation, status string, brokerConnections int, consumerLag int64, err error) {
	if operation == "produce" {
		mc.kafkaMessagesProduced.WithLabelValues(topic, status).Inc()
	} else if operation == "consume" {
		mc.kafkaMessagesConsumed.WithLabelValues(topic, status).Inc()
	}

	if err != nil {
		mc.kafkaMessageErrors.WithLabelValues(topic, "processing_error").Inc()
	}

	mc.kafkaBrokerConnections.Set(float64(brokerConnections))

	if consumerLag >= 0 {
		mc.kafkaConsumerLag.WithLabelValues(topic, "default").Set(float64(consumerLag))
	}
}

// RecordApplicationMetrics records application-level metrics
func (mc *MetricsCollector) RecordApplicationMetrics(activeUsers, totalUsers int, operation, status string, duration time.Duration, err error) {
	mc.activeUsers.Set(float64(activeUsers))
	mc.totalUsers.Set(float64(totalUsers))

	mc.processingTime.WithLabelValues(operation, status).Observe(duration.Seconds())

	if err != nil {
		errorType := "unknown"
		if err != nil {
			errorType = "application_error"
		}
		mc.errorRate.WithLabelValues(errorType, "app").Inc()
	}
}

// GetMetricsHandler returns the Prometheus metrics handler
func (mc *MetricsCollector) GetMetricsHandler() http.Handler {
	return promhttp.Handler()
}

// responseWriter is a wrapper around http.ResponseWriter to capture status code and response size
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	size       int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.size += n
	return n, err
}

// MetricsConfig holds configuration for metrics collection
type MetricsConfig struct {
	Enabled         bool          `json:"enabled"`
	Port            int           `json:"port"`
	Path            string        `json:"path"`
	Subsystem       string        `json:"subsystem"`
	Namespace       string        `json:"namespace"`
	CollectInterval time.Duration `json:"collect_interval"`
	EnableRuntime   bool          `json:"enable_runtime"`
	EnableProcess   bool          `json:"enable_process"`
	EnableGoMetrics bool          `json:"enable_go_metrics"`
}

// DefaultMetricsConfig returns default metrics configuration
func DefaultMetricsConfig() MetricsConfig {
	return MetricsConfig{
		Enabled:         true,
		Port:            9090,
		Path:            "/metrics",
		Subsystem:       "cinematique",
		Namespace:       "cinematique",
		CollectInterval: 15 * time.Second,
		EnableRuntime:   true,
		EnableProcess:   true,
		EnableGoMetrics: true,
	}
}

// StartMetricsServer starts the Prometheus metrics server
func (mc *MetricsCollector) StartMetricsServer(ctx context.Context, cfg MetricsConfig) error {
	if !cfg.Enabled {
		logger.GetLogger().Info("Metrics server disabled")
		return nil
	}

	mux := http.NewServeMux()
	mux.Handle(cfg.Path, mc.GetMetricsHandler())

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	logger.GetLogger().Info("Starting metrics server",
		zap.Int("port", cfg.Port),
		zap.String("path", cfg.Path),
	)

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.GetLogger().Error("Metrics server error", zap.Error(err))
		}
	}()

	// Wait for context cancellation
	<-ctx.Done()

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.GetLogger().Error("Error shutting down metrics server", zap.Error(err))
		return err
	}

	logger.GetLogger().Info("Metrics server stopped")
	return nil
}
