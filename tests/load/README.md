# Load Testing для Cinematique

## Описание

Нагрузочные тесты для проверки производительности и масштабируемости микросервисной архитектуры Cinematique.

## Инструменты

- **k6** - современный инструмент для load testing
- **Grafana k6 Cloud** (опционально) - для визуализации результатов

## Установка k6

### macOS
```bash
brew install k6
```

### Linux
```bash
sudo gpg -k
sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69
echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | sudo tee /etc/apt/sources.list.d/k6.list
sudo apt-get update
sudo apt-get install k6
```

### Docker
```bash
docker pull grafana/k6:latest
```

## Структура тестов

```
tests/load/
├── README.md                    # Эта документация
├── run-load-tests.sh           # Скрипт запуска всех тестов
├── scenarios/                   # Сценарии нагрузки
│   ├── smoke.js                # Smoke test (минимальная нагрузка)
│   ├── load.js                 # Load test (средняя нагрузка)
│   ├── stress.js               # Stress test (высокая нагрузка)
│   ├── spike.js                # Spike test (резкие скачки)
│   └── soak.js                 # Soak test (длительная нагрузка)
├── services/                    # Тесты отдельных сервисов
│   ├── auth-service.js
│   ├── user-service.js
│   ├── movie-service.js
│   ├── actor-service.js
│   ├── search-service.js
│   └── analytics-service.js
└── utils/                       # Утилиты
    ├── config.js               # Конфигурация
    └── helpers.js              # Вспомогательные функции
```

## Типы тестов

### 1. Smoke Test
Минимальная нагрузка для проверки базовой функциональности.
- **VUs**: 1-5
- **Duration**: 1-5 минут
- **Цель**: Убедиться, что система работает

```bash
k6 run scenarios/smoke.js
```

### 2. Load Test
Средняя ожидаемая нагрузка.
- **VUs**: 50-100
- **Duration**: 10-30 минут
- **Цель**: Проверить производительность при нормальной нагрузке

```bash
k6 run scenarios/load.js
```

### 3. Stress Test
Высокая нагрузка для поиска пределов системы.
- **VUs**: 100-500
- **Duration**: 10-30 минут
- **Цель**: Найти точку отказа

```bash
k6 run scenarios/stress.js
```

### 4. Spike Test
Резкие скачки нагрузки.
- **VUs**: 0 → 1000 → 0
- **Duration**: 5-10 минут
- **Цель**: Проверить поведение при резких изменениях

```bash
k6 run scenarios/spike.js
```

### 5. Soak Test
Длительная нагрузка для поиска утечек памяти.
- **VUs**: 50-100
- **Duration**: 1-24 часа
- **Цель**: Найти проблемы стабильности

```bash
k6 run scenarios/soak.js
```

## Запуск тестов

### Все тесты
```bash
./run-load-tests.sh
```

### Отдельный сервис
```bash
k6 run services/auth-service.js
```

### С параметрами
```bash
k6 run --vus 100 --duration 30s scenarios/load.js
```

### С выводом результатов
```bash
k6 run --out json=results.json scenarios/load.js
```

## Метрики

k6 собирает следующие метрики:

- **http_req_duration** - время ответа
- **http_req_failed** - процент ошибок
- **http_reqs** - количество запросов в секунду
- **vus** - количество виртуальных пользователей
- **iterations** - количество итераций

## Пороговые значения (Thresholds)

Определены следующие пороги для успешного прохождения тестов:

```javascript
export const options = {
  thresholds: {
    http_req_duration: ['p(95)<500'],  // 95% запросов < 500ms
    http_req_failed: ['rate<0.01'],    // < 1% ошибок
    http_reqs: ['rate>100'],           // > 100 RPS
  },
};
```

## Мониторинг во время тестов

Рекомендуется следить за:

1. **Grafana дашборды** - http://localhost:3000
2. **Prometheus метрики** - http://localhost:9090
3. **Kubernetes pods** - `kubectl top pods -n cinematique`
4. **HPA автоскейлинг** - `kubectl get hpa -n cinematique -w`

## Интерпретация результатов

### Хорошие показатели
- ✅ p95 latency < 500ms
- ✅ Error rate < 1%
- ✅ Throughput > 100 RPS
- ✅ CPU < 80%
- ✅ Memory стабильна

### Проблемные показатели
- ❌ p95 latency > 1s
- ❌ Error rate > 5%
- ❌ Throughput падает
- ❌ CPU > 90%
- ❌ Memory растет (утечка)

## Примеры команд

### Smoke test всех сервисов
```bash
k6 run --vus 5 --duration 2m scenarios/smoke.js
```

### Load test с 100 пользователями
```bash
k6 run --vus 100 --duration 10m scenarios/load.js
```

### Stress test до 500 пользователей
```bash
k6 run scenarios/stress.js
```

### Результаты в JSON
```bash
k6 run --out json=results/load-test-$(date +%Y%m%d-%H%M%S).json scenarios/load.js
```

## CI/CD интеграция

Добавьте в GitHub Actions:

```yaml
- name: Run Load Tests
  run: |
    k6 run --quiet scenarios/smoke.js
```

## Troubleshooting

### Проблема: Connection refused
**Решение**: Убедитесь, что все сервисы запущены
```bash
docker-compose ps
```

### Проблема: Высокий error rate
**Решение**: Проверьте логи сервисов
```bash
docker-compose logs -f auth-service
```

### Проблема: Низкий throughput
**Решение**: Проверьте resource limits в Kubernetes
```bash
kubectl describe pod <pod-name> -n cinematique
```

## Дополнительные ресурсы

- [k6 Documentation](https://k6.io/docs/)
- [k6 Examples](https://k6.io/docs/examples/)
- [Best Practices](https://k6.io/docs/testing-guides/test-types/)
