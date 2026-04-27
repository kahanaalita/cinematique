package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

// TestConfig содержит конфигурацию для E2E тестов
type TestConfig struct {
	APIGatewayURL            string
	AuthServiceURL           string
	UserServiceURL           string
	MovieServiceURL          string
	SearchServiceURL         string
	ActorServiceURL          string
	RecommendationServiceURL string
	AnalyticsServiceURL      string
	Timeout                  time.Duration
}

// TestClient предоставляет методы для взаимодействия с API
type TestClient struct {
	config *TestConfig
	client *http.Client
	token  string
}

// TestUser представляет тестового пользователя
type TestUser struct {
	Username     string
	Email        string
	Password     string
	Token        string
	AccessToken  string
	RefreshToken string
	UserID       string
}

var (
	testConfig *TestConfig
	testClient *TestClient
)

// SetupTest инициализирует тестовое окружение
func SetupTest(t *testing.T) *TestClient {
	t.Helper()

	if testConfig == nil {
		testConfig = &TestConfig{
			APIGatewayURL:            getEnv("API_GATEWAY_URL", "http://localhost:8080"),
			AuthServiceURL:           getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
			UserServiceURL:           getEnv("USER_SERVICE_URL", "http://localhost:8082"),
			MovieServiceURL:          getEnv("MOVIE_SERVICE_URL", "http://localhost:8083"),
			SearchServiceURL:         getEnv("SEARCH_SERVICE_URL", "http://localhost:8084"),
			AnalyticsServiceURL:      getEnv("ANALYTICS_SERVICE_URL", "http://localhost:8085"),
			ActorServiceURL:          getEnv("ACTOR_SERVICE_URL", "http://localhost:8086"),
			RecommendationServiceURL: getEnv("RECOMMENDATION_SERVICE_URL", "http://localhost:8087"),
			Timeout:                  30 * time.Second,
		}
	}

	client := &TestClient{
		config: testConfig,
		client: &http.Client{
			Timeout: testConfig.Timeout,
		},
	}

	// Проверяем доступность сервисов
	if err := client.WaitForServices(t); err != nil {
		t.Skipf("E2E environment is not ready: %v", err)
	}

	return client
}

// WaitForServices ожидает готовности всех сервисов
func (c *TestClient) WaitForServices(t *testing.T) error {
	t.Helper()

	services := []struct {
		name string
		url  string
	}{
		{name: "API Gateway", url: c.config.APIGatewayURL + "/health"},
		{name: "Auth Service", url: c.config.AuthServiceURL + "/api/v1/health"},
		{name: "User Service", url: c.config.UserServiceURL + "/health"},
		{name: "Movie Service", url: c.config.MovieServiceURL + "/health"},
		{name: "Search Service", url: c.config.SearchServiceURL + "/health"},
		{name: "Analytics Service", url: c.config.AnalyticsServiceURL + "/health"},
		{name: "Actor Service", url: c.config.ActorServiceURL + "/health"},
		{name: "Recommendation Service", url: c.config.RecommendationServiceURL + "/api/v1/health"},
	}

	maxRetries := 30
	retryDelay := 2 * time.Second

	for _, service := range services {
		t.Logf("Waiting for %s at %s...", service.name, service.url)

		for i := 0; i < maxRetries; i++ {
			resp, err := c.client.Get(service.url)
			if err == nil && resp.StatusCode == http.StatusOK {
				resp.Body.Close()
				t.Logf("%s is ready", service.name)
				break
			}

			if resp != nil {
				resp.Body.Close()
			}

			if i == maxRetries-1 {
				return fmt.Errorf("%s is not ready after %d retries", service.name, maxRetries)
			}

			time.Sleep(retryDelay)
		}
	}

	return nil
}

// DoRequest выполняет HTTP запрос
func (c *TestClient) DoRequest(method, url string, body interface{}, headers map[string]string) (*http.Response, error) {
	var reqBody io.Reader

	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Добавляем токен авторизации если есть
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	// Добавляем дополнительные заголовки
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	return c.client.Do(req)
}

// SetToken устанавливает токен авторизации
func (c *TestClient) SetToken(token string) {
	c.token = token
}

// ParseResponse парсит JSON ответ
func (c *TestClient) ParseResponse(resp *http.Response, v interface{}) error {
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
	}

	if v != nil {
		if err := json.Unmarshal(body, v); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}

// ParseWrappedResponse парсит ответ в shared success envelope.
func (c *TestClient) ParseWrappedResponse(resp *http.Response, v interface{}) error {
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var envelope struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
	}

	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("failed to unmarshal wrapped response: %w", err)
	}

	if !envelope.Success {
		return fmt.Errorf("wrapped response reported failure: %s", string(body))
	}

	if v != nil {
		if err := json.Unmarshal(envelope.Data, v); err != nil {
			return fmt.Errorf("failed to unmarshal wrapped payload: %w", err)
		}
	}

	return nil
}

// CreateTestUser создаёт тестового пользователя
func (c *TestClient) CreateTestUser(t *testing.T) *TestUser {
	t.Helper()

	timestamp := time.Now().Unix()
	user := &TestUser{
		Username: fmt.Sprintf("testuser_%d", timestamp),
		Email:    fmt.Sprintf("test_%d@example.com", timestamp),
		Password: "Test123!@#",
	}

	// Регистрация
	registerData := map[string]interface{}{
		"username": user.Username,
		"email":    user.Email,
		"password": user.Password,
	}

	resp, err := c.DoRequest("POST", c.config.APIGatewayURL+"/api/v1/auth/register", registerData, nil)
	if err != nil {
		t.Fatalf("Failed to register user: %v", err)
	}

	var registerResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		User         struct {
			ID int `json:"id"`
		} `json:"user"`
	}

	if err := c.ParseResponse(resp, &registerResp); err != nil {
		t.Fatalf("Failed to parse register response: %v", err)
	}

	user.AccessToken = registerResp.AccessToken
	user.Token = registerResp.AccessToken
	user.RefreshToken = registerResp.RefreshToken
	user.UserID = fmt.Sprintf("%d", registerResp.User.ID)

	t.Logf("Created test user: %s (ID: %s)", user.Email, user.UserID)

	return user
}

// CleanupTestUser удаляет тестового пользователя
func (c *TestClient) CleanupTestUser(t *testing.T, user *TestUser) {
	t.Helper()

	if user == nil || user.AccessToken == "" {
		return
	}

	c.SetToken(user.AccessToken)

	resp, err := c.DoRequest("DELETE", c.config.APIGatewayURL+"/api/v1/users/account", nil, nil)
	if err != nil {
		t.Logf("Warning: Failed to cleanup test user: %v", err)
		return
	}
	defer resp.Body.Close()

	t.Logf("Cleaned up test user: %s", user.Email)
}

// AssertStatusCode проверяет код ответа
func AssertStatusCode(t *testing.T, resp *http.Response, expected int) {
	t.Helper()

	if resp.StatusCode != expected {
		body, _ := io.ReadAll(resp.Body)
		t.Errorf("Expected status code %d, got %d. Body: %s", expected, resp.StatusCode, string(body))
	}
}

// AssertNotEmpty проверяет что значение не пустое
func AssertNotEmpty(t *testing.T, value, fieldName string) {
	t.Helper()

	if value == "" {
		t.Errorf("Expected %s to be not empty", fieldName)
	}
}

// AssertEqual проверяет равенство значений
func AssertEqual(t *testing.T, expected, actual interface{}, fieldName string) {
	t.Helper()

	if expected != actual {
		t.Errorf("Expected %s to be %v, got %v", fieldName, expected, actual)
	}
}

// getEnv получает переменную окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
