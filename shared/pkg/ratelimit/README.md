# Rate Limiting Package

Пакет для ограничения частоты запросов (rate limiting) с использованием Redis.

## 🚀 Возможности

- **Redis-based rate limiting** - распределенное ограничение запросов
- **Гибкая конфигурация** - настройка лимитов и временных окон
- **Gin middleware** - готовая интеграция с Gin framework
- **Поддержка логирования** - интеграция с `shared/pkg/logger`
- **Selective limiting** - ограничение только определенных endpoints
- **User-based limiting** - разные лимиты для разных пользователей
- **IP-based limiting** - защита от злоупотреблений по IP
- **Информативные заголовки** - X-RateLimit-* headers

## 📦 Установка

```go
import "cinematique/shared/pkg/ratelimit"
```

## 🔧 Использование

### Базовая настройка

```go
package main

import (
    "time"
    
    "github.com/gin-gonic/gin"
    
    "cinematique/shared/pkg/ratelimit"
    "cinematique/shared/pkg/logger"
)

func main() {
    // Создаем Redis клиент
    redisClient, err := ratelimit.NewRedisClient("localhost", "6379", "", 0)
    if err != nil {
        panic(err)
    }
    defer redisClient.Close()
    
    // Создаем rate limiter: 100 запросов в минуту
    limiter := ratelimit.NewRedisRateLimiter(redisClient, 100, time.Minute)
    
    // Конфигурация middleware
    config := ratelimit.Config{
        Enabled: true,
        GetUserID: func(c *gin.Context) string {
            // Извлекаем user_id из контекста/токена
            userID, _ := c.Get("user_id")
            if id, ok := userID.(string); ok {
                return id
            }
            return ""
        },
    }
    
    // Создаем Gin router
    router := gin.New()
    
    // Применяем middleware
    router.Use(ratelimit.Middleware(limiter, config))
    
    router.GET("/api/movies", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "success"})
    })
    
    router.Run(":8080")
}
```

### С логированием

```go
// Создаем логгер
log := logger.NewLogger(logger.Config{
    Level:  "info",
    Format: "json",
})

// Применяем middleware с логированием
router.Use(ratelimit.MiddlewareWithLogger(limiter, config, log))
```

### Ограничение только определенных endpoints

```go
config := ratelimit.Config{
    Enabled: true,
    RestrictedEndpoints: []string{
        "/api/v1/movies",
        "/api/v1/actors",
        "/api/v1/search",
    },
    GetUserID: func(c *gin.Context) string {
        return extractUserID(c)
    },
}
```

### Парсинг конфигурации из переменных окружения

```go
import "os"

host, port, password, db, err := ratelimit.ParseRedisConfig(
    os.Getenv("REDIS_HOST"),
    os.Getenv("REDIS_PORT"),
    os.Getenv("REDIS_PASSWORD"),
    os.Getenv("REDIS_DB"),
)
if err != nil {
    panic(err)
}

redisClient, err := ratelimit.NewRedisClient(host, port, password, db)
```

## 🎯 Примеры конфигурации

### Строгий лимит (API с высокой нагрузкой)

```go
// 10 запросов в 10 секунд
limiter := ratelimit.NewRedisRateLimiter(redisClient, 10, 10*time.Second)
```

### Стандартный лимит

```go
// 100 запросов в минуту
limiter := ratelimit.NewRedisRateLimiter(redisClient, 100, time.Minute)
```

### Мягкий лимит (внутренние API)

```go
// 1000 запросов в час
limiter := ratelimit.NewRedisRateLimiter(redisClient, 1000, time.Hour)
```

## 📊 HTTP Headers

Middleware автоматически добавляет заголовки:

```
X-RateLimit-Limit: 100          # Максимальное количество запросов
X-RateLimit-Remaining: 45       # Оставшееся количество запросов
X-RateLimit-Reset: 1699999999   # Unix timestamp сброса счетчика
```

## ⚠️ Ответ при превышении лимита

HTTP Status: `429 Too Many Requests`

```json
{
  "error": "Too many requests",
  "message": "Rate limit exceeded. Maximum 100 requests per 1m0s",
  "current_count": 101,
  "limit": 100,
  "window": "1m0s",
  "retry_after": 60
}
```

## 🔑 Ключи Redis

Формат ключа: `ratelimit:{user_id}:{ip}:{endpoint}:{timestamp_minute}`

Примеры:
- `ratelimit:user123:192.168.1.1:/api/movies:1699999980`
- `ratelimit:anonymous:203.0.113.1:/api/search:1699999980`

TTL ключа устанавливается равным временному окну (window).

## 🧪 Тестирование

```bash
# Запуск всех тестов
go test ./shared/pkg/ratelimit/...

# С покрытием
go test -cover ./shared/pkg/ratelimit/...

# Verbose режим
go test -v ./shared/pkg/ratelimit/...
```

## 🏗️ Архитектура

```
shared/pkg/ratelimit/
├── types.go          # Интерфейсы и типы
├── redis.go          # Redis rate limiter реализация
├── client.go         # Redis клиент и утилиты
├── middleware.go     # Gin middleware
├── redis_test.go     # Тесты Redis limiter
├── client_test.go    # Тесты клиента
├── middleware_test.go # Тесты middleware
├── config_test.go    # Тесты конфигурации
└── README.md         # Документация
```

## 🔌 Интеграция с микросервисами

### Movie Service

```go
import "cinematique/shared/pkg/ratelimit"

// В main.go
redisClient, _ := ratelimit.NewRedisClient("redis", "6379", "", 0)
limiter := ratelimit.NewRedisRateLimiter(redisClient, 100, time.Minute)

config := ratelimit.Config{
    Enabled: true,
    RestrictedEndpoints: []string{"/api/v1/movies"},
    GetUserID: func(c *gin.Context) string {
        return c.GetString("user_id")
    },
}

router.Use(ratelimit.Middleware(limiter, config))
```

### API Gateway

```go
// Более строгий лимит для gateway
limiter := ratelimit.NewRedisRateLimiter(redisClient, 50, 30*time.Second)

config := ratelimit.Config{
    Enabled: true,
    // Ограничиваем все endpoints
    RestrictedEndpoints: nil,
    GetUserID: extractUserFromJWT,
}
```

## ⚙️ Переменные окружения

```bash
# Redis конфигурация
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# Rate limiting
RATE_LIMIT_ENABLED=true
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=60s
```

## 🔒 Безопасность

- **IP extraction** - корректное извлечение IP из прокси-заголовков
- **Anonymous users** - отдельный лимит для неавторизованных пользователей
- **Distributed** - работает в кластере благодаря Redis
- **TTL** - автоматическая очистка старых ключей

## 📈 Производительность

- **O(1)** сложность проверки лимита
- **Минимальная задержка** - один запрос к Redis
- **Масштабируемость** - поддержка Redis Cluster
- **Эффективность памяти** - автоматическое удаление через TTL

## 🤝 Совместимость

- ✅ Gin Framework
- ✅ Redis 6.0+
- ✅ Go 1.23.0
- ✅ Kubernetes
- ✅ Docker

## 📝 TODO

- [ ] Поддержка различных стратегий (sliding window, token bucket)
- [ ] Метрики Prometheus
- [ ] Graceful degradation при недоступности Redis
- [ ] Поддержка whitelist/blacklist
- [ ] Rate limiting по ролям пользователей

## 📄 Лицензия

MIT License
