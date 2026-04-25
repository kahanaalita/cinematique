package gateway

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// LoadScenario represents a load test scenario
type LoadScenario struct {
	Name      string            `json:"name"`
	Weight    int               `json:"weight"`
	Requests  []*LoadRequest    `json:"requests"`
	ThinkTime time.Duration     `json:"think_time"`
	Timeout   time.Duration     `json:"timeout"`
	Headers   map[string]string `json:"headers,omitempty"`
}

// LoadRequest represents a single load test request
type LoadRequest struct {
	Method       string            `json:"method"`
	URL          string            `json:"url"`
	Headers      map[string]string `json:"headers,omitempty"`
	Body         string            `json:"body,omitempty"`
	Timeout      time.Duration     `json:"timeout"`
	ExpectStatus []int             `json:"expect_status"`
}

// LoadTestMetrics represents load test metrics
type LoadTestMetrics struct {
	TotalRequests      int64           `json:"total_requests"`
	SuccessfulRequests int64           `json:"successful_requests"`
	FailedRequests     int64           `json:"failed_requests"`
	TotalLatency       time.Duration   `json:"total_latency"`
	MinLatency         time.Duration   `json:"min_latency"`
	MaxLatency         time.Duration   `json:"max_latency"`
	AvgLatency         time.Duration   `json:"avg_latency"`
	P50Latency         time.Duration   `json:"p50_latency"`
	P95Latency         time.Duration   `json:"p95_latency"`
	P99Latency         time.Duration   `json:"p99_latency"`
	RequestsPerSecond  float64         `json:"requests_per_second"`
	SuccessRate        float64         `json:"success_rate"`
	ErrorRate          float64         `json:"error_rate"`
	Latencies          []time.Duration `json:"latencies"`
	StartTime          time.Time       `json:"start_time"`
}

// TestStats represents test statistics
type TestStats struct {
	TotalRequests      int64         `json:"total_requests"`
	SuccessfulRequests int64         `json:"successful_requests"`
	FailedRequests     int64         `json:"failed_requests"`
	RequestsPerSecond  float64       `json:"requests_per_second"`
	SuccessRate        float64       `json:"success_rate"`
	ErrorRate          float64       `json:"error_rate"`
	AvgLatency         time.Duration `json:"avg_latency"`
	MinLatency         time.Duration `json:"min_latency"`
	MaxLatency         time.Duration `json:"max_latency"`
	P50Latency         time.Duration `json:"p50_latency"`
	P95Latency         time.Duration `json:"p95_latency"`
	P99Latency         time.Duration `json:"p99_latency"`
}

// LoadTestAuthConfig represents authentication configuration for load tests
type LoadTestAuthConfig struct {
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Token    string `json:"token,omitempty"`
	Type     string `json:"type,omitempty"` // basic, bearer, oauth2
}

// Threshold represents performance threshold
type Threshold struct {
	Metric     string        `json:"metric"`
	Threshold  string        `json:"threshold"`
	AbortOn    bool          `json:"abort_on"`
	DelayAbort time.Duration `json:"delay_abort"`
}

// HTTPScenario represents HTTP load test scenario
type HTTPScenario struct {
	Name         string            `json:"name"`
	Method       string            `json:"method"`
	URL          string            `json:"url"`
	Headers      map[string]string `json:"headers,omitempty"`
	Body         string            `json:"body,omitempty"`
	Weight       int               `json:"weight"` // Weight for scenario selection
	ThinkTime    time.Duration     `json:"think_time"`
	Timeout      time.Duration     `json:"timeout"`
	ExpectStatus []int             `json:"expect_status"`
}

// LocustTask represents Locust task configuration
type LocustTask struct {
	Name     string        `json:"name"`
	Weight   int           `json:"weight"`
	Function string        `json:"function"`
	MinWait  time.Duration `json:"min_wait"`
	MaxWait  time.Duration `json:"max_wait"`
}

// WebInterfaceConfig represents web interface configuration
type WebInterfaceConfig struct {
	Host       string      `json:"host"`
	Port       int         `json:"port"`
	Auth       *AuthConfig `json:"auth,omitempty"`
	StatsURL   string      `json:"stats_url"`
	SwaggerURL string      `json:"swagger_url"`
}

// DistributedConfig represents distributed load testing configuration
type DistributedConfig struct {
	Master      string        `json:"master"`
	Workers     []string      `json:"workers"`
	Mode        string        `json:"mode"` // distributed, master, worker
	SyncTimeout time.Duration `json:"sync_timeout"`
	Heartbeat   time.Duration `json:"heartbeat"`
}

// CustomMetric represents custom metric definition
type CustomMetric struct {
	Name        string `json:"name"`
	Type        string `json:"type"` // counter, gauge, rate, trend
	Description string `json:"description"`
	Unit        string `json:"unit"`
}

// ReportConfig represents report generation configuration
type ReportConfig struct {
	Format        string `json:"format"` // html, json, csv
	Output        string `json:"output"`
	IncludeCharts bool   `json:"include_charts"`
	IncludeLogs   bool   `json:"include_logs"`
}

// BenchmarkConfig represents benchmark configuration
type BenchmarkConfig struct {
	BaseURL     string          `json:"base_url"`
	Scenarios   []string        `json:"scenarios"`
	Durations   []time.Duration `json:"durations"`
	UserCounts  []int           `json:"user_counts"`
	Metrics     []string        `json:"metrics"`
	CompareWith string          `json:"compare_with,omitempty"`
}

// ThresholdResult represents threshold evaluation result
type ThresholdResult struct {
	Metric      string    `json:"metric"`
	Threshold   string    `json:"threshold"`
	Passed      bool      `json:"passed"`
	Actual      string    `json:"actual"`
	EvaluatedAt time.Time `json:"evaluated_at"`
}

// TestError represents test error
type TestError struct {
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	Scenario  string    `json:"scenario,omitempty"`
	Request   string    `json:"request,omitempty"`
	Response  string    `json:"response,omitempty"`
}

// BenchmarkResults represents benchmark results
type BenchmarkResults struct {
	Name        string                       `json:"name"`
	StartTime   time.Time                    `json:"start_time"`
	EndTime     time.Time                    `json:"end_time"`
	Scenarios   map[string]*TestResult       `json:"scenarios"`
	Comparisons map[string]*ComparisonResult `json:"comparisons,omitempty"`
	Summary     *BenchmarkSummary            `json:"summary"`
}

// ComparisonResult represents benchmark comparison result
type ComparisonResult struct {
	Metric        string  `json:"metric"`
	CurrentValue  float64 `json:"current_value"`
	PreviousValue float64 `json:"previous_value"`
	PercentChange float64 `json:"percent_change"`
	Improvement   bool    `json:"improvement"`
	Significance  string  `json:"significance"` // significant, minor, none
}

// BenchmarkSummary represents benchmark summary
type BenchmarkSummary struct {
	TotalTests      int      `json:"total_tests"`
	PassedTests     int      `json:"passed_tests"`
	FailedTests     int      `json:"failed_tests"`
	Improvements    int      `json:"improvements"`
	Regressions     int      `json:"regressions"`
	OverallScore    float64  `json:"overall_score"`
	Recommendations []string `json:"recommendations"`
}

// LoadTester represents load testing interface
type LoadTester interface {
	Configure(ctx context.Context, config *LoadTestConfig) error
	SetupHTTPScenarios(ctx context.Context, scenarios []*HTTPScenario) error
	SetThresholds(ctx context.Context, thresholds []*Threshold) error
	GetMetrics(ctx context.Context) (*LoadTestMetrics, error)
	RunTest(ctx context.Context) (*TestResult, error)
	SetupLocustTasks(ctx context.Context, tasks []*LocustTask) error
	SetupWebInterface(ctx context.Context, config *WebInterfaceConfig) error
	SetupDistributed(ctx context.Context, config *DistributedConfig) error
	SetupCustomMetrics(ctx context.Context, metrics []*CustomMetric) error
	GenerateReport(ctx context.Context, config *ReportConfig) (string, error)
	RunBenchmark(ctx context.Context, config *BenchmarkConfig) (*BenchmarkResults, error)
}

// LoadTestManager represents the main load test manager
type LoadTestManager struct {
	tester  LoadTester
	config  *LoadTestConfig
	metrics *LoadTestMetrics
}

// NewLoadTestManager creates a new load test manager
func NewLoadTestManager(tester LoadTester, config *LoadTestConfig) *LoadTestManager {
	return &LoadTestManager{
		tester:  tester,
		config:  config,
		metrics: &LoadTestMetrics{},
	}
}

// Configure configures the load test manager
func (m *LoadTestManager) Configure(ctx context.Context, config *LoadTestConfig) error {
	if config == nil {
		return errors.New("config cannot be nil")
	}

	m.config = config

	// Configure the underlying tester
	err := m.tester.Configure(ctx, config)
	if err != nil {
		return fmt.Errorf("failed to configure load tester: %w", err)
	}

	return nil
}

// SetupHTTPScenarios sets up HTTP test scenarios
func (m *LoadTestManager) SetupHTTPScenarios(ctx context.Context, scenarios []*HTTPScenario) error {
	if m.tester == nil {
		return errors.New("load tester not initialized")
	}

	return m.tester.SetupHTTPScenarios(ctx, scenarios)
}

// SetThresholds sets performance thresholds
func (m *LoadTestManager) SetThresholds(ctx context.Context, thresholds []*Threshold) error {
	if m.tester == nil {
		return errors.New("load tester not initialized")
	}

	return m.tester.SetThresholds(ctx, thresholds)
}

// GetMetrics returns current load test metrics
func (m *LoadTestManager) GetMetrics(ctx context.Context) (*LoadTestMetrics, error) {
	if m.tester == nil {
		return nil, errors.New("load tester not initialized")
	}

	metrics, err := m.tester.GetMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get metrics: %w", err)
	}

	m.metrics = metrics
	return metrics, nil
}

// RunTest executes the load test
func (m *LoadTestManager) RunTest(ctx context.Context) (*TestResult, error) {
	if m.tester == nil {
		return nil, errors.New("load tester not initialized")
	}

	result, err := m.tester.RunTest(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to run test: %w", err)
	}

	return result, nil
}

// SetupLocustTasks sets up Locust tasks
func (m *LoadTestManager) SetupLocustTasks(ctx context.Context, tasks []*LocustTask) error {
	if m.tester == nil {
		return errors.New("load tester not initialized")
	}

	return m.tester.SetupLocustTasks(ctx, tasks)
}

// SetupWebInterface sets up web interface for monitoring
func (m *LoadTestManager) SetupWebInterface(ctx context.Context, config *WebInterfaceConfig) error {
	if m.tester == nil {
		return errors.New("load tester not initialized")
	}

	return m.tester.SetupWebInterface(ctx, config)
}

// SetupDistributed sets up distributed load testing
func (m *LoadTestManager) SetupDistributed(ctx context.Context, config *DistributedConfig) error {
	if m.tester == nil {
		return errors.New("load tester not initialized")
	}

	return m.tester.SetupDistributed(ctx, config)
}

// SetupCustomMetrics sets up custom metrics
func (m *LoadTestManager) SetupCustomMetrics(ctx context.Context, metrics []*CustomMetric) error {
	if m.tester == nil {
		return errors.New("load tester not initialized")
	}

	return m.tester.SetupCustomMetrics(ctx, metrics)
}

// GenerateReport generates test report
func (m *LoadTestManager) GenerateReport(ctx context.Context, config *ReportConfig) (string, error) {
	if m.tester == nil {
		return "", errors.New("load tester not initialized")
	}

	return m.tester.GenerateReport(ctx, config)
}

// RunBenchmark runs performance benchmark
func (m *LoadTestManager) RunBenchmark(ctx context.Context, config *BenchmarkConfig) (*BenchmarkResults, error) {
	if m.tester == nil {
		return nil, errors.New("load tester not initialized")
	}

	return m.tester.RunBenchmark(ctx, config)
}

// GetLastMetrics returns the last retrieved metrics
func (m *LoadTestManager) GetLastMetrics() *LoadTestMetrics {
	return m.metrics
}

// ValidateConfig validates load test configuration
func (m *LoadTestManager) ValidateConfig(config *LoadTestConfig) error {
	if config == nil {
		return errors.New("config cannot be nil")
	}

	if config.ConcurrentUsers <= 0 {
		return errors.New("concurrent users must be greater than 0")
	}

	if config.TestDuration <= 0 {
		return errors.New("test duration must be greater than 0")
	}

	return nil
}
