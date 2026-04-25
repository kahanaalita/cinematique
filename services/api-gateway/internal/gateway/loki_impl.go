package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// LokiLoggerImpl implements LokiLogger interface
type LokiLoggerImpl struct {
	config      *LokiConfig
	httpClient  *http.Client
	batchQueue  []*LogEntry
	batchMutex  sync.Mutex
	metrics     *LokiMetrics
	isRunning   bool
	stopChannel chan struct{}
}

// NewLokiLogger creates a new Loki logger implementation
func NewLokiLogger() *LokiLoggerImpl {
	return &LokiLoggerImpl{
		batchQueue:  make([]*LogEntry, 0),
		metrics:     &LokiMetrics{LastFlush: time.Now()},
		httpClient:  &http.Client{Timeout: time.Second * 10},
		stopChannel: make(chan struct{}),
	}
}

// Configure configures the Loki logger
func (l *LokiLoggerImpl) Configure(ctx context.Context, config *LokiConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	l.config = config

	// Start background batch processor
	if !l.isRunning {
		go l.batchProcessor()
		l.isRunning = true
	}

	return nil
}

// WriteLog writes a log entry
func (l *LokiLoggerImpl) WriteLog(ctx context.Context, entry *LogEntry) error {
	if l.config == nil {
		return fmt.Errorf("logger not configured")
	}

	if entry == nil {
		return fmt.Errorf("log entry cannot be nil")
	}

	// Set timestamp if not provided
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now()
	}

	// Add default labels if not provided
	if entry.Labels == nil {
		entry.Labels = make(map[string]string)
	}

	if _, exists := entry.Labels["service"]; !exists && l.config.ServiceName != "" {
		entry.Labels["service"] = l.config.ServiceName
	}

	if _, exists := entry.Labels["level"]; !exists && entry.Level != "" {
		entry.Labels["level"] = entry.Level
	}

	// Add to batch queue
	l.batchMutex.Lock()
	l.batchQueue = append(l.batchQueue, entry)
	l.metrics.LogsWritten++
	l.batchMutex.Unlock()

	return nil
}

// WriteStructuredLog writes a structured log entry
func (l *LokiLoggerImpl) WriteStructuredLog(ctx context.Context, entry *StructuredLogEntry) error {
	if l.config == nil {
		return fmt.Errorf("logger not configured")
	}

	if entry == nil {
		return fmt.Errorf("structured log entry cannot be nil")
	}

	// Convert to LogEntry
	logEntry := &LogEntry{
		Timestamp: entry.Timestamp,
		Level:     entry.Level,
		Message:   entry.Message,
		Labels:    entry.Labels,
		Fields:    entry.Fields,
	}

	if logEntry.Timestamp.IsZero() {
		logEntry.Timestamp = time.Now()
	}

	return l.WriteLog(ctx, logEntry)
}

// WriteStream writes a stream of logs
func (l *LokiLoggerImpl) WriteStream(ctx context.Context, stream *LogStream) error {
	if l.config == nil {
		return fmt.Errorf("logger not configured")
	}

	if stream == nil {
		return fmt.Errorf("log stream cannot be nil")
	}

	// Write each entry in the stream
	for _, entry := range stream.Entries {
		err := l.WriteLog(ctx, &entry)
		if err != nil {
			return fmt.Errorf("failed to write stream entry: %w", err)
		}
	}

	return nil
}

// QueryLogs queries logs from Loki
func (l *LokiLoggerImpl) QueryLogs(ctx context.Context, query *LogQuery) (*LogQueryResult, error) {
	if l.config == nil {
		return nil, fmt.Errorf("logger not configured")
	}

	if l.config.QueryEndpoint == "" {
		return nil, fmt.Errorf("no query endpoint configured")
	}

	// Build query URL
	url := fmt.Sprintf("%s/loki/api/v1/query_range", l.config.QueryEndpoint)

	// Prepare query parameters
	params := buildQueryParams(query)

	// Create request
	req, err := http.NewRequestWithContext(ctx, "GET", url+"?"+params, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create query request: %w", err)
	}

	// Set headers
	if l.config.Username != "" && l.config.Password != "" {
		req.SetBasicAuth(l.config.Username, l.config.Password)
	}
	req.Header.Set("Accept", "application/json")

	// Execute request
	resp, err := l.httpClient.Do(req)
	if err != nil {
		l.metrics.QueriesFailed++
		l.metrics.LastError = err.Error()
		l.metrics.LastErrorTime = time.Now()
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		l.metrics.QueriesFailed++
		body, _ := io.ReadAll(resp.Body)
		l.metrics.LastError = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body))
		l.metrics.LastErrorTime = time.Now()
		return nil, fmt.Errorf("query failed with status %d", resp.StatusCode)
	}

	// Парсинг ответа
	var queryResult LokiQueryResponse
	err = json.NewDecoder(resp.Body).Decode(&queryResult)
	if err != nil {
		l.metrics.QueriesFailed++
		return nil, fmt.Errorf("failed to parse query response: %w", err)
	}

	l.metrics.QueriesExecuted++

	// Convert LokiQueryResponse to LogQueryResult
	result := &LogQueryResult{
		Status: queryResult.Status,
		Data: QueryData{
			ResultType: queryResult.Data.ResultType,
			Result:     make([]Result, 0),
		},
	}

	return result, nil
}

// GetMetrics returns logger metrics
func (l *LokiLoggerImpl) GetMetrics(ctx context.Context) (*LokiMetrics, error) {
	l.batchMutex.Lock()
	defer l.batchMutex.Unlock()

	metrics := *l.metrics
	metrics.QueueSize = int64(len(l.batchQueue))
	return &metrics, nil
}

// HealthCheck performs health check
func (l *LokiLoggerImpl) HealthCheck(ctx context.Context) error {
	if l.config == nil {
		return fmt.Errorf("logger not configured")
	}

	if l.config.PushEndpoint == "" && l.config.QueryEndpoint == "" {
		return fmt.Errorf("no endpoints configured")
	}

	// Try to reach push endpoint
	if l.config.PushEndpoint != "" {
		url := fmt.Sprintf("%s/ready", l.config.PushEndpoint)
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return fmt.Errorf("failed to create health check request: %w", err)
		}

		resp, err := l.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("push endpoint health check failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 500 {
			return fmt.Errorf("push endpoint unhealthy: status %d", resp.StatusCode)
		}
	}

	return nil
}

// Flush flushes pending logs
func (l *LokiLoggerImpl) Flush(ctx context.Context) error {
	l.batchMutex.Lock()
	pending := make([]*LogEntry, len(l.batchQueue))
	copy(pending, l.batchQueue)
	l.batchQueue = l.batchQueue[:0]
	l.batchMutex.Unlock()

	if len(pending) == 0 {
		return nil
	}

	return l.sendBatch(ctx, pending)
}

// batchProcessor processes log batches in background
func (l *LokiLoggerImpl) batchProcessor() {
	ticker := time.NewTicker(l.config.BatchInterval)
	defer ticker.Stop()

	for {
		select {
		case <-l.stopChannel:
			// Flush remaining logs before exit
			l.Flush(context.Background())
			return
		case <-ticker.C:
			l.Flush(context.Background())
		}
	}
}

// sendBatch sends a batch of logs to Loki
func (l *LokiLoggerImpl) sendBatch(ctx context.Context, logs []*LogEntry) error {
	if l.config == nil {
		return fmt.Errorf("logger not configured")
	}

	if l.config.PushEndpoint == "" {
		return fmt.Errorf("no push endpoint configured")
	}

	// Group logs by labels
	streams := make(map[string][]LokiLogEntry)

	for _, log := range logs {
		labels := buildLabelString(log.Labels)

		lokiEntry := LokiLogEntry{
			Timestamp: log.Timestamp.UnixNano(),
			Line:      buildLogLine(log),
		}

		streams[labels] = append(streams[labels], lokiEntry)
	}

	// Build Loki push request
	pushRequest := LokiPushRequest{
		Streams: make([]LokiStream, 0),
	}

	for labels, entries := range streams {
		stream := LokiStream{
			Stream: parseLabelString(labels),
			Values: make([][2]string, 0),
		}

		for _, entry := range entries {
			stream.Values = append(stream.Values, [2]string{
				fmt.Sprintf("%d", entry.Timestamp),
				entry.Line,
			})
		}

		pushRequest.Streams = append(pushRequest.Streams, stream)
	}

	// Convert to JSON
	data, err := json.Marshal(pushRequest)
	if err != nil {
		l.metrics.BatchesFailed++
		l.metrics.LastError = err.Error()
		l.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("failed to marshal push request: %w", err)
	}

	// Send to Loki
	url := fmt.Sprintf("%s/loki/api/v1/push", l.config.PushEndpoint)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(data))
	if err != nil {
		l.metrics.BatchesFailed++
		l.metrics.LastError = err.Error()
		l.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("failed to create push request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if l.config.Username != "" && l.config.Password != "" {
		req.SetBasicAuth(l.config.Username, l.config.Password)
	}

	resp, err := l.httpClient.Do(req)
	if err != nil {
		l.metrics.BatchesFailed++
		l.metrics.LastError = err.Error()
		l.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("failed to send batch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		l.metrics.BatchesFailed++
		body, _ := io.ReadAll(resp.Body)
		l.metrics.LastError = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body))
		l.metrics.LastErrorTime = time.Now()
		return fmt.Errorf("Loki returned status %d", resp.StatusCode)
	}

	l.metrics.BatchesSent++
	l.metrics.LastFlush = time.Now()

	return nil
}

// Helper functions

func buildLabelString(labels map[string]string) string {
	var parts []string
	for k, v := range labels {
		parts = append(parts, fmt.Sprintf("%s=\"%s\"", k, strings.ReplaceAll(v, "\"", "\\\"")))
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func parseLabelString(labelStr string) map[string]string {
	labels := make(map[string]string)

	// Remove braces
	labelStr = strings.Trim(labelStr, "{}")
	if labelStr == "" {
		return labels
	}

	// Split by comma but respect quoted values
	parts := strings.Split(labelStr, ",")
	for _, part := range parts {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			key := strings.TrimSpace(kv[0])
			value := strings.Trim(kv[1], "\"")
			value = strings.ReplaceAll(value, "\\\"", "\"")
			labels[key] = value
		}
	}

	return labels
}

func buildLogLine(entry *LogEntry) string {
	if entry.Message != "" && len(entry.Fields) == 0 {
		return entry.Message
	}

	// Build structured log
	logData := map[string]interface{}{
		"message":   entry.Message,
		"level":     entry.Level,
		"timestamp": entry.Timestamp.Format(time.RFC3339Nano),
	}

	// Add fields
	for k, v := range entry.Fields {
		logData[k] = v
	}

	data, _ := json.Marshal(logData)
	return string(data)
}

func buildQueryParams(query *LogQuery) string {
	params := []string{}

	if query.Query != "" {
		params = append(params, fmt.Sprintf("query=%s", query.Query))
	}

	if !query.Start.IsZero() {
		params = append(params, fmt.Sprintf("start=%d", query.Start.UnixNano()))
	}

	if !query.End.IsZero() {
		params = append(params, fmt.Sprintf("end=%d", query.End.UnixNano()))
	}

	if query.Limit > 0 {
		params = append(params, fmt.Sprintf("limit=%d", query.Limit))
	}

	if query.Direction != "" {
		params = append(params, fmt.Sprintf("direction=%s", query.Direction))
	}

	return strings.Join(params, "&")
}

// Loki API structures

type LokiPushRequest struct {
	Streams []LokiStream `json:"streams"`
}

type LokiStream struct {
	Stream map[string]string `json:"stream"`
	Values [][2]string       `json:"values"`
}

type LokiLogEntry struct {
	Timestamp int64  `json:"timestamp"`
	Line      string `json:"line"`
}

type LokiQueryResponse struct {
	Status string                `json:"status"`
	Data   LokiQueryResponseData `json:"data"`
}

type LokiQueryResponseData struct {
	ResultType string       `json:"resultType"`
	Result     []LokiResult `json:"result"`
}

type LokiResult struct {
	Stream LokiStream  `json:"stream"`
	Values [][2]string `json:"values"`
}
