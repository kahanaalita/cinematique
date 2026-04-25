package gateway

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

// LoadTestImpl implements LoadTest interface
type LoadTestImpl struct {
	config      *LoadTestConfig
	metrics     *LoadTestMetrics
	results     []*TestResult
	mutex       sync.RWMutex
	isRunning   int32
	stopChannel chan struct{}
}

// NewLoadTest creates a new load test implementation
func NewLoadTest() *LoadTestImpl {
	return &LoadTestImpl{
		results:     make([]*TestResult, 0),
		metrics:     &LoadTestMetrics{StartTime: time.Now()},
		stopChannel: make(chan struct{}),
	}
}

// Configure configures the load test
func (l *LoadTestImpl) Configure(ctx context.Context, config *LoadTestConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	l.mutex.Lock()
	defer l.mutex.Unlock()

	l.config = config
	return nil
}

// RunLoadTest runs the load test
func (l *LoadTestImpl) RunLoadTest(ctx context.Context) (*LoadTestResult, error) {
	if l.config == nil {
		return nil, fmt.Errorf("load test not configured")
	}

	if !atomic.CompareAndSwapInt32(&l.isRunning, 0, 1) {
		return nil, fmt.Errorf("load test is already running")
	}
	defer atomic.StoreInt32(&l.isRunning, 0)

	startTime := time.Now()
	result := &LoadTestResult{}

	// Reset metrics
	l.mutex.Lock()
	l.metrics = &LoadTestMetrics{StartTime: startTime}
	l.mutex.Unlock()

	// Run load test with constant load (simplified)
	err := l.runConstantLoad(ctx, result)
	if err != nil {
		return nil, err
	}

	endTime := time.Now()
	result.TestDuration = endTime.Sub(startTime)

	// Calculate final statistics
	l.calculateFinalStats(result)

	return result, nil
}

// runConstantLoad runs constant load test
func (l *LoadTestImpl) runConstantLoad(ctx context.Context, result *LoadTestResult) error {
	duration := l.config.TestDuration
	if duration == 0 {
		duration = time.Minute * 5 // Default 5 minutes
	}

	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	// Start constant number of virtual users
	for i := 0; i < l.config.ConcurrentUsers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			l.runVirtualUser(ctx, userID, "constant")
		}(i)
	}

	// Wait for completion or timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// runRampLoad runs ramp-up load test
func (l *LoadTestImpl) runRampLoad(ctx context.Context, result *LoadTestResult) error {
	duration := l.config.TestDuration
	if duration == 0 {
		duration = time.Minute * 10 // Default 10 minutes
	}

	rampDuration := duration / 2 // Ramp up for first half

	// Ramp up phase
	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	// Gradually increase users
	rampInterval := rampDuration / time.Duration(l.config.ConcurrentUsers)
	for i := 0; i < l.config.ConcurrentUsers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			// Wait for ramp up time
			time.Sleep(rampInterval * time.Duration(userID))
			l.runVirtualUser(ctx, userID, "ramp")
		}(i)
	}

	// Wait for completion
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// runSpikeLoad runs spike load test
func (l *LoadTestImpl) runSpikeLoad(ctx context.Context, result *LoadTestResult) error {
	duration := l.config.TestDuration
	if duration == 0 {
		duration = time.Minute * 5 // Default 5 minutes
	}

	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	// Normal load for first part
	normalUsers := l.config.ConcurrentUsers / 3

	// Start normal users
	for i := 0; i < normalUsers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			l.runVirtualUser(ctx, userID, "spike-normal")
		}(i)
	}

	// Spike in the middle
	spikeStartTime := duration / 3
	spikeDuration := duration / 3

	go func() {
		time.Sleep(spikeStartTime)
		for i := normalUsers; i < l.config.ConcurrentUsers; i++ {
			wg.Add(1)
			go func(userID int) {
				defer wg.Done()
				l.runVirtualUser(ctx, userID, "spike-peak")
			}(i)
		}
		time.Sleep(spikeDuration)
		// Spike users will stop when context is cancelled
	}()

	// Wait for completion
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// runStressLoad runs stress test
func (l *LoadTestImpl) runStressLoad(ctx context.Context, result *LoadTestResult) error {
	duration := l.config.TestDuration
	if duration == 0 {
		duration = time.Minute * 15 // Default 15 minutes
	}

	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	// Start with base users and gradually increase
	baseUsers := l.config.ConcurrentUsers / 4
	currentUsers := baseUsers

	for i := 0; i < baseUsers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			l.runVirtualUser(ctx, userID, "stress")
		}(i)
	}

	// Gradually add more users to find breaking point
	addInterval := duration / time.Duration(l.config.ConcurrentUsers-baseUsers)
	for i := baseUsers; i < l.config.ConcurrentUsers; i++ {
		select {
		case <-ctx.Done():
			break
		case <-time.After(addInterval):
			wg.Add(1)
			go func(userID int) {
				defer wg.Done()
				l.runVirtualUser(ctx, userID, "stress")
			}(i)
			currentUsers++
		}
	}

	// Wait for completion
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// runVirtualUser simulates a virtual user
func (l *LoadTestImpl) runVirtualUser(ctx context.Context, userID int, testType string) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			// Execute random request
			start := time.Now()
			success := l.executeRequest(ctx, userID)
			duration := time.Since(start)

			// Record metrics
			l.recordRequest(success, duration)

			// Wait between requests
			waitTime := l.calculateWaitTime(testType)
			select {
			case <-time.After(waitTime):
				continue
			case <-ctx.Done():
				return
			}
		}
	}
}

// executeRequest executes a single request
func (l *LoadTestImpl) executeRequest(ctx context.Context, userID int) bool {
	// Simulate different types of requests
	requests := []func(context.Context, int) bool{
		l.simulateAuthRequest,
		l.simulateMovieBrowseRequest,
		l.simulateMovieSearchRequest,
		l.simulateUserRequest,
	}

	// Random selection
	requestType := rand.Intn(len(requests))
	return requests[requestType](ctx, userID)
}

// simulateAuthRequest simulates authentication request
func (l *LoadTestImpl) simulateAuthRequest(ctx context.Context, userID int) bool {
	// Simulate API call latency
	latency := time.Duration(rand.Intn(100)+50) * time.Millisecond
	time.Sleep(latency)

	// Simulate success rate (95% success)
	return rand.Float32() > 0.05
}

// simulateMovieBrowseRequest simulates movie browsing request
func (l *LoadTestImpl) simulateMovieBrowseRequest(ctx context.Context, userID int) bool {
	// Simulate API call latency
	latency := time.Duration(rand.Intn(200)+100) * time.Millisecond
	time.Sleep(latency)

	// Simulate success rate (98% success)
	return rand.Float32() > 0.02
}

// simulateMovieSearchRequest simulates movie search request
func (l *LoadTestImpl) simulateMovieSearchRequest(ctx context.Context, userID int) bool {
	// Simulate API call latency
	latency := time.Duration(rand.Intn(300)+150) * time.Millisecond
	time.Sleep(latency)

	// Simulate success rate (97% success)
	return rand.Float32() > 0.03
}

// simulateUserRequest simulates user profile request
func (l *LoadTestImpl) simulateUserRequest(ctx context.Context, userID int) bool {
	// Simulate API call latency
	latency := time.Duration(rand.Intn(150)+75) * time.Millisecond
	time.Sleep(latency)

	// Simulate success rate (96% success)
	return rand.Float32() > 0.04
}

// calculateWaitTime calculates wait time between requests
func (l *LoadTestImpl) calculateWaitTime(testType string) time.Duration {
	baseWait := time.Millisecond * 100

	switch testType {
	case "constant":
		return baseWait
	case "ramp":
		return time.Duration(rand.Intn(200)+50) * time.Millisecond
	case "spike-normal":
		return baseWait * 2
	case "spike-peak":
		return time.Duration(rand.Intn(50)+10) * time.Millisecond
	case "stress":
		return time.Duration(rand.Intn(100)+20) * time.Millisecond
	default:
		return baseWait
	}
}

// recordRequest records request metrics
func (l *LoadTestImpl) recordRequest(success bool, duration time.Duration) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	l.metrics.TotalRequests++

	if success {
		l.metrics.SuccessfulRequests++
	} else {
		l.metrics.FailedRequests++
	}

	l.metrics.TotalLatency += duration
	l.metrics.MinLatency = minDuration(l.metrics.MinLatency, duration)
	l.metrics.MaxLatency = max(l.metrics.MaxLatency, duration)

	// Update percentile calculations (simplified)
	l.metrics.Latencies = append(l.metrics.Latencies, duration)
	if len(l.metrics.Latencies) > 1000 {
		// Keep only last 1000 samples for memory efficiency
		l.metrics.Latencies = l.metrics.Latencies[500:]
	}
}

// calculateFinalStats calculates final test statistics
func (l *LoadTestImpl) calculateFinalStats(result *LoadTestResult) {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	metrics := l.metrics

	result.TotalRequests = metrics.TotalRequests
	result.SuccessfulRequests = metrics.SuccessfulRequests
	result.FailedRequests = metrics.FailedRequests

	if metrics.TotalRequests > 0 {
		// Calculate average latency
		result.AverageResponseTime = metrics.TotalLatency / time.Duration(metrics.TotalRequests)
		result.MinResponseTime = metrics.MinLatency
		result.MaxResponseTime = metrics.MaxLatency

		// Calculate rates
		result.RequestsPerSecond = float64(metrics.TotalRequests) / result.TestDuration.Seconds()
		result.ErrorRate = float64(metrics.FailedRequests) / float64(metrics.TotalRequests) * 100
	}
}

// calculatePercentile calculates percentile (simplified)
func (l *LoadTestImpl) calculatePercentile(latencies []time.Duration, percentile float64) time.Duration {
	if len(latencies) == 0 {
		return 0
	}

	// Simple implementation - in real use would sort and calculate properly
	index := int(float64(len(latencies)) * percentile)
	if index >= len(latencies) {
		index = len(latencies) - 1
	}
	return latencies[index]
}

// GetMetrics returns load test metrics
func (l *LoadTestImpl) GetMetrics(ctx context.Context) (*LoadTestMetrics, error) {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	metrics := *l.metrics
	return &metrics, nil
}

// GetResults returns test results
func (l *LoadTestImpl) GetResults(ctx context.Context) ([]*TestResult, error) {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	results := make([]*TestResult, len(l.results))
	copy(results, l.results)
	return results, nil
}

// Stop останавливает the load test
func (l *LoadTestImpl) Stop(ctx context.Context) error {
	if atomic.CompareAndSwapInt32(&l.isRunning, 1, 0) {
		close(l.stopChannel)
		return nil
	}
	return fmt.Errorf("load test is not running")
}

// HealthCheck performs health check
func (l *LoadTestImpl) HealthCheck(ctx context.Context) error {
	l.mutex.RLock()
	config := l.config
	l.mutex.RUnlock()

	if config == nil {
		return fmt.Errorf("load test not configured")
	}

	// Check if test is running
	if atomic.LoadInt32(&l.isRunning) == 1 {
		return nil // Тест is running, which is healthy
	}

	return nil // Тест is not running, which is also healthy
}

// Helper functions
func minDuration(a, b time.Duration) time.Duration {
	if a == 0 || b < a {
		return b
	}
	return a
}

func max(a, b time.Duration) time.Duration {
	if b > a {
		return b
	}
	return a
}
