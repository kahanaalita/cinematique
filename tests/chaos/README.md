# Chaos Engineering для Cinematique

## Описание

Chaos Engineering - это практика экспериментов над распределенной системой для выявления слабых мест и повышения устойчивости к сбоям.

## Принципы Chaos Engineering

1. **Определить нормальное состояние** - метрики, которые показывают здоровье системы
2. **Сформулировать гипотезу** - предположение о поведении системы при сбое
3. **Внести хаос** - симулировать реальные сбои
4. **Проверить гипотезу** - система должна оставаться работоспособной
5. **Исправить проблемы** - улучшить устойчивость системы

## Инструменты

### Kubernetes Native
- **kubectl** - для удаления подов и симуляции сбоев
- **kubectl drain** - для эвакуации нод

### Chaos Mesh (рекомендуется)
Мощный инструмент для Chaos Engineering в Kubernetes.

#### Установка Chaos Mesh
```bash
# Добавить Helm репозиторий
helm repo add chaos-mesh https://charts.chaos-mesh.org

# Установить Chaos Mesh
kubectl create ns chaos-mesh
helm install chaos-mesh chaos-mesh/chaos-mesh -n chaos-mesh --set chaosDaemon.runtime=containerd --set chaosDaemon.socketPath=/run/containerd/containerd.sock

# Проверить установку
kubectl get pods -n chaos-mesh
```

### Litmus Chaos (альтернатива)
```bash
kubectl apply -f https://litmuschaos.github.io/litmus/litmus-operator-v2.0.0.yaml
```

## Типы экспериментов

### 1. Pod Chaos
Тестирование отказа подов.

**Сценарии:**
- Удаление пода
- Перезапуск пода
- Pod failure

**Ожидаемое поведение:**
- ✅ Kubernetes автоматически перезапускает под
- ✅ HPA создает новые реплики при необходимости
- ✅ Сервис остается доступным через другие реплики
- ✅ Запросы не теряются (retry механизм)

### 2. Network Chaos
Тестирование сетевых проблем.

**Сценарии:**
- Network delay (задержка)
- Network loss (потеря пакетов)
- Network partition (разделение сети)
- Network bandwidth limitation

**Ожидаемое поведение:**
- ✅ Таймауты работают корректно
- ✅ Retry механизм срабатывает
- ✅ Circuit breaker защищает от каскадных сбоев
- ✅ Graceful degradation

### 3. Stress Chaos
Тестирование нагрузки на ресурсы.

**Сценарии:**
- CPU stress
- Memory stress
- Disk I/O stress

**Ожидаемое поведение:**
- ✅ HPA масштабирует поды при высокой нагрузке
- ✅ Resource limits предотвращают OOM
- ✅ Liveness/Readiness probes работают
- ✅ Система не падает полностью

### 4. Database Chaos
Тестирование отказа базы данных.

**Сценарии:**
- PostgreSQL pod failure
- Redis pod failure
- Kafka broker failure
- Elasticsearch node failure

**Ожидаемое поведение:**
- ✅ Connection pool переподключается
- ✅ Транзакции откатываются корректно
- ✅ Кэш восстанавливается
- ✅ Сообщения не теряются (Kafka retention)

### 5. Time Chaos
Тестирование проблем со временем.

**Сценарии:**
- Clock skew
- Time offset

**Ожидаемое поведение:**
- ✅ JWT токены валидируются корректно
- ✅ Timestamps в логах корректны
- ✅ Distributed tracing работает

## Структура тестов

```
tests/chaos/
├── README.md                    # Эта документация
├── experiments/                 # Chaos эксперименты
│   ├── pod-failure.yaml        # Pod chaos
│   ├── network-delay.yaml      # Network chaos
│   ├── cpu-stress.yaml         # CPU stress
│   ├── memory-stress.yaml      # Memory stress
│   ├── db-failure.yaml         # Database failure
│   └── partition.yaml          # Network partition
├── scripts/                     # Скрипты для запуска
│   ├── run-pod-chaos.sh
│   ├── run-network-chaos.sh
│   ├── run-stress-chaos.sh
│   └── run-db-chaos.sh
└── verify/                      # Скрипты проверки
    ├── check-availability.sh
    ├── check-metrics.sh
    └── check-logs.sh
```

## Базовые эксперименты (без Chaos Mesh)

### Эксперимент 1: Pod Failure

```bash
# Удалить случайный под auth-service
kubectl delete pod -n cinematique -l app=auth-service --field-selector=status.phase=Running --force --grace-period=0

# Проверить восстановление
kubectl get pods -n cinematique -l app=auth-service -w

# Проверить доступность сервиса
curl http://localhost:8080/api/v1/auth/health
```

### Эксперимент 2: Database Failure

```bash
# Удалить PostgreSQL pod
kubectl delete pod -n cinematique postgres-0 --force --grace-period=0

# Проверить восстановление
kubectl get pods -n cinematique -l app=postgres -w

# Проверить подключение сервисов
kubectl logs -n cinematique -l app=auth-service --tail=50
```

### Эксперимент 3: High CPU Load

```bash
# Запустить stress test внутри пода
kubectl exec -n cinematique -it $(kubectl get pod -n cinematique -l app=movie-service -o jsonpath='{.items[0].metadata.name}') -- stress --cpu 2 --timeout 60s

# Наблюдать за HPA
kubectl get hpa -n cinematique -w

# Проверить метрики
kubectl top pods -n cinematique -l app=movie-service
```

## Эксперименты с Chaos Mesh

### Pod Chaos Experiment

```yaml
apiVersion: chaos-mesh.org/v1alpha1
kind: PodChaos
metadata:
  name: pod-failure-auth
  namespace: chaos-mesh
spec:
  action: pod-failure
  mode: one
  duration: '30s'
  selector:
    namespaces:
      - cinematique
    labelSelectors:
      app: auth-service
```

### Network Delay Experiment

```yaml
apiVersion: chaos-mesh.org/v1alpha1
kind: NetworkChaos
metadata:
  name: network-delay
  namespace: chaos-mesh
spec:
  action: delay
  mode: one
  selector:
    namespaces:
      - cinematique
    labelSelectors:
      app: movie-service
  delay:
    latency: '100ms'
    correlation: '100'
    jitter: '0ms'
  duration: '1m'
```

## Метрики для мониторинга

Во время экспериментов следите за:

### Grafana Dashboards
- **Service Health** - доступность сервисов
- **Request Rate** - количество запросов
- **Error Rate** - процент ошибок
- **Response Time** - время ответа (p95, p99)
- **Pod Status** - состояние подов

### Prometheus Queries
```promql
# Error rate
rate(http_requests_total{status=~"5.."}[5m])

# Request duration p95
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))

# Pod restarts
rate(kube_pod_container_status_restarts_total[5m])

# CPU usage
rate(container_cpu_usage_seconds_total[5m])
```

### Kubernetes Events
```bash
kubectl get events -n cinematique --sort-by='.lastTimestamp'
```

## Чек-лист перед экспериментом

- [ ] Все сервисы работают нормально
- [ ] Мониторинг настроен и работает
- [ ] Есть baseline метрик (нормальное состояние)
- [ ] Определена гипотеза эксперимента
- [ ] Есть план отката (rollback)
- [ ] Команда готова наблюдать за экспериментом
- [ ] Не production окружение (или согласовано)

## Чек-лист после эксперимента

- [ ] Система восстановилась автоматически
- [ ] Нет потери данных
- [ ] Метрики вернулись к baseline
- [ ] Логи проанализированы
- [ ] Найденные проблемы задокументированы
- [ ] План улучшений создан

## Примеры сценариев

### Сценарий 1: Отказ Auth Service
**Гипотеза:** При отказе одного пода auth-service, система остается доступной через другие реплики.

**Шаги:**
1. Запустить load test
2. Удалить один под auth-service
3. Проверить error rate (должен быть < 1%)
4. Проверить автоматическое восстановление

**Ожидаемый результат:**
- ✅ Кратковременный рост latency
- ✅ Error rate < 1%
- ✅ Под автоматически пересоздан
- ✅ Сервис доступен

### Сценарий 2: Отказ PostgreSQL
**Гипотеза:** При отказе PostgreSQL, сервисы используют кэш и gracefully деградируют.

**Шаги:**
1. Удалить PostgreSQL pod
2. Попытаться выполнить read операции
3. Попытаться выполнить write операции
4. Проверить восстановление

**Ожидаемый результат:**
- ✅ Read операции работают из кэша
- ✅ Write операции возвращают 503 Service Unavailable
- ✅ PostgreSQL восстанавливается из PVC
- ✅ Данные не потеряны

### Сценарий 3: Network Partition
**Гипотеза:** При network partition между сервисами, circuit breaker предотвращает каскадные сбои.

**Шаги:**
1. Создать network partition между movie-service и search-service
2. Попытаться выполнить поиск
3. Проверить circuit breaker
4. Восстановить сеть

**Ожидаемый результат:**
- ✅ Circuit breaker открывается
- ✅ Fallback механизм срабатывает
- ✅ Другие сервисы не затронуты
- ✅ После восстановления circuit breaker закрывается

## Best Practices

1. **Начинайте с малого** - сначала простые эксперименты
2. **Автоматизируйте** - создавайте скрипты для повторяемости
3. **Мониторьте** - всегда следите за метриками
4. **Документируйте** - записывайте результаты
5. **Улучшайте** - исправляйте найденные проблемы
6. **Регулярность** - проводите эксперименты регулярно
7. **Production-like** - тестируйте в окружении, похожем на production

## Дополнительные ресурсы

- [Principles of Chaos Engineering](https://principlesofchaos.org/)
- [Chaos Mesh Documentation](https://chaos-mesh.org/docs/)
- [Litmus Chaos](https://litmuschaos.io/)
- [Google SRE Book - Testing for Reliability](https://sre.google/sre-book/testing-reliability/)
