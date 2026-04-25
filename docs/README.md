# Cinematique Kubernetes Infrastructure

Этот каталог содержит полную Kubernetes инфраструктуру для микросервисного приложения Cinematique, реализованную с использованием методологии TDD (Test-Driven Development).

## 📋 Структура

### 🧪 Тестовые файлы (TDD подход)
- `rbac_test.go` - Тесты для Namespaces и RBAC
- `configmaps-secrets_test.go` - Тесты для ConfigMaps и Secrets  
- `deployments_test.go` - Тесты для Deployments всех сервисов
- `services_test.go` - Тесты для Services (ClusterIP/Headless)
- `statefulsets_test.go` - Тесты для StatefulSets баз данных
- `hpa_test.go` - Тесты для HorizontalPodAutoscalers
- `network-policies_test.go` - Тесты для Network Policies
- `k8s_test.go` - Интеграционные тесты покрытия

### 📄 YAML манифесты
- `namespaces-rbac.yaml` - Namespaces и RBAC компоненты
- `configmaps.yaml` - ConfigMaps для конфигурации сервисов
- `secrets.yaml` - Secrets для чувствительных данных
- `deployments.yaml` - Deployments всех микросервисов
- `services.yaml` - Services для коммуникации
- `statefulsets.yaml` - StatefulSets для баз данных
- `hpa.yaml` - Автомасштабирование
- `network-policies.yaml` - Сетевые политики безопасности

## 🏗️ Архитектура

### Микросервисы
- **user-service** (8081) - Управление пользователями
- **auth-service** (8082) - Аутентификация и авторизация
- **movie-service** (8083) - Управление фильмами
- **actor-service** (8084) - Управление актерами
- **search-service** (8085) - Поиск и индексация
- **analytics-service** (8086) - Аналитика и метрики
- **content-service** (8087) - Управление контентом
- **api-gateway** (8080) - API шлюз

### Инфраструктурные компоненты
- **PostgreSQL** (5432) - Основная база данных
- **Redis** (6379) - Кэширование и сессии
- **Kafka** (9092) - Message broker для событий
- **Zookeeper** (2181) - Координация Kafka
- **Elasticsearch** (9200/9300) - Поисковый движок
- **ClickHouse** (8123/9000) - Аналитическая база данных

## 🔧 Развертывание

### Предварительные требования
```bash
# Установите kubectl
# Установите helm (опционально)
# Настройте доступ к Kubernetes кластеру
```

### Порядок развертывания
```bash
# 1. Создаем инфраструктуру
kubectl apply -f namespaces-rbac.yaml

# 2. Добавляем конфигурацию
kubectl apply -f configmaps.yaml
kubectl apply -f secrets.yaml

# 3. Разворачиваем базы данных
kubectl apply -f statefulsets.yaml
kubectl apply -f services.yaml

# 4. Разворачиваем приложения
kubectl apply -f deployments.yaml

# 5. Настраиваем автомасштабирование
kubectl apply -f hpa.yaml

# 6. Применяем сетевые политики
kubectl apply -f network-policies.yaml
```

## 🧪 Тестирование

### Запуск тестов
```bash
# Запуск всех тестов
go test -v ./...

# Запуск конкретного теста
go test -v -run TestUserServiceDeployment

# Запуск с покрытием
go test -v -cover ./...
```

### TDD методология
Все Kubernetes манифесты разработаны с использованием TDD:

1. **Red Phase** - Сначала пишем failing тесты
2. **Green Phase** - Реализуем минимальный код для прохождения тестов
3. **Refactor Phase** - Оптимизируем код, сохраняя прохождение тестов

## 📊 Мониторинг

### Health Checks
Все сервисы имеют:
- Liveness probes (`/health`)
- Readiness probes (`/ready`)
- Proper resource limits и requests

### Метрики
- Prometheus метрики для всех сервисов
- Custom метрики для бизнес-логики
- HPA метрики для автомасштабирования

## 🔒 Безопасность

### Network Policies
- Изолированные namespace'ы
- Минимальные привилегии (least privilege)
- Контролируемый трафик между сервисами
- DNS доступ разрешен

### Secrets Management
- Base64 кодирование чувствительных данных
- Отдельные secrets для каждого сервиса
- Environment-specific конфигурации

### RBAC
- Service accounts для каждого компонента
- Минимальные необходимые права
- Cluster roles для системных компонентов

## 📈 Масштабирование

### Horizontal Pod Autoscalers
- CPU utilization: 60-80%
- Memory utilization: 70-85%
- Custom метрики (при необходимости)
- Минимальные и максимальные реплики

### Resource Management
- Оптимизированные resource requests
- Proper limits для предотвращения OOM
- QoS классы для критичных сервисов

## 🌐 Сетевая архитектура

### Services
- ClusterIP для внутренних сервисов
- Headless services для StatefulSets
- Proper port mapping
- Service discovery через DNS

### Ingress (для будущей реализации)
- API Gateway как единственная точка входа
- TLS терминирование
- Rate limiting и authentication

## 🔄 CI/CD интеграция

### GitOps (планируется)
- ArgoCD или Flux для автоматического развертывания
- Version control для всех манифестов
- Automated testing в pipeline

### Helm Charts (планируется)
- Параметризованные шаблоны
- Environment-specific values
- Dependency management

## 🐛 Troubleshooting

### Основные команды
```bash
# Проверка статуса подов
kubectl get pods -n cinematique

# Логи сервисов
kubectl logs -f deployment/user-service -n cinematique

# Проверка событий
kubectl get events -n cinematique --sort-by='.lastTimestamp'

# Проверка HPA
kubectl get hpa -n cinematique

# Проверка Network Policies
kubectl get networkpolicies -n cinematique
```

### Common Issues
1. **Pending pods** - Проверьте resource requests и limits
2. **CrashLoopBackOff** - Проверьте логи и health checks
3. **Network connectivity** - Проверьте Network Policies
4. **Image pull errors** - Проверьте registry доступ и теги

## 📝 Примечания

- Все манифесты следуют Kubernetes best practices
- Используются актуальные API версии
- Proper labels и annotations для всех ресурсов
- Backup стратегии для StatefulSets
- Monitoring и logging интеграция

## 🚀 Следующие шаги

1. **Monitoring Stack**: Jaeger, Loki, ServiceMonitors
2. **Ingress Controller**: NGINX/Envoy с TLS
3. **GitOps**: ArgoCD/Flux интеграция
4. **Helm Charts**: Параметризованные деплои
5. **Multi-environment**: Dev/Staging/Prod конфигурации
