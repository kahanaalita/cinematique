package gateway

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ServiceMonitorImpl implements ServiceMonitor interface
type ServiceMonitorImpl struct {
	config      *ServiceMonitorConfig
	httpClient  *http.Client
	metrics     *MonitorMetrics
	targets     []*MonitorTarget
	mutex       sync.RWMutex
	isRunning   bool
	stopChannel chan struct{}
}

// NewServiceMonitor creates a new service monitor implementation
func NewServiceMonitor() *ServiceMonitorImpl {
	return &ServiceMonitorImpl{
		targets:     make([]*MonitorTarget, 0),
		metrics:     &MonitorMetrics{LastScrape: time.Now()},
		httpClient:  &http.Client{Timeout: time.Second * 10},
		stopChannel: make(chan struct{}),
	}
}

// Configure configures the service monitor
func (s *ServiceMonitorImpl) Configure(ctx context.Context, config *ServiceMonitorConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.config = config

	// Start background scraper
	if !s.isRunning {
		go s.scrapeLoop()
		s.isRunning = true
	}

	return nil
}

// AddTarget adds a monitoring target
func (s *ServiceMonitorImpl) AddTarget(ctx context.Context, target *MonitorTarget) error {
	if target == nil {
		return fmt.Errorf("target cannot be nil")
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.targets = append(s.targets, target)
	s.metrics.TargetsAdded++

	return nil
}

// RemoveTarget removes a monitoring target
func (s *ServiceMonitorImpl) RemoveTarget(ctx context.Context, targetID string) error {
	if targetID == "" {
		return fmt.Errorf("target ID cannot be empty")
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i, target := range s.targets {
		if target.ID == targetID {
			s.targets = append(s.targets[:i], s.targets[i+1:]...)
			s.metrics.TargetsRemoved++
			return nil
		}
	}

	return fmt.Errorf("target not found: %s", targetID)
}

// GetTargets returns all monitoring targets
func (s *ServiceMonitorImpl) GetTargets(ctx context.Context) ([]*MonitorTarget, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	targets := make([]*MonitorTarget, len(s.targets))
	copy(targets, s.targets)
	return targets, nil
}

// ScrapeMetrics scrapes metrics from all targets
func (s *ServiceMonitorImpl) ScrapeMetrics(ctx context.Context) (*ScrapeResult, error) {
	if s.config == nil {
		return nil, fmt.Errorf("monitor not configured")
	}

	s.mutex.RLock()
	targets := make([]*MonitorTarget, len(s.targets))
	copy(targets, s.targets)
	s.mutex.RUnlock()

	result := &ScrapeResult{
		Timestamp: time.Now(),
		Results:   make([]*TargetResult, 0),
		Total:     0,
		Success:   0,
		Failed:    0,
	}

	for _, target := range targets {
		targetResult, err := s.scrapeTarget(ctx, target)
		if err != nil {
			s.metrics.ScrapesFailed++
			result.Failed++

			targetResult = &TargetResult{
				TargetID:  target.ID,
				TargetURL: target.URL,
				Success:   false,
				Error:     err.Error(),
				Timestamp: time.Now(),
			}
		} else {
			s.metrics.ScrapesSucceeded++
			result.Success++
		}

		result.Results = append(result.Results, targetResult)
		result.Total++
	}

	s.metrics.LastScrape = time.Now()
	return result, nil
}

// scrapeTarget scrapes metrics from a single target
func (s *ServiceMonitorImpl) scrapeTarget(ctx context.Context, target *MonitorTarget) (*TargetResult, error) {
	// Build metrics URL
	metricsURL := target.URL
	if !strings.HasSuffix(metricsURL, "/metrics") {
		metricsURL += "/metrics"
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, "GET", metricsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	if target.Headers != nil {
		for k, v := range target.Headers {
			req.Header.Set(k, v)
		}
	}

	// Execute request
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to scrape target: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("target returned status %d: %s", resp.StatusCode, string(body))
	}

	// Read metrics data
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Парсинг метрик
	metrics, err := s.parseMetrics(string(body))
	if err != nil {
		return nil, fmt.Errorf("failed to parse metrics: %w", err)
	}

	// Apply metric rules
	if s.config.Rules != nil {
		metrics = s.applyRules(metrics, s.config.Rules)
	}

	return &TargetResult{
		TargetID:  target.ID,
		TargetURL: target.URL,
		Success:   true,
		Metrics:   metrics,
		Timestamp: time.Now(),
		Duration:  time.Since(time.Now()),
	}, nil
}

// parseMetrics parses Prometheus metrics format
func (s *ServiceMonitorImpl) parseMetrics(data string) ([]*Metric, error) {
	var metrics []*Metric

	lines := strings.Split(data, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip comments and empty lines
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Парсинг строки метрики
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		metricName := parts[0]
		valueStr := parts[1]

		// Парсинг значения
		value, err := strconv.ParseFloat(valueStr, 64)
		if err != nil {
			continue // Skip invalid values
		}

		// Extract labels from metric name
		name, labels := s.extractLabels(metricName)

		metric := &Metric{
			Name:      name,
			Value:     value,
			Labels:    labels,
			Timestamp: time.Now(),
			Type:      "gauge", // Default type
		}

		metrics = append(metrics, metric)
	}

	return metrics, nil
}

// extractLabels extracts labels from metric name
func (s *ServiceMonitorImpl) extractLabels(metricName string) (string, map[string]string) {
	labels := make(map[string]string)
	name := metricName

	if strings.Contains(metricName, "{") && strings.Contains(metricName, "}") {
		start := strings.Index(metricName, "{")
		end := strings.Index(metricName, "}")

		if start > 0 && end > start {
			name = metricName[:start]
			labelsStr := metricName[start+1 : end]

			// Parse labels
			labelPairs := strings.Split(labelsStr, ",")
			for _, pair := range labelPairs {
				kv := strings.SplitN(pair, "=", 2)
				if len(kv) == 2 {
					key := strings.TrimSpace(kv[0])
					value := strings.Trim(kv[1], `"`)
					labels[key] = value
				}
			}
		}
	}

	return name, labels
}

// applyRules applies metric rules
func (s *ServiceMonitorImpl) applyRules(metrics []*Metric, rules []*MetricRule) []*Metric {
	var filtered []*Metric

	for _, metric := range metrics {
		keep := true

		for _, rule := range rules {
			if s.matchesRule(metric, rule) {
				switch rule.Action {
				case "drop":
					keep = false
				case "keep":
					keep = true
				case "rename":
					if rule.NewName != "" {
						metric.Name = rule.NewName
					}
				}
			}
		}

		if keep {
			filtered = append(filtered, metric)
		}
	}

	return filtered
}

// matchesRule checks if metric matches rule
func (s *ServiceMonitorImpl) matchesRule(metric *Metric, rule *MetricRule) bool {
	// Check name pattern
	if rule.NamePattern != "" {
		if !strings.Contains(metric.Name, rule.NamePattern) {
			return false
		}
	}

	// Check label filters
	for key, value := range rule.LabelFilters {
		if metricValue, exists := metric.Labels[key]; !exists || metricValue != value {
			return false
		}
	}

	return true
}

// GetMetrics returns monitor metrics
func (s *ServiceMonitorImpl) GetMetrics(ctx context.Context) (*MonitorMetrics, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	metrics := *s.metrics
	metrics.ActiveTargets = int64(len(s.targets))
	return &metrics, nil
}

// HealthCheck performs health check
func (s *ServiceMonitorImpl) HealthCheck(ctx context.Context) error {
	s.mutex.RLock()
	config := s.config
	targets := s.targets
	s.mutex.RUnlock()

	if config == nil {
		return fmt.Errorf("monitor not configured")
	}

	if len(targets) == 0 {
		return fmt.Errorf("no targets configured")
	}

	// Check if we can scrape at least one target
	for _, target := range targets {
		ctx, cancel := context.WithTimeout(ctx, time.Second*5)
		defer cancel()

		_, err := s.scrapeTarget(ctx, target)
		if err == nil {
			return nil // At least one target is healthy
		}
	}

	return fmt.Errorf("all targets are unhealthy")
}

// scrapeLoop runs background scraping
func (s *ServiceMonitorImpl) scrapeLoop() {
	if s.config == nil || s.config.ScrapeInterval <= 0 {
		return
	}

	ticker := time.NewTicker(s.config.ScrapeInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopChannel:
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*30)
			s.ScrapeMetrics(ctx)
			cancel()
		}
	}
}

// ExportMetrics exports metrics in Prometheus format
func (s *ServiceMonitorImpl) ExportMetrics(ctx context.Context) (string, error) {
	result, err := s.ScrapeMetrics(ctx)
	if err != nil {
		return "", err
	}

	var builder strings.Builder

	for _, targetResult := range result.Results {
		if !targetResult.Success {
			continue
		}

		for _, metric := range targetResult.Metrics {
			// Build metric line
			line := metric.Name

			// Add labels
			if len(metric.Labels) > 0 {
				var labelPairs []string
				for k, v := range metric.Labels {
					labelPairs = append(labelPairs, fmt.Sprintf(`%s="%s"`, k, v))
				}
				line += "{" + strings.Join(labelPairs, ",") + "}"
			}

			line += fmt.Sprintf(" %.6f", metric.Value)

			if metric.Help != "" {
				builder.WriteString(fmt.Sprintf("# HELP %s %s\n", metric.Name, metric.Help))
			}
			if metric.Type != "" {
				builder.WriteString(fmt.Sprintf("# TYPE %s %s\n", metric.Name, metric.Type))
			}
			builder.WriteString(line + "\n")
		}
	}

	return builder.String(), nil
}

// GetAlertStatus returns alert status
func (s *ServiceMonitorImpl) GetAlertStatus(ctx context.Context) (*AlertStatus, error) {
	result, err := s.ScrapeMetrics(ctx)
	if err != nil {
		return nil, err
	}

	status := &AlertStatus{
		TotalAlerts:    0,
		ActiveAlerts:   0,
		ResolvedAlerts: 0,
		Alerts:         make([]*Alert, 0),
	}

	if s.config.Rules == nil {
		return status, nil
	}

	// Check alert rules
	for _, rule := range s.config.Rules {
		if rule.AlertRule == nil {
			continue
		}

		alertRule := rule.AlertRule

		for _, targetResult := range result.Results {
			if !targetResult.Success {
				continue
			}

			for _, metric := range targetResult.Metrics {
				if s.matchesRule(metric, &MetricRule{
					NamePattern:  alertRule.MetricName,
					LabelFilters: alertRule.LabelFilters,
				}) {
					// Evaluate alert condition
					triggered := s.evaluateAlertCondition(metric, alertRule)

					alert := &Alert{
						Type:      alertRule.AlertName,
						Message:   fmt.Sprintf("%s: %s threshold exceeded", alertRule.MetricName, alertRule.Condition),
						Severity:  alertRule.Severity,
						Timestamp: time.Now(),
						Triggered: 1,
						Resolved:  !triggered,
					}

					if triggered {
						status.ActiveAlerts++
						status.Alerts = append(status.Alerts, alert)
					}
					status.TotalAlerts++
				}
			}
		}
	}

	return status, nil
}

// evaluateAlertCondition evaluates alert condition
func (s *ServiceMonitorImpl) evaluateAlertCondition(metric *Metric, rule *AlertRule) bool {
	switch rule.Condition {
	case "gt":
		return metric.Value > rule.Threshold
	case "lt":
		return metric.Value < rule.Threshold
	case "eq":
		return metric.Value == rule.Threshold
	case "ne":
		return metric.Value != rule.Threshold
	default:
		return false
	}
}

// Stop останавливает the service monitor
func (s *ServiceMonitorImpl) Stop(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.isRunning {
		close(s.stopChannel)
		s.isRunning = false
	}

	return nil
}
