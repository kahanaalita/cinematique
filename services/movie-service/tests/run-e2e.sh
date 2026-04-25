#!/bin/bash

# Скрипт для запуска E2E тестов movie-service

set -e

echo "=== Movie Service E2E Tests ==="

# Проверка что docker-compose запущен
if ! docker ps | grep -q cinematique-movie-service; then
    echo "Error: movie-service container is not running"
    echo "Please start services with: docker-compose up -d movie-service"
    exit 1
fi

# Ждем пока сервис станет готов
echo "Waiting for movie-service to be ready..."
max_attempts=30
attempt=0

while [ $attempt -lt $max_attempts ]; do
    if curl -s http://localhost:8086/health > /dev/null 2>&1; then
        echo "✓ Movie service is ready"
        break
    fi
    attempt=$((attempt + 1))
    echo "Attempt $attempt/$max_attempts..."
    sleep 2
done

if [ $attempt -eq $max_attempts ]; then
    echo "Error: movie-service did not become ready in time"
    echo "Checking logs:"
    docker logs cinematique-movie-service --tail 50
    exit 1
fi

# Запускаем E2E тесты
echo ""
echo "Running E2E tests..."
cd "$(dirname "$0")"
go test -v -tags=e2e -timeout=5m ./...

echo ""
echo "=== E2E Tests Completed ==="
