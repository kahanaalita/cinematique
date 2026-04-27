# E2E Tests для Cinematique

Этот пакет содержит поддерживаемый end-to-end минимум для проверки живого runtime-сценария системы Cinematique.

## Поддерживаемый набор

- **setup_test.go** - настройка тестового окружения и вспомогательные функции
- **smoke_flow_test.go** - минимальный воспроизводимый сценарий через актуальные `api-gateway` routes

## Предварительные требования

1. Все микросервисы должны быть запущены
2. API Gateway должен быть доступен
3. База данных должна быть инициализирована

## Переменные окружения

Тесты используют следующие переменные окружения (с значениями по умолчанию):

```bash
API_GATEWAY_URL=http://localhost:8080
AUTH_SERVICE_URL=http://localhost:8081
USER_SERVICE_URL=http://localhost:8082
MOVIE_SERVICE_URL=http://localhost:8083
SEARCH_SERVICE_URL=http://localhost:8084
ANALYTICS_SERVICE_URL=http://localhost:8085
ACTOR_SERVICE_URL=http://localhost:8086
RECOMMENDATION_SERVICE_URL=http://localhost:8087
```

## Запуск тестов

### Запуск поддерживаемого E2E набора

```bash
cd tests/e2e
go test -v
```

### Запуск smoke flow

```bash
go test -v -run TestSmokeFlow
```

Подтвержденный baseline:

```bash
go test ./... -run TestSmokeFlow -count=1 -v
```

Последний подтвержденный результат для этого smoke-сценария: `PASS` на локально поднятом минимальном Docker-стеке.

### Запуск с таймаутом

```bash
go test -v -timeout 5m
```

### Запуск в short mode (пропускает длительные тесты)

```bash
go test -v -short
```

### Запуск с кастомными переменными окружения

```bash
API_GATEWAY_URL=http://api.cinematique.local go test -v
```

## Запуск с Docker Compose

Если вы используете docker-compose для запуска сервисов:

```bash
# Запустить все сервисы
docker-compose up -d

# Подождать пока сервисы запустятся
sleep 10

# Запустить E2E тесты
cd tests/e2e
API_GATEWAY_URL=http://localhost:8080 go test -v

# Остановить сервисы
docker-compose down
```

## Запуск в Kubernetes

Если сервисы развёрнуты в Kubernetes:

```bash
# Port-forward API Gateway
kubectl port-forward svc/api-gateway 8080:8080 &

# Запустить тесты
cd tests/e2e
go test -v

# Остановить port-forward
pkill -f "kubectl port-forward"
```

## Smoke Flow

Минимальный воспроизводимый сценарий без зависимости от случайных данных:

1. Регистрация пользователя
2. Логин
3. Получение профиля
4. Поиск фильмов
5. Получение realtime analytics
6. Refresh token, если он выдается сервисом
7. Logout

## Scope

Исторические расширенные E2E-сценарии удалены как устаревшие: они были привязаны к старым маршрутам и не соответствовали текущим контрактам `auth` и `api-gateway`.
Если понадобится вернуть расширенный набор, его нужно писать заново поверх актуальных routes, а не восстанавливать старые файлы.

## Отладка тестов

### Включить подробный вывод

```bash
go test -v -count=1
```

### Запустить с race detector

```bash
go test -v -race
```

### Профилирование

```bash
go test -v -cpuprofile=cpu.prof -memprofile=mem.prof
```

### Просмотр покрытия

```bash
go test -v -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## CI/CD Integration

### GitHub Actions

```yaml
name: E2E Tests

on: [push, pull_request]

jobs:
  e2e:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      
      - name: Set up Go
        uses: actions/setup-go@v2
        with:
          go-version: 1.23.0
      
      - name: Start services
        run: docker-compose up -d
      
      - name: Wait for services
        run: sleep 30
      
      - name: Run E2E tests
        run: |
          cd tests/e2e
          go test -v -timeout 10m
      
      - name: Stop services
        run: docker-compose down
```

## Troubleshooting

### Тесты падают с "connection refused"

Проверьте что все сервисы запущены:

```bash
curl http://localhost:8080/health
```

### Тесты падают с timeout

Увеличьте timeout:

```bash
go test -v -timeout 10m
```

### Тесты падают из-за rate limiting

Запустите тесты в short mode:

```bash
go test -v -short
```

### Проблемы с cleanup

Убедитесь что тестовые пользователи удаляются:

```bash
# Проверить логи
docker-compose logs api-gateway
```

## Best Practices

1. **Изоляция тестов** - Каждый тест создаёт своего пользователя и очищает данные после выполнения
2. **Идемпотентность** - Тесты можно запускать многократно без побочных эффектов
3. **Независимость** - Тесты не зависят друг от друга и могут выполняться в любом порядке
4. **Реалистичность** - Тесты имитируют реальное поведение пользователей
5. **Покрытие** - Тесты покрывают как успешные сценарии, так и ошибки

## Метрики

После запуска тестов вы увидите:

- Количество пройденных/упавших тестов
- Время выполнения каждого теста
- Покрытие кода (если включено)
- Логи запросов и ответов

## Поддержка

Если у вас возникли проблемы с E2E тестами:

1. Проверьте что все сервисы запущены и доступны
2. Проверьте логи сервисов
3. Запустите тесты с флагом `-v` для подробного вывода
4. Проверьте переменные окружения

## Дальнейшее развитие

Планируемые улучшения:

- [ ] Добавить тесты для WebSocket соединений
- [ ] Добавить тесты для file uploads
- [ ] Добавить тесты для real-time notifications
- [ ] Добавить performance benchmarks
- [ ] Добавить visual regression tests
- [ ] Интеграция с Allure для красивых отчётов
