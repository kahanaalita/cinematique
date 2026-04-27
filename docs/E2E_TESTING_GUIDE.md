# 🧪 Руководство по E2E тестированию Cinematique

## 📋 Содержание

1. [Быстрый старт](#быстрый-старт)
2. [Требования](#требования)
3. [Структура проекта](#структура-проекта)
4. [Запуск тестов](#запуск-тестов)
5. [Troubleshooting](#troubleshooting)

---

## 🚀 Быстрый старт

### Вариант 1: Автоматический запуск (рекомендуется)

```bash
# Запустить поддерживаемый smoke flow одной командой
./run-e2e-tests.sh

# Запустить smoke flow явно
./run-e2e-tests.sh -run TestSmokeFlow
```

Этот скрипт автоматически:
- Остановит существующие контейнеры
- Соберёт Docker образы
- Запустит инфраструктуру (PostgreSQL, Redis, Kafka, Elasticsearch, ClickHouse)
- Запустит все микросервисы
- Проверит доступность сервисов
- Запустит E2E тесты
- Покажет логи при ошибках
- Остановит контейнеры после завершения

### Вариант 2: Ручной запуск

```bash
# 1. Запустить инфраструктуру
./start-infrastructure.sh

# 2. Запустить микросервисы
docker-compose up -d auth-service user-service movie-service actor-service \
  search-service recommendation-service analytics-service api-gateway

# 3. Подождать готовности (30 секунд)
sleep 30

# 4. Проверить статус
docker-compose ps

# 5. Запустить тесты
cd tests/e2e
./run_tests.sh

# 6. Остановить всё
cd ../..
docker-compose down
```

---

## 📦 Требования

### Обязательно:
- Docker 20.10+
- Docker Compose 2.0+
- Go 1.23.0
- 8GB RAM минимум
- 20GB свободного места на диске

### Проверка:
```bash
docker --version
docker-compose --version
go version
```

---

## 📁 Структура проекта

```
cinematique/
├── docker-compose.yaml           # Конфигурация всех сервисов
├── run-e2e-tests.sh             # Автоматический запуск тестов
├── start-infrastructure.sh       # Запуск только инфраструктуры
├── E2E_TESTING_GUIDE.md         # Это руководство
│
├── services/                     # Микросервисы
│   ├── api-gateway/
│   ├── auth-service/
│   ├── user-service/
│   ├── movie-service/
│   ├── actor-service/
│   ├── search-service/
│   ├── recommendation-service/
│   └── analytics-service/
│
└── tests/e2e/                   # E2E тесты
    ├── setup_test.go
    ├── smoke_flow_test.go
    ├── run_tests.sh
    ├── Makefile
    └── README.md
```

---

## 🧪 Запуск тестов

### Все тесты
```bash
./run-e2e-tests.sh
```

### Поддерживаемый smoke flow
```bash
./run-e2e-tests.sh -run TestSmokeFlow
```

### Короткие тесты (быстрая проверка)
```bash
cd tests/e2e
./run_tests.sh short
```

### С подробным выводом
```bash
./run-e2e-tests.sh -v
```

### Только проверка сервисов (без тестов)
```bash
cd tests/e2e
./run_tests.sh -c
```

## ✅ Подтвержденный baseline

На текущем состоянии репозитория подтвержден проход поддерживаемого smoke-сценария:

```bash
cd tests/e2e
go test ./... -run TestSmokeFlow -count=1 -v
```

Подтвержденный результат:
- все обязательные сервисы проходят `health`
- регистрация и логин проходят через `api-gateway`
- профиль пользователя доступен сразу после регистрации
- smoke-сценарий завершается с `PASS`

---

## 🔧 Управление сервисами

### Запуск всех сервисов
```bash
docker-compose up -d
```

### Запуск только инфраструктуры
```bash
./start-infrastructure.sh
```

### Запуск конкретного сервиса
```bash
docker-compose up -d api-gateway
docker-compose up -d auth-service
```

### Просмотр логов
```bash
# Все сервисы
docker-compose logs -f

# Конкретный сервис
docker-compose logs -f api-gateway
docker-compose logs -f auth-service

# Последние 50 строк
docker-compose logs --tail=50 api-gateway
```

### Проверка статуса
```bash
docker-compose ps
```

### Остановка
```bash
# Остановить всё
docker-compose down

# Остановить и удалить volumes
docker-compose down -v

# Остановить конкретный сервис
docker-compose stop api-gateway
```

### Пересборка образов
```bash
# Пересобрать всё
docker-compose build

# Пересобрать конкретный сервис
docker-compose build api-gateway

# Пересобрать без кэша
docker-compose build --no-cache
```

---

## 🐛 Troubleshooting

### Проблема: "API Gateway is not available"

**Причина:** Сервисы ещё не запустились или упали

**Решение:**
```bash
# Проверить статус
docker-compose ps

# Проверить логи
docker-compose logs api-gateway

# Перезапустить
docker-compose restart api-gateway

# Или пересоздать
docker-compose up -d --force-recreate api-gateway
```

### Проблема: "connection refused"

**Причина:** Порт занят или сервис не слушает

**Решение:**
```bash
# Проверить какие порты заняты
lsof -i :8080
lsof -i :8081

# Убить процесс на порту
kill -9 <PID>

# Изменить порт в docker-compose.yaml
# Например: "8090:8080" вместо "8080:8080"
```

### Проблема: Kafka не стартует после повторного запуска стека

**Симптом:** в логах Kafka есть `NodeExistsException` для `/brokers/ids/1`

**Причина:** в Zookeeper осталась протухшая ephemeral session от предыдущего запуска

**Решение:**
```bash
docker-compose logs --tail=80 kafka
docker-compose logs --tail=60 zookeeper

# После истечения старой Zookeeper session обычно достаточно:
docker-compose up -d kafka

# Затем при необходимости дозапустить зависящие сервисы:
docker-compose up -d auth-service user-service movie-service actor-service \
  search-service analytics-service api-gateway
```

### Проблема: "build failed"

**Причина:** Ошибка компиляции или отсутствие зависимостей

**Решение:**
```bash
# Проверить логи сборки
docker-compose build api-gateway 2>&1 | tee build.log

# Пересобрать без кэша
docker-compose build --no-cache api-gateway

# Проверить Dockerfile
cat services/api-gateway/Dockerfile
```

### Проблема: Тесты падают с timeout

**Причина:** Сервисы медленно отвечают

**Решение:**
```bash
# Увеличить timeout в тестах
go test -v -timeout 15m

# Или запустить короткие тесты
cd tests/e2e
./run_tests.sh short
```

### Проблема: "no space left on device"

**Причина:** Закончилось место на диске

**Решение:**
```bash
# Очистить неиспользуемые образы
docker system prune -a

# Очистить volumes
docker volume prune

# Очистить всё
docker system prune -a --volumes
```

### Проблема: Сервис постоянно перезапускается

**Причина:** Ошибка в коде или неправильная конфигурация

**Решение:**
```bash
# Посмотреть логи
docker-compose logs --tail=100 auth-service

# Запустить в интерактивном режиме
docker-compose up auth-service

# Проверить переменные окружения
docker-compose config
```

### Проблема: PostgreSQL не запускается

**Причина:** Порт 5432 занят или данные повреждены

**Решение:**
```bash
# Проверить порт
lsof -i :5433

# Удалить volume и пересоздать
docker-compose down -v
docker-compose up -d postgres

# Проверить логи
docker-compose logs postgres
```

---

## 📊 Мониторинг

### Доступные UI

После запуска `docker-compose up -d` доступны:

- **API Gateway:** http://localhost:8080
- **Prometheus:** http://localhost:9090
- **Grafana:** http://localhost:3000 (admin/admin)
- **Kafdrop (Kafka UI):** http://localhost:9000
- **Elasticsearch:** http://localhost:9200
- **ClickHouse:** http://localhost:8123

### Health Checks

```bash
# API Gateway
curl http://localhost:8080/health

# Auth Service
curl http://localhost:8081/api/v1/health

# User Service
curl http://localhost:8082/health

# Movie Service
curl http://localhost:8083/health

# Search Service
curl http://localhost:8084/health

# Analytics Service
curl http://localhost:8085/health

# Actor Service
curl http://localhost:8086/health

# Recommendation Service
curl http://localhost:8087/api/v1/health
```

### Метрики

```bash
# Prometheus метрики API Gateway
curl http://localhost:8080/metrics

# Prometheus метрики Auth Service
curl http://localhost:8081/metrics
```

---

## 🎯 Что тестируется

### Smoke Flow (smoke_flow_test.go)
- Регистрация пользователя
- Логин
- Получение профиля
- Поиск фильмов
- Analytics realtime
- Refresh токена, если он выдается сервисом
- Logout

---

## ⏱️ Время выполнения

- **Сборка образов:** ~5-10 минут (первый раз)
- **Запуск сервисов:** ~1-2 минуты
- **Поддерживаемый smoke flow:** ~1-2 минуты
- **Короткий smoke flow:** ~1 минута

---

## 📈 Следующие шаги

После успешного прохождения E2E тестов:

1. ✅ **E2E тесты** - ГОТОВО
2. ⏭️ **Load тесты** - Следующий шаг (tests/load/)
3. ⏭️ **AlertManager** - Настройка алертов
4. ⏭️ **Backup Strategy** - Автоматические бэкапы
5. ⏭️ **CI/CD Integration** - GitHub Actions

---

## 💡 Советы

1. **Используйте автоматический скрипт** `./run-e2e-tests.sh` для полного цикла
2. **Запускайте короткие тесты** во время разработки
3. **Проверяйте логи** при ошибках: `docker-compose logs -f`
4. **Очищайте volumes** между запусками если нужно: `docker-compose down -v`
5. **Мониторьте ресурсы:** `docker stats`

---

## 🆘 Получить помощь

```bash
# Помощь по скрипту
./run-e2e-tests.sh --help

# Помощь по тестам
cd tests/e2e
./run_tests.sh --help

# Статус контейнеров
docker-compose ps

# Логи всех сервисов
docker-compose logs

# Использование ресурсов
docker stats
```

---

**Последнее обновление:** 5 декабря 2024  
**Версия:** 1.0  
**Статус:** E2E тесты готовы к запуску
