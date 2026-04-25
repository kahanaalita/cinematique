.PHONY: test test-short test-verbose test-race test-cover test-smoke test-one clean

# Переменные окружения по умолчанию
API_GATEWAY_URL ?= http://localhost:8080
AUTH_SERVICE_URL ?= http://localhost:8081
USER_SERVICE_URL ?= http://localhost:8082
CONTENT_SERVICE_URL ?= http://localhost:8083
SEARCH_SERVICE_URL ?= http://localhost:8084
RECOMMENDATION_SERVICE_URL ?= http://localhost:8085
ANALYTICS_SERVICE_URL ?= http://localhost:8086

# Экспорт переменных
export API_GATEWAY_URL
export AUTH_SERVICE_URL
export USER_SERVICE_URL
export CONTENT_SERVICE_URL
export SEARCH_SERVICE_URL
export RECOMMENDATION_SERVICE_URL
export ANALYTICS_SERVICE_URL

# Запуск поддерживаемого smoke flow
test:
	@echo "Running E2E tests..."
	go test -v -timeout 10m

# Запуск тестов в short mode (пропускает длительные тесты)
test-short:
	@echo "Running E2E tests in short mode..."
	go test -v -short -timeout 5m

# Запуск с подробным выводом
test-verbose:
	@echo "Running E2E tests with verbose output..."
	go test -v -count=1 -timeout 10m

# Запуск с race detector
test-race:
	@echo "Running E2E tests with race detector..."
	go test -v -race -timeout 15m

# Запуск с покрытием кода
test-cover:
	@echo "Running E2E tests with coverage..."
	go test -v -coverprofile=coverage.out -timeout 10m
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Запуск конкретного теста
test-one:
	@echo "Running specific test: $(TEST)"
	go test -v -run $(TEST) -timeout 5m

# Запуск smoke flow
test-smoke:
	@echo "Running smoke flow tests..."
	go test -v -run TestSmokeFlow -timeout 5m

# Проверка доступности сервисов
check-services:
	@echo "Checking service availability..."
	@curl -f $(API_GATEWAY_URL)/health || (echo "API Gateway is not available" && exit 1)
	@echo "✓ API Gateway is available"

# Установка зависимостей
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Очистка
clean:
	@echo "Cleaning up..."
	rm -f coverage.out coverage.html
	rm -f *.prof

# Запуск с docker-compose
test-docker:
	@echo "Starting services with docker-compose..."
	cd ../.. && docker-compose up -d
	@echo "Waiting for services to be ready..."
	sleep 30
	@echo "Running E2E tests..."
	$(MAKE) test
	@echo "Stopping services..."
	cd ../.. && docker-compose down

# Запуск в Kubernetes (с port-forward)
test-k8s:
	@echo "Setting up port-forward to API Gateway..."
	kubectl port-forward svc/api-gateway 8080:8080 &
	@echo "Waiting for port-forward..."
	sleep 5
	@echo "Running E2E tests..."
	$(MAKE) test
	@echo "Stopping port-forward..."
	pkill -f "kubectl port-forward" || true

# Помощь
help:
	@echo "Available targets:"
	@echo "  test              - Run supported smoke E2E flow"
	@echo "  test-short        - Run smoke flow in short mode"
	@echo "  test-verbose      - Run tests with verbose output"
	@echo "  test-race         - Run tests with race detector"
	@echo "  test-cover        - Run tests with coverage report"
	@echo "  test-one TEST=... - Run specific test"
	@echo "  test-smoke        - Run smoke flow test"
	@echo "  check-services    - Check if services are available"
	@echo "  deps              - Install dependencies"
	@echo "  clean             - Clean up generated files"
	@echo "  test-docker       - Run tests with docker-compose"
	@echo "  test-k8s          - Run tests in Kubernetes"
	@echo ""
	@echo "Environment variables:"
	@echo "  API_GATEWAY_URL   - API Gateway URL (default: http://localhost:8080)"
	@echo "  AUTH_SERVICE_URL  - Auth Service URL (default: http://localhost:8081)"
	@echo "  ... (see Makefile for full list)"
