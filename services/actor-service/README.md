# Actor Service

Микросервис для управления актерами в системе Cinematique.

## Описание

Actor Service отвечает за:
- CRUD операции с актерами
- Управление фильмографией актеров
- Поиск актеров
- Публикацию событий в Kafka
- Автоматические миграции БД

## Технологии

- **Go 1.23.0**
- **PostgreSQL** - основное хранилище
- **Redis** - кэширование
- **Kafka** - обмен событиями
- **Gin** - HTTP фреймворк
- **Prometheus** - метрики

## API Endpoints

### Актеры

#### Получить список актеров
```http
GET /api/v1/actors?limit=20&offset=0
```

#### Поиск актеров
```http
GET /api/v1/actors/search?q=Tom+Hanks
```

#### Получить актера по ID
```http
GET /api/v1/actors/:id
```

#### Создать актера
```http
POST /api/v1/actors
Content-Type: application/json

{
  "id": "uuid",
  "name": "Tom Hanks",
  "biography": "American actor and filmmaker",
  "birth_date": "1956-07-09T00:00:00Z"
}
```

#### Обновить актера
```http
PUT /api/v1/actors/:id
Content-Type: application/json

{
  "name": "Tom Hanks",
  "biography": "Updated biography",
  "birth_date": "1956-07-09T00:00:00Z"
}
```

#### Удалить актера
```http
DELETE /api/v1/actors/:id
```

#### Добавить фильм в фильмографию
```http
POST /api/v1/actors/:id/movies
Content-Type: application/json

{
  "movie_id": "uuid",
  "movie_title": "Forrest Gump",
  "year": 1994,
  "role": "Forrest Gump"
}
```

#### Популярные актеры
```http
GET /api/v1/actors/popular?limit=10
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
- `KAFKA_GROUP_ID` - ID группы потребителей (по умолчанию: actor-service)

### Logging
- `LOG_LEVEL` - уровень логирования: debug, info, warn, error (по умолчанию: info)
- `LOG_FORMAT` - формат логов: json, console (по умолчанию: json)
- `ENVIRONMENT` - окружение: development, production (по умолчанию: development)

## Kafka Events

### Публикуемые события

#### ActorCreated
```json
{
  "event_type": "actor-created",
  "actor_id": "uuid",
  "actor_name": "Tom Hanks",
  "biography": "American actor",
  "birth_date": "1956-07-09",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### ActorUpdated
```json
{
  "event_type": "actor-updated",
  "actor_id": "uuid",
  "actor_name": "Tom Hanks",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### ActorDeleted
```json
{
  "event_type": "actor-deleted",
  "actor_id": "uuid",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### MovieAddedToActor
```json
{
  "event_type": "movie-added-to-actor",
  "actor_id": "uuid",
  "movie_id": "uuid",
  "movie_title": "Forrest Gump",
  "year": 1994,
  "timestamp": "2024-01-01T00:00:00Z"
}
```

### Потребляемые события

#### MovieCreated / MovieUpdated
Обновляет информацию о фильмах в фильмографии актеров.

## Запуск

### Локально

```bash
# Установить зависимости
go mod download

# Запустить сервис (миграции выполнятся автоматически)
go run ./services/actor-service/cmd/server
```

### Docker

```bash
# Собрать образ
docker build -t actor-service:latest -f services/actor-service/Dockerfile .

# Запустить контейнер
docker run -p 8080:8080 \
  -e DB_HOST=postgres \
  -e REDIS_HOST=redis \
  -e KAFKA_BROKERS=kafka:9092 \
  actor-service:latest
```

### Docker Compose

```bash
docker-compose up actor-service
```

## Тестирование

```bash
# Unit тесты
go test ./services/actor-service/...

# Integration тесты (требуется инфраструктура)
go test -tags=integration ./services/actor-service/...

# Тесты с покрытием
go test -cover ./services/actor-service/...
```

## Миграции БД

Actor Service имеет встроенный migrator, который автоматически выполняет миграции при запуске.

Миграции создают следующие таблицы:
- `actors` - основная таблица актеров
- `actor_movies` - связь актеров с фильмами (фильмография)

## Архитектура

```
services/actor-service/
├── cmd/
│   └── server/          # Точка входа
│       ├── main.go
│       └── main_test.go
├── internal/
│   └── actor/
│       ├── domain/      # Доменная логика
│       ├── repository/  # Слой данных (включая migrator)
│       ├── service/     # Бизнес-логика
│       └── transport/   # HTTP и Kafka handlers
│           ├── http/
│           └── kafka/
├── k8s/                 # Kubernetes манифесты
├── Dockerfile
└── README.md
```

## Особенности

### Встроенный Migrator

Actor Service использует встроенный migrator для управления схемой БД:

```go
migrator := repository.NewMigrator(db)
if err := migrator.Up(); err != nil {
    log.Fatal(err)
}
```

Миграции выполняются автоматически при старте сервиса.

### Кэширование

Сервис использует Redis для кэширования данных актеров. При недоступности Redis сервис продолжает работать без кэша.

## Мониторинг

Сервис экспортирует метрики Prometheus на `/metrics`:

- `http_requests_total` - общее количество HTTP запросов
- `http_request_duration_seconds` - длительность HTTP запросов
- `actor_operations_total` - количество операций с актерами
- `cache_hits_total` - попадания в кэш
- `cache_misses_total` - промахи кэша

## Troubleshooting

### Сервис не запускается

1. Проверьте доступность PostgreSQL: `pg_isready -h localhost -p 5432`
2. Проверьте доступность Redis: `redis-cli ping`
3. Проверьте доступность Kafka: `kafka-topics.sh --list --bootstrap-server localhost:9092`
4. Проверьте логи: `docker logs cinematique-actor-service`

### Ошибки миграций

Если миграции не выполняются автоматически, проверьте:
- Права пользователя БД на создание таблиц
- Логи сервиса на наличие ошибок миграций
- Состояние таблицы `schema_migrations`

### Проблемы с Kafka

Сервис может работать без Kafka (события не будут публиковаться). Проверьте логи на предмет ошибок подключения.
