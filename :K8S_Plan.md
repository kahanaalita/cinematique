# План реализации микросервисной архитектуры Cinematique (TDD подход)

## 🎯 **Основной принцип: Test-Driven Development (TDD)**

**Важнейшее правило:** Всегда начинаем с написания тестов, которые проходят успешно (FAILING тесты), а затем реализуем код, который заставляет эти тесты проходить. 

**Процесс TDD:**
1. **Red:** Пишем тест, который ожидает определенное поведение
2. **Green:** Пишем минимальный код, чтобы тест прошел
3. **Refactor:** Улучшаем код, сохраняя прохождение тестов

Этот подход гарантирует:
- ✅ 100% покрытие кода тестами
- ✅ Чистую архитектуру и дизайн
- ✅ Немедленную обратную связь
- ✅ Уверенность при рефакторинге

---

**Фаза 0: Подготовка инфраструктуры разработки**
Настройка локального окружения
Посмотри на этот проект, какие пункты были выполнены, проходит ли теста.
Установка minikube/kind для локального K8s кластера
Установка kubectl, helm, skaffold
Настройка Docker registry (локальный или Docker Hub)
Создание базовой структуры репозитория с Go modules
Настройка CI/CD пайплайна

GitHub Actions / GitLab CI для запуска тестов
Линтеры (golangci-lint)
Автоматическая сборка Docker образов
Фаза 1: Shared библиотеки и инфраструктурный код
1.1 Пакет shared/config
**TDD процесс:**
- **Red:** Сначала пишем тесты для загрузки, валидации и дефолтных значений
- **Green:** Реализуем минимальный код для прохождения тестов
- **Refactor:** Оптимизируем структуру и производительность

**Тесты (пишем первыми):**

Тест загрузки конфигурации из ENV переменных
Тест валидации обязательных полей
Тест дефолтных значений
**Реализация (после прохождения тестов):**

Структуры конфигурации для каждого сервиса
Загрузка через viper/envconfig

1.2 Пакет shared/logger
**TDD процесс:**
- **Red:** Пишем тесты для форматирования, уровней и контекста
- **Green:** Реализуем базовый logger
- **Refactor:** Добавляем middleware и оптимизации

**Тесты (пишем первыми):**

Тест форматирования логов (JSON)
Тест уровней логирования
Тест добавления контекстных полей (trace_id, service_name)
**Реализация (после прохождения тестов):**

Обёртка над zap/zerolog
Middleware для HTTP с request_id

1.3 Пакет shared/database
**TDD процесс:**
- **Red:** Пишем тесты для подключения, пула и миграций
- **Green:** Реализуем базовый database wrapper
- **Refactor:** Добавляем health checks и оптимизации

**Тесты (пишем первыми):**

Тест подключения к PostgreSQL (testcontainers)
Тест пула соединений
Тест reconnect при потере связи
Тест миграций (golang-migrate)
**Реализация (после прохождения тестов):**

Connection pool с pgxpool
Миграции
Health check функция

1.4 Пакет shared/cache
**TDD процесс:**
- **Red:** Пишем тесты для Redis операций
- **Green:** Реализуем базовый cache wrapper
- **Refactor:** Добавляем оптимизации и batch операции

**Тесты (пишем первыми):**

Тест подключения к Redis (testcontainers)
Тест Set/Get/Delete операций
Тест TTL
Тест сериализации структур
Реализация:

Redis клиент (go-redis)
Generic методы для кэширования
1.5 Пакет shared/messaging
Тесты:

Тест подключения к Kafka (testcontainers)
Тест публикации сообщения
Тест консьюмера с обработкой
Тест retry при ошибках
Тест dead letter queue
Реализация:

Producer с гарантией доставки
Consumer group с graceful shutdown
Сериализация через protobuf/JSON
1.6 Пакет shared/http
Тесты:

Тест middleware для логирования
Тест middleware для метрик
Тест middleware для recovery
Тест middleware для CORS
Тест health/ready эндпоинтов
Реализация:

Chi/Gin router с middleware стеком
Стандартные handlers (/health, /ready, /metrics)
1.7 Пакет shared/auth
Тесты:

Тест валидации JWT токена
Тест извлечения claims
Тест проверки ролей
Тест expired токена
Реализация:

JWT валидатор
Middleware для авторизации
Интеграция с Keycloak
1.8 Пакет shared/metrics
Тесты:

Тест регистрации метрик
Тест HTTP request duration histogram
Тест custom counters
Реализация:

Prometheus metrics
Стандартные метрики для всех сервисов
Фаза 2: Auth Service
2.1 Domain Layer
Тесты:

Тест создания User entity
Тест валидации email
Тест валидации пароля (сложность)
Тест хеширования пароля
Реализация:

User entity
Value objects (Email, Password)
2.2 Repository Layer
Тесты (testcontainers + PostgreSQL):

Тест создания пользователя
Тест поиска по email
Тест поиска по ID
Тест обновления refresh token
Тест уникальности email
Реализация:

UserRepository interface
PostgreSQL implementation
2.3 Service Layer
Тесты (mocks):

Тест регистрации нового пользователя
Тест регистрации с существующим email (ошибка)
Тест логина с правильными credentials
Тест логина с неправильным паролем
Тест refresh token flow
Тест logout (инвалидация токена)
Тест интеграции с Keycloak
Реализация:

AuthService с бизнес-логикой
Keycloak client
2.4 Handler Layer
Тесты (httptest):

POST /api/v1/auth/register - успех
POST /api/v1/auth/register - validation error
POST /api/v1/auth/login - успех
POST /api/v1/auth/login - unauthorized
POST /api/v1/auth/refresh - успех
POST /api/v1/auth/logout - успех
GET /health, /ready
Реализация:

HTTP handlers
Request/Response DTOs
Validation
2.5 Kafka Integration
Тесты:

Тест публикации события user-registration
Тест формата сообщения
Реализация:

Event publisher для user events
2.6 Integration Tests
E2E тест полного flow регистрации и логина
Тест с реальным Keycloak (testcontainers)
Фаза 3: User Service
3.1 Domain Layer
Тесты:

Тест User entity с профилем
Тест UserPreferences
Тест WatchHistory entry
Реализация:

User aggregate
Profile, Preferences value objects
3.2 Repository Layer
Тесты:

Тест CRUD для User
Тест обновления профиля
Тест добавления в watch history
Тест получения watch history с пагинацией
Тест favorites (add/remove/list)
Реализация:

UserRepository
WatchHistoryRepository
FavoritesRepository
3.3 Service Layer
Тесты:

Тест получения профиля
Тест обновления профиля
Тест добавления фильма в историю
Тест получения рекомендаций на основе истории
Тест управления favorites
Реализация:

UserService
Кэширование профиля в Redis
3.4 Handler Layer
Тесты:

GET /api/v1/users/:id
PUT /api/v1/users/:id
GET /api/v1/users/:id/history
POST /api/v1/users/:id/favorites
DELETE /api/v1/users/:id/favorites/:movieId
Тесты авторизации (только свой профиль)
Реализация:

HTTP handlers с JWT middleware
3.5 Kafka Consumer
Тесты:

Тест обработки user-registration события
Тест создания профиля при регистрации
Реализация:

Consumer для user-registration topic
Фаза 4: Movie Service
4.1 Domain Layer
Тесты:

Тест Movie entity
Тест Genre value object
Тест Rating calculation
Тест Duration validation
Реализация:

Movie aggregate
Genre, Rating, Duration value objects
4.2 Repository Layer
Тесты:

Тест CRUD для Movie
Тест поиска по жанру
Тест поиска по году
Тест пагинации
Тест сортировки (rating, year, title)
Тест фильтрации по нескольким критериям
Реализация:

MovieRepository с query builder
4.3 Service Layer
Тесты:

Тест получения фильма по ID
Тест получения списка с фильтрами
Тест создания фильма (admin)
Тест обновления фильма
Тест удаления фильма
Тест инкремента просмотров
Тест кэширования популярных фильмов
Реализация:

MovieService
Redis кэш для hot data
4.4 Handler Layer
Тесты:

GET /api/v1/movies - список с пагинацией
GET /api/v1/movies/:id - детали фильма
POST /api/v1/movies - создание (admin only)
PUT /api/v1/movies/:id - обновление
DELETE /api/v1/movies/:id - удаление
GET /api/v1/movies/popular
GET /api/v1/movies/genres/:genre
Реализация:

HTTP handlers
Role-based access control
4.5 Kafka Integration
Тесты:

Тест публикации movie-views события
Тест публикации movie-updates для Search Service
Реализация:

Event publisher
Фаза 5: Actor Service
5.1 Domain Layer
Тесты:

Тест Actor entity
Тест Biography value object
Тест Filmography
Реализация:

Actor aggregate
5.2 Repository Layer
Тесты:

Тест CRUD для Actor
Тест поиска по имени
Тест связи actor-movie (many-to-many)
Тест получения фильмографии
Реализация:

ActorRepository
ActorMovieRepository
5.3 Service Layer
Тесты:

Тест получения актёра с фильмографией
Тест поиска актёров
Тест добавления актёра к фильму
Тест кэширования популярных актёров
Реализация:

ActorService
5.4 Handler Layer
Тесты:

GET /api/v1/actors
GET /api/v1/actors/:id
POST /api/v1/actors
PUT /api/v1/actors/:id
GET /api/v1/actors/:id/movies
GET /api/v1/movies/:id/actors
Реализация:

HTTP handlers
5.5 Kafka Integration
Тесты:

Тест публикации actor-updates
Реализация:

Event publisher
Фаза 6: Search Service
6.1 Elasticsearch Integration
Тесты (testcontainers):

Тест создания индексов (movies, actors)
Тест маппинга полей
Тест индексации документа
Тест обновления документа
Тест удаления документа
Реализация:

ES client wrapper
Index management
6.2 Search Repository
Тесты:

Тест полнотекстового поиска по названию
Тест поиска с fuzzy matching
Тест поиска с фильтрами (год, жанр, рейтинг)
Тест автодополнения (suggestions)
Тест поиска актёров
Тест комбинированного поиска
Реализация:

SearchRepository с ES queries
6.3 Service Layer
Тесты:

Тест поиска с ранжированием
Тест пагинации результатов
Тест агрегаций (facets по жанрам)
Реализация:

SearchService
6.4 Handler Layer
Тесты:

GET /api/v1/search?q=query
GET /api/v1/search/movies
GET /api/v1/search/actors
GET /api/v1/search/suggest
Реализация:

HTTP handlers
6.5 Kafka Consumer
Тесты:

Тест обработки movie-updates
Тест обработки actor-updates
Тест синхронизации индекса
Реализация:

Consumers для синхронизации с ES
Фаза 7: Analytics Service
7.1 ClickHouse Integration
Тесты:

Тест подключения
Тест создания таблиц
Тест batch insert
Тест агрегирующих запросов
Реализация:

ClickHouse client
Schema migrations
7.2 Repository Layer
Тесты:

Тест записи события просмотра
Тест записи события поиска
Тест получения статистики по фильму
Тест получения топ фильмов за период
Тест получения статистики пользователя
Реализация:

AnalyticsRepository
7.3 Service Layer
Тесты:

Тест агрегации просмотров по дням
Тест расчёта trending фильмов
Тест генерации отчётов
Реализация:

AnalyticsService
7.4 Handler Layer
Тесты:

GET /api/v1/analytics/movies/:id/stats
GET /api/v1/analytics/trending
GET /api/v1/analytics/reports/daily
Реализация:

HTTP handlers (admin only)
7.5 Kafka Consumer
Тесты:

Тест обработки movie-views
Тест обработки movie-searches
Тест batch processing
Реализация:

Consumers с batch insert в ClickHouse
Фаза 8: API Gateway (Ingress конфигурация)
8.1 Ingress Rules
Тесты:

Тест роутинга к каждому сервису
Тест rate limiting
Тест SSL termination
Тест CORS headers
Реализация:

Ingress YAML манифесты
Rate limit annotations
8.2 Authentication Middleware
Тесты:

Тест проверки JWT на gateway уровне
Тест пропуска public endpoints
Тест forwarding headers
Реализация:

Nginx/Envoy конфигурация
Фаза 9: Kubernetes манифесты
9.1 Namespaces и RBAC
Создание namespaces (prod, staging, monitoring)
ServiceAccounts
Roles и RoleBindings
9.2 ConfigMaps и Secrets
Тесты:

Тест что все env переменные заданы
Тест что secrets не в plain text
Реализация:

ConfigMaps для каждого сервиса
Secrets (sealed-secrets или external-secrets)
9.3 Deployments
Deployment для каждого микросервиса
Resource limits/requests
Liveness/Readiness probes
Rolling update strategy
9.4 Services
ClusterIP services для внутренней коммуникации
Headless services для StatefulSets
9.5 StatefulSets
PostgreSQL с PVC
Redis с persistence
Kafka + Zookeeper
Elasticsearch cluster
9.6 HPA
HorizontalPodAutoscaler для каждого сервиса
Метрики CPU/Memory
Custom metrics (requests per second)
9.7 Network Policies
Изоляция между namespaces
Разрешение только необходимого трафика
Фаза 10: Мониторинг и Observability
10.1 Prometheus
Тесты:

Тест что метрики экспортируются
Тест ServiceMonitor конфигурации
Реализация:

ServiceMonitors для всех сервисов
AlertManager rules
10.2 Grafana
Дашборды для каждого сервиса
Общий дашборд кластера
Алерты
10.3 Jaeger
Тесты:

Тест что traces отправляются
Тест propagation между сервисами
Реализация:

OpenTelemetry integration
Jaeger deployment
10.4 Loki
Сбор логов со всех подов
Grafana интеграция
Фаза 11: E2E и Load Testing
11.1 E2E Tests
Полный user journey: регистрация → логин → поиск → просмотр
Тест всех API endpoints
Тест error scenarios
11.2 Load Tests (k6/locust)
Тест производительности каждого сервиса
Тест под нагрузкой (1000 RPS)
Тест автоскейлинга
11.3 Chaos Engineering
Тест отказа пода
Тест отказа базы данных
Тест network partition
Фаза 12: Production Deployment
12.1 GitOps Setup
ArgoCD или Flux
Helm charts для всех компонентов
Environment-specific values
12.2 Secrets Management
HashiCorp Vault или AWS Secrets Manager
External Secrets Operator
12.3 Backup Strategy
PostgreSQL backups (pg_dump + S3)
Redis RDB snapshots
Elasticsearch snapshots
12.4 Disaster Recovery
Multi-region setup (если требуется)
Документация по восстановлению