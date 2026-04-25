package gateway

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// JaegerConfig represents Jaeger tracer configuration
type JaegerConfig struct {
	ServiceName       string                 `json:"service_name"`
	AgentHost         string                 `json:"agent_host"`
	AgentPort         int                    `json:"agent_port"`
	CollectorEndpoint string                 `json:"collector_endpoint"`
	SamplingServerURL string                 `json:"sampling_server_url"`
	SamplingType      string                 `json:"sampling_type"`
	SamplingParam     float64                `json:"sampling_param"`
	SamplerOptions    map[string]interface{} `json:"sampler_options"`
	Tags              map[string]string      `json:"tags"`
	MaxPacketSize     int                    `json:"max_packet_size"`
	DisableMetrics    bool                   `json:"disable_metrics"`
	EnableCompression bool                   `json:"enable_compression"`
	Timeout           time.Duration          `json:"timeout"`
}

// SpanContext represents span context for propagation
type SpanContext struct {
	TraceID  string            `json:"trace_id"`
	SpanID   string            `json:"span_id"`
	ParentID string            `json:"parent_id,omitempty"`
	Flags    uint32            `json:"flags"`
	Baggage  map[string]string `json:"baggage,omitempty"`
	Debug    bool              `json:"debug"`
	Sampled  bool              `json:"sampled"`
}

// Span represents a tracing span
type Span interface {
	SetTags(tags map[string]interface{}) error
	Log(logs []LogEntry) error
	SetBaggageItem(key, value string) error
	GetBaggageItem(key string) (string, error)
	Finish() error
	Context() *SpanContext
}

// JaegerLogEntry represents a log entry within a span
type JaegerLogEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields"`
}

// SamplingConfig represents sampling configuration
type SamplingConfig struct {
	Type       string  `json:"type"`
	Param      float64 `json:"param"`
	ManagerURL string  `json:"manager_url"`
}

// Process represents process information for spans
type Process struct {
	ServiceName string            `json:"service_name"`
	Tags        map[string]string `json:"tags"`
}

// SpanData represents span data for batch sending
type SpanData struct {
	TraceID       string            `json:"trace_id"`
	SpanID        string            `json:"span_id"`
	ParentSpanID  string            `json:"parent_span_id,omitempty"`
	OperationName string            `json:"operation_name"`
	StartTime     time.Time         `json:"start_time"`
	Duration      time.Duration     `json:"duration"`
	Tags          map[string]string `json:"tags"`
	Logs          []LogEntry        `json:"logs"`
	Status        string            `json:"status"`
	References    []SpanReference   `json:"references,omitempty"`
}

// SpanReference represents span reference
type SpanReference struct {
	RefType string `json:"ref_type"`
	TraceID string `json:"trace_id"`
	SpanID  string `json:"span_id"`
}

// SpanBatch represents a batch of spans for sending
type SpanBatch struct {
	Process *Process    `json:"process"`
	Spans   []*SpanData `json:"spans"`
}

// JaegerMetrics represents Jaeger tracer metrics
type JaegerMetrics struct {
	SpansCreated      int64     `json:"spans_created"`
	SpansFinished     int64     `json:"spans_finished"`
	SpansDropped      int64     `json:"spans_dropped"`
	BatchesSent       int64     `json:"batches_sent"`
	BatchesFailed     int64     `json:"batches_failed"`
	TracesAccepted    int64     `json:"traces_accepted"`
	TracesRejected    int64     `json:"traces_rejected"`
	SamplingDecisions int64     `json:"sampling_decisions"`
	LastFlush         time.Time `json:"last_flush"`
	LastError         string    `json:"last_error,omitempty"`
	LastErrorTime     time.Time `json:"last_error_time,omitempty"`
}

// JaegerTracer represents the Jaeger tracer interface
type JaegerTracer interface {
	Configure(ctx context.Context, config *JaegerConfig) error
	StartSpan(ctx context.Context, operationName string) (Span, error)
	StartChildSpan(ctx context.Context, operationName string, parent Span) (Span, error)
	InjectSpanContext(ctx context.Context, spanCtx *SpanContext) (context.Context, error)
	ExtractSpanContext(ctx context.Context) (*SpanContext, error)
	InjectTraceHeaders(ctx context.Context, headers map[string]string) error
	ConfigureSampling(ctx context.Context, config *SamplingConfig) error
	ShouldSample(traceID string) bool
	SendBatch(ctx context.Context, batch *SpanBatch) error
	Flush(ctx context.Context) error
	GetMetrics(ctx context.Context) (*JaegerMetrics, error)
	HealthCheck(ctx context.Context) error
}

// JaegerManager represents the main Jaeger tracing manager
type JaegerManager struct {
	tracer  JaegerTracer
	config  *JaegerConfig
	metrics *JaegerMetrics
}

// NewJaegerManager creates a new Jaeger tracing manager
func NewJaegerManager(tracer JaegerTracer, config *JaegerConfig) *JaegerManager {
	return &JaegerManager{
		tracer: tracer,
		config: config,
		metrics: &JaegerMetrics{
			LastFlush: time.Now(),
		},
	}
}

// StartTrace starts a new trace
func (m *JaegerManager) StartTrace(ctx context.Context, operationName string) (Span, error) {
	if m.tracer == nil {
		return nil, errors.New("jaeger tracer not initialized")
	}

	span, err := m.tracer.StartSpan(ctx, operationName)
	if err != nil {
		return nil, fmt.Errorf("failed to start span: %w", err)
	}

	m.metrics.SpansCreated++
	return span, nil
}

// StartChildTrace starts a child span
func (m *JaegerManager) StartChildTrace(ctx context.Context, operationName string, parent Span) (Span, error) {
	if m.tracer == nil {
		return nil, errors.New("jaeger tracer not initialized")
	}

	span, err := m.tracer.StartChildSpan(ctx, operationName, parent)
	if err != nil {
		return nil, fmt.Errorf("failed to start child span: %w", err)
	}

	m.metrics.SpansCreated++
	return span, nil
}

// InjectTraceContext injects trace context into headers
func (m *JaegerManager) InjectTraceContext(ctx context.Context, headers map[string]string) error {
	if m.tracer == nil {
		return errors.New("jaeger tracer not initialized")
	}

	return m.tracer.InjectTraceHeaders(ctx, headers)
}

// ExtractTraceContext extracts trace context from headers
func (m *JaegerManager) ExtractTraceContext(ctx context.Context, headers map[string]string) (*SpanContext, error) {
	if m.tracer == nil {
		return nil, errors.New("jaeger tracer not initialized")
	}

	// Create new context with headers
	for key, value := range headers {
		ctx = context.WithValue(ctx, key, value)
	}

	return m.tracer.ExtractSpanContext(ctx)
}

// TraceHTTP traces HTTP requests
func (m *JaegerManager) TraceHTTP(ctx context.Context, method, url string, headers map[string]string) (Span, error) {
	if m.tracer == nil {
		return nil, errors.New("jaeger tracer not initialized")
	}

	span, err := m.tracer.StartSpan(ctx, "http-request")
	if err != nil {
		return nil, fmt.Errorf("failed to start HTTP span: %w", err)
	}

	// Set HTTP tags
	tags := map[string]interface{}{
		"http.method": method,
		"http.url":    url,
		"component":   "http-client",
	}

	err = span.SetTags(tags)
	if err != nil {
		span.Finish()
		return nil, fmt.Errorf("failed to set HTTP tags: %w", err)
	}

	m.metrics.SpansCreated++
	return span, nil
}

// TraceDatabase traces database operations
func (m *JaegerManager) TraceDatabase(ctx context.Context, operation, query string) (Span, error) {
	if m.tracer == nil {
		return nil, errors.New("jaeger tracer not initialized")
	}

	span, err := m.tracer.StartSpan(ctx, "database-operation")
	if err != nil {
		return nil, fmt.Errorf("failed to start database span: %w", err)
	}

	// Set database tags
	tags := map[string]interface{}{
		"db.operation": operation,
		"db.type":      "sql",
		"component":    "database",
	}

	// Only include query if it's not too long (for privacy)
	if len(query) <= 200 {
		tags["db.statement"] = query
	}

	err = span.SetTags(tags)
	if err != nil {
		span.Finish()
		return nil, fmt.Errorf("failed to set database tags: %w", err)
	}

	m.metrics.SpansCreated++
	return span, nil
}

// TraceService traces service-to-service calls
func (m *JaegerManager) TraceService(ctx context.Context, serviceName, operation string) (Span, error) {
	if m.tracer == nil {
		return nil, errors.New("jaeger tracer not initialized")
	}

	span, err := m.tracer.StartSpan(ctx, "service-call")
	if err != nil {
		return nil, fmt.Errorf("failed to start service span: %w", err)
	}

	// Set service tags
	tags := map[string]interface{}{
		"service.name":      serviceName,
		"service.operation": operation,
		"component":         "rpc",
	}

	err = span.SetTags(tags)
	if err != nil {
		span.Finish()
		return nil, fmt.Errorf("failed to set service tags: %w", err)
	}

	m.metrics.SpansCreated++
	return span, nil
}

// GetMetrics returns Jaeger metrics
func (m *JaegerManager) GetMetrics(ctx context.Context) (*JaegerMetrics, error) {
	if m.tracer == nil {
		return nil, errors.New("jaeger tracer not initialized")
	}

	// Get tracer metrics
	tracerMetrics, err := m.tracer.GetMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tracer metrics: %w", err)
	}

	// Combine with manager metrics
	combinedMetrics := &JaegerMetrics{
		SpansCreated:      m.metrics.SpansCreated,
		SpansFinished:     tracerMetrics.SpansFinished,
		SpansDropped:      tracerMetrics.SpansDropped,
		BatchesSent:       tracerMetrics.BatchesSent,
		BatchesFailed:     tracerMetrics.BatchesFailed,
		TracesAccepted:    tracerMetrics.TracesAccepted,
		TracesRejected:    tracerMetrics.TracesRejected,
		SamplingDecisions: tracerMetrics.SamplingDecisions,
		LastFlush:         tracerMetrics.LastFlush,
		LastError:         tracerMetrics.LastError,
		LastErrorTime:     tracerMetrics.LastErrorTime,
	}

	return combinedMetrics, nil
}

// Flush flushes pending spans
func (m *JaegerManager) Flush(ctx context.Context) error {
	if m.tracer == nil {
		return errors.New("jaeger tracer not initialized")
	}

	err := m.tracer.Flush(ctx)
	if err != nil {
		return fmt.Errorf("failed to flush tracer: %w", err)
	}

	m.metrics.LastFlush = time.Now()
	return nil
}

// HealthCheck performs health check on Jaeger tracer
func (m *JaegerManager) HealthCheck(ctx context.Context) error {
	if m.tracer == nil {
		return errors.New("jaeger tracer not initialized")
	}

	return m.tracer.HealthCheck(ctx)
}
