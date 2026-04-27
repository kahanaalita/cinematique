# Makefile for Auth Service

.PHONY: test build run docker-test clean help

# Default target
help:
	@echo "Available commands:"
	@echo "  test         - Run all tests"
	@echo "  test-unit    - Run unit tests only"
	@echo "  test-integration - Run integration tests only"
	@echo "  test-repo    - Run repository tests only"
	@echo "  build        - Build the application"
	@echo "  run          - Run the application"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-test  - Run tests in Docker"
	@echo "  clean        - Clean build artifacts"

# Run all tests
test:
	@echo "Running all tests..."
	go test -v ./...

# Run unit tests only
test-unit:
	@echo "Running unit tests..."
	go test -v -run "TestJWTService\|TestAuthService" ./internal/auth/test/

# Run integration tests only
test-integration:
	@echo "Running integration tests..."
	go test -v -run "TestAuthHandler\|TestIntegration" ./internal/handler/test/

# Run repository tests only
test-repo:
	@echo "Running repository tests..."
	go test -v -run "TestUserRepository" ./internal/repository/test/

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Build the application
build:
	@echo "Building auth service..."
	go build -o bin/auth-service ./cmd/main.go

# Run the application
run:
	@echo "Running auth service..."
	go run ./cmd/main.go

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t cinematique/auth-service:latest .

# Run tests in Docker
docker-test:
	@echo "Running tests in Docker..."
	docker run --rm \
		-v "$(PWD)":/app \
		-w /app \
		golang:1.23.0-alpine \
		sh -c "go mod download && go test -v ./..."

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f bin/auth-service
	rm -f coverage.out coverage.html
	go clean -testcache

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Vet code
vet:
	@echo "Vetting code..."
	go vet ./...

# Lint code (requires golangci-lint)
lint:
	@echo "Linting code..."
	golangci-lint run

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Update dependencies
update-deps:
	@echo "Updating dependencies..."
	go get -u ./...
	go mod tidy

# Security check (requires gosec)
security:
	@echo "Running security check..."
	gosec ./...

# Development setup
dev-setup: deps
	@echo "Setting up development environment..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest

# CI pipeline
ci: fmt vet test security
	@echo "CI pipeline completed successfully"
