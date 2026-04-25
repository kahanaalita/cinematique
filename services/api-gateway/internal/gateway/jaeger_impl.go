package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// JaegerTracerImpl implements JaegerTracer interface
type JaegerTracerImpl struct {
	config      *JaegerConfig
	spans       map[string]*JaegerSpanImpl
	mutex       sync.RWMutex
	metrics     *JaegerMetrics
	batchQueue  []*SpanData
	batchMutex  sync.Mutex
	httpClient  *http.Client
	isRunning   bool
	stopChannel chan struct{}
}

// JaegerSpanImpl implements Span interface
type JaegerSpanImpl struct {
	context    *SpanContext
	tags       map[string]interface{}
	logs       []LogEntry
	startTime  time.Time
	finishTime *time.Time
	finished   bool
	mutex      sync.RWMutex
	tracer     *JaegerTracerImpl
}

// NewJaegerTracer creates a new Jaeger tracer implementation
func NewJaegerTracer() *JaegerTracerImpl {
	return &JaegerTracerImpl{
		spans:       make(map[string]*JaegerSpanImpl),
		metrics:     &JaegerMetrics{LastFlush: time.Now()},
		batchQueue:  make([]*SpanData, 0),
		httpClient:  &http.Client{Timeout: time.Second * 10},
		stopChannel: make(chan struct{}),
	}
}

// Configure configures the Jaeger tracer
func (j *JaegerTracerImpl) Configure(ctx context.Context, config *JaegerConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	j.mutex.Lock()
	defer j.mutex.Unlock()

	j.config = config

	// Start background batch processor
	if !j.isRunning {
		go j.batchProcessor()
		j.isRunning = true
	}

	return nil
}

// StartSpan starts a new span
func (j *JaegerTracerImpl) StartSpan(ctx context.Context, operationName string) (Span, error) {
	if j.config == nil {
		return nil, fmt.Errorf("tracer not configured")
	}

	spanID := generateSpanID()
	traceID := generateTraceID()

	spanCtx := &SpanContext{
		TraceID: traceID,
		SpanID:  spanID,
		Flags:   1,
		Baggage: make(map[string]string),
		Sampled: j.shouldSample(traceID),
	}

	span := &JaegerSpanImpl{
		context:   spanCtx,
		tags:      make(map[string]interface{}),
		logs:      make([]LogEntry, 0),
		startTime: time.Now(),
		tracer:    j,
	}

	j.mutex.Lock()
	j.spans[spanID] = span
	j.metrics.SpansCreated++
	j.mutex.Unlock()

	return span, nil
}

// StartChildSpan starts a child span
func (j *JaegerTracerImpl) StartChildSpan(ctx context.Context, operationName string, parent Span) (Span, error) {
	if j.config == nil {
		return nil, fmt.Errorf("tracer not configured")
	}

	parentSpan, ok := parent.(*JaegerSpanImpl)
	if !ok {
		return nil, fmt.Errorf("invalid parent span type")
	}

	spanID := generateSpanID()

	spanCtx := &SpanContext{
		TraceID:  parentSpan.context.TraceID,
		SpanID:   spanID,
		ParentID: parentSpan.context.SpanID,
		Flags:    parentSpan.context.Flags,
		Baggage:  make(map[string]string),
		Sampled:  parentSpan.context.Sampled,
	}

	// Copy baggage from parent
	for k, v := range parentSpan.context.Baggage {
		spanCtx.Baggage[k] = v
	}

	span := &JaegerSpanImpl{
		context:   spanCtx,
		tags:      make(map[string]interface{}),
		logs:      make([]LogEntry, 0),
		startTime: time.Now(),
		tracer:    j,
	}

	j.mutex.Lock()
	j.spans[spanID] = span
	j.metrics.SpansCreated++
	j.mutex.Unlock()

	return span, nil
}

// InjectSpanContext injects span context into context
func (j *JaegerTracerImpl) InjectSpanContext(ctx context.Context, spanCtx *SpanContext) (context.Context, error) {
	if spanCtx == nil {
		return ctx, fmt.Errorf("span context cannot be nil")
	}

	// Store in context
	ctx = context.WithValue(ctx, "jaeger-trace-id", spanCtx.TraceID)
	ctx = context.WithValue(ctx, "jaeger-span-id", spanCtx.SpanID)
	ctx = context.WithValue(ctx, "jaeger-parent-id", spanCtx.ParentID)
	ctx = context.WithValue(ctx, "jaeger-sampled", spanCtx.Sampled)

	// Store baggage
	for k, v := range spanCtx.Baggage {
		ctx = context.WithValue(ctx, fmt.Sprintf("jaeger-baggage-%s", k), v)
	}

	return ctx, nil
}

// ExtractSpanContext extracts span context from context
func (j *JaegerTracerImpl) ExtractSpanContext(ctx context.Context) (*SpanContext, error) {
	traceID, ok := ctx.Value("jaeger-trace-id").(string)
	if !ok {
		return nil, fmt.Errorf("no trace ID in context")
	}

	spanID, ok := ctx.Value("jaeger-span-id").(string)
	if !ok {
		return nil, fmt.Errorf("no span ID in context")
	}

	parentID, _ := ctx.Value("jaeger-parent-id").(string)
	sampled, _ := ctx.Value("jaeger-sampled").(bool)

	spanCtx := &SpanContext{
		TraceID:  traceID,
		SpanID:   spanID,
		ParentID: parentID,
		Sampled:  sampled,
		Baggage:  make(map[string]string),
	}

	// Extract baggage from known keys
	if baggageUserID, ok := ctx.Value("jaeger-baggage-user-id").(string); ok {
		spanCtx.Baggage["user-id"] = baggageUserID
	}
	if baggageRole, ok := ctx.Value("jaeger-baggage-user-role").(string); ok {
		spanCtx.Baggage["user-role"] = baggageRole
	}

	return spanCtx, nil
}

// InjectTraceHeaders injects trace headers
func (j *JaegerTracerImpl) InjectTraceHeaders(ctx context.Context, headers map[string]string) error {
	spanCtx, err := j.ExtractSpanContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to extract span context: %w", err)
	}

	headers["uber-trace-id"] = fmt.Sprintf("%s:%s:%s:%d",
		spanCtx.TraceID, spanCtx.SpanID, spanCtx.ParentID, spanCtx.Flags)

	return nil
}

// ConfigureSampling configures sampling
func (j *JaegerTracerImpl) ConfigureSampling(ctx context.Context, config *SamplingConfig) error {
	if j.config == nil {
		return fmt.Errorf("tracer not configured")
	}

	j.mutex.Lock()
	defer j.mutex.Unlock()

	j.config.SamplingType = config.Type
	j.config.SamplingParam = config.Param

	return nil
}

// ShouldSample determines if a trace should be sampled
func (j *JaegerTracerImpl) ShouldSample(traceID string) bool {
	if j.config == nil {
		return false
	}

	switch j.config.SamplingType {
	case "constant":
		return j.config.SamplingParam > 0.5
	case "probabilistic":
		// Better hash-based sampling for testing
		hash := 0
		for i, char := range traceID {
			hash += int(char) * (i + 1)
		}
		return float64(hash%1000) < (j.config.SamplingParam * 1000)
	default:
		return true
	}
}

// SendBatch sends a batch of spans
func (j *JaegerTracerImpl) SendBatch(ctx context.Context, batch *SpanBatch) error {
	if j.config == nil {
		return fmt.Errorf("tracer not configured")
	}

	if j.config.CollectorEndpoint == "" {
		return fmt.Errorf("no collector endpoint configured")
	}

	// Convert to JSON
	data, err := json.Marshal(batch)
	if err != nil {
		return fmt.Errorf("failed to marshal batch: %w", err)
	}

	// Send to collector
	url := fmt.Sprintf("%s/api/v1/spans", j.config.CollectorEndpoint)
	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(string(data)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := j.httpClient.Do(req)
	if err != nil {
		j.metrics.BatchesFailed++
		j.metrics.LastError = err.Error()
		j.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("failed to send batch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		j.metrics.BatchesFailed++
		body, _ := io.ReadAll(resp.Body)
		j.metrics.LastError = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body))
		j.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("collector returned status %d", resp.StatusCode)
	}

	j.metrics.BatchesSent++
	j.metrics.LastFlush = time.Now()

	return nil
}

// Flush flushes pending spans
func (j *JaegerTracerImpl) Flush(ctx context.Context) error {
	j.batchMutex.Lock()
	pending := make([]*SpanData, len(j.batchQueue))
	copy(pending, j.batchQueue)
	j.batchQueue = j.batchQueue[:0]
	j.batchMutex.Unlock()

	if len(pending) == 0 {
		return nil
	}

	// Create batch
	process := &Process{
		ServiceName: j.config.ServiceName,
		Tags:        j.config.Tags,
	}

	batch := &SpanBatch{
		Process: process,
		Spans:   pending,
	}

	return j.SendBatch(ctx, batch)
}

// GetMetrics returns tracer metrics
func (j *JaegerTracerImpl) GetMetrics(ctx context.Context) (*JaegerMetrics, error) {
	j.mutex.RLock()
	defer j.mutex.RUnlock()

	metrics := *j.metrics
	return &metrics, nil
}

// HealthCheck performs health check
func (j *JaegerTracerImpl) HealthCheck(ctx context.Context) error {
	if j.config == nil {
		return fmt.Errorf("tracer not configured")
	}

	if j.config.CollectorEndpoint == "" {
		return fmt.Errorf("no collector endpoint configured")
	}

	// Simple health check - try to reach collector
	url := fmt.Sprintf("%s/", j.config.CollectorEndpoint)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := j.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return fmt.Errorf("collector unhealthy: status %d", resp.StatusCode)
	}

	return nil
}

// batchProcessor processes span batches in background
func (j *JaegerTracerImpl) batchProcessor() {
	ticker := time.NewTicker(time.Second * 5) // Default batch interval
	defer ticker.Stop()

	for {
		select {
		case <-j.stopChannel:
			// Flush remaining spans before exit
			j.Flush(context.Background())
			return
		case <-ticker.C:
			j.Flush(context.Background())
		}
	}
}

// shouldSample determines if a trace should be sampled
func (j *JaegerTracerImpl) shouldSample(traceID string) bool {
	j.mutex.RLock()
	defer j.mutex.RUnlock()

	return j.ShouldSample(traceID)
}

// generateTraceID generates a trace ID
func generateTraceID() string {
	return fmt.Sprintf("%x", time.Now().UnixNano())
}

// generateSpanID generates a span ID
func generateSpanID() string {
	return fmt.Sprintf("%x", time.Now().UnixNano()+int64(time.Now().Nanosecond()))
}

// Span implementation methods

// SetTags sets tags for the span
func (s *JaegerSpanImpl) SetTags(tags map[string]interface{}) error {
	if s.finished {
		return fmt.Errorf("span already finished")
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	for k, v := range tags {
		s.tags[k] = v
	}

	return nil
}

// Log adds logs to the span
func (s *JaegerSpanImpl) Log(logs []LogEntry) error {
	if s.finished {
		return fmt.Errorf("span already finished")
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.logs = append(s.logs, logs...)
	return nil
}

// SetBaggageItem sets a baggage item
func (s *JaegerSpanImpl) SetBaggageItem(key, value string) error {
	if s.finished {
		return fmt.Errorf("span already finished")
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.context.Baggage[key] = value
	return nil
}

// GetBaggageItem gets a baggage item
func (s *JaegerSpanImpl) GetBaggageItem(key string) (string, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	value, exists := s.context.Baggage[key]
	if !exists {
		return "", fmt.Errorf("baggage item not found: %s", key)
	}

	return value, nil
}

// Finish finishes the span
func (s *JaegerSpanImpl) Finish() error {
	if s.finished {
		return fmt.Errorf("span already finished")
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	now := time.Now()
	s.finishTime = &now
	s.finished = true

	// Convert to SpanData and queue for batch processing
	spanData := &SpanData{
		TraceID:       s.context.TraceID,
		SpanID:        s.context.SpanID,
		ParentSpanID:  s.context.ParentID,
		OperationName: "operation", // Could be passed in constructor
		StartTime:     s.startTime,
		Duration:      now.Sub(s.startTime),
		Tags:          make(map[string]string),
		Logs:          s.logs,
		Status:        "ok",
	}

	// Convert tags to strings
	for k, v := range s.tags {
		spanData.Tags[k] = fmt.Sprintf("%v", v)
	}

	// Add to batch queue
	s.tracer.batchMutex.Lock()
	s.tracer.batchQueue = append(s.tracer.batchQueue, spanData)
	s.tracer.batchMutex.Unlock()

	s.tracer.mutex.Lock()
	s.tracer.metrics.SpansFinished++
	delete(s.tracer.spans, s.context.SpanID)
	s.tracer.mutex.Unlock()

	return nil
}

// Context returns the span context
func (s *JaegerSpanImpl) Context() *SpanContext {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.context
}
