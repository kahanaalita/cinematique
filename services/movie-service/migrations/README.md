# Movie Service Database Migrations

Этот каталог содержит SQL миграции для movie-service.

## Структура

Миграции следуют паттерну:
- `XXX_description.up.sql` - применение миграции
- `XXX_description.down.sql` - откат миграции

## Миграции

### 001_create_movies_table
Создаёт основную таблицу `movies` с полями:
- `id` - уникальный идентификатор фильма
- `title` - название фильма
- `genre` - жанр
- `duration_minutes` - продолжительность в минутах
- `rating` - средний рейтинг (0-10)
- `rating_count` - количество оценок
- `release_date` - дата выхода
- `views` - количество просмотров
- `created_at`, `updated_at` - временные метки

**Индексы:**
- По жанру, рейтингу, дате выхода, просмотрам, названию
- Композитный индекс для популярных фильмов
- Индекс по году выхода

### 002_create_movie_actors_table
Создаёт таблицу связи `movie_actors` для связи фильмов и актёров:
- `movie_id` - ID фильма (FK)
- `actor_id` - ID актёра
- `actor_name` - имя актёра (денормализовано)
- `role` - роль в фильме

**Индексы:**
- По movie_id, actor_id, actor_name

## Применение миграций

### Вручную (PostgreSQL)
```bash
# Применить миграцию
psql -U postgres -d cinematheque -f 001_create_movies_table.up.sql

# Откатить миграцию
psql -U postgres -d cinematheque -f 001_create_movies_table.down.sql
```

### С использованием golang-migrate
```bash
# Установка
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Применить все миграции
migrate -path ./migrations -database "postgresql://postgres:password@localhost:5432/cinematheque?sslmode=disable" up

# Откатить последнюю миграцию
migrate -path ./migrations -database "postgresql://postgres:password@localhost:5432/cinematheque?sslmode=disable" down 1
```

### В Kubernetes
Миграции применяются через Job перед запуском сервиса (см. `k8s/database-migration.yaml`).

## Проверка схемы

```sql
-- Проверить таблицы
\dt

-- Проверить индексы
\di

-- Проверить структуру таблицы movies
\d movies

-- Проверить структуру таблицы movie_actors
\d movie_actors
```
