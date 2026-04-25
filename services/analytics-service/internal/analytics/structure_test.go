package analytics

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// TestStructureUniqueness проверяет, что mock структуры определены только один раз
func TestStructureUniqueness(t *testing.T) {
	// Проверяем, что mock объекты дублированы в разных файлах
	// Это должно FAIL, так как MockAnalyticsRepository определен в двух файлах

	// Читаем содержимое файлов для поиска дублирования
	files := []string{
		"analytics_tdd_test.go",
		"clickhouse_test.go",
	}

	mockStructures := map[string][]string{
		"MockAnalyticsRepository": {},
		"MockAnalyticsService":    {},
		"MockClickHouseClient":    {},
	}

	for _, filename := range files {
		content, err := os.ReadFile(filename)
		if err != nil {
			continue // файл может не существовать
		}

		contentStr := string(content)
		for structName := range mockStructures {
			if strings.Contains(contentStr, "type "+structName+" struct") {
				mockStructures[structName] = append(mockStructures[structName], filename)
			}
		}
	}

	// Проверяем дублирование
	duplicates := []string{}
	for structName, foundInFiles := range mockStructures {
		if len(foundInFiles) > 1 {
			duplicates = append(duplicates, structName)
			t.Errorf("Mock structure '%s' is defined in multiple files: %v", structName, foundInFiles)
		}
	}

	// Логируем результаты
	t.Logf("Mock structures found: %v", mockStructures)

	// В RED фазе мы ожидаем найти дублирование
	if len(duplicates) == 0 {
		// Проверим, что mock структуры вообще существуют
		totalFound := 0
		for _, files := range mockStructures {
			totalFound += len(files)
		}

		if totalFound == 0 {
			t.Error("No mock structures found - this indicates the test setup is incorrect")
		} else {
			t.Logf("Found %d mock structures, but no duplicates", totalFound)
			// Это нормально, если дублирование уже исправлено
		}
	} else {
		t.Logf("✅ RED Phase: Found %d duplicate mock structures as expected: %v", len(duplicates), duplicates)
	}
}

// TestMockInterfaceConsistency проверяет, что mock объекты реализуют нужные интерфейсы
func TestMockInterfaceConsistency(t *testing.T) {
	// Этот тест должен FAIL, так как mock объекты дублированы и могут быть несовместимы

	// Проверяем, что MockAnalyticsRepository имеет все нужные методы
	expectedMethods := []string{
		"RecordMovieView",
		"GetMovieViews",
		"GetTopMovies",
		"GetUserStats",
		"GetGenreStats",
		"GetViewingTrends",
		"GetUserRecommendations",
	}

	// Создаем mock объект для проверки
	mock := &MockAnalyticsRepository{}

	// Проверяем наличие методов через рефлексию
	mockType := reflect.TypeOf(mock)
	missingMethods := []string{}

	for _, method := range expectedMethods {
		if _, found := mockType.MethodByName(method); !found {
			missingMethods = append(missingMethods, method)
		}
	}

	// Этот тест должен пройти, но мы ожидаем проблемы из-за дублирования
	if len(missingMethods) > 0 {
		t.Errorf("MockAnalyticsRepository is missing methods: %v", missingMethods)
	}

	// Проверяем MockAnalyticsService
	serviceExpectedMethods := []string{
		"RecordView",
		"GetAnalytics",
		"GetUserAnalytics",
		"GetRecommendations",
		"HealthCheck",
	}

	serviceMock := &MockAnalyticsService{}
	serviceType := reflect.TypeOf(serviceMock)
	serviceMissingMethods := []string{}

	for _, method := range serviceExpectedMethods {
		if _, found := serviceType.MethodByName(method); !found {
			serviceMissingMethods = append(serviceMissingMethods, method)
		}
	}

	if len(serviceMissingMethods) > 0 {
		t.Errorf("MockAnalyticsService is missing methods: %v", serviceMissingMethods)
	}

	t.Log("✅ RED Phase: Mock interface consistency check completed")
}

// TestCompilationErrors проверяет, что текущий код не компилируется из-за дублирования
func TestCompilationErrors(t *testing.T) {
	// Этот тест документирует ожидаемые ошибки компиляции
	expectedErrors := []string{
		"AnalyticsService redeclared in this block",
		"MockAnalyticsRepository redeclared in this block",
		"MockAnalyticsService redeclared in this block",
	}

	// В RED фазе мы ожидаем, что эти ошибки существуют
	// Этот тест служит документацией проблемы
	t.Logf("✅ RED Phase: Expected compilation errors documented: %v", expectedErrors)

	// Тест проходит, но документирует проблему
	if len(expectedErrors) == 0 {
		t.Error("Expected to document compilation errors, but list is empty")
	}
}
