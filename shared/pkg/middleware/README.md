# Middleware Package

Стандартные HTTP middleware для Gin framework в проекте Cinematique.

## 🚀 Возможности

- **CORS** - настраиваемая поддержка Cross-Origin Resource Sharing
- **Request ID** - уникальный идентификатор для каждого запроса
- **Metrics** - сбор метрик HTTP запросов с логированием
- **Recovery** - обработка паник с graceful recovery

## 📦 Установка

```go
import "cinematique/shared/pkg/middleware"
```

## 🔧 Использование

### CORS Middleware

```go
package main

import (
    "github.com/gin-gonic/gin"
    "cinematique/shared/pkg/middleware"
)

func main() {
    router := gin.New()
    
    // Стандартная конфигурация
    router.Use(middleware.CORS(middleware.DefaultCORSConfig()))
    
    // Кастомная конфигурация
    corsConfig := middleware.CORSConfig{
        AllowOrigins:     []string{"https://example.com", "https://app.example.com"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        ExposeHeaders:    []string{"X-Request-ID"},
        AllowCredentials: true,
    }
    router.Use(middleware.CORS(corsConfig))
    
    router.Run(":8080")
}
```

### Request ID Middleware

```go
package main

import (
    "github.com/gin-gonic/gin"
    "cinematique/shared/pkg/middleware"
)

func main() {
    router := gin.New()
    
    // Стандартная конфигурация (UUID v4)
    router.Use(middleware.RequestID(middleware.DefaultRequestIDConfig()))
    
    // Кастомный генератор
    config := middleware.RequestIDConfig{
        HeaderName: "X-Request-ID",
        Generator: func() string {
            return "custom-" + time.Now().Format("20060102150405")
        },
    }
    router.Use(middleware.RequestID(config))
    
    // Использование в хендлере
    router.GET("/test", func(c *gin.Context) {
        requestID := middleware.GetRequestID(c)
        c.JSON(200, gin.H{"request_id": requestID})
    })
    
    router.Run(":8080")
}
```

### Metrics Middleware

```go
package main

import (
    "github.com/gin-gonic/gin"
    "cinematique/shared/pkg/middleware"
    "cinematique/shared/pkg/logger"
)

func main() {
    router := gin.New()
    
    // Без логгера
    router.Use(middleware.Metrics(middleware.DefaultMetricsConfig()))
    
    // С логгером
    log := logger.NewLogger(logger.Config{
        Level:  "info",
        Format: "json",
    })
    router.Use(middleware.MetricsWithLogger(log))
    
    // Кастомная конфигурация
    metricsConfig := middleware.MetricsConfig{
        SkipPaths: []string{"/health", "/ready", "/metrics", "/favicon.ico"},
        Logger:    log,
    }
    router.Use(middleware.Metrics(metricsConfig))
    
    router.Run(":8080")
}
```

### Recovery Middleware

```go
package main

import (
    "github.com/gin-gonic/gin"
    "cinematique/shared/pkg/middleware"
    "cinematique/shared/pkg/logger"
)

func main() {
    router := gin.New()
    
    // Стандартная конфигурация
    router.Use(middleware.Recovery(middleware.DefaultRecoveryConfig()))
    
    // С логгером
    log := logger.NewLogger(logger.Config{
        Level:  "info",
        Format: "json",
    })
    router.Use(middleware.RecoveryWithLogger(log))
    
    // Кастомная конфигурация
    recoveryConfig := middleware.RecoveryConfig{
        Logger:           log,
        EnableStackTrace: true,
    }
    router.Use(middleware.Recovery(recoveryConfig))
    
    router.Run(":8080")
}
```

## 🎯 Полный пример

```go
package main

import (
    "github.com/gin-gonic/gin"
    
    "cinematique/shared/pkg/middleware"
    "cinematique/shared/pkg/logger"
)

func main() {
    // Инициализация логгера
    log := logger.NewLogger(logger.Config{
        Level:  "info",
        Format: "json",
    })
    
    // Создание router
    router := gin.New()
    
    // Применение middleware в правильном порядке
    router.Use(middleware.Recovery(middleware.DefaultRecoveryConfig()))
    router.Use(middleware.RequestID(middleware.DefaultRequestIDConfig()))
    router.Use(middleware.CORS(middleware.DefaultCORSConfig()))
    router.Use(middleware.MetricsWithLogger(log))
    
    // Добавление routes
    router.GET("/api/v1/movies", func(c *gin.Context) {
        requestID := middleware.GetRequestID(c)
        c.JSON(200, gin.H{
            "request_id": requestID,
            "movies":     []string{"Movie 1", "Movie 2"},
        })
    })
    
    router.Run(":8080")
}
```

## 📊 Порядок применения middleware

Рекомендуемый порядок для оптимальной работы:

1. **Recovery** - должен быть первым для перехвата всех паник
2. **RequestID** - генерирует ID для логирования
3. **CORS** - обрабатывает CORS заголовки
4. **Metrics** - логирует запросы (использует RequestID)
5. **Auth** - аутентификация (если нужна)
6. **RateLimit** - ограничение запросов (если нужно)

```go
router.Use(middleware.Recovery(recoveryConfig))
router.Use(middleware.RequestID(requestIDConfig))
router.Use(middleware.CORS(corsConfig))
router.Use(middleware.Metrics(metricsConfig))
// Далее специфичные middleware
```

## 🔍 Детали реализации

### CORS

- Поддержка wildcard (`*`) и конкретных origins
- Обработка preflight запросов (OPTIONS)
- Настройка credentials
- Expose headers для клиента

### Request ID

- UUID v4 по умолчанию
- Поддержка существующих request ID из заголовков
- Добавление в контекст Gin и HTTP request context
- Кастомные генераторы

### Metrics

- Логирование метода, пути, статуса, latency
- Пропуск health check endpoints
- Интеграция с logger package
- Готовность к интеграции с Prometheus

### Recovery

- Перехват паник
- Логирование с stack trace
- Graceful error response
- Интеграция с Request ID

## 🧪 Тестирование

```bash
# Запуск всех тестов
go test ./shared/pkg/middleware/...

# С покрытием
go test -cover ./shared/pkg/middleware/...

# Verbose режим
go test -v ./shared/pkg/middleware/...
```

## 📝 Примеры для микросервисов

### Movie Service

```go
router := gin.New()
router.Use(middleware.RecoveryWithLogger(log))
router.Use(middleware.RequestID(middleware.DefaultRequestIDConfig()))
router.Use(middleware.CORS(middleware.DefaultCORSConfig()))
router.Use(middleware.MetricsWithLogger(log))
router.Use(ratelimit.Middleware(limiter, rateLimitConfig))
```

### API Gateway

```go
router := gin.New()
router.Use(middleware.RecoveryWithLogger(log))
router.Use(middleware.RequestID(middleware.DefaultRequestIDConfig()))

// Более строгий CORS для gateway
corsConfig := middleware.CORSConfig{
    AllowOrigins:     []string{"https://app.cinematique.com"},
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
    AllowCredentials: true,
}
router.Use(middleware.CORS(corsConfig))
router.Use(middleware.MetricsWithLogger(log))
```

## ⚙️ Конфигурация через переменные окружения

```bash
# CORS
CORS_ALLOW_ORIGINS=https://example.com,https://app.example.com
CORS_ALLOW_CREDENTIALS=true

# Request ID
REQUEST_ID_HEADER=X-Request-ID

# Metrics
METRICS_SKIP_PATHS=/health,/ready,/metrics
```

## 🔒 Безопасность

- **CORS**: Настройте конкретные origins в production
- **Request ID**: Не доверяйте клиентским request ID для критичной логики
- **Recovery**: Stack traces не должны попадать в production responses
- **Metrics**: Не логируйте чувствительные данные (пароли, токены)

## 📚 Интеграция с другими пакетами

### С Logger

```go
import (
    "cinematique/shared/pkg/middleware"
    "cinematique/shared/pkg/logger"
)

log := logger.NewLogger(logger.Config{Level: "info"})
router.Use(middleware.RecoveryWithLogger(log))
router.Use(middleware.MetricsWithLogger(log))
```

### С Rate Limiting

```go
import (
    "cinematique/shared/pkg/middleware"
    "cinematique/shared/pkg/ratelimit"
)

router.Use(middleware.RequestID(middleware.DefaultRequestIDConfig()))
router.Use(ratelimit.Middleware(limiter, rateLimitConfig))
```

### С Auth

```go
import (
    "cinematique/shared/pkg/middleware"
    "cinematique/shared/pkg/auth"
)

router.Use(middleware.RequestID(middleware.DefaultRequestIDConfig()))
authMiddleware := auth.NewAuthMiddleware(validator, blacklist, true)
router.Use(authMiddleware.RequireAuth())
```

## 🤝 Совместимость

- ✅ Gin Framework v1.9+
- ✅ Go 1.23.0
- ✅ Kubernetes
- ✅ Docker

## 📄 Лицензия

MIT License
