# Recommendation Service

Сервис рекомендаций для платформы Cinematique. Предоставляет персонализированные рекомендации фильмов на основе истории просмотров, предпочтений пользователей и трендов.

## Возможности

### Алгоритмы рекомендаций

1. **Collaborative Filtering** - рекомендации на основе похожих пользователей
2. **Content-Based** - рекомендации на основе жанров и актеров
3. **Hybrid** - комбинация collaborative (60%) и content-based (40%)
4. **Trending** - популярные фильмы с расчетом trend score

### API Endpoints

```
GET  /api/v1/recommendations?user_id={uuid}&limit=10&algorithm=hybrid
GET  /api/v1/recommendations/trending?limit=20&time_window=week
GET  /api/v1/recommendations/similar/:movieId?limit=10
POST /api/v1/interactions
GET  /api/v1/health
GET  /api/v1/ready
```

### Фильтры

- Жанры (genres)
- Минимальный/максимальный рейтинг (min_rating, max_rating)
- Год выпуска (year_from, year_to)
- Исключение фильмов (exclude_movies)

## Архитектура

```
recommendation-service/
├── cmd/server/           # Точка входа
├── internal/
│   └── recommendation/
│       ├── domain/       # Бизнес-логика и entities
│       ├── repository/   # Работа с Redis
│       ├── service/      # Recommendation engine
│       └── transport/
│           ├── http/     # REST API handlers
│           └── kafka/    # Event consumers
├── go.mod
├── Dockerfile
└── README.md
```

## Зависимости

- **Redis** - кэширование рекомендаций, профилей, метаданных
- **Kafka** - обработка событий взаимодействий пользователей
- **Shared packages** - общие компоненты (config, logger, cache, messaging)

## Kafka Events

### Входящие события

**user-interactions** - взаимодействия пользователей:
```json
{
  "user_id": "uuid",
  "movie_id": "string",
  "type": "view|favorite|rating|search|complete",
  "value": 0.0,
  "timestamp": "2024-01-01T00:00:00Z"
}
```

**content-events** - события контента:
```json
{
  "event_type": "view_started|view_progress|view_completed",
  "user_id": "uuid",
  "content_id": "string",
  "progress": 0.9,
  "timestamp": "2024-01-01T00:00:00Z"
}
```

## Запуск

### Локально

```bash
cd services/recommendation-service
go run cmd/server/main.go
```

### Docker

```bash
docker build -t recommendation-service .
docker run -p 8083:8083 recommendation-service
```

### Переменные окружения

```env
HTTP_PORT=8083
REDIS_HOST=localhost
REDIS_PORT=6379
KAFKA_BROKERS=localhost:9092
ENVIRONMENT=development
```

## Тестирование

```bash
# Все тесты
go test ./... -v

# Domain тесты
go test ./internal/recommendation/domain/... -v

# Kafka consumer тесты
go test ./internal/recommendation/transport/kafka/... -v
```

## Примеры использования

### Получить персонализированные рекомендации

```bash
curl "http://localhost:8083/api/v1/recommendations?user_id=123e4567-e89b-12d3-a456-426614174000&limit=10&algorithm=hybrid&genres=sci-fi,drama&min_rating=7.0"
```

### Получить трендовые фильмы

```bash
curl "http://localhost:8083/api/v1/recommendations/trending?limit=20&time_window=week"
```

### Получить похожие фильмы

```bash
curl "http://localhost:8083/api/v1/recommendations/similar/movie-123?limit=10"
```

### Записать взаимодействие

```bash
curl -X POST http://localhost:8083/api/v1/interactions \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "123e4567-e89b-12d3-a456-426614174000",
    "movie_id": "movie-123",
    "type": "favorite",
    "value": 1.0
  }'
```

## Метрики

Сервис экспортирует метрики Prometheus на порту, указанном в `MONITORING_PORT`.

## Статус

✅ Domain Layer - реализован и протестирован
✅ Repository Layer - реализован
✅ Service Layer - 4 алгоритма реализованы
✅ HTTP Handler - полный REST API
✅ Kafka Consumer - обработка событий
✅ Main.go - инициализация сервиса
✅ Dockerfile - готов к деплою
