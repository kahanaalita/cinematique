#!/bin/bash

# Скрипт проверки работоспособности микросервисов
# Phase 6.5.2: Локальное тестирование

set -e

echo "=========================================="
echo "Phase 6.5.2: Проверка микросервисов"
echo "=========================================="
echo ""

# Цвета для вывода
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # Без цвета

# Функция проверки здоровья сервиса
check_service() {
    local service_name=$1
    local port=$2
    local endpoint=${3:-"/health"}
    
    echo -n "Проверка $service_name (порт $port)... "
    
    if curl -s -f "http://localhost:$port$endpoint" > /dev/null 2>&1; then
        echo -e "${GREEN}✓ OK${NC}"
        return 0
    else
        echo -e "${RED}✗ FAILED${NC}"
        return 1
    fi
}

# Функция проверки что сервис запущен
check_container() {
    local container_name=$1
    
    if docker ps --format '{{.Names}}' | grep -q "^${container_name}$"; then
        return 0
    else
        return 1
    fi
}

echo "1. Проверка инфраструктурных сервисов..."
echo "----------------------------------------"

# PostgreSQL
echo -n "PostgreSQL... "
if docker exec cinematique-postgres pg_isready -U postgres > /dev/null 2>&1; then
    echo -e "${GREEN}✓ OK${NC}"
else
    echo -e "${RED}✗ FAILED${NC}"
fi

# Redis
echo -n "Redis... "
if docker exec cinematique-redis redis-cli ping > /dev/null 2>&1; then
    echo -e "${GREEN}✓ OK${NC}"
else
    echo -e "${RED}✗ FAILED${NC}"
fi

# Kafka
echo -n "Kafka... "
if check_container "cinematique-kafka"; then
    echo -e "${GREEN}✓ OK${NC}"
else
    echo -e "${RED}✗ FAILED${NC}"
fi

# Elasticsearch
echo -n "Elasticsearch... "
if curl -s -f "http://localhost:9200/_cluster/health" > /dev/null 2>&1; then
    echo -e "${GREEN}✓ OK${NC}"
else
    echo -e "${RED}✗ FAILED${NC}"
fi

# ClickHouse
echo -n "ClickHouse... "
if curl -s -f "http://localhost:8123/ping" > /dev/null 2>&1; then
    echo -e "${GREEN}✓ OK${NC}"
else
    echo -e "${RED}✗ FAILED${NC}"
fi

echo ""
echo "2. Проверка микросервисов..."
echo "----------------------------------------"

# Счетчики
total=0
success=0
failed=0

# Auth Service
total=$((total + 1))
if check_service "auth-service" 8081; then
    success=$((success + 1))
else
    failed=$((failed + 1))
fi

# User Service
total=$((total + 1))
if check_service "user-service" 8082; then
    success=$((success + 1))
else
    failed=$((failed + 1))
fi

# Content Service
total=$((total + 1))
if check_service "content-service" 8083; then
    success=$((success + 1))
else
    failed=$((failed + 1))
fi

# Search Service
total=$((total + 1))
if check_service "search-service" 8084; then
    success=$((success + 1))
else
    failed=$((failed + 1))
fi

# Recommendation Service
total=$((total + 1))
if check_service "recommendation-service" 8085; then
    success=$((success + 1))
else
    failed=$((failed + 1))
fi

# Movie Service
total=$((total + 1))
if check_service "movie-service" 8086; then
    success=$((success + 1))
else
    failed=$((failed + 1))
fi

# Actor Service
total=$((total + 1))
if check_service "actor-service" 8087; then
    success=$((success + 1))
else
    failed=$((failed + 1))
fi

# Analytics Service
total=$((total + 1))
if check_service "analytics-service" 8089; then
    success=$((success + 1))
else
    failed=$((failed + 1))
fi

# API Gateway
total=$((total + 1))
if check_service "api-gateway" 8080 "/"; then
    success=$((success + 1))
else
    failed=$((failed + 1))
fi

echo ""
echo "3. Проверка отсутствия монолита..."
echo "----------------------------------------"

if check_container "cinematique-app" || check_container "cinematique-monolith"; then
    echo -e "${RED}✗ ОШИБКА: Монолит все еще запущен!${NC}"
    echo "Необходимо остановить монолит перед удалением internal/"
    exit 1
else
    echo -e "${GREEN}✓ Монолит не запущен${NC}"
fi

echo ""
echo "=========================================="
echo "Результаты проверки:"
echo "=========================================="
echo -e "Всего сервисов: $total"
echo -e "${GREEN}Работают: $success${NC}"
echo -e "${RED}Не работают: $failed${NC}"
echo ""

if [ $failed -eq 0 ]; then
    echo -e "${GREEN}✓ Все микросервисы работают корректно!${NC}"
    echo ""
    echo "Готовность к Phase 7 (удаление internal/):"
    echo "  ✓ Монолит отключен"
    echo "  ✓ Все микросервисы работают"
    echo "  ✓ Инфраструктура готова"
    echo ""
    echo -e "${GREEN}Можно приступать к Phase 7!${NC}"
    exit 0
else
    echo -e "${RED}✗ Некоторые сервисы не работают${NC}"
    echo ""
    echo "Рекомендации:"
    echo "  1. Проверьте логи: docker-compose logs <service-name>"
    echo "  2. Перезапустите проблемные сервисы: docker-compose restart <service-name>"
    echo "  3. Проверьте конфигурацию в docker-compose.yaml"
    echo ""
    exit 1
fi
