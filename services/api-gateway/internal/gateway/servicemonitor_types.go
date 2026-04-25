package gateway

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ServiceMonitorTLSConfig represents TLS configuration for ServiceMonitor
type ServiceMonitorTLSConfig struct {
	CertFile   string `json:"cert_file,omitempty"`
	KeyFile    string `json:"key_file,omitempty"`
	CAFile     string `json:"ca_file,omitempty"`
	SkipVerify bool   `json:"skip_verify"`
}

// ServiceMonitorConfig represents ServiceMonitor configuration
type ServiceMonitorConfig struct {
	Name                 string            `json:"name"`
	Namespace            string            `json:"namespace"`
	ServiceName          string            `json:"service_name"`
	Port                 int               `json:"port"`
	Path                 string            `json:"path"`
	Interval             string            `json:"interval"`
	ScrapeInterval       time.Duration     `json:"scrape_interval"`
	ScrapeTimeout        time.Duration     `json:"scrape_timeout"`
	HonorLabels          bool              `json:"honor_labels"`
	Scheme               string            `json:"scheme"`
	TLSConfig            *TLSConfig        `json:"tls_config,omitempty"`
	RelabelConfigs       []*RelabelConfig  `json:"relabel_configs,omitempty"`
	MetricRelabelConfigs []*RelabelConfig  `json:"metric_relabel_configs,omitempty"`
	SampleLimit          int               `json:"sample_limit"`
	TargetLabels         map[string]string `json:"target_labels,omitempty"`
	Targets              []*MonitorTarget  `json:"targets,omitempty"`
	Rules                []*MetricRule     `json:"rules,omitempty"`
	Labels               map[string]string `json:"labels,omitempty"`
}

// RelabelConfig represents relabeling configuration
type RelabelConfig struct {
	SourceLabels []string `json:"source_labels,omitempty"`
	Separator    string   `json:"separator,omitempty"`
	TargetLabel  string   `json:"target_label,omitempty"`
	Regex        string   `json:"regex,omitempty"`
	Replacement  string   `json:"replacement,omitempty"`
	Action       string   `json:"action"`
}

// AlertRule represents an alerting rule
type AlertRule struct {
	Name         string            `json:"name"`
	Expr         string            `json:"expr"`
	For          string            `json:"for"`
	Labels       map[string]string `json:"labels"`
	Annotations  map[string]string `json:"annotations"`
	AlertName    string            `json:"alert_name"`
	Description  string            `json:"description"`
	Severity     string            `json:"severity"`
	MetricName   string            `json:"metric_name"`
	LabelFilters map[string]string `json:"label_filters"`
	Threshold    float64           `json:"threshold"`
	Condition    string            `json:"condition"`
}

// AggregationRule represents metrics aggregation rule
type AggregationRule struct {
	Name     string   `json:"name"`
	Expr     string   `json:"expr"`
	Labels   []string `json:"labels,omitempty"`
	Interval string   `json:"interval"`
}

// RecordingRule represents a recording rule
type RecordingRule struct {
	Name   string            `json:"name"`
	Expr   string            `json:"expr"`
	Labels map[string]string `json:"labels,omitempty"`
}

// ServiceConfig represents a service configuration
type ServiceConfig struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Port      int    `json:"port"`
	Path      string `json:"path"`
}

// ScrapedMetrics represents scraped metrics data
type ScrapedMetrics struct {
	Target     string            `json:"target"`
	Timestamp  time.Time         `json:"timestamp"`
	Metrics    map[string]string `json:"metrics"`
	Labels     map[string]string `json:"labels"`
	SampleSize int64             `json:"sample_size"`
}

// ParsedMetrics represents parsed metrics
type ParsedMetrics struct {
	Metrics   []*MetricFamily   `json:"metrics"`
	Timestamp time.Time         `json:"timestamp"`
	Labels    map[string]string `json:"labels"`
}

// MetricFamily represents a metric family
type MetricFamily struct {
	Name    string    `json:"name"`
	Help    string    `json:"help"`
	Type    string    `json:"type"`
	Metrics []*Metric `json:"metrics"`
}

// Metric represents a single metric
type Metric struct {
	Name      string            `json:"name"`
	Value     float64           `json:"value"`
	Labels    map[string]string `json:"labels,omitempty"`
	Timestamp time.Time         `json:"timestamp,omitempty"`
	Type      string            `json:"type,omitempty"`
	Help      string            `json:"help,omitempty"`
}

// MonitorTarget represents a monitoring target
type MonitorTarget struct {
	ID          string            `json:"id"`
	URL         string            `json:"url"`
	Interval    time.Duration     `json:"interval"`
	Timeout     time.Duration     `json:"timeout"`
	Headers     map[string]string `json:"headers,omitempty"`
	MetricsPath string            `json:"metrics_path,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
}

// ScrapeResult represents scrape results
type ScrapeResult struct {
	Timestamp time.Time       `json:"timestamp"`
	Results   []*TargetResult `json:"results"`
	Total     int             `json:"total"`
	Success   int             `json:"success"`
	Failed    int             `json:"failed"`
}

// TargetResult represents target scrape result
type TargetResult struct {
	TargetID  string        `json:"target_id"`
	TargetURL string        `json:"target_url"`
	Success   bool          `json:"success"`
	Metrics   []*Metric     `json:"metrics,omitempty"`
	Error     string        `json:"error,omitempty"`
	Timestamp time.Time     `json:"timestamp"`
	Duration  time.Duration `json:"duration"`
}

// MetricRule represents metric processing rule
type MetricRule struct {
	NamePattern  string            `json:"name_pattern"`
	LabelFilters map[string]string `json:"label_filters"`
	Action       string            `json:"action"`
	NewName      string            `json:"new_name,omitempty"`
	AlertRule    *AlertRule        `json:"alert_rule,omitempty"`
}

// AlertStatus represents alert status
type AlertStatus struct {
	TotalAlerts    int64    `json:"total_alerts"`
	ActiveAlerts   int64    `json:"active_alerts"`
	ResolvedAlerts int64    `json:"resolved_alerts"`
	Alerts         []*Alert `json:"alerts"`
}

// ServiceMonitorAlert represents an alert
type ServiceMonitorAlert struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Severity     string    `json:"severity"`
	TargetID     string    `json:"target_id"`
	MetricName   string    `json:"metric_name"`
	CurrentValue float64   `json:"current_value"`
	Threshold    float64   `json:"threshold"`
	Condition    string    `json:"condition"`
	Status       string    `json:"status"`
	State        string    `json:"state"`
	Timestamp    time.Time `json:"timestamp"`
}

// Target represents a monitoring target
type Target struct {
	Labels    map[string]string `json:"labels"`
	Address   string            `json:"address"`
	Health    string            `json:"health"`
	LastError string            `json:"last_error,omitempty"`
}

// AggregatedMetrics represents aggregated metrics
type AggregatedMetrics struct {
	Metrics   []*MetricFamily   `json:"metrics"`
	Timestamp time.Time         `json:"timestamp"`
	Labels    map[string]string `json:"labels"`
}

// EvaluatedRule represents an evaluated recording rule
type EvaluatedRule struct {
	Name      string            `json:"name"`
	Expr      string            `json:"expr"`
	Labels    map[string]string `json:"labels"`
	Value     float64           `json:"value"`
	Timestamp time.Time         `json:"timestamp"`
}

// MonitorMetrics represents ServiceMonitor metrics
type MonitorMetrics struct {
	ScrapesTotal     int64         `json:"scrapes_total"`
	ScrapesFailed    int64         `json:"scrapes_failed"`
	ScrapesSucceeded int64         `json:"scrapes_succeeded"`
	ScrapeDuration   time.Duration `json:"scrape_duration"`
	LastScrape       time.Time     `json:"last_scrape"`
	TargetsUp        int64         `json:"targets_up"`
	TargetsDown      int64         `json:"targets_down"`
	TargetsAdded     int64         `json:"targets_added"`
	TargetsRemoved   int64         `json:"targets_removed"`
	ActiveTargets    int64         `json:"active_targets"`
	AlertsActive     int64         `json:"alerts_active"`
	AlertsFiring     int64         `json:"alerts_firing"`
	LastAlert        time.Time     `json:"last_alert"`
	LastError        string        `json:"last_error,omitempty"`
	LastErrorTime    time.Time     `json:"last_error_time,omitempty"`
}

// MultiServiceMetrics represents metrics from multiple services
type MultiServiceMetrics struct {
	Services  map[string]*ScrapedMetrics `json:"services"`
	Timestamp time.Time                  `json:"timestamp"`
	Labels    map[string]string          `json:"labels"`
}

// ServiceMonitor represents the ServiceMonitor interface
type ServiceMonitor interface {
	Configure(ctx context.Context, config *ServiceMonitorConfig) error
	ScrapeMetrics(ctx context.Context) (*ScrapedMetrics, error)
	ParseMetrics(ctx context.Context, rawMetrics string) (*ParsedMetrics, error)
	DiscoverTargets(ctx context.Context) ([]*Target, error)
	ConfigureAlerts(ctx context.Context, rules []*AlertRule) error
	EvaluateAlerts(ctx context.Context) ([]*Alert, error)
	ConfigureAggregations(ctx context.Context, rules []*AggregationRule) error
	GetAggregatedMetrics(ctx context.Context) (*AggregatedMetrics, error)
	ConfigureRecordingRules(ctx context.Context, rules []*RecordingRule) error
	EvaluateRecordingRules(ctx context.Context) ([]*EvaluatedRule, error)
	ExportMetrics(ctx context.Context, format string) (string, error)
	HealthCheck(ctx context.Context) error
	GetMonitorMetrics(ctx context.Context) (*MonitorMetrics, error)
	ConfigureMultiService(ctx context.Context, services []*ServiceConfig) error
	GetAllServiceMetrics(ctx context.Context) (*MultiServiceMetrics, error)
}

// ServiceMonitorManager represents the main ServiceMonitor manager
type ServiceMonitorManager struct {
	monitor ServiceMonitor
	config  *ServiceMonitorConfig
	metrics *MonitorMetrics
}

// NewServiceMonitorManager creates a new ServiceMonitor manager
func NewServiceMonitorManager(monitor ServiceMonitor, config *ServiceMonitorConfig) *ServiceMonitorManager {
	return &ServiceMonitorManager{
		monitor: monitor,
		config:  config,
		metrics: &MonitorMetrics{
			LastScrape: time.Now(),
		},
	}
}

// Configure configures the ServiceMonitor manager
func (m *ServiceMonitorManager) Configure(ctx context.Context, config *ServiceMonitorConfig) error {
	if config == nil {
		return errors.New("config cannot be nil")
	}

	m.config = config

	// Configure the underlying monitor
	err := m.monitor.Configure(ctx, config)
	if err != nil {
		return fmt.Errorf("failed to configure ServiceMonitor: %w", err)
	}

	return nil
}

// ScrapeMetrics scrapes metrics from the target
func (m *ServiceMonitorManager) ScrapeMetrics(ctx context.Context) (*ScrapedMetrics, error) {
	if m.monitor == nil {
		return nil, errors.New("ServiceMonitor not initialized")
	}

	start := time.Now()
	metrics, err := m.monitor.ScrapeMetrics(ctx)
	duration := time.Since(start)

	if err != nil {
		m.metrics.ScrapesFailed++
		m.metrics.LastError = err.Error()
		m.metrics.LastErrorTime = time.Now()
		return nil, fmt.Errorf("failed to scrape metrics: %w", err)
	}

	m.metrics.ScrapesTotal++
	m.metrics.ScrapeDuration = duration
	m.metrics.LastScrape = time.Now()

	return metrics, nil
}

// ParseMetrics parses raw metrics text
func (m *ServiceMonitorManager) ParseMetrics(ctx context.Context, rawMetrics string) (*ParsedMetrics, error) {
	if m.monitor == nil {
		return nil, errors.New("ServiceMonitor not initialized")
	}

	parsed, err := m.monitor.ParseMetrics(ctx, rawMetrics)
	if err != nil {
		return nil, fmt.Errorf("failed to parse metrics: %w", err)
	}

	return parsed, nil
}

// DiscoverTargets discovers monitoring targets
func (m *ServiceMonitorManager) DiscoverTargets(ctx context.Context) ([]*Target, error) {
	if m.monitor == nil {
		return nil, errors.New("ServiceMonitor not initialized")
	}

	targets, err := m.monitor.DiscoverTargets(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to discover targets: %w", err)
	}

	// Update target health counts
	for _, target := range targets {
		if target.Health == "up" {
			m.metrics.TargetsUp++
		} else {
			m.metrics.TargetsDown++
		}
	}

	return targets, nil
}

// ConfigureAlerts configures alerting rules
func (m *ServiceMonitorManager) ConfigureAlerts(ctx context.Context, rules []*AlertRule) error {
	if m.monitor == nil {
		return errors.New("ServiceMonitor not initialized")
	}

	return m.monitor.ConfigureAlerts(ctx, rules)
}

// EvaluateAlerts evaluates alerting rules
func (m *ServiceMonitorManager) EvaluateAlerts(ctx context.Context) ([]*Alert, error) {
	if m.monitor == nil {
		return nil, errors.New("ServiceMonitor not initialized")
	}

	alerts, err := m.monitor.EvaluateAlerts(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate alerts: %w", err)
	}

	// Update alert counts
	m.metrics.AlertsActive = int64(len(alerts))
	for _, alert := range alerts {
		if !alert.Resolved {
			m.metrics.AlertsFiring++
		}
	}

	if len(alerts) > 0 {
		m.metrics.LastAlert = time.Now()
	}

	return alerts, nil
}

// ConfigureAggregations configures metrics aggregation rules
func (m *ServiceMonitorManager) ConfigureAggregations(ctx context.Context, rules []*AggregationRule) error {
	if m.monitor == nil {
		return errors.New("ServiceMonitor not initialized")
	}

	return m.monitor.ConfigureAggregations(ctx, rules)
}

// GetAggregatedMetrics gets aggregated metrics
func (m *ServiceMonitorManager) GetAggregatedMetrics(ctx context.Context) (*AggregatedMetrics, error) {
	if m.monitor == nil {
		return nil, errors.New("ServiceMonitor not initialized")
	}

	return m.monitor.GetAggregatedMetrics(ctx)
}

// ConfigureRecordingRules configures recording rules
func (m *ServiceMonitorManager) ConfigureRecordingRules(ctx context.Context, rules []*RecordingRule) error {
	if m.monitor == nil {
		return errors.New("ServiceMonitor not initialized")
	}

	return m.monitor.ConfigureRecordingRules(ctx, rules)
}

// EvaluateRecordingRules evaluates recording rules
func (m *ServiceMonitorManager) EvaluateRecordingRules(ctx context.Context) ([]*EvaluatedRule, error) {
	if m.monitor == nil {
		return nil, errors.New("ServiceMonitor not initialized")
	}

	return m.monitor.EvaluateRecordingRules(ctx)
}

// ExportMetrics exports metrics in specified format
func (m *ServiceMonitorManager) ExportMetrics(ctx context.Context, format string) (string, error) {
	if m.monitor == nil {
		return "", errors.New("ServiceMonitor not initialized")
	}

	return m.monitor.ExportMetrics(ctx, format)
}

// GetMonitorMetrics returns ServiceMonitor metrics
func (m *ServiceMonitorManager) GetMonitorMetrics(ctx context.Context) (*MonitorMetrics, error) {
	if m.monitor == nil {
		return nil, errors.New("ServiceMonitor not initialized")
	}

	// Get monitor metrics
	_, err := m.monitor.GetMonitorMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get monitor metrics: %w", err)
	}

	// Combine with manager metrics
	combinedMetrics := &MonitorMetrics{
		ScrapesTotal:   m.metrics.ScrapesTotal,
		ScrapesFailed:  m.metrics.ScrapesFailed,
		ScrapeDuration: m.metrics.ScrapeDuration,
		LastScrape:     m.metrics.LastScrape,
		TargetsUp:      m.metrics.TargetsUp,
		TargetsDown:    m.metrics.TargetsDown,
		AlertsActive:   m.metrics.AlertsActive,
		AlertsFiring:   m.metrics.AlertsFiring,
		LastAlert:      m.metrics.LastAlert,
		LastError:      m.metrics.LastError,
		LastErrorTime:  m.metrics.LastErrorTime,
	}

	return combinedMetrics, nil
}

// HealthCheck performs health check on ServiceMonitor
func (m *ServiceMonitorManager) HealthCheck(ctx context.Context) error {
	if m.monitor == nil {
		return errors.New("ServiceMonitor not initialized")
	}

	return m.monitor.HealthCheck(ctx)
}

// ConfigureMultiService configures monitoring for multiple services
func (m *ServiceMonitorManager) ConfigureMultiService(ctx context.Context, services []*ServiceConfig) error {
	if m.monitor == nil {
		return errors.New("ServiceMonitor not initialized")
	}

	return m.monitor.ConfigureMultiService(ctx, services)
}

// GetAllServiceMetrics gets metrics from all configured services
func (m *ServiceMonitorManager) GetAllServiceMetrics(ctx context.Context) (*MultiServiceMetrics, error) {
	if m.monitor == nil {
		return nil, errors.New("ServiceMonitor not initialized")
	}

	return m.monitor.GetAllServiceMetrics(ctx)
}
