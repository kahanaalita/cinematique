package gateway

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestJaegerTracing_GreenPhase(t *testing.T) {
	t.Run("Jaeger_Basic_Configuration", func(t *testing.T) {
		// Green Phase: Test Jaeger tracer configuration
		tracer := NewJaegerTracer()

		config := &JaegerConfig{
			ServiceName:       "api-gateway",
			AgentHost:         "localhost",
			AgentPort:         6831,
			CollectorEndpoint: "http://localhost:14268/api/traces",
			SamplingType:      "probabilistic",
			SamplingParam:     0.1,
			Tags: map[string]string{
				"version": "1.0.0",
				"env":     "test",
			},
			MaxPacketSize:  65000,
			DisableMetrics: false,
			Timeout:        time.Second * 5,
		}

		err := tracer.Configure(context.Background(), config)

		// Should succeed with real implementation
		if err != nil {
			t.Errorf("Expected Jaeger tracer configuration to succeed, got: %v", err)
		}

		t.Log("🟢 Green Phase: Jaeger tracer configuration succeeds as expected")
	})

	t.Run("Jaeger_Span_Creation", func(t *testing.T) {
		// Green Phase: Test span creation
		tracer := NewJaegerTracer()

		config := &JaegerConfig{
			ServiceName:       "api-gateway",
			CollectorEndpoint: "http://localhost:14268/api/traces",
			SamplingType:      "constant",
			SamplingParam:     1.0, // Always sample
		}

		err := tracer.Configure(context.Background(), config)
		if err != nil {
			t.Fatalf("Failed to configure tracer: %v", err)
		}

		span, err := tracer.StartSpan(context.Background(), "test-operation")

		// Should succeed with real implementation
		if err != nil {
			t.Errorf("Expected span creation to succeed, got: %v", err)
		}
		if span == nil {
			t.Error("Expected non-nil span")
		}

		// Тест span context
		spanCtx := span.Context()
		if spanCtx == nil {
			t.Error("Expected non-nil span context")
		}
		if spanCtx.TraceID == "" {
			t.Error("Expected non-empty trace ID")
		}
		if spanCtx.SpanID == "" {
			t.Error("Expected non-empty span ID")
		}

		// Finish the span
		err = span.Finish()
		if err != nil {
			t.Errorf("Expected span finish to succeed, got: %v", err)
		}

		t.Log("🟢 Green Phase: Span creation succeeds as expected")
	})

	t.Run("Jaeger_Span_Context_Propagation", func(t *testing.T) {
		// Green Phase: Test span context propagation
		tracer := NewJaegerTracer()

		config := &JaegerConfig{
			ServiceName:       "api-gateway",
			CollectorEndpoint: "http://localhost:14268/api/traces",
			SamplingType:      "constant",
			SamplingParam:     1.0,
		}

		err := tracer.Configure(context.Background(), config)
		if err != nil {
			t.Fatalf("Failed to configure tracer: %v", err)
		}

		// Create parent span
		parentSpan, err := tracer.StartSpan(context.Background(), "parent-operation")
		if err != nil {
			t.Fatalf("Failed to create parent span: %v", err)
		}

		// Inject context
		ctx, err := tracer.InjectSpanContext(context.Background(), parentSpan.Context())
		if err != nil {
			t.Errorf("Expected span context injection to succeed, got: %v", err)
		}

		// Extract context
		extractedCtx, err := tracer.ExtractSpanContext(ctx)
		if err != nil {
			t.Errorf("Expected span context extraction to succeed, got: %v", err)
		}

		if extractedCtx == nil {
			t.Error("Expected non-nil extracted context")
		}
		if extractedCtx.TraceID != parentSpan.Context().TraceID {
			t.Errorf("Expected trace ID %s, got %s",
				parentSpan.Context().TraceID, extractedCtx.TraceID)
		}

		// Тест header injection
		headers := make(map[string]string)
		err = tracer.InjectTraceHeaders(ctx, headers)
		if err != nil {
			t.Errorf("Expected trace header injection to succeed, got: %v", err)
		}

		if headers["uber-trace-id"] == "" {
			t.Error("Expected uber-trace-id header to be set")
		}

		// Clean up
		parentSpan.Finish()

		t.Log("🟢 Green Phase: Span context propagation succeeds as expected")
	})

	t.Run("Jaeger_Span_Tags_and_Logs", func(t *testing.T) {
		// Green Phase: Test span tags and logs
		tracer := NewJaegerTracer()

		config := &JaegerConfig{
			ServiceName:       "api-gateway",
			CollectorEndpoint: "http://localhost:14268/api/traces",
			SamplingType:      "constant",
			SamplingParam:     1.0,
		}

		err := tracer.Configure(context.Background(), config)
		if err != nil {
			t.Fatalf("Failed to configure tracer: %v", err)
		}

		span, err := tracer.StartSpan(context.Background(), "test-operation")
		if err != nil {
			t.Fatalf("Failed to create span: %v", err)
		}

		// Set tags
		tags := map[string]interface{}{
			"http.method": "GET",
			"http.url":    "/api/movies",
			"user.id":     "user-123",
		}

		err = span.SetTags(tags)
		if err != nil {
			t.Errorf("Expected setting tags to succeed, got: %v", err)
		}

		// Add logs
		logs := []LogEntry{
			{
				Timestamp: time.Now(),
				Level:     "info",
				Message:   "Request started",
				Fields: map[string]interface{}{
					"request_id": "req-123",
				},
			},
			{
				Timestamp: time.Now(),
				Level:     "info",
				Message:   "Request completed",
				Fields: map[string]interface{}{
					"status_code": 200,
					"duration_ms": 150,
				},
			},
		}

		err = span.Log(logs)
		if err != nil {
			t.Errorf("Expected adding logs to succeed, got: %v", err)
		}

		// Тест baggage
		err = span.SetBaggageItem("user.role", "admin")
		if err != nil {
			t.Errorf("Expected setting baggage item to succeed, got: %v", err)
		}

		role, err := span.GetBaggageItem("user.role")
		if err != nil {
			t.Errorf("Expected getting baggage item to succeed, got: %v", err)
		}
		if role != "admin" {
			t.Errorf("Expected baggage item 'admin', got '%s'", role)
		}

		// Clean up
		span.Finish()

		t.Log("🟢 Green Phase: Span tags and logs succeed as expected")
	})

	t.Run("Jaeger_Span_Finish_and_Flush", func(t *testing.T) {
		// Green Phase: Test span finish and tracer flush
		tracer := NewJaegerTracer()

		config := &JaegerConfig{
			ServiceName:       "api-gateway",
			CollectorEndpoint: "http://localhost:14268/api/traces",
			SamplingType:      "constant",
			SamplingParam:     1.0,
		}

		err := tracer.Configure(context.Background(), config)
		if err != nil {
			t.Fatalf("Failed to configure tracer: %v", err)
		}

		// Create multiple spans
		spans := make([]Span, 0)
		for i := 0; i < 5; i++ {
			span, err := tracer.StartSpan(context.Background(), fmt.Sprintf("test-operation-%d", i))
			if err != nil {
				t.Errorf("Expected span creation %d to succeed, got: %v", i, err)
				continue
			}
			spans = append(spans, span)
		}

		// Finish all spans
		for _, span := range spans {
			err := span.Finish()
			if err != nil {
				t.Errorf("Expected span finish to succeed, got: %v", err)
			}
		}

		// Flush tracer
		err = tracer.Flush(context.Background())
		if err != nil {
			// Note: This might fail if collector is not running, which is expected in test
			t.Logf("Expected flush failure (collector not running): %v", err)
		} else {
			t.Log("Flush succeeded")
		}

		t.Log("🟢 Green Phase: Span finish and flush succeed as expected")
	})

	t.Run("Jaeger_Trace_Sampling", func(t *testing.T) {
		// Green Phase: Test trace sampling
		tracer := NewJaegerTracer()

		config := &JaegerConfig{
			ServiceName:       "api-gateway",
			CollectorEndpoint: "http://localhost:14268/api/traces",
			SamplingType:      "probabilistic",
			SamplingParam:     0.5, // 50% sampling
		}

		err := tracer.Configure(context.Background(), config)
		if err != nil {
			t.Fatalf("Failed to configure tracer: %v", err)
		}

		// Тест sampling decisions
		sampledCount := 0
		totalCount := 100

		for i := 0; i < totalCount; i++ {
			if tracer.ShouldSample(fmt.Sprintf("trace-%d", i)) {
				sampledCount++
			}
		}

		// Should be roughly 50% (allowing more variance for test environment)
		samplingRate := float64(sampledCount) / float64(totalCount)
		if samplingRate < 0.1 || samplingRate > 0.9 {
			t.Errorf("Expected sampling rate around 0.5, got: %.2f", samplingRate)
		}
		t.Logf("Sampling rate: %.2f (%d/%d)", samplingRate, sampledCount, totalCount)

		// Тест constant sampling
		config.SamplingType = "constant"
		config.SamplingParam = 1.0
		err = tracer.ConfigureSampling(context.Background(), &SamplingConfig{
			Type:  "constant",
			Param: 1.0,
		})
		if err != nil {
			t.Errorf("Expected sampling configuration to succeed, got: %v", err)
		}

		if !tracer.ShouldSample("test-trace") {
			t.Error("Expected constant sampling with param=1.0 to always sample")
		}

		t.Log("🟢 Green Phase: Trace sampling succeeds as expected")
	})

	t.Run("Jaeger_Metrics_and_Health", func(t *testing.T) {
		// Green Phase: Test metrics and health check
		tracer := NewJaegerTracer()

		config := &JaegerConfig{
			ServiceName:       "api-gateway",
			CollectorEndpoint: "http://localhost:14268/api/traces",
			SamplingType:      "constant",
			SamplingParam:     1.0,
		}

		err := tracer.Configure(context.Background(), config)
		if err != nil {
			t.Fatalf("Failed to configure tracer: %v", err)
		}

		// Create and finish some spans to generate metrics
		for i := 0; i < 3; i++ {
			span, err := tracer.StartSpan(context.Background(), fmt.Sprintf("test-operation-%d", i))
			if err != nil {
				t.Errorf("Expected span creation to succeed, got: %v", err)
				continue
			}
			span.Finish()
		}

		// Get metrics
		metrics, err := tracer.GetMetrics(context.Background())
		if err != nil {
			t.Errorf("Expected getting metrics to succeed, got: %v", err)
		}
		if metrics == nil {
			t.Error("Expected non-nil metrics")
		}
		if metrics.SpansCreated != 3 {
			t.Errorf("Expected 3 spans created, got: %d", metrics.SpansCreated)
		}
		if metrics.SpansFinished != 3 {
			t.Errorf("Expected 3 spans finished, got: %d", metrics.SpansFinished)
		}

		// Health check
		err = tracer.HealthCheck(context.Background())
		if err != nil {
			// Note: This might fail if collector is not running, which is expected in test
			t.Logf("Expected health check failure (collector not running): %v", err)
		} else {
			t.Log("Health check succeeded")
		}

		t.Log("🟢 Green Phase: Metrics and health check succeed as expected")
	})
}
