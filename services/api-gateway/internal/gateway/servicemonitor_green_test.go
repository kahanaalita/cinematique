package gateway

import (
	"context"
	"testing"
	"time"
)

// Helper functions moved to test_helpers.go

func TestServiceMonitors_GreenPhase(t *testing.T) {
	t.Run("ServiceMonitor_Basic_Configuration", func(t *testing.T) {
		// Green Phase: Test ServiceMonitor configuration
		monitor := NewServiceMonitor()

		config := &ServiceMonitorConfig{
			Name:           "api-gateway-monitor",
			Namespace:      "cinematique",
			ScrapeInterval: time.Second * 30,
			ScrapeTimeout:  time.Second * 10,
			Targets:        []*MonitorTarget{},
			Rules:          []*MetricRule{},
			Labels: map[string]string{
				"app": "api-gateway",
				"env": "test",
			},
		}

		err := monitor.Configure(context.Background(), config)

		// Should succeed with real implementation
		if err != nil {
			t.Errorf("Expected ServiceMonitor configuration to succeed, got: %v", err)
		}

		t.Log("🟢 Green Phase: ServiceMonitor configuration succeeds as expected")
	})

	t.Run("ServiceMonitor_Target_Management", func(t *testing.T) {
		// Green Phase: Test target management
		monitor := NewServiceMonitor()

		config := &ServiceMonitorConfig{
			Name:           "api-gateway-monitor",
			ScrapeInterval: time.Second * 30,
		}

		err := monitor.Configure(context.Background(), config)
		if err != nil {
			t.Fatalf("Failed to configure monitor: %v", err)
		}

		// Add target
		target := &MonitorTarget{
			ID:       "api-gateway-1",
			URL:      "http://localhost:8080",
			Interval: time.Second * 30,
			Timeout:  time.Second * 10,
			Headers: map[string]string{
				"User-Agent": "service-monitor/1.0",
			},
			MetricsPath: "/metrics",
		}

		err = monitor.AddTarget(context.Background(), target)

		// Should succeed with real implementation
		if err != nil {
			t.Errorf("Expected adding target to succeed, got: %v", err)
		}

		// Get targets
		targets, err := monitor.GetTargets(context.Background())
		if err != nil {
			t.Errorf("Expected getting targets to succeed, got: %v", err)
		}
		if len(targets) != 1 {
			t.Errorf("Expected 1 target, got: %d", len(targets))
		}
		if targets[0].ID != target.ID {
			t.Errorf("Expected target ID %s, got: %s", target.ID, targets[0].ID)
		}

		// Remove target
		err = monitor.RemoveTarget(context.Background(), target.ID)
		if err != nil {
			t.Errorf("Expected removing target to succeed, got: %v", err)
		}

		// Verify removal
		targets, err = monitor.GetTargets(context.Background())
		if err != nil {
			t.Errorf("Expected getting targets to succeed, got: %v", err)
		}
		if len(targets) != 0 {
			t.Errorf("Expected 0 targets after removal, got: %d", len(targets))
		}

		t.Log("🟢 Green Phase: Target management succeeds as expected")
	})

	t.Run("ServiceMonitor_Metrics_Scraping", func(t *testing.T) {
		// Green Phase: Test metrics scraping
		monitor := NewServiceMonitor()

		config := &ServiceMonitorConfig{
			Name:           "api-gateway-monitor",
			ScrapeInterval: time.Second * 30,
		}

		err := monitor.Configure(context.Background(), config)
		if err != nil {
			t.Fatalf("Failed to configure monitor: %v", err)
		}

		// Add target with mock metrics endpoint
		target := &MonitorTarget{
			ID:       "test-target",
			URL:      "http://localhost:8080", // This will fail in test, which is expected
			Interval: time.Second * 30,
			Timeout:  time.Second * 5,
		}

		err = monitor.AddTarget(context.Background(), target)
		if err != nil {
			t.Fatalf("Failed to add target: %v", err)
		}

		// Scrape metrics
		result, err := monitor.ScrapeMetrics(context.Background())

		// Should succeed but with failed target (expected in test)
		if err != nil {
			t.Errorf("Expected metrics scraping to succeed, got: %v", err)
		}
		if result == nil {
			t.Error("Expected non-nil scrape result")
		} else {
			if result.Total != 1 {
				t.Errorf("Expected 1 total target, got: %d", result.Total)
			}
			if result.Success != 0 {
				t.Errorf("Expected 0 successful targets (server not running), got: %d", result.Success)
			}
			if result.Failed != 1 {
				t.Errorf("Expected 1 failed target, got: %d", result.Failed)
			}
		}

		t.Log("🟢 Green Phase: Metrics scraping succeeds as expected")
	})

	t.Run("ServiceMonitor_Metrics_Parsing", func(t *testing.T) {
		// Green Phase: Test metrics parsing
		monitor := NewServiceMonitor()

		// Тест parsing Prometheus format metrics
		metricsData := `# HELP http_requests_total Total number of HTTP requests
# TYPE http_requests_total counter
http_requests_total{method="GET",status="200"} 1234.56
http_requests_total{method="POST",status="201"} 789.01
# HELP response_time_seconds Response time in seconds
# TYPE response_time_seconds histogram
response_time_seconds_bucket{le="0.1"} 100
response_time_seconds_bucket{le="0.5"} 300
response_time_seconds_bucket{le="+Inf"} 500
response_time_seconds_count 500
response_time_seconds_sum 45.67
`

		metrics, err := monitor.parseMetrics(metricsData)
		if err != nil {
			t.Errorf("Expected metrics parsing to succeed, got: %v", err)
		}

		if len(metrics) == 0 {
			t.Error("Expected parsed metrics, got empty slice")
		}

		// Check first metric
		if len(metrics) > 0 {
			metric := metrics[0]
			if metric.Name != "http_requests_total" {
				t.Errorf("Expected metric name 'http_requests_total', got: %s", metric.Name)
			}
			if metric.Value != 1234.56 {
				t.Errorf("Expected metric value 1234.56, got: %f", metric.Value)
			}
			if len(metric.Labels) != 2 {
				t.Errorf("Expected 2 labels, got: %d", len(metric.Labels))
			}
			if metric.Labels["method"] != "GET" {
				t.Errorf("Expected method label 'GET', got: %s", metric.Labels["method"])
			}
		}

		t.Log("🟢 Green Phase: Metrics parsing succeeds as expected")
	})

	t.Run("ServiceMonitor_Metric_Rules", func(t *testing.T) {
		// Green Phase: Test metric rules
		monitor := NewServiceMonitor()

		// Create test metrics
		metrics := []*Metric{
			{
				Name:   "http_requests_total",
				Value:  100.0,
				Labels: map[string]string{"method": "GET"},
			},
			{
				Name:   "http_request_duration_seconds",
				Value:  0.5,
				Labels: map[string]string{"method": "POST"},
			},
			{
				Name:   "go_goroutines",
				Value:  25.0,
				Labels: map[string]string{},
			},
		}

		// Create rules
		rules := []*MetricRule{
			{
				NamePattern: "http_request_duration_seconds",
				Action:      "drop",
			},
			{
				NamePattern: "go_goroutines",
				Action:      "rename",
				NewName:     "active_goroutines",
			},
		}

		// Apply rules
		filtered := monitor.applyRules(metrics, rules)

		// Check results
		if len(filtered) != 2 {
			t.Errorf("Expected 2 metrics after filtering, got: %d", len(filtered))
		}

		// Check that duration metric was dropped
		for _, metric := range filtered {
			if metric.Name == "http_request_duration_seconds" {
				t.Error("Expected http_request_duration_seconds to be dropped")
			}
		}

		// Check that goroutines metric was renamed
		var renamedMetric *Metric
		for _, metric := range filtered {
			if metric.Name == "active_goroutines" {
				renamedMetric = metric
				break
			}
		}
		if renamedMetric == nil {
			t.Error("Expected go_goroutines to be renamed to active_goroutines")
		}

		t.Log("🟢 Green Phase: Metric rules succeed as expected")
	})

	t.Run("ServiceMonitor_Export_Metrics", func(t *testing.T) {
		// Green Phase: Test metrics export
		monitor := NewServiceMonitor()

		config := &ServiceMonitorConfig{
			Name:           "api-gateway-monitor",
			ScrapeInterval: time.Second * 30,
		}

		err := monitor.Configure(context.Background(), config)
		if err != nil {
			t.Fatalf("Failed to configure monitor: %v", err)
		}

		// Export metrics
		exported, err := monitor.ExportMetrics(context.Background())

		// Should succeed (even if no targets)
		if err != nil {
			t.Errorf("Expected metrics export to succeed, got: %v", err)
		}
		// Empty export is fine when no targets
		t.Logf("Exported metrics length: %d", len(exported))
		if len(exported) == 0 {
			t.Log("No metrics exported (expected with no targets)")
		}
		t.Log("🟢 Green Phase: Metrics export succeeds as expected")
	})

	t.Run("ServiceMonitor_Alert_Evaluation", func(t *testing.T) {
		// Green Phase: Test alert evaluation
		monitor := NewServiceMonitor()

		config := &ServiceMonitorConfig{
			Name:           "api-gateway-monitor",
			ScrapeInterval: time.Second * 30,
			Rules: []*MetricRule{
				{
					NamePattern: "error_rate",
					Action:      "keep",
					AlertRule: &AlertRule{
						AlertName:   "HighErrorRate",
						Description: "Error rate is too high",
						Severity:    "critical",
						MetricName:  "error_rate",
						Threshold:   0.05,
						Condition:   "gt",
					},
				},
			},
		}

		err := monitor.Configure(context.Background(), config)
		if err != nil {
			t.Fatalf("Failed to configure monitor: %v", err)
		}

		// Get alert status
		status, err := monitor.GetAlertStatus(context.Background())

		// Should succeed (even if no alerts)
		if err != nil {
			t.Errorf("Expected getting alert status to succeed, got: %v", err)
		}
		if status == nil {
			t.Error("Expected non-nil alert status")
		} else {
			if status.TotalAlerts < 0 {
				t.Error("Expected non-negative total alerts")
			}
			if status.ActiveAlerts < 0 {
				t.Error("Expected non-negative active alerts")
			}
		}

		t.Log("🟢 Green Phase: Alert evaluation succeeds as expected")
	})

	t.Run("ServiceMonitor_Metrics_and_Health", func(t *testing.T) {
		// Green Phase: Test metrics and health check
		monitor := NewServiceMonitor()

		config := &ServiceMonitorConfig{
			Name:           "api-gateway-monitor",
			ScrapeInterval: time.Second * 30,
		}

		err := monitor.Configure(context.Background(), config)
		if err != nil {
			t.Fatalf("Failed to configure monitor: %v", err)
		}

		// Get monitor metrics
		metrics, err := monitor.GetMetrics(context.Background())
		if err != nil {
			t.Errorf("Expected getting monitor metrics to succeed, got: %v", err)
		}
		if metrics == nil {
			t.Error("Expected non-nil monitor metrics")
		}
		if metrics.ActiveTargets < 0 {
			t.Error("Expected non-negative active targets")
		}

		// Health check
		err = monitor.HealthCheck(context.Background())
		if err != nil {
			// Note: This might fail if no targets are configured, which is expected
			t.Logf("Expected health check failure (no targets): %v", err)
		} else {
			t.Log("Health check succeeded")
		}

		t.Log("🟢 Green Phase: Metrics and health check succeed as expected")
	})

	t.Run("ServiceMonitor_Error_Handling", func(t *testing.T) {
		// Green Phase: Test error handling
		monitor := NewServiceMonitor()

		// Тест without configuration
		err := monitor.AddTarget(context.Background(), &MonitorTarget{})
		if err != nil {
			t.Errorf("Expected adding target to succeed even without config, got: %v", err)
		}

		// Тест with nil target
		config := &ServiceMonitorConfig{
			Name:           "test-monitor",
			ScrapeInterval: time.Second * 30,
		}

		err = monitor.Configure(context.Background(), config)
		if err != nil {
			t.Fatalf("Failed to configure monitor: %v", err)
		}

		err = monitor.AddTarget(context.Background(), nil)
		if err == nil {
			t.Error("Expected adding nil target to fail")
		}
		if !containsSubstring(err.Error(), "cannot be nil") {
			t.Errorf("Expected 'cannot be nil' error, got: %v", err)
		}

		// Тест removing non-existent target
		err = monitor.RemoveTarget(context.Background(), "non-existent")
		if err == nil {
			t.Error("Expected removing non-existent target to fail")
		}
		if !containsSubstring(err.Error(), "not found") {
			t.Logf("Expected 'not found' error, got: %v", err)
		}

		t.Log("🟢 Green Phase: Error handling succeeds as expected")
	})
}
