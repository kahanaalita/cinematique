# Keycloak Client Package

Пакет для интеграции с Keycloak в проекте Cinematique.

## Возможности

- Валидация JWT токенов от Keycloak
- Извлечение информации о пользователе из токенов
- Маппинг ролей Keycloak на локальные роли
- Проверка прав доступа
- Интеграция с shared/pkg/logger для логирования

## Использование

### Инициализация клиента

```go
import "cinematique/shared/pkg/keycloak"

config := keycloak.Config{
    ServerURL: "http://keycloak:8080",
    Realm:     "cinematique",
    ClientID:  "cinematique-api",
    Enabled:   true,
}

client := keycloak.NewClient(config)
if err := client.Initialize(); err != nil {
    log.Fatal(err)
}
```

### Валидация токена

```go
// Простая валидация
claims, err := client.ValidateToken(tokenString)
if err != nil {
    return err
}

// Валидация с опциями
options := keycloak.ValidationOptions{
    ValidateAudience: true,
    ValidateIssuer:   true,
    RequiredRoles:    []string{"user"},
    AllowExpired:     false,
}

userInfo, err := client.ValidateTokenWithOptions(tokenString, options)
if err != nil {
    return err
}

fmt.Printf("User: %s, Role: %s\n", userInfo.Username, userInfo.LocalRole)
```

### Извлечение токена из заголовка

```go
token, err := keycloak.ExtractTokenFromHeader(r.Header.Get("Authorization"))
if err != nil {
    return err
}

claims, err := client.ValidateToken(token)
```

### Проверка ролей

```go
claims, _ := client.ValidateToken(tokenString)

// Получить все роли
roles := client.GetUserRoles(claims)

// Проверить наличие роли
if client.HasRole(claims, "admin") {
    // Пользователь - администратор
}

// Маппинг на локальную роль
localRole := client.MapKeycloakRoleToLocal(claims)
```

### Получение информации о пользователе

```go
claims, _ := client.ValidateToken(tokenString)

userID := client.GetUserID(claims)
username := client.GetUsername(claims)
```

### Утилиты

```go
// Проверка истечения токена
expired, err := keycloak.IsTokenExpired(tokenString)

// Получение issuer
issuer, err := keycloak.GetTokenIssuer(tokenString)

// Получение subject
subject, err := keycloak.GetTokenSubject(tokenString)

// Проверка по issuer
isKeycloak := keycloak.IsKeycloakTokenByIssuer(
    tokenString,
    "http://keycloak:8080",
    "cinematique",
)
```

## Конфигурация

### Config структура

```go
type Config struct {
    ServerURL string // URL Keycloak сервера
    Realm     string // Имя realm
    ClientID  string // ID клиента
    Enabled   bool   // Включен ли Keycloak
}
```

### Переменные окружения

```bash
KEYCLOAK_SERVER_URL=http://keycloak:8080
KEYCLOAK_REALM=cinematique
KEYCLOAK_CLIENT_ID=cinematique-api
KEYCLOAK_ENABLED=true
```

## Типы данных

### UserInfo

```go
type UserInfo struct {
    ID                string
    Username          string
    Email             string
    Name              string
    Roles             []string
    LocalRole         string
    IsEmailVerified   bool
    PreferredUsername string
}
```

### TokenInfo

```go
type TokenInfo struct {
    Type      TokenType
    Subject   string
    Issuer    string
    Audience  string
    ExpiresAt int64
    IssuedAt  int64
    Valid     bool
}
```

### ValidationOptions

```go
type ValidationOptions struct {
    ValidateAudience bool
    ValidateIssuer   bool
    RequiredRoles    []string
    AllowExpired     bool
}
```

## Маппинг ролей

Keycloak роли автоматически маппятся на локальные:

| Keycloak Role | Local Role |
|---------------|------------|
| admin, administrator, cinematique-admin | admin |
| moderator, cinematique-moderator | moderator |
| user, cinematique-user | user |
| (по умолчанию) | user |

## Ошибки

```go
var (
    ErrTokenInvalid     = errors.New("invalid token")
    ErrTokenExpired     = errors.New("token expired")
    ErrInvalidIssuer    = errors.New("invalid issuer")
    ErrJWKSNotFetched   = errors.New("JWKS not initialized")
    ErrInvalidAudience  = errors.New("invalid audience")
    ErrMissingClaims    = errors.New("missing required claims")
    ErrClientNotEnabled = errors.New("keycloak client not enabled")
    ErrInvalidConfig    = errors.New("invalid keycloak configuration")
)
```

## Тестирование

```bash
# Unit тесты
go test ./shared/pkg/keycloak/...

# С покрытием
go test -cover ./shared/pkg/keycloak/...

# Integration тесты (требуется Keycloak)
go test -tags=integration ./shared/pkg/keycloak/...
```

## Зависимости

- `github.com/lestrrat-go/jwx/v2` - JWT парсинг и валидация
- `go.uber.org/zap` - логирование
- `cinematique/shared/pkg/logger` - shared logger

## Примеры интеграции

### HTTP Middleware

```go
func KeycloakAuthMiddleware(client keycloak.KeycloakClient) gin.HandlerFunc {
    return func(c *gin.Context) {
        token, err := keycloak.ExtractTokenFromHeader(c.GetHeader("Authorization"))
        if err != nil {
            c.JSON(401, gin.H{"error": "unauthorized"})
            c.Abort()
            return
        }

        userInfo, err := client.ValidateTokenWithOptions(token, keycloak.DefaultValidationOptions())
        if err != nil {
            c.JSON(401, gin.H{"error": "invalid token"})
            c.Abort()
            return
        }

        c.Set("user_id", userInfo.ID)
        c.Set("username", userInfo.Username)
        c.Set("role", userInfo.LocalRole)
        c.Next()
    }
}
```

### Feature Flag

```go
func (s *AuthService) ValidateToken(token string) (*UserInfo, error) {
    if s.keycloakEnabled {
        // Попытка валидации через Keycloak
        userInfo, err := s.keycloakClient.ValidateTokenWithOptions(token, options)
        if err == nil {
            return userInfo, nil
        }
        
        // Fallback на локальную валидацию
        if s.fallbackToLocal {
            return s.validateLocalToken(token)
        }
        
        return nil, err
    }
    
    // Только локальная валидация
    return s.validateLocalToken(token)
}
```

## Логирование

Клиент автоматически логирует:
- Инициализацию и получение JWKS
- Успешные валидации токенов
- Ошибки валидации (invalid issuer, expired, etc.)
- Проверки ролей

Уровни логирования:
- `Info` - инициализация, успешные операции
- `Debug` - детали валидации токенов
- `Warn` - проблемы с валидацией (invalid issuer, audience)
- `Error` - критические ошибки (JWKS fetch failed)
