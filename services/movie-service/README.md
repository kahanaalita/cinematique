# Movie Service

Микросервис для управления фильмами в системе Cinematique.

## Описание

Movie Service отвечает за:
- CRUD операции с фильмами
- Поиск и фильтрацию фильмов
- Управление связями фильмов с актерами
- Статистику просмотров
- Публикацию событий в Kafka

## Технологии

- **Go 1.23.0**
- **PostgreSQL** - основное хранилище
- **Redis** - кэширование
- **Kafka** - обмен событиями
- **Gin** - HTTP фреймворк
- **Prometheus** - метрики

## API Endpoints

### Фильмы

#### Получить список фильмов
```http
GET /api/v1/movies?page=1&page_size=20&sort_by=title&sort_desc=false
```

Query параметры:
- `page` - номер страницы (по умолчанию: 1)
- `page_size` - размер страницы (по умолчанию: 20, макс: 100)
- `sort_by` - поле сортировки: title, rating, release_date, views
- `sort_desc` - обратная сортировка (true/false)
- `genre` - фильтр по жанру (можно несколько)
- `year_min`, `year_max` - фильтр по году выпуска
- `rating_min`, `rating_max` - фильтр по рейтингу

#### Поиск фильмов
```http
GET /api/v1/movies/search?q=matrix&genre=sci-fi&year=1999&min_rating=8.0
```

#### Получить фильм по ID
```http
GET /api/v1/movies/:id
```

#### Создать фильм
```http
POST /api/v1/movies
Content-Type: application/json

{
  "title": "The Matrix",
  "genre": "sci-fi",
  "duration": 136,
  "rating": 8.7,
  "release_date": "1999-03-31"
}
```

#### Обновить фильм
```http
PUT /api/v1/movies/:id
Content-Type: application/json

{
  "title": "The Matrix Reloaded",
  "genre": "sci-fi",
  "duration": 138,
  "rating": 7.2
}
```

#### Удалить фильм
```http
DELETE /api/v1/movies/:id
```

### Дополнительные endpoints

#### Популярные фильмы
```http
GET /api/v1/movies/popular?limit=10
```

#### Фильмы по жанру
```http
GET /api/v1/movies/genres/:genre?page=1&page_size=20
```

#### Фильмы по году
```http
GET /api/v1/movies/years/:year?page=1&page_size=20
```

#### Статистика
```http
GET /api/v1/movies/stats
```

### Служебные endpoints

#### Health check
```http
GET /health
```

#### Readiness check
```http
GET /ready
```

#### Метрики Prometheus
```http
GET /metrics
```

## Переменные окружения

### HTTP Server
- `HTTP_PORT` - порт HTTP сервера (по умолчанию: 8080)
- `HTTP_READ_TIMEOUT` - таймаут чтения (по умолчанию: 15s)
- `HTTP_WRITE_TIMEOUT` - таймаут записи (по умолчанию: 15s)

### Database
- `DB_HOST` - хост PostgreSQL (по умолчанию: localhost)
- `DB_PORT` - порт PostgreSQL (по умолчанию: 5432)
- `DB_USER` - пользователь БД (по умолчанию: postgres)
- `DB_PASSWORD` - пароль БД
- `DB_NAME` - имя БД (по умолчанию: cinematheque)
- `DB_SSL_MODE` - режим SSL (по умолчанию: disable)
- `DB_MAX_CONNS` - макс. соединений (по умолчанию: 25)
- `DB_MIN_CONNS` - мин. соединений (по умолчанию: 5)

### Redis
- `REDIS_HOST` - хост Redis (по умолчанию: localhost)
- `REDIS_PORT` - порт Redis (по умолчанию: 6379)
- `REDIS_PASSWORD` - пароль Redis
- `REDIS_DB` - номер БД Redis (по умолчанию: 0)

### Kafka
- `KAFKA_BROKERS` - список брокеров через запятую (по умолчанию: localhost:9092)
- `KAFKA_GROUP_ID` - ID группы потребителей (по умолчанию: movie-service)

### Logging
- `LOG_LEVEL` - уровень логирования: debug, info, warn, error (по умолчанию: info)
- `LOG_FORMAT` - формат логов: json, console (по умолчанию: json)
- `ENVIRONMENT` - окружение: development, production (по умолчанию: development)

## Kafka Events

### Публикуемые события

#### MovieCreated
```json
{
  "event_type": "movie.created",
  "movie_id": "uuid",
  "title": "The Matrix",
  "genre": "sci-fi",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### MovieUpdated
```json
{
  "event_type": "movie.updated",
  "movie_id": "uuid",
  "changes": ["title", "rating"],
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### MovieDeleted
```json
{
  "event_type": "movie.deleted",
  "movie_id": "uuid",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### MovieViewed
```json
{
  "event_type": "movie.viewed",
  "movie_id": "uuid",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

### Потребляемые события

#### ActorCreated / ActorUpdated
Обновляет информацию об актерах в фильмах.

## Запуск

### Локально

```bash
# Установить зависимости
go mod download

# Запустить миграции
migrate -path ./services/movie-service/migrations -database "postgresql://user:pass@localhost:5432/cinematheque?sslmode=disable" up

# Запустить сервис
go run ./services/movie-service/cmd/server
```

### Docker

```bash
# Собрать образ
docker build -t movie-service:latest -f services/movie-service/Dockerfile .

# Запустить контейнер
docker run -p 8080:8080 \
  -e DB_HOST=postgres \
  -e REDIS_HOST=redis \
  -e KAFKA_BROKERS=kafka:9092 \
  movie-service:latest
```

### Docker Compose

```bash
docker-compose up movie-service
```

## Тестирование

```bash
# Unit тесты
go test ./services/movie-service/...

# Integration тесты (требуется инфраструктура)
go test -tags=integration ./services/movie-service/...

# Тесты с покрытием
go test -cover ./services/movie-service/...
```

## Миграции БД

Миграции находятся в `services/movie-service/migrations/`.

```bash
# Применить миграции
migrate -path ./services/movie-service/migrations \
  -database "postgresql://user:pass@localhost:5432/cinematheque?sslmode=disable" up

# Откатить миграции
migrate -path ./services/movie-service/migrations \
  -database "postgresql://user:pass@localhost:5432/cinematheque?sslmode=disable" down
```

## Архитектура

```
services/movie-service/
├── cmd/
│   └── server/          # Точка входа
│       ├── main.go
│       └── main_test.go
├── internal/
│   └── movie/
│       ├── domain/      # Доменная логика
│       ├── repository/  # Слой данных
│       ├── service/     # Бизнес-логика
│       └── transport/   # HTTP и Kafka handlers
│           ├── http/
│           └── kafka/
├── migrations/          # SQL миграции
├── Dockerfile
└── README.md
```

## Мониторинг

Сервис экспортирует метрики Prometheus на `/metrics`:

- `http_requests_total` - общее количество HTTP запросов
- `http_request_duration_seconds` - длительность HTTP запросов
- `movie_operations_total` - количество операций с фильмами
- `cache_hits_total` - попадания в кэш
- `cache_misses_total` - промахи кэша

## Troubleshooting

### Сервис не запускается

1. Проверьте доступность PostgreSQL: `pg_isready -h localhost -p 5432`
2. Проверьте доступность Redis: `redis-cli ping`
3. Проверьте доступность Kafka: `kafka-topics.sh --list --bootstrap-server localhost:9092`
4. Проверьте логи: `docker logs movie-service`

### Медленные запросы

1. Проверьте индексы в БД
2. Проверьте статистику кэша в метриках
3. Увеличьте `DB_MAX_CONNS` если много конкурентных запросов

### Проблемы с Kafka

Сервис может работать без Kafka (события не будут публиковаться). Проверьте логи на предмет ошибок подключения.
