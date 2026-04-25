# Quick Start Guide для E2E тестов

## 🚀 Быстрый старт

### Вариант 1: Запуск с Docker Compose (рекомендуется)

```bash
# Запустить поддерживаемый smoke flow одной командой
./run_tests.sh -d
```

### Вариант 2: Ручной запуск

```bash
# 1. Запустить сервисы
cd ../..
docker-compose up -d

# 2. Подождать пока сервисы запустятся
sleep 30

# 3. Вернуться в директорию тестов
cd tests/e2e

# 4. Проверить доступность сервисов
./run_tests.sh -c

# 5. Запустить smoke flow
./run_tests.sh

# 6. Остановить сервисы
cd ../..
docker-compose down
```

### Вариант 3: Использование Makefile

```bash
# Запустить с docker-compose
make test-docker

# Или запустить smoke flow явно
make test-smoke
```

## 📋 Доступные команды

### Скрипт run_tests.sh

```bash
# Показать помощь
./run_tests.sh --help

# Запустить smoke flow
./run_tests.sh

# Запустить короткий smoke flow
./run_tests.sh short

# Запустить с docker-compose
./run_tests.sh -d
./run_tests.sh -d smoke

# Только проверить доступность сервисов
./run_tests.sh -c

# Пропустить проверку сервисов
./run_tests.sh -s
```

### Makefile команды

```bash
# Основные команды
make test              # Запустить все тесты
make test-short        # Короткие тесты
make test-verbose      # С подробным выводом
make test-cover        # С покрытием кода

# Поддерживаемый сценарий
make test-smoke        # Smoke flow

# Утилиты
make check-services    # Проверить сервисы
make deps              # Установить зависимости
make clean             # Очистить
```

## 🔧 Настройка окружения

### Переменные окружения

```bash
# Установить кастомный URL API Gateway
export API_GATEWAY_URL=http://api.cinematique.local

# Или передать при запуске
API_GATEWAY_URL=http://localhost:8080 ./run_tests.sh
```

### Полный список переменных

```bash
export API_GATEWAY_URL=http://localhost:8080
export AUTH_SERVICE_URL=http://localhost:8081
export USER_SERVICE_URL=http://localhost:8082
export CONTENT_SERVICE_URL=http://localhost:8083
export SEARCH_SERVICE_URL=http://localhost:8084
export RECOMMENDATION_SERVICE_URL=http://localhost:8085
export ANALYTICS_SERVICE_URL=http://localhost:8086
```

## 🐛 Troubleshooting

### Проблема: "API Gateway is not available"

**Решение:**
```bash
# Проверить что сервисы запущены
docker-compose ps

# Если не запущены, запустить
cd ../..
docker-compose up -d

# Подождать 30 секунд
sleep 30

# Проверить доступность
curl http://localhost:8080/health
```

### Проблема: "connection refused"

**Решение:**
```bash
# Проверить логи сервисов
docker-compose logs api-gateway

# Перезапустить сервисы
docker-compose restart

# Или пересоздать
docker-compose down
docker-compose up -d
```

### Проблема: Тесты падают с timeout

**Решение:**
```bash
# Увеличить timeout
go test -v -timeout 15m

# Или запустить короткие тесты
./run_tests.sh short
```

### Проблема: "build failed"

**Решение:**
```bash
# Переустановить зависимости
rm go.sum
go mod download
go mod tidy

# Проверить компиляцию
go test -c -o /dev/null
```

## 📊 Примеры использования

### Разработка: быстрая проверка

```bash
# Запустить smoke flow
./run_tests.sh smoke
```

### CI/CD: полная проверка

```bash
# Запустить все тесты с docker-compose
./run_tests.sh -d
```

### Отладка: конкретный тест

```bash
# Запустить smoke flow с подробным выводом
go test -v -run TestSmokeFlow
```

### Production: проверка перед деплоем

```bash
# Запустить все тесты с покрытием
make test-cover

# Проверить результаты
open coverage.html
```

## 🎯 Что тестируется

### Smoke Flow
- Регистрация
- Логин
- Получение профиля
- Поиск фильмов
- Analytics realtime
- Refresh token, если доступен
- Logout

### Search Flow (search)
- Поиск по названию
- Fuzzy matching
- Фильтры и агрегации
- Автодополнение

### Recommendation Flow (recommendations)
- Персонализированные рекомендации
- Похожие фильмы
- Различные алгоритмы

### Error Scenarios (errors)
- HTTP коды ошибок
- Валидация
- Rate limiting
- Конкурентные запросы

## ⏱️ Время выполнения

- **Все тесты:** ~5-10 минут
- **Short mode:** ~2-3 минуты
- **Одна группа:** ~1-2 минуты
- **Один тест:** ~10-30 секунд

## 📈 Следующие шаги

После успешного прохождения E2E тестов:

1. Запустить Load тесты (tests/load/)
2. Настроить CI/CD для автоматического запуска
3. Добавить тесты в pre-commit hook
4. Настроить мониторинг результатов тестов

## 💡 Советы

1. **Используйте short mode** для быстрой проверки во время разработки
2. **Запускайте полные тесты** перед коммитом
3. **Проверяйте логи** если тесты падают
4. **Используйте -v флаг** для подробного вывода
5. **Очищайте данные** между запусками если нужно

## 🆘 Получить помощь

```bash
# Показать помощь по скрипту
./run_tests.sh --help

# Показать помощь по Makefile
make help

# Проверить статус сервисов
docker-compose ps
docker-compose logs
```
