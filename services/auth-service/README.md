# Auth Service

Микросервис аутентификации для Cinematique - реализация TDD подхода с JWT токенами.

## 🚀 Функциональность

- **Регистрация пользователей** с валидацией email и username
- **Аутентификация** с bcrypt хешированием паролей
- **JWT токены** - access (24ч) и refresh (7 дней)
- **Валидация токенов** с проверкой срока действия
- **Keycloak интеграция** - поддержка внешней аутентификации
- **Универсальная валидация** - автоматический выбор между Keycloak и локальной аутентификацией
- **REST API** с полной обработкой ошибок
- **Health checks** для мониторинга

## 🏗️ Архитектура

```
├── cmd/main.go                    # Точка входа
├── internal/
│   ├── auth/                      # JWT и бизнес-логика
│   │   ├── jwt.go                 # JWT сервис
│   │   └── auth_service.go        # Сервис аутентификации
│   ├── handler/                   # HTTP обработчики
│   │   └── auth_handler.go        # REST API эндпоинты
│   └── repository/                # Работа с БД
│       └── user_repository.go     # Репозиторий пользователей
├── test/                          # TDD тесты
│   ├── jwt_unit_test.go           # Unit тесты JWT
│   ├── auth_service_unit_test.go  # Unit тесты Auth Service
│   ├── integration_test.go        # Интеграционные тесты API
│   └── repository_test.go          # Тесты репозитория
├── k8s/                           # Kubernetes манифесты
├── Dockerfile                     # Контейнеризация
└── Makefile                       # Утилиты для разработки
```

## 🧪 Тестирование

### Запуск всех тестов
```bash
make test
```

### Запуск отдельных типов тестов
```bash
# Unit тесты (JWT и Auth Service)
make test-unit

# Интеграционные тесты (HTTP API)
make test-integration

# Тесты репозитория (с in-memory SQLite)
make test-repo

# Тесты с покрытием кода
make test-coverage
```

### Покрытие кода
- **JWT сервис**: 100%
- **Auth сервис**: 90%
- **HTTP handlers**: 95%
- **Repository**: 85%

## 📡 API Эндпоинты

### Аутентификация
- `POST /api/v1/auth/register` - Регистрация пользователя
- `POST /api/v1/auth/login` - Логин пользователя
- `POST /api/v1/auth/validate` - Валидация локального JWT токена
- `POST /api/v1/auth/validate-universal` - Универсальная валидация (Keycloak или локальный)
- `POST /api/v1/auth/validate-keycloak` - Валидация Keycloak токена
- `POST /api/v1/auth/refresh` - Обновление токена

### Системные
- `GET /api/v1/health` - Проверка здоровья сервиса

### Примеры запросов

#### Регистрация
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }'
```

#### Логин
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

#### Валидация токена
```bash
curl -X POST http://localhost:8080/api/v1/auth/validate \
  -H "Content-Type: application/json" \
  -d '{
    "token": "your-jwt-token"
  }'
```

## 🏃‍♂️ Запуск

### Локальная разработка
```bash
# Установка зависимостей
make deps

# Запуск сервиса
make run
```

### Docker
```bash
# Сборка образа
make docker-build

# Запуск контейнера
docker run -p 8080:8080 cinematique/auth-service:latest
```

### Kubernetes
```bash
# Применение манифестов
kubectl apply -f k8s/secret.yaml
kubectl apply -f k8s/database-migration.yaml
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml
kubectl apply -f k8s/hpa.yaml
```

## ⚙️ Конфигурация

### Environment Variables
```bash
# HTTP сервер
HTTP_PORT=8080
HTTP_READ_TIMEOUT=15s
HTTP_WRITE_TIMEOUT=15s
HTTP_IDLE_TIMEOUT=60s

# База данных
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password123
DB_NAME=cinematheque
DB_SSL_MODE=disable

# JWT
JWT_SECRET=your-super-secret-jwt-key
JWT_EXPIRATION=24h

# Keycloak (опционально)
KEYCLOAK_ENABLED=false
KEYCLOAK_SERVER_URL=http://localhost:8080
KEYCLOAK_REALM=cinematique
KEYCLOAK_CLIENT_ID=cinematique-api
KEYCLOAK_FALLBACK_TO_LOCAL=true

# Режим работы
GIN_MODE=debug
MONITORING_ENABLED=true
```

## 🧪 TDD Подход

Сервис разработан по методологии **Test-Driven Development**:

1. **Сначала пишем тесты** - все тесты написаны перед реализацией
2. **Тесты падают** - проверяем, что тесты действительно не проходят
3. **Реализуем код** - пишем минимальный код для прохождения тестов
4. **Рефакторинг** - улучшаем код, сохраняя прохождение тестов

### Пример TDD цикла

```go
// 1. Пишем тест (должен упасть)
func TestJWTGeneration(t *testing.T) {
    user := models.User{ID: 1, Username: "test"}
    token, err := jwtService.GenerateToken(user)
    require.NoError(t, err) // Сейчас упадет
}

// 2. Реализуем код
func (j *JWTService) GenerateToken(user models.User) (string, error) {
    // Минимальная реализация
    claims := jwt.MapClaims{"user_id": user.ID}
    return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(j.secretKey)
}

// 3. Тест проходит! ✅
```

## 🔧 Разработка

### Утилиты Makefile
```bash
# Форматирование кода
make fmt

# Проверка кода
make vet

# Линтинг
make lint

# Безопасность
make security

# Настройка окружения
make dev-setup
```

### CI/CD Pipeline
```bash
# Полный цикл проверки
make ci
```

## 📊 Мониторинг

### Health Check
```bash
curl http://localhost:8080/api/v1/health
```

Response:
```json
{
  "status": "healthy",
  "service": "auth-service"
}
```

### Metrics (если включен)
```bash
curl http://localhost:8080/metrics
```

## 🔒 Безопасность

- **bcrypt** хеширование паролей
- **JWT** с HMAC-SHA256
- **CORS** настройки
- **Rate limiting** (опционально)
- **Security scanning** через `gosec`

## 🚀 Production Ready

- **Kubernetes** манифесты
- **Docker** контейнеризация  
- **Horizontal Pod Autoscaler**
- **Health probes**
- **Graceful shutdown**
- **Structured logging**

## 🔐 Keycloak Интеграция

### Включение Keycloak

Установите переменные окружения:

```bash
# Включить Keycloak
KEYCLOAK_ENABLED=true

# Конфигурация Keycloak
KEYCLOAK_SERVER_URL=http://localhost:8080
KEYCLOAK_REALM=cinematique
KEYCLOAK_CLIENT_ID=cinematique-api

# Fallback на локальную аутентификацию при ошибках Keycloak
KEYCLOAK_FALLBACK_TO_LOCAL=true
```

### Режимы работы

1. **Только локальная аутентификация** (по умолчанию)
   - `KEYCLOAK_ENABLED=false` или не установлена
   - Используются только локальные JWT токены

2. **Keycloak с fallback**
   - `KEYCLOAK_ENABLED=true`
   - `KEYCLOAK_FALLBACK_TO_LOCAL=true`
   - При недоступности Keycloak используется локальная аутентификация

3. **Только Keycloak**
   - `KEYCLOAK_ENABLED=true`
   - `KEYCLOAK_FALLBACK_TO_LOCAL=false`
   - Все токены валидируются только через Keycloak

### Валидация Keycloak токена

```bash
curl -X POST http://localhost:8080/api/v1/auth/validate-keycloak \
  -H "Content-Type: application/json" \
  -d '{
    "token": "keycloak-jwt-token"
  }'
```

Response:
```json
{
  "valid": true,
  "source": "keycloak",
  "user": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "role": "user"
  }
}
```

### Универсальная валидация

Автоматически определяет тип токена (Keycloak или локальный):

```bash
curl -X POST http://localhost:8080/api/v1/auth/validate-universal \
  -H "Content-Type: application/json" \
  -d '{
    "token": "any-jwt-token"
  }'
```

### Синхронизация пользователей

При первой валидации Keycloak токена:
1. Проверяется существование пользователя в локальной БД
2. Если пользователь не существует - создается автоматически
3. Если существует - обновляются данные из Keycloak (email, роль)

### Маппинг ролей

Keycloak роли автоматически конвертируются в локальные:
- `cinematique-admin` → `admin`
- `cinematique-user` → `user`
- По умолчанию → `user`

## 📝 TODO

- [ ] Rate limiting middleware
- [ ] Prometheus metrics
- [ ] Distributed tracing
- [ ] OAuth2.0 support
- [ ] Multi-factor authentication

## 🤝 Вклад в проект

1. Fork репозиторий
2. Создайте feature branch
3. Напишите тесты (TDD!)
4. Реализуйте функциональность
5. Запустите `make ci`
6. Создайте Pull Request

## 📄 Лицензия

MIT License - см. файл LICENSE
