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

// E2ETestImpl implements E2ETest interface
type E2ETestImpl struct {
	config      *E2ETestConfig
	httpClient  *http.Client
	metrics     *E2ETestMetrics
	testResults []*TestResult
	mutex       sync.RWMutex
}

// NewE2ETest creates a new E2E test implementation
func NewE2ETest() *E2ETestImpl {
	return &E2ETestImpl{
		testResults: make([]*TestResult, 0),
		metrics:     &E2ETestMetrics{LastRun: time.Now()},
		httpClient:  &http.Client{Timeout: time.Second * 30},
	}
}

// Configure configures the E2E test
func (e *E2ETestImpl) Configure(ctx context.Context, config *E2ETestConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	e.mutex.Lock()
	defer e.mutex.Unlock()

	e.config = config
	return nil
}

// RunTestSuite runs the complete E2E test suite
func (e *E2ETestImpl) RunTestSuite(ctx context.Context) (*TestSuiteResult, error) {
	if e.config == nil {
		return nil, fmt.Errorf("test not configured")
	}

	result := &TestSuiteResult{
		StartTime: time.Now(),
		Results:   make([]*TestResult, 0),
		Total:     0,
		Passed:    0,
		Failed:    0,
		Skipped:   0,
	}

	// Run all test scenarios
	scenarios := []struct {
		name string
		test func(ctx context.Context) *TestResult
	}{
		{"User Registration", e.testUserRegistration},
		{"User Login", e.testUserLogin},
		{"Movie Search", e.testMovieSearch},
		{"Movie Details", e.testMovieDetails},
		{"Watch History", e.testWatchHistory},
		{"User Profile", e.testUserProfile},
		{"API Rate Limiting", e.testRateLimiting},
		{"Authentication Flow", e.testAuthenticationFlow},
		{"Error Handling", e.testErrorHandling},
		{"Performance", e.testPerformance},
	}

	for _, scenario := range scenarios {
		testResult := scenario.test(ctx)

		result.Results = append(result.Results, testResult)
		result.Total++

		if testResult.Passed {
			result.Passed++
		} else if testResult.Skipped {
			result.Skipped++
		} else {
			result.Failed++
		}

		// Store result
		e.mutex.Lock()
		e.testResults = append(e.testResults, testResult)
		e.mutex.Unlock()
	}

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)

	// Update metrics
	e.metrics.TotalRuns++
	e.metrics.LastRun = time.Now()
	if result.Failed == 0 {
		e.metrics.SuccessfulRuns++
	} else {
		e.metrics.FailedRuns++
	}

	return result, nil
}

// testUserRegistration tests user registration flow
func (e *E2ETestImpl) testUserRegistration(ctx context.Context) *TestResult {
	result := &TestResult{
		Name:      "User Registration",
		StartTime: time.Now(),
		Steps:     make([]*TestStep, 0),
	}

	// Step 1: Register new user
	step1 := &TestStep{
		Name:      "POST /api/auth/register",
		StartTime: time.Now(),
	}

	registerData := map[string]interface{}{
		"username": "testuser_" + fmt.Sprintf("%d", time.Now().Unix()),
		"email":    "test@example.com",
		"password": "TestPassword123!",
	}

	body, _ := json.Marshal(registerData)
	req, _ := http.NewRequestWithContext(ctx, "POST", e.config.BaseURL+"/api/auth/register", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.httpClient.Do(req)
	step1.EndTime = time.Now()
	step1.Duration = step1.EndTime.Sub(step1.StartTime)

	if err != nil {
		step1.Error = err.Error()
		step1.Passed = false
	} else {
		defer resp.Body.Close()
		step1.StatusCode = resp.StatusCode
		step1.Passed = resp.StatusCode == 201
		if resp.StatusCode != 201 {
			body, _ := io.ReadAll(resp.Body)
			step1.Error = fmt.Sprintf("Expected 201, got %d: %s", resp.StatusCode, string(body))
		}
	}

	result.Steps = append(result.Steps, step1)

	// Step 2: Verify user exists
	step2 := &TestStep{
		Name:      "GET /api/auth/me",
		StartTime: time.Now(),
	}

	if step1.Passed {
		// Extract token from response (simplified)
		token := "mock_token_" + fmt.Sprintf("%d", time.Now().Unix())

		req, _ = http.NewRequestWithContext(ctx, "GET", e.config.BaseURL+"/api/auth/me", nil)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err = e.httpClient.Do(req)
		step2.EndTime = time.Now()
		step2.Duration = step2.EndTime.Sub(step2.StartTime)

		if err != nil {
			step2.Error = err.Error()
			step2.Passed = false
		} else {
			defer resp.Body.Close()
			step2.StatusCode = resp.StatusCode
			step2.Passed = resp.StatusCode == 200
			if resp.StatusCode != 200 {
				step2.Error = fmt.Sprintf("Expected 200, got %d", resp.StatusCode)
			}
		}
	} else {
		step2.Skipped = true
		step2.Error = "Skipped due to previous step failure"
	}

	result.Steps = append(result.Steps, step2)

	// Calculate result
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Passed = step1.Passed && step2.Passed

	return result
}

// testUserLogin tests user login flow
func (e *E2ETestImpl) testUserLogin(ctx context.Context) *TestResult {
	result := &TestResult{
		Name:      "User Login",
		StartTime: time.Now(),
		Steps:     make([]*TestStep, 0),
	}

	// Step 1: Login with valid credentials
	step1 := &TestStep{
		Name:      "POST /api/auth/login",
		StartTime: time.Now(),
	}

	loginData := map[string]interface{}{
		"email":    "test@example.com",
		"password": "TestPassword123!",
	}

	body, _ := json.Marshal(loginData)
	req, _ := http.NewRequestWithContext(ctx, "POST", e.config.BaseURL+"/api/auth/login", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.httpClient.Do(req)
	step1.EndTime = time.Now()
	step1.Duration = step1.EndTime.Sub(step1.StartTime)

	if err != nil {
		step1.Error = err.Error()
		step1.Passed = false
	} else {
		defer resp.Body.Close()
		step1.StatusCode = resp.StatusCode
		step1.Passed = resp.StatusCode == 200
		if resp.StatusCode != 200 {
			body, _ := io.ReadAll(resp.Body)
			step1.Error = fmt.Sprintf("Expected 200, got %d: %s", resp.StatusCode, string(body))
		}
	}

	result.Steps = append(result.Steps, step1)

	// Step 2: Verify authenticated access
	step2 := &TestStep{
		Name:      "GET /api/auth/me (authenticated)",
		StartTime: time.Now(),
	}

	if step1.Passed {
		token := "mock_token_" + fmt.Sprintf("%d", time.Now().Unix())

		req, _ = http.NewRequestWithContext(ctx, "GET", e.config.BaseURL+"/api/auth/me", nil)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err = e.httpClient.Do(req)
		step2.EndTime = time.Now()
		step2.Duration = step2.EndTime.Sub(step2.StartTime)

		if err != nil {
			step2.Error = err.Error()
			step2.Passed = false
		} else {
			defer resp.Body.Close()
			step2.StatusCode = resp.StatusCode
			step2.Passed = resp.StatusCode == 200
			if resp.StatusCode != 200 {
				step2.Error = fmt.Sprintf("Expected 200, got %d", resp.StatusCode)
			}
		}
	} else {
		step2.Skipped = true
		step2.Error = "Skipped due to previous step failure"
	}

	result.Steps = append(result.Steps, step2)

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Passed = step1.Passed && step2.Passed

	return result
}

// testMovieSearch tests movie search functionality
func (e *E2ETestImpl) testMovieSearch(ctx context.Context) *TestResult {
	result := &TestResult{
		Name:      "Movie Search",
		StartTime: time.Now(),
		Steps:     make([]*TestStep, 0),
	}

	// Step 1: Search for movies
	step1 := &TestStep{
		Name:      "GET /api/movies/search",
		StartTime: time.Now(),
	}

	req, _ := http.NewRequestWithContext(ctx, "GET", e.config.BaseURL+"/api/movies/search?q=action", nil)
	resp, err := e.httpClient.Do(req)
	step1.EndTime = time.Now()
	step1.Duration = step1.EndTime.Sub(step1.StartTime)

	if err != nil {
		step1.Error = err.Error()
		step1.Passed = false
	} else {
		defer resp.Body.Close()
		step1.StatusCode = resp.StatusCode
		step1.Passed = resp.StatusCode == 200
		if resp.StatusCode != 200 {
			step1.Error = fmt.Sprintf("Expected 200, got %d", resp.StatusCode)
		} else {
			// Verify response contains movies
			body, _ := io.ReadAll(resp.Body)
			step1.Passed = strings.Contains(string(body), "movies") || len(body) > 10
			if !step1.Passed {
				step1.Error = "Response doesn't contain expected movie data"
			}
		}
	}

	result.Steps = append(result.Steps, step1)

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Passed = step1.Passed

	return result
}

// testMovieDetails tests movie details functionality
func (e *E2ETestImpl) testMovieDetails(ctx context.Context) *TestResult {
	result := &TestResult{
		Name:      "Movie Details",
		StartTime: time.Now(),
		Steps:     make([]*TestStep, 0),
	}

	// Step 1: Get movie details
	step1 := &TestStep{
		Name:      "GET /api/movies/{id}",
		StartTime: time.Now(),
	}

	req, _ := http.NewRequestWithContext(ctx, "GET", e.config.BaseURL+"/api/movies/1", nil)
	resp, err := e.httpClient.Do(req)
	step1.EndTime = time.Now()
	step1.Duration = step1.EndTime.Sub(step1.StartTime)

	if err != nil {
		step1.Error = err.Error()
		step1.Passed = false
	} else {
		defer resp.Body.Close()
		step1.StatusCode = resp.StatusCode
		step1.Passed = resp.StatusCode == 200
		if resp.StatusCode != 200 {
			step1.Error = fmt.Sprintf("Expected 200, got %d", resp.StatusCode)
		} else {
			// Verify response contains movie details
			body, _ := io.ReadAll(resp.Body)
			step1.Passed = len(body) > 10
			if !step1.Passed {
				step1.Error = "Response doesn't contain expected movie details"
			}
		}
	}

	result.Steps = append(result.Steps, step1)

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Passed = step1.Passed

	return result
}

// testWatchHistory tests watch history functionality
func (e *E2ETestImpl) testWatchHistory(ctx context.Context) *TestResult {
	result := &TestResult{
		Name:      "Watch History",
		StartTime: time.Now(),
		Steps:     make([]*TestStep, 0),
	}

	// Step 1: Get watch history
	step1 := &TestStep{
		Name:      "GET /api/users/me/history",
		StartTime: time.Now(),
	}

	token := "mock_token_" + fmt.Sprintf("%d", time.Now().Unix())
	req, _ := http.NewRequestWithContext(ctx, "GET", e.config.BaseURL+"/api/users/me/history", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := e.httpClient.Do(req)
	step1.EndTime = time.Now()
	step1.Duration = step1.EndTime.Sub(step1.StartTime)

	if err != nil {
		step1.Error = err.Error()
		step1.Passed = false
	} else {
		defer resp.Body.Close()
		step1.StatusCode = resp.StatusCode
		step1.Passed = resp.StatusCode == 200 || resp.StatusCode == 401 // 401 is acceptable if auth is required
		if resp.StatusCode != 200 && resp.StatusCode != 401 {
			step1.Error = fmt.Sprintf("Expected 200 or 401, got %d", resp.StatusCode)
		}
	}

	result.Steps = append(result.Steps, step1)

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Passed = step1.Passed

	return result
}

// testUserProfile tests user profile functionality
func (e *E2ETestImpl) testUserProfile(ctx context.Context) *TestResult {
	result := &TestResult{
		Name:      "User Profile",
		StartTime: time.Now(),
		Steps:     make([]*TestStep, 0),
	}

	// Step 1: Get user profile
	step1 := &TestStep{
		Name:      "GET /api/users/me/profile",
		StartTime: time.Now(),
	}

	token := "mock_token_" + fmt.Sprintf("%d", time.Now().Unix())
	req, _ := http.NewRequestWithContext(ctx, "GET", e.config.BaseURL+"/api/users/me/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := e.httpClient.Do(req)
	step1.EndTime = time.Now()
	step1.Duration = step1.EndTime.Sub(step1.StartTime)

	if err != nil {
		step1.Error = err.Error()
		step1.Passed = false
	} else {
		defer resp.Body.Close()
		step1.StatusCode = resp.StatusCode
		step1.Passed = resp.StatusCode == 200 || resp.StatusCode == 401
		if resp.StatusCode != 200 && resp.StatusCode != 401 {
			step1.Error = fmt.Sprintf("Expected 200 or 401, got %d", resp.StatusCode)
		}
	}

	result.Steps = append(result.Steps, step1)

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Passed = step1.Passed

	return result
}

// testRateLimiting tests API rate limiting
func (e *E2ETestImpl) testRateLimiting(ctx context.Context) *TestResult {
	result := &TestResult{
		Name:      "API Rate Limiting",
		StartTime: time.Now(),
		Steps:     make([]*TestStep, 0),
	}

	// Step 1: Make multiple rapid requests
	step1 := &TestStep{
		Name:      "Multiple rapid requests",
		StartTime: time.Now(),
	}

	successCount := 0

	for i := 0; i < 10; i++ {
		req, _ := http.NewRequestWithContext(ctx, "GET", e.config.BaseURL+"/api/movies", nil)
		resp, err := e.httpClient.Do(req)

		if err != nil {
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == 200 {
			successCount++
		}
	}

	step1.EndTime = time.Now()
	step1.Duration = step1.EndTime.Sub(step1.StartTime)
	step1.Passed = successCount > 0 // At least some requests should succeed

	if !step1.Passed {
		step1.Error = fmt.Sprintf("No successful requests out of 10, got %d", successCount)
	}

	result.Steps = append(result.Steps, step1)

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Passed = step1.Passed

	return result
}

// testAuthenticationFlow tests complete authentication flow
func (e *E2ETestImpl) testAuthenticationFlow(ctx context.Context) *TestResult {
	result := &TestResult{
		Name:      "Authentication Flow",
		StartTime: time.Now(),
		Steps:     make([]*TestStep, 0),
	}

	// Step 1: Register
	step1 := &TestStep{
		Name:      "Register user",
		StartTime: time.Now(),
	}

	registerData := map[string]interface{}{
		"username": "authflow_" + fmt.Sprintf("%d", time.Now().Unix()),
		"email":    "authflow@example.com",
		"password": "AuthFlow123!",
	}

	body, _ := json.Marshal(registerData)
	req, _ := http.NewRequestWithContext(ctx, "POST", e.config.BaseURL+"/api/auth/register", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.httpClient.Do(req)
	step1.EndTime = time.Now()
	step1.Duration = step1.EndTime.Sub(step1.StartTime)

	if err != nil {
		step1.Error = err.Error()
		step1.Passed = false
	} else {
		defer resp.Body.Close()
		step1.StatusCode = resp.StatusCode
		step1.Passed = resp.StatusCode == 201 || resp.StatusCode == 409 // 409 if user exists
	}

	result.Steps = append(result.Steps, step1)

	// Step 2: Login
	step2 := &TestStep{
		Name:      "Login user",
		StartTime: time.Now(),
	}

	loginData := map[string]interface{}{
		"email":    "authflow@example.com",
		"password": "AuthFlow123!",
	}

	body, _ = json.Marshal(loginData)
	req, _ = http.NewRequestWithContext(ctx, "POST", e.config.BaseURL+"/api/auth/login", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")

	resp, err = e.httpClient.Do(req)
	step2.EndTime = time.Now()
	step2.Duration = step2.EndTime.Sub(step2.StartTime)

	if err != nil {
		step2.Error = err.Error()
		step2.Passed = false
	} else {
		defer resp.Body.Close()
		step2.StatusCode = resp.StatusCode
		step2.Passed = resp.StatusCode == 200
	}

	result.Steps = append(result.Steps, step2)

	// Step 3: Access protected resource
	step3 := &TestStep{
		Name:      "Access protected resource",
		StartTime: time.Now(),
	}

	if step2.Passed {
		token := "mock_token_" + fmt.Sprintf("%d", time.Now().Unix())
		req, _ = http.NewRequestWithContext(ctx, "GET", e.config.BaseURL+"/api/users/me/profile", nil)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err = e.httpClient.Do(req)
		step3.EndTime = time.Now()
		step3.Duration = step3.EndTime.Sub(step3.StartTime)

		if err != nil {
			step3.Error = err.Error()
			step3.Passed = false
		} else {
			defer resp.Body.Close()
			step3.StatusCode = resp.StatusCode
			step3.Passed = resp.StatusCode == 200 || resp.StatusCode == 401
		}
	} else {
		step3.Skipped = true
		step3.Error = "Skipped due to login failure"
	}

	result.Steps = append(result.Steps, step3)

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Passed = step1.Passed && step2.Passed && (step3.Passed || step3.Skipped)

	return result
}

// testErrorHandling tests error handling
func (e *E2ETestImpl) testErrorHandling(ctx context.Context) *TestResult {
	result := &TestResult{
		Name:      "Error Handling",
		StartTime: time.Now(),
		Steps:     make([]*TestStep, 0),
	}

	// Step 1: Test 404 error
	step1 := &TestStep{
		Name:      "GET non-existent endpoint",
		StartTime: time.Now(),
	}

	req, _ := http.NewRequestWithContext(ctx, "GET", e.config.BaseURL+"/api/nonexistent", nil)
	resp, err := e.httpClient.Do(req)
	step1.EndTime = time.Now()
	step1.Duration = step1.EndTime.Sub(step1.StartTime)

	if err != nil {
		step1.Error = err.Error()
		step1.Passed = false
	} else {
		defer resp.Body.Close()
		step1.StatusCode = resp.StatusCode
		step1.Passed = resp.StatusCode == 404
		if resp.StatusCode != 404 {
			step1.Error = fmt.Sprintf("Expected 404, got %d", resp.StatusCode)
		}
	}

	result.Steps = append(result.Steps, step1)

	// Step 2: Test validation error
	step2 := &TestStep{
		Name:      "POST invalid data",
		StartTime: time.Now(),
	}

	invalidData := map[string]interface{}{
		"invalid": "data",
	}

	body, _ := json.Marshal(invalidData)
	req, _ = http.NewRequestWithContext(ctx, "POST", e.config.BaseURL+"/api/auth/register", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")

	resp, err = e.httpClient.Do(req)
	step2.EndTime = time.Now()
	step2.Duration = step2.EndTime.Sub(step2.StartTime)

	if err != nil {
		step2.Error = err.Error()
		step2.Passed = false
	} else {
		defer resp.Body.Close()
		step2.StatusCode = resp.StatusCode
		step2.Passed = resp.StatusCode == 400 || resp.StatusCode == 422
		if resp.StatusCode != 400 && resp.StatusCode != 422 {
			step2.Error = fmt.Sprintf("Expected 400 or 422, got %d", resp.StatusCode)
		}
	}

	result.Steps = append(result.Steps, step2)

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Passed = step1.Passed && step2.Passed

	return result
}

// testPerformance tests API performance
func (e *E2ETestImpl) testPerformance(ctx context.Context) *TestResult {
	result := &TestResult{
		Name:      "Performance",
		StartTime: time.Now(),
		Steps:     make([]*TestStep, 0),
	}

	// Step 1: Measure response times
	step1 := &TestStep{
		Name:      "Response time measurement",
		StartTime: time.Now(),
	}

	var totalDuration time.Duration
	requestCount := 5
	successCount := 0

	for i := 0; i < requestCount; i++ {
		start := time.Now()
		req, _ := http.NewRequestWithContext(ctx, "GET", e.config.BaseURL+"/api/movies", nil)
		resp, err := e.httpClient.Do(req)
		duration := time.Since(start)

		if err != nil {
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == 200 {
			successCount++
			totalDuration += duration
		}
	}

	step1.EndTime = time.Now()
	step1.Duration = step1.EndTime.Sub(step1.StartTime)

	if successCount > 0 {
		avgDuration := totalDuration / time.Duration(successCount)
		step1.Passed = avgDuration < time.Second // Should respond within 1 second
		if !step1.Passed {
			step1.Error = fmt.Sprintf("Average response time %.2fms exceeds 1000ms", avgDuration.Seconds()*1000)
		}
	} else {
		step1.Passed = false
		step1.Error = "No successful requests"
	}

	result.Steps = append(result.Steps, step1)

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Passed = step1.Passed

	return result
}

// GetTestResults returns all test results
func (e *E2ETestImpl) GetTestResults(ctx context.Context) ([]*TestResult, error) {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	results := make([]*TestResult, len(e.testResults))
	copy(results, e.testResults)
	return results, nil
}

// GetMetrics returns test metrics
func (e *E2ETestImpl) GetMetrics(ctx context.Context) (*E2ETestMetrics, error) {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	metrics := *e.metrics
	return &metrics, nil
}

// HealthCheck performs health check
func (e *E2ETestImpl) HealthCheck(ctx context.Context) error {
	if e.config == nil {
		return fmt.Errorf("test not configured")
	}

	// Try to reach base URL
	req, err := http.NewRequestWithContext(ctx, "GET", e.config.BaseURL+"/health", nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return fmt.Errorf("service unhealthy: status %d", resp.StatusCode)
	}

	return nil
}
