# Миграционный гайд: internal/domain → shared/pkg/models

Руководство по переводу старого монолита на использование общих моделей из `shared/pkg/models`.

## 🎯 Цель миграции

Унифицировать модели данных между монолитом и микросервисами для:
- Упрощения поддержки кода
- Переиспользования типов
- Подготовки к полному переходу на микросервисную архитектуру

## 📋 Таблица соответствия типов

| internal/domain | shared/pkg/models | Изменения |
|----------------|-------------------|-----------|
| `domain.Actor` | `models.Actor` | Добавлены db-теги |
| `domain.Movie` | `models.Movie` | Добавлены db-теги |
| `domain.User` | `models.User` | Добавлены db-теги |
| `domain.ActorUpdate` | `models.ActorUpdate` | Идентичны |
| `domain.MovieUpdate` | `models.MovieUpdate` | Идентичны |
| `domain.ActorWithFilms` | `models.ActorWithMovies` | Переименовано |
| - | `models.MovieWithActors` | Новый тип |
| `domain.MovieActor` | `models.MovieActor` | Добавлены db-теги |

## 📦 Таблица соответствия ошибок

| internal/domain | shared/pkg/errors |
|----------------|-------------------|
| `domain.ErrActorNotFound` | `errors.ErrActorNotFound` |
| `domain.ErrMovieNotFound` | `errors.ErrMovieNotFound` |
| `domain.ErrActorHasMovies` | `errors.ErrActorHasMovies` |
| `domain.ErrEmptyPassword` | - (специфично для монолита) |
| `domain.ErrEnvNotLoaded` | `errors.ErrEnvNotLoaded` |

## 🔄 Пошаговая миграция

### Шаг 1: Обновление импортов

**Было:**
```go
import (
    "cinematique/internal/domain"
)
```

**Стало:**
```go
import (
    "cinematique/shared/pkg/models"
    "cinematique/shared/pkg/errors"
)
```

### Шаг 2: Замена типов в сигнатурах функций

**Было:**
```go
func GetActor(id int) (*domain.Actor, error) {
    // ...
}

func UpdateActor(id int, update domain.ActorUpdate) error {
    // ...
}
```

**Стало:**
```go
func GetActor(id int) (*models.Actor, error) {
    // ...
}

func UpdateActor(id int, update models.ActorUpdate) error {
    // ...
}
```

### Шаг 3: Замена ошибок

**Было:**
```go
if err != nil {
    return domain.ErrActorNotFound
}
```

**Стало:**
```go
if err != nil {
    return errors.ErrActorNotFound
}
```

### Шаг 4: Обновление структур с вложенными типами

**Было:**
```go
type ActorService struct {
    repo ActorRepository
}

func (s *ActorService) GetWithMovies(id int) (*domain.ActorWithFilms, error) {
    // ...
}
```

**Стало:**
```go
type ActorService struct {
    repo ActorRepository
}

func (s *ActorService) GetWithMovies(id int) (*models.ActorWithMovies, error) {
    // ...
}
```

### Шаг 5: Обновление констант

**Было:**
```go
if user.Role == domain.RoleAdmin {
    // ...
}
```

**Стало:**
```go
if user.Role == models.RoleAdmin {
    // ...
}
```

## 📝 Примеры миграции файлов

### Repository (internal/repository/actor.go)

**Было:**
```go
package repository

import (
    "cinematique/internal/domain"
    "database/sql"
)

type ActorRepository struct {
    db *sql.DB
}

func (r *ActorRepository) GetByID(id int) (*domain.Actor, error) {
    var actor domain.Actor
    err := r.db.QueryRow(
        "SELECT id, name, gender, birth_date FROM actors WHERE id = $1",
        id,
    ).Scan(&actor.ID, &actor.Name, &actor.Gender, &actor.BirthDate)
    
    if err == sql.ErrNoRows {
        return nil, domain.ErrActorNotFound
    }
    return &actor, err
}
```

**Стало:**
```go
package repository

import (
    "cinematique/shared/pkg/models"
    "cinematique/shared/pkg/errors"
    "database/sql"
)

type ActorRepository struct {
    db *sql.DB
}

func (r *ActorRepository) GetByID(id int) (*models.Actor, error) {
    var actor models.Actor
    err := r.db.QueryRow(
        "SELECT id, name, gender, birth_date FROM actors WHERE id = $1",
        id,
    ).Scan(&actor.ID, &actor.Name, &actor.Gender, &actor.BirthDate)
    
    if err == sql.ErrNoRows {
        return nil, errors.ErrActorNotFound
    }
    return &actor, err
}
```

### Service (internal/service/actor.go)

**Было:**
```go
package service

import (
    "cinematique/internal/domain"
)

type ActorService struct {
    repo ActorRepository
}

func (s *ActorService) Update(id int, update domain.ActorUpdate) error {
    actor, err := s.repo.GetByID(id)
    if err != nil {
        return err
    }
    
    if update.Name != nil {
        actor.Name = *update.Name
    }
    
    return s.repo.Update(actor)
}
```

**Стало:**
```go
package service

import (
    "cinematique/shared/pkg/models"
)

type ActorService struct {
    repo ActorRepository
}

func (s *ActorService) Update(id int, update models.ActorUpdate) error {
    actor, err := s.repo.GetByID(id)
    if err != nil {
        return err
    }
    
    if update.Name != nil {
        actor.Name = *update.Name
    }
    
    return s.repo.Update(actor)
}
```

### Handler (internal/handlers/handlers.go)

**Было:**
```go
package handlers

import (
    "cinematique/internal/domain"
    "github.com/gin-gonic/gin"
)

func (h *Handler) GetActor(c *gin.Context) {
    id := parseID(c)
    actor, err := h.actorService.GetByID(id)
    if err == domain.ErrActorNotFound {
        c.JSON(404, gin.H{"error": "actor not found"})
        return
    }
    c.JSON(200, actor)
}
```

**Стало:**
```go
package handlers

import (
    "cinematique/shared/pkg/models"
    "cinematique/shared/pkg/errors"
    "github.com/gin-gonic/gin"
)

func (h *Handler) GetActor(c *gin.Context) {
    id := parseID(c)
    actor, err := h.actorService.GetByID(id)
    if err == errors.ErrActorNotFound {
        c.JSON(404, gin.H{"error": "actor not found"})
        return
    }
    c.JSON(200, actor)
}
```

## ⚠️ Важные замечания

### 1. DB-теги
Модели в `shared/pkg/models` содержат db-теги для ORM/SQL сканирования:
```go
type Actor struct {
    ID        int       `json:"id" db:"id"`
    Name      string    `json:"name" db:"name"`
    // ...
}
```

Это не влияет на существующий код, но позволяет использовать библиотеки типа `sqlx`.

### 2. Переименование ActorWithFilms → ActorWithMovies
Для консистентности названий:
- `domain.ActorWithFilms` → `models.ActorWithMovies`
- Добавлен симметричный тип `models.MovieWithActors`

### 3. Специфичные ошибки монолита
Некоторые ошибки остаются в `internal/domain`:
- `ErrEmptyPassword` - специфично для старой логики
- Другие специфичные для монолита ошибки

Их можно оставить до полной миграции.

## 🧪 Тестирование после миграции

### 1. Запуск unit-тестов
```bash
go test ./internal/...
```

### 2. Проверка компиляции
```bash
go build ./...
```

### 3. Интеграционные тесты
```bash
go test -tags=integration ./...
```

## 📊 Прогресс миграции

Отслеживайте прогресс миграции файлов:

- [ ] `internal/repository/actor.go`
- [ ] `internal/repository/movie.go`
- [ ] `internal/repository/user.go`
- [ ] `internal/service/actor.go`
- [ ] `internal/service/movie.go`
- [ ] `internal/service/auth.go`
- [ ] `internal/handlers/handlers.go`
- [ ] `internal/controller/actor_controller.go`
- [ ] `internal/controller/movie_controller.go`

## 🎯 Финальный шаг

После полной миграции всех файлов:

1. Удалить `internal/domain/domain.go`
2. Обновить все импорты
3. Запустить полный набор тестов
4. Обновить документацию

## 📚 Дополнительные ресурсы

- [shared/pkg/models/models.go](./models.go) - актуальные модели
- [shared/pkg/errors/errors.go](../errors/errors.go) - общие ошибки
- [shared/pkg/models/models_test.go](./models_test.go) - примеры использования

## 🤝 Поддержка

При возникновении вопросов или проблем:
1. Проверьте таблицу соответствия типов
2. Изучите примеры миграции
3. Запустите тесты для проверки корректности

---

**Статус:** Готово к использованию  
**Версия:** 1.0  
**Дата:** 2024
