#!/bin/bash

set -e

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # Без цвета

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  Cinematique E2E Test Runner${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""

# Функция для проверки доступности сервиса
check_service() {
    local service_name=$1
    local url=$2
    local max_attempts=30
    local attempt=1

    echo -e "${YELLOW}Проверка доступности $service_name...${NC}"
    
    while [ $attempt -le $max_attempts ]; do
        if curl -s -f "$url" > /dev/null 2>&1; then
            echo -e "${GREEN}✓ $service_name доступен${NC}"
            return 0
        fi
        echo -n "."
        sleep 2
        attempt=$((attempt + 1))
    done
    
    echo -e "${RED}✗ $service_name недоступен после $max_attempts попыток${NC}"
    return 1
}

# Остановка и очистка при выходе
cleanup() {
    echo -e "\n${YELLOW}Остановка сервисов...${NC}"
    docker-compose down
    echo -e "${GREEN}Готово!${NC}"
}

# Установка trap для cleanup
trap cleanup EXIT INT TERM

# Шаг 1: Остановка существующих контейнеров
echo -e "${YELLOW}Шаг 1: Остановка существующих контейнеров...${NC}"
docker-compose down -v

# Шаг 2: Сборка образов
echo -e "${YELLOW}Шаг 2: Сборка Docker образов...${NC}"
docker-compose build

# Шаг 3: Запуск инфраструктуры
echo -e "${YELLOW}Шаг 3: Запуск инфраструктурных сервисов...${NC}"
docker-compose up -d postgres redis zookeeper kafka elasticsearch clickhouse

# Ожидание готовности инфраструктуры
echo -e "${YELLOW}Ожидание готовности инфраструктуры (30 секунд)...${NC}"
sleep 30

# Шаг 4: Запуск микросервисов
echo -e "${YELLOW}Шаг 4: Запуск микросервисов...${NC}"
docker-compose up -d auth-service user-service movie-service actor-service search-service recommendation-service analytics-service

# Ожидание готовности микросервисов
echo -e "${YELLOW}Ожидание готовности микросервисов (20 секунд)...${NC}"
sleep 20

# Шаг 5: Запуск API Gateway
echo -e "${YELLOW}Шаг 5: Запуск API Gateway...${NC}"
docker-compose up -d api-gateway

# Ожидание готовности API Gateway
echo -e "${YELLOW}Ожидание готовности API Gateway (10 секунд)...${NC}"
sleep 10

# Шаг 6: Проверка доступности сервисов
echo -e "${YELLOW}Шаг 6: Проверка доступности сервисов...${NC}"
check_service "API Gateway" "http://localhost:8080/health" || exit 1
check_service "Auth Service" "http://localhost:8081/api/v1/health" || exit 1
check_service "User Service" "http://localhost:8082/health" || exit 1
check_service "Movie Service" "http://localhost:8083/health" || exit 1
check_service "Search Service" "http://localhost:8084/health" || exit 1
check_service "Analytics Service" "http://localhost:8085/health" || exit 1
check_service "Actor Service" "http://localhost:8086/health" || exit 1
check_service "Recommendation Service" "http://localhost:8087/api/v1/health" || exit 1

# Шаг 7: Показать статус контейнеров
echo -e "\n${YELLOW}Статус контейнеров:${NC}"
docker-compose ps

# Шаг 8: Запуск E2E тестов
echo -e "\n${GREEN}========================================${NC}"
echo -e "${GREEN}  Запуск E2E тестов${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""

cd tests/e2e

# Установка зависимостей если нужно
if [ ! -f "go.sum" ]; then
    echo -e "${YELLOW}Установка зависимостей...${NC}"
    go mod download
    go mod tidy
fi

# Запуск тестов
echo -e "${YELLOW}Запуск тестов...${NC}"
set +e
go test -v -timeout 10m "$@"
TEST_EXIT_CODE=$?
set -e

cd ../..

# Шаг 9: Показать логи при ошибках
if [ $TEST_EXIT_CODE -ne 0 ]; then
    echo -e "\n${RED}========================================${NC}"
    echo -e "${RED}  Тесты завершились с ошибками${NC}"
    echo -e "${RED}========================================${NC}"
    echo -e "\n${YELLOW}Логи API Gateway:${NC}"
    docker-compose logs --tail=50 api-gateway
    echo -e "\n${YELLOW}Логи Auth Service:${NC}"
    docker-compose logs --tail=50 auth-service
else
    echo -e "\n${GREEN}========================================${NC}"
    echo -e "${GREEN}  Все тесты прошли успешно! ✓${NC}"
    echo -e "${GREEN}========================================${NC}"
fi

exit $TEST_EXIT_CODE
