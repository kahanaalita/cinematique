# Cinematique - Микросервисная платформа для управления кинотеатром

> Современная микросервисная архитектура на Go с использованием Docker, Kubernetes и event-driven подхода

[![Go Version](https://img.shields.io/badge/Go-1.23.0-00ADD8?style=flat&logo=go)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)](https://www.docker.com/)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-Ready-326CE5?style=flat&logo=kubernetes)](https://kubernetes.io/)

---

## 📋 Содержание

- [Архитектура](#архитектура)
- [Микросервисы](#микросервисы)
- [Технологический стек](#технологический-стек)
- [Быстрый старт](#быстрый-старт)
- [Разработка](#разработка)
- [Развертывание](#развертывание)
- [Мониторинг](#мониторинг)
- [Документация](#документация)

---

## 🏗️ Архитектура

Проект построен на микросервисной архитектуре с использованием event-driven подхода и shared библиотек.

```
┌─────────────────────────────────────────────────────────────┐
│                        API Gateway                          │
│                      (Port 8080)                            │
└────────────────────┬────────────────────────────────────────┘
                     │
        ┌────────────┼────────────┐
        │            │            │
   ┌────▼───┐   ┌───▼────┐  ┌───▼────┐
   │ Auth   │   │ Movie  │  │ Actor  │
   │ :8081  │   │ :8086  │  │ :8087  │
   └────┬───┘   └───┬────┘  └───┬────┘
        │           │            │
        └───────────┼────────────┘
                    │
        ┌───────────▼────────────┐
        │   Kafka Event Bus      │
        └────────────────────────┘
```

### Принципы архитектуры

- **Микросервисы**: Каждый сервис независим и отвечает за свой домен
- **Event-Driven**: Асинхронное взаимодействие через Kafka
- **Shared Libraries**: Переиспользуемые компоненты в `shared/pkg/`
- **API Gateway**: Единая точка входа для клиентов
- **Containerization**: Docker для локальной разработки, Kubernetes для production

---

## 🚀 Микросервисы

| Сервис | Порт | Описание | Технологии |
|--------|------|----------|------------|
| **API Gateway** | 8080 | Единая точка входа, маршрутизация | Gin, JWT |
| **Auth Service** | 8081 | Аутентификация и авторизация | JWT, Keycloak, PostgreSQL |
| **User Service** | 8082 | Управление пользователями | PostgreSQL, Redis, Kafka |
| **Content Service** | 8083 | Управление контентом | PostgreSQL, Redis, Kafka |
| **Search Service** | 8084 | Полнотекстовый поиск | Elasticsearch, Kafka |
| **Recommendation Service** | 8085 | Рекомендательная система | PostgreSQL, Redis |
| **Movie Service** | 8086 | Управление фильмами | PostgreSQL, Redis, Kafka |
| **Actor Service** | 8087 | Управление актерами | PostgreSQL, Redis, Kafka |
| **Analytics Service** | 8089 | Аналитика и метрики | ClickHouse, Kafka |

### Shared пакеты

Все общие компоненты вынесены в `shared/pkg/`:

```
shared/pkg/
├── auth/           # JWT, middleware, токены
├── cache/          # Redis кеширование
├── config/         # Конфигурация сервисов
├── database/       # PostgreSQL подключения
├── errors/         # Стандартизированные ошибки
├── http/           # HTTP сервер и утилиты
├── keycloak/       # Keycloak интеграция
├── logger/         # Структурированное логирование (zap)
├── messaging/      # Kafka Producer/Consumer
├── metrics/        # Prometheus метрики
├── middleware/     # HTTP middleware (CORS, RequestID, Recovery)
├── models/         # Доменные модели
└── ratelimit/      # Rate limiting через Redis
```

---

## 🛠️ Технологический стек

### Backend
- **Go 1.23.0** - основной язык
- **Gin** - HTTP фреймворк
- **pgx/v5** - нативный PostgreSQL драйвер
- **database/sql** - стандартная библиотека для работы с БД

### Базы данных
- **PostgreSQL 13** - основная БД
- **Redis 7** - кеш и rate limiting
- **Elasticsearch 8** - полнотекстовый поиск
- **ClickHouse** - аналитика

### Messaging & Events
- **Apache Kafka** - event bus
- **Zookeeper** - координация Kafka

### Мониторинг
- **Prometheus** - сбор метрик
- **Grafana** - визуализация
- **Kafdrop** - мониторинг Kafka

### Инфраструктура
- **Docker & Docker Compose** - контейнеризация
- **Kubernetes** - оркестрация (production)
- **Helm** - пакетный менеджер для K8s

---

## ⚡ Быстрый старт

### Предварительные требования

- Docker 20.10+
- Docker Compose 2.0+
- Go 1.23.0 (для локальной разработки)

### Запуск всех сервисов

```bash
# Клонирование репозитория
git clone <repository-url>
cd cinematique

# Запуск всех сервисов
docker-compose up -d

# Проверка работоспособности
./check-microservices.sh

# Просмотр логов
docker-compose logs -f

# Остановка
docker-compose down
```

### Проверка сервисов

После запуска доступны следующие endpoints:

- **API Gateway**: http://localhost:8080
- **Auth Service**: http://localhost:8081/health
- **Movie Service**: http://localhost:8086/health
- **Actor Service**: http://localhost:8087/health
- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/admin)
- **Kafdrop**: http://localhost:9000

---

## 💻 Разработка

### Структура проекта

```
cinematique/
├── services/              # Микросервисы
│   ├── auth-service/
│   ├── movie-service/
│   ├── actor-service/
│   └── ...
├── shared/                # Общие библиотеки
│   └── pkg/
│       ├── auth/
│       ├── database/
│       └── ...
├── k8s/                   # Kubernetes манифесты
├── docs/                  # Документация
├── tests/                 # E2E тесты
├── docker-compose.yaml    # Локальная разработка
└── go.mod                 # Единый go.mod для монорепо
```

### Локальная разработка

```bash
# Запуск конкретного сервиса
docker-compose up -d movie-service

# Пересборка сервиса
docker-compose up -d --build movie-service

# Просмотр логов сервиса
docker-compose logs -f movie-service

# Запуск тестов
go test ./services/movie-service/...

# Запуск E2E тестов
./run-e2e-tests.sh
```

### Добавление нового микросервиса

1. Создайте структуру в `services/new-service/`
2. Используйте shared пакеты из `shared/pkg/`
3. Добавьте сервис в `docker-compose.yaml`
4. Создайте K8s манифесты в `services/new-service/k8s/`
5. Обновите API Gateway для маршрутизации

Пример структуры:
```
services/new-service/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   └── ...
├── k8s/
│   ├── deployment.yaml
│   ├── service.yaml
│   └── ...
├── Dockerfile
└── README.md
```

---

## 🚢 Развертывание

### Docker Compose (локально)

```bash
# Запуск
docker-compose up -d

# Масштабирование сервиса
docker-compose up -d --scale movie-service=3

# Остановка
docker-compose down
```

### Kubernetes (production)

```bash
# Создание namespace
kubectl create namespace cinematique

# Развертывание всех сервисов
kubectl apply -f services/movie-service/k8s/
kubectl apply -f services/actor-service/k8s/
kubectl apply -f services/auth-service/k8s/
# ... для всех сервисов

# Проверка статуса
kubectl get pods -n cinematique
kubectl get services -n cinematique

# Просмотр логов
kubectl logs -f deployment/movie-service -n cinematique

# Масштабирование
kubectl scale deployment movie-service --replicas=5 -n cinematique
```

### Автомасштабирование (HPA)

Каждый сервис имеет HorizontalPodAutoscaler:

```yaml
# services/movie-service/k8s/hpa.yaml
minReplicas: 3
maxReplicas: 10
metrics:
  - CPU: 70%
  - Memory: 80%
```

---

## 📊 Мониторинг

### Prometheus

Метрики доступны на http://localhost:9090

Примеры запросов:
```promql
# Количество HTTP запросов
http_requests_total

# Latency запросов
http_request_duration_seconds

# Использование памяти
go_memstats_alloc_bytes
```

### Grafana

Дашборды доступны на http://localhost:3000

Предустановленные дашборды:
- Обзор микросервисов
- Метрики Kafka
- Метрики PostgreSQL
- Метрики Redis

### Логирование

Все сервисы используют структурированное логирование (zap):

```bash
# Просмотр логов всех сервисов
docker-compose logs -f

# Фильтрация по уровню
docker-compose logs -f | grep ERROR

# Логи конкретного сервиса
docker-compose logs -f movie-service
```

---

## 📚 Документация

### Документация сервисов

Каждый сервис имеет свой README:
- [Movie Service](./services/movie-service/README.md)
- [Actor Service](./services/actor-service/README.md)
- [Auth Service](./services/auth-service/README.md)

### Дополнительная документация

- [Keycloak Integration](./docs/KEYCLOAK_INTEGRATION.md)
- [Rate Limiting](./docs/RATE_LIMITING.md)
- [Migration Complete](./MIGRATION_COMPLETE.md)
- [Phase 7 Readiness](./PHASE_7_READINESS.md)

### API документация

API документация доступна через Swagger (если настроен):
- http://localhost:8080/swagger/index.html

---

## 🧪 Тестирование

### Unit тесты

```bash
# Все тесты
go test ./...

# Тесты конкретного сервиса
go test ./services/movie-service/...

# С покрытием
go test -cover ./...
```

### Integration тесты

```bash
# Запуск integration тестов
go test -tags=integration ./...
```

### E2E тесты

```bash
# Запуск E2E тестов
./run-e2e-tests.sh

# Или вручную
cd tests/e2e
go test -v ./...
```

---

## 🔒 Безопасность

### Аутентификация

- JWT токены для API
- Keycloak для SSO (опционально)
- Rate limiting для защиты от DDoS

### Секреты

Секреты управляются через:
- Environment variables (локально)
- Kubernetes Secrets (production)
- Vault (опционально)

---

## 🤝 Вклад в проект

1. Fork репозитория
2. Создайте feature branch (`git checkout -b feature/amazing-feature`)
3. Commit изменения (`git commit -m 'Add amazing feature'`)
4. Push в branch (`git push origin feature/amazing-feature`)
5. Откройте Pull Request

---

## 📝 Лицензия

[Укажите лицензию]

---

## 👥 Команда

[Информация о команде]

---

## 📞 Контакты

- **Email**: [email]
- **Slack**: [slack-channel]
- **Issues**: [github-issues]

---

**Версия**: 2.0 (Microservices)  
**Последнее обновление**: 2024-12-06
