//go:build e2e
// +build e2e

package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

const (
	baseURL = "http://localhost:8086"
	timeout = 30 * time.Second
)

// TestE2EMovieServiceHealthCheck проверяет health endpoints
func TestE2EMovieServiceHealthCheck(t *testing.T) {
	client := &http.Client{Timeout: 5 * time.Second}

	tests := []struct {
		name     string
		endpoint string
	}{
		{"Health Check", "/health"},
		{"Ready Check", "/ready"},
		{"Metrics", "/metrics"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := client.Get(baseURL + tt.endpoint)
			if err != nil {
				t.Fatalf("Failed to call %s: %v", tt.endpoint, err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				t.Errorf("Expected status 200, got %d", resp.StatusCode)
			}
		})
	}
}

// TestE2EMovieServiceCRUD проверяет полный CRUD цикл
func TestE2EMovieServiceCRUD(t *testing.T) {
	client := &http.Client{Timeout: timeout}
	ctx := context.Background()

	// 1. Создание фильма
	t.Run("Create Movie", func(t *testing.T) {
		movie := map[string]interface{}{
			"title":        "The Matrix",
			"genre":        "sci-fi",
			"duration":     136,
			"rating":       8.7,
			"release_date": "1999-03-31",
		}

		body, _ := json.Marshal(movie)
		resp, err := client.Post(baseURL+"/api/v1/movies", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("Failed to create movie: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			t.Errorf("Expected status 201, got %d", resp.StatusCode)
		}

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)

		movieID, ok := result["id"].(string)
		if !ok || movieID == "" {
			t.Fatal("Movie ID not returned")
		}

		// Сохраняем ID для следующих тестов
		ctx = context.WithValue(ctx, "movieID", movieID)
	})

	// 2. Получение фильма по ID
	movieID := ctx.Value("movieID").(string)
	t.Run("Get Movie By ID", func(t *testing.T) {
		resp, err := client.Get(baseURL + "/api/v1/movies/" + movieID)
		if err != nil {
			t.Fatalf("Failed to get movie: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		var movie map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&movie)

		if movie["title"] != "The Matrix" {
			t.Errorf("Expected title 'The Matrix', got '%v'", movie["title"])
		}
	})

	// 3. Обновление фильма
	t.Run("Update Movie", func(t *testing.T) {
		update := map[string]interface{}{
			"title":    "The Matrix Reloaded",
			"genre":    "sci-fi",
			"duration": 138,
			"rating":   7.2,
		}

		body, _ := json.Marshal(update)
		req, _ := http.NewRequest(http.MethodPut, baseURL+"/api/v1/movies/"+movieID, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("Failed to update movie: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}
	})

	// 4. Удаление фильма
	t.Run("Delete Movie", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodDelete, baseURL+"/api/v1/movies/"+movieID, nil)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("Failed to delete movie: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusNoContent {
			t.Errorf("Expected status 204, got %d", resp.StatusCode)
		}
	})

	// 5. Проверка что фильм удален
	t.Run("Verify Movie Deleted", func(t *testing.T) {
		resp, err := client.Get(baseURL + "/api/v1/movies/" + movieID)
		if err != nil {
			t.Fatalf("Failed to verify deletion: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", resp.StatusCode)
		}
	})
}

// TestE2EMovieServiceList проверяет получение списка фильмов
func TestE2EMovieServiceList(t *testing.T) {
	client := &http.Client{Timeout: timeout}

	// Создаем несколько фильмов для теста
	movies := []map[string]interface{}{
		{
			"title":        "Inception",
			"genre":        "sci-fi",
			"duration":     148,
			"rating":       8.8,
			"release_date": "2010-07-16",
		},
		{
			"title":        "Interstellar",
			"genre":        "sci-fi",
			"duration":     169,
			"rating":       8.6,
			"release_date": "2014-11-07",
		},
	}

	createdIDs := []string{}
	for _, movie := range movies {
		body, _ := json.Marshal(movie)
		resp, err := client.Post(baseURL+"/api/v1/movies", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("Failed to create test movie: %v", err)
		}

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()

		if id, ok := result["id"].(string); ok {
			createdIDs = append(createdIDs, id)
		}
	}

	// Cleanup
	defer func() {
		for _, id := range createdIDs {
			req, _ := http.NewRequest(http.MethodDelete, baseURL+"/api/v1/movies/"+id, nil)
			client.Do(req)
		}
	}()

	t.Run("Get Movies List", func(t *testing.T) {
		resp, err := client.Get(baseURL + "/api/v1/movies?page=1&page_size=10")
		if err != nil {
			t.Fatalf("Failed to get movies list: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)

		movies, ok := result["movies"].([]interface{})
		if !ok {
			t.Fatal("Movies array not found in response")
		}

		if len(movies) < 2 {
			t.Errorf("Expected at least 2 movies, got %d", len(movies))
		}
	})
}

// TestE2EMovieServiceSearch проверяет поиск фильмов
func TestE2EMovieServiceSearch(t *testing.T) {
	client := &http.Client{Timeout: timeout}

	// Создаем тестовый фильм
	movie := map[string]interface{}{
		"title":        "The Dark Knight",
		"genre":        "action",
		"duration":     152,
		"rating":       9.0,
		"release_date": "2008-07-18",
	}

	body, _ := json.Marshal(movie)
	resp, err := client.Post(baseURL+"/api/v1/movies", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to create test movie: %v", err)
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()

	movieID := result["id"].(string)
	defer func() {
		req, _ := http.NewRequest(http.MethodDelete, baseURL+"/api/v1/movies/"+movieID, nil)
		client.Do(req)
	}()

	// Даем время на индексацию
	time.Sleep(1 * time.Second)

	t.Run("Search Movies", func(t *testing.T) {
		resp, err := client.Get(baseURL + "/api/v1/movies/search?q=Dark+Knight")
		if err != nil {
			t.Fatalf("Failed to search movies: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		var searchResult map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&searchResult)

		movies, ok := searchResult["movies"].([]interface{})
		if !ok {
			t.Fatal("Movies array not found in search response")
		}

		if len(movies) == 0 {
			t.Error("Expected to find at least one movie")
		}
	})
}

// TestE2EMovieServiceFilters проверяет фильтрацию
func TestE2EMovieServiceFilters(t *testing.T) {
	client := &http.Client{Timeout: timeout}

	t.Run("Filter By Genre", func(t *testing.T) {
		resp, err := client.Get(baseURL + "/api/v1/movies/genres/sci-fi?page=1&page_size=10")
		if err != nil {
			t.Fatalf("Failed to filter by genre: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}
	})

	t.Run("Filter By Year", func(t *testing.T) {
		resp, err := client.Get(baseURL + "/api/v1/movies/years/2010?page=1&page_size=10")
		if err != nil {
			t.Fatalf("Failed to filter by year: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}
	})

	t.Run("Get Popular Movies", func(t *testing.T) {
		resp, err := client.Get(baseURL + "/api/v1/movies/popular?limit=5")
		if err != nil {
			t.Fatalf("Failed to get popular movies: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}
	})
}

// TestE2EMovieServiceStats проверяет статистику
func TestE2EMovieServiceStats(t *testing.T) {
	client := &http.Client{Timeout: timeout}

	resp, err := client.Get(baseURL + "/api/v1/movies/stats")
	if err != nil {
		t.Fatalf("Failed to get stats: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var stats map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&stats)

	if stats == nil {
		t.Error("Expected stats object, got nil")
	}
}

// waitForService ждет пока сервис станет доступен
func waitForService(t *testing.T) {
	client := &http.Client{Timeout: 2 * time.Second}
	maxAttempts := 30

	for i := 0; i < maxAttempts; i++ {
		resp, err := client.Get(baseURL + "/health")
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			return
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(1 * time.Second)
	}

	t.Fatal("Service did not become ready in time")
}

func TestMain(m *testing.M) {
	fmt.Println("Waiting for movie-service to be ready...")
	// В реальном E2E тесте здесь была бы проверка готовности сервиса
	time.Sleep(5 * time.Second)
	m.Run()
}
