#!/bin/bash

set -e

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${GREEN}Запуск инфраструктурных сервисов...${NC}"

docker-compose up -d postgres redis zookeeper kafka elasticsearch clickhouse prometheus grafana kafdrop

echo -e "${YELLOW}Ожидание готовности сервисов (30 секунд)...${NC}"
sleep 30

echo -e "${GREEN}Инфраструктура запущена!${NC}"
echo ""
echo "Доступные сервисы:"
echo "  PostgreSQL:     localhost:5433"
echo "  Redis:          localhost:6379"
echo "  Kafka:          localhost:9092"
echo "  Elasticsearch:  localhost:9200"
echo "  ClickHouse:     localhost:8123"
echo "  Prometheus:     http://localhost:9090"
echo "  Grafana:        http://localhost:3000 (admin/admin)"
echo "  Kafdrop:        http://localhost:9000"
echo ""
echo -e "${YELLOW}Для запуска микросервисов используйте:${NC}"
echo "  docker-compose up -d auth-service user-service movie-service search-service analytics-service actor-service recommendation-service api-gateway"
