package gateway

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// LokiConfig represents Loki logger configuration
type LokiConfig struct {
	ServiceName   string            `json:"service_name"`
	ServerURL     string            `json:"server_url"`
	PushEndpoint  string            `json:"push_endpoint"`
	QueryEndpoint string            `json:"query_endpoint"`
	TenantID      string            `json:"tenant_id,omitempty"`
	Username      string            `json:"username,omitempty"`
	Password      string            `json:"password,omitempty"`
	BatchSize     int               `json:"batch_size"`
	BatchTimeout  time.Duration     `json:"batch_timeout"`
	BatchInterval time.Duration     `json:"batch_interval"`
	MaxRetries    int               `json:"max_retries"`
	RetryDelay    time.Duration     `json:"retry_delay"`
	Timeout       time.Duration     `json:"timeout"`
	Labels        map[string]string `json:"labels"`
	Compression   string            `json:"compression"`
	EnableTLS     bool              `json:"enable_tls"`
	TLSConfig     *TLSConfig        `json:"tls_config,omitempty"`
}

// LokiTLSConfig represents TLS configuration for Loki
type LokiTLSConfig struct {
	CertFile   string `json:"cert_file,omitempty"`
	KeyFile    string `json:"key_file,omitempty"`
	CAFile     string `json:"ca_file,omitempty"`
	SkipVerify bool   `json:"skip_verify"`
}

// StructuredLogEntry represents a structured log entry for Loki
type StructuredLogEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields"`
	Labels    map[string]string      `json:"labels,omitempty"`
}

// LogQuery represents a log query for Loki
type LogQuery struct {
	Query     string            `json:"query"`
	Start     time.Time         `json:"start"`
	End       time.Time         `json:"end"`
	Limit     int               `json:"limit"`
	Direction string            `json:"direction"`
	Labels    map[string]string `json:"labels,omitempty"`
}

// LogQueryResult represents the result of a log query
type LogQueryResult struct {
	Status   string            `json:"status"`
	Data     QueryData         `json:"data"`
	Stats    QueryStats        `json:"stats"`
	Error    string            `json:"error,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// QueryData represents query data
type QueryData struct {
	ResultType string   `json:"resultType"`
	Result     []Result `json:"result"`
}

// Result represents a query result
type Result struct {
	Stream Stream  `json:"stream"`
	Values []Value `json:"values"`
}

// Stream represents a log stream
type Stream struct {
	Labels map[string]string `json:"labels"`
}

// Value represents a log value
type Value []string

// QueryStats represents query statistics
type QueryStats struct {
	Summary Summary `json:"summary"`
}

// Summary represents query summary
type Summary struct {
	TotalBytesProcessed int64 `json:"totalBytesProcessed"`
	TotalLinesProcessed int64 `json:"totalLinesProcessed"`
}

// LogEntry represents a log entry
type LogEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Labels    map[string]string      `json:"labels,omitempty"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

// LogStream represents a log stream
type LogStream struct {
	Labels  map[string]string `json:"labels"`
	Entries []LogEntry        `json:"entries"`
}

// RetentionPolicy represents a log retention policy
type RetentionPolicy struct {
	Name        string            `json:"name"`
	Duration    time.Duration     `json:"duration"`
	Labels      map[string]string `json:"labels"`
	Compression string            `json:"compression"`
}

// LokiMetrics represents Loki logger metrics
type LokiMetrics struct {
	LogsSent        int64     `json:"logs_sent"`
	LogsFailed      int64     `json:"logs_failed"`
	LogsWritten     int64     `json:"logs_written"`
	BatchesSent     int64     `json:"batches_sent"`
	BatchesFailed   int64     `json:"batches_failed"`
	BytesSent       int64     `json:"bytes_sent"`
	QueriesExecuted int64     `json:"queries_executed"`
	QueriesFailed   int64     `json:"queries_failed"`
	LastBatchSent   time.Time `json:"last_batch_sent"`
	LastQuery       time.Time `json:"last_query"`
	LastFlush       time.Time `json:"last_flush"`
	LastError       string    `json:"last_error,omitempty"`
	LastErrorTime   time.Time `json:"last_error_time,omitempty"`
	ActiveStreams   int64     `json:"active_streams"`
	TotalStreams    int64     `json:"total_streams"`
	QueueSize       int64     `json:"queue_size"`
}

// LokiLogger represents the Loki logger interface
type LokiLogger interface {
	Configure(ctx context.Context, config *LokiConfig) error
	Info(ctx context.Context, message string, fields map[string]interface{}) error
	Error(ctx context.Context, message string, fields map[string]interface{}) error
	Debug(ctx context.Context, message string, fields map[string]interface{}) error
	Warn(ctx context.Context, message string, fields map[string]interface{}) error
	StructuredLog(ctx context.Context, entry *StructuredLogEntry) error
	BatchLog(ctx context.Context, entries []*LogEntry) error
	QueryLogs(ctx context.Context, query *LogQuery) (*LogQueryResult, error)
	SetLabels(ctx context.Context, labels map[string]string) error
	GetLabels(ctx context.Context) (map[string]string, error)
	CreateStream(ctx context.Context, stream *LogStream) error
	GetStreams(ctx context.Context) ([]*LogStream, error)
	GetMetrics(ctx context.Context) (*LokiMetrics, error)
	HealthCheck(ctx context.Context) error
	SetRetentionPolicy(ctx context.Context, policy *RetentionPolicy) error
	GetRetentionPolicies(ctx context.Context) ([]*RetentionPolicy, error)
}

// LokiMiddleware represents middleware for HTTP request/response logging
type LokiMiddleware interface {
	LogRequest(ctx context.Context, request *LogRequest) error
	LogResponse(ctx context.Context, request *LogRequest, response *LogResponse) error
}

// LogRequest represents HTTP request for logging
type LogRequest struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body,omitempty"`
}

// LogResponse represents HTTP response for logging
type LogResponse struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body,omitempty"`
}

// LokiManager represents the main Loki logging manager
type LokiManager struct {
	logger  LokiLogger
	config  *LokiConfig
	metrics *LokiMetrics
	labels  map[string]string
	streams map[string]*LogStream
}

// NewLokiManager creates a new Loki logging manager
func NewLokiManager(logger LokiLogger, config *LokiConfig) *LokiManager {
	return &LokiManager{
		logger: logger,
		config: config,
		metrics: &LokiMetrics{
			LastBatchSent: time.Now(),
		},
		labels:  make(map[string]string),
		streams: make(map[string]*LogStream),
	}
}

// Configure configures the Loki manager
func (m *LokiManager) Configure(ctx context.Context, config *LokiConfig) error {
	if config == nil {
		return errors.New("config cannot be nil")
	}

	m.config = config

	// Configure the underlying logger
	err := m.logger.Configure(ctx, config)
	if err != nil {
		return fmt.Errorf("failed to configure Loki logger: %w", err)
	}

	// Set default labels if provided
	if config.Labels != nil {
		m.labels = config.Labels
	}

	return nil
}

// Info logs an info message
func (m *LokiManager) Info(ctx context.Context, message string, fields map[string]interface{}) error {
	if m.logger == nil {
		return errors.New("Loki logger not initialized")
	}

	err := m.logger.Info(ctx, message, fields)
	if err != nil {
		m.metrics.LogsFailed++
		m.metrics.LastError = err.Error()
		m.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("failed to log info message: %w", err)
	}

	m.metrics.LogsSent++
	return nil
}

// Ошибка logs an error message
func (m *LokiManager) Error(ctx context.Context, message string, fields map[string]interface{}) error {
	if m.logger == nil {
		return errors.New("Loki logger not initialized")
	}

	err := m.logger.Error(ctx, message, fields)
	if err != nil {
		m.metrics.LogsFailed++
		m.metrics.LastError = err.Error()
		m.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("failed to log error message: %w", err)
	}

	m.metrics.LogsSent++
	return nil
}

// Debug logs a debug message
func (m *LokiManager) Debug(ctx context.Context, message string, fields map[string]interface{}) error {
	if m.logger == nil {
		return errors.New("Loki logger not initialized")
	}

	err := m.logger.Debug(ctx, message, fields)
	if err != nil {
		m.metrics.LogsFailed++
		m.metrics.LastError = err.Error()
		m.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("failed to log debug message: %w", err)
	}

	m.metrics.LogsSent++
	return nil
}

// Warn logs a warning message
func (m *LokiManager) Warn(ctx context.Context, message string, fields map[string]interface{}) error {
	if m.logger == nil {
		return errors.New("Loki logger not initialized")
	}

	err := m.logger.Warn(ctx, message, fields)
	if err != nil {
		m.metrics.LogsFailed++
		m.metrics.LastError = err.Error()
		m.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("failed to log warning message: %w", err)
	}

	m.metrics.LogsSent++
	return nil
}

// StructuredLog logs a structured entry
func (m *LokiManager) StructuredLog(ctx context.Context, entry *StructuredLogEntry) error {
	if m.logger == nil {
		return errors.New("Loki logger not initialized")
	}

	// Merge with manager labels
	if entry.Labels == nil {
		entry.Labels = make(map[string]string)
	}
	for k, v := range m.labels {
		if _, exists := entry.Labels[k]; !exists {
			entry.Labels[k] = v
		}
	}

	err := m.logger.StructuredLog(ctx, entry)
	if err != nil {
		m.metrics.LogsFailed++
		m.metrics.LastError = err.Error()
		m.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("failed to log structured entry: %w", err)
	}

	m.metrics.LogsSent++
	return nil
}

// BatchLog logs multiple entries in a batch
func (m *LokiManager) BatchLog(ctx context.Context, entries []*LogEntry) error {
	if m.logger == nil {
		return errors.New("Loki logger not initialized")
	}

	err := m.logger.BatchLog(ctx, entries)
	if err != nil {
		m.metrics.BatchesFailed++
		m.metrics.LastError = err.Error()
		m.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("failed to batch log entries: %w", err)
	}

	m.metrics.BatchesSent++
	m.metrics.LastBatchSent = time.Now()
	m.metrics.LogsSent += int64(len(entries))
	return nil
}

// QueryLogs queries logs from Loki
func (m *LokiManager) QueryLogs(ctx context.Context, query *LogQuery) (*LogQueryResult, error) {
	if m.logger == nil {
		return nil, errors.New("Loki logger not initialized")
	}

	result, err := m.logger.QueryLogs(ctx, query)
	if err != nil {
		m.metrics.QueriesFailed++
		m.metrics.LastError = err.Error()
		m.metrics.LastErrorTime = time.Now()
		return nil, fmt.Errorf("failed to query logs: %w", err)
	}

	m.metrics.QueriesExecuted++
	m.metrics.LastQuery = time.Now()
	return result, nil
}

// SetLabels sets default labels for all logs
func (m *LokiManager) SetLabels(ctx context.Context, labels map[string]string) error {
	if m.logger == nil {
		return errors.New("Loki logger not initialized")
	}

	err := m.logger.SetLabels(ctx, labels)
	if err != nil {
		return fmt.Errorf("failed to set labels: %w", err)
	}

	m.labels = labels
	return nil
}

// GetLabels gets current default labels
func (m *LokiManager) GetLabels(ctx context.Context) (map[string]string, error) {
	if m.logger == nil {
		return nil, errors.New("Loki logger not initialized")
	}

	return m.logger.GetLabels(ctx)
}

// CreateStream creates a new log stream
func (m *LokiManager) CreateStream(ctx context.Context, stream *LogStream) error {
	if m.logger == nil {
		return errors.New("Loki logger not initialized")
	}

	// Merge with manager labels
	if stream.Labels == nil {
		stream.Labels = make(map[string]string)
	}
	for k, v := range m.labels {
		if _, exists := stream.Labels[k]; !exists {
			stream.Labels[k] = v
		}
	}

	err := m.logger.CreateStream(ctx, stream)
	if err != nil {
		return fmt.Errorf("failed to create stream: %w", err)
	}

	// Store stream reference
	streamKey := generateStreamKey(stream.Labels)
	m.streams[streamKey] = stream
	m.metrics.TotalStreams++
	m.metrics.ActiveStreams++

	return nil
}

// GetStreams gets all active streams
func (m *LokiManager) GetStreams(ctx context.Context) ([]*LogStream, error) {
	if m.logger == nil {
		return nil, errors.New("Loki logger not initialized")
	}

	return m.logger.GetStreams(ctx)
}

// GetMetrics returns Loki metrics
func (m *LokiManager) GetMetrics(ctx context.Context) (*LokiMetrics, error) {
	if m.logger == nil {
		return nil, errors.New("Loki logger not initialized")
	}

	// Get logger metrics
	loggerMetrics, err := m.logger.GetMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get logger metrics: %w", err)
	}

	// Combine with manager metrics
	combinedMetrics := &LokiMetrics{
		LogsSent:        m.metrics.LogsSent,
		LogsFailed:      m.metrics.LogsFailed,
		BatchesSent:     m.metrics.BatchesSent,
		BatchesFailed:   m.metrics.BatchesFailed,
		BytesSent:       loggerMetrics.BytesSent,
		QueriesExecuted: m.metrics.QueriesExecuted,
		QueriesFailed:   m.metrics.QueriesFailed,
		LastBatchSent:   m.metrics.LastBatchSent,
		LastQuery:       m.metrics.LastQuery,
		LastError:       m.metrics.LastError,
		LastErrorTime:   m.metrics.LastErrorTime,
		ActiveStreams:   m.metrics.ActiveStreams,
		TotalStreams:    m.metrics.TotalStreams,
	}

	return combinedMetrics, nil
}

// HealthCheck performs health check on Loki logger
func (m *LokiManager) HealthCheck(ctx context.Context) error {
	if m.logger == nil {
		return errors.New("Loki logger not initialized")
	}

	return m.logger.HealthCheck(ctx)
}

// SetRetentionPolicy sets a log retention policy
func (m *LokiManager) SetRetentionPolicy(ctx context.Context, policy *RetentionPolicy) error {
	if m.logger == nil {
		return errors.New("Loki logger not initialized")
	}

	return m.logger.SetRetentionPolicy(ctx, policy)
}

// GetRetentionPolicies gets all retention policies
func (m *LokiManager) GetRetentionPolicies(ctx context.Context) ([]*RetentionPolicy, error) {
	if m.logger == nil {
		return nil, errors.New("Loki logger not initialized")
	}

	return m.logger.GetRetentionPolicies(ctx)
}

// generateStreamKey generates a unique key for a stream based on labels
func generateStreamKey(labels map[string]string) string {
	key := ""
	for k, v := range labels {
		if key != "" {
			key += ","
		}
		key += fmt.Sprintf("%s=%s", k, v)
	}
	return key
}
