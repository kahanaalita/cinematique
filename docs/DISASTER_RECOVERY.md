# План восстановления после катастрофы (Disaster Recovery Plan)

## Обзор

Комплексный план восстановления микросервисной архитектуры Cinematique после критических сбоев.

## Цели восстановления

- **RTO (Recovery Time Objective)**: 30 минут
- **RPO (Recovery Point Objective)**: 1 час
- **Availability Target**: 99.9% (8.76 часов downtime в год)

## Классификация инцидентов

### Уровень 1: Критический 🔴
**Примеры:**
- Полная потеря кластера Kubernetes
- Потеря всех данных PostgreSQL
- Компрометация безопасности

**RTO**: 30 минут  
**Ответственные**: DevOps Lead, CTO  
**Эскалация**: Немедленная

### Уровень 2: Высокий 🟠
**Примеры:**
- Потеря одного namespace
- Отказ критичного сервиса (Auth, User)
- Потеря одной БД (PostgreSQL, Redis)

**RTO**: 1 час  
**Ответственные**: DevOps Team  
**Эскалация**: В течение 15 минут

### Уровень 3: Средний 🟡
**Примеры:**
- Отказ некритичного сервиса (Analytics)
- Проблемы с производительностью
- Частичная потеря данных

**RTO**: 4 часа  
**Ответственные**: On-call Engineer  
**Эскалация**: В течение 1 часа

### Уровень 4: Низкий 🟢
**Примеры:**
- Отказ одного пода
- Проблемы с мониторингом
- Незначительные ошибки

**RTO**: 24 часа  
**Ответственные**: Development Team  
**Эскалация**: Не требуется

## Сценарии восстановления

### Сценарий 1: Полная потеря Kubernetes кластера

#### Причины
- Отказ облачного провайдера
- Критическая ошибка конфигурации
- Кибератака

#### Шаги восстановления

**1. Оценка ситуации (5 минут)**
```bash
# Проверить доступность кластера
kubectl cluster-info

# Проверить статус нод
kubectl get nodes

# Проверить критичные сервисы
curl http://api.cinematique.com/health
```

**2. Активация резервного кластера (10 минут)**
```bash
# Переключить kubectl context на backup кластер
kubectl config use-context backup-cluster

# Проверить готовность
kubectl get nodes
kubectl get namespaces
```

**3. Восстановление инфраструктуры (10 минут)**
```bash
# Применить все манифесты из Git
cd k8s/
kubectl apply -f namespaces-rbac.yaml
kubectl apply -f configmaps.yaml
kubectl apply -f secrets.yaml
kubectl apply -f statefulsets.yaml
kubectl apply -f deployments.yaml
kubectl apply -f services.yaml
kubectl apply -f hpa.yaml
kubectl apply -f network-policies.yaml

# Проверить статус
kubectl get pods -n cinematique -w
```

**4. Восстановление данных (15 минут)**
```bash
# PostgreSQL
kubectl exec -n cinematique postgres-0 -- bash -c \
  "aws s3 cp s3://cinematique-backups/postgres/latest.sql.gz - | gunzip | psql -U cinematique"

# Redis
kubectl exec -n cinematique redis-0 -- bash -c \
  "aws s3 cp s3://cinematique-backups/redis/latest.rdb /data/dump.rdb"
kubectl delete pod -n cinematique redis-0  # Перезапуск для загрузки

# Elasticsearch
kubectl exec -n cinematique elasticsearch-0 -- bash -c \
  "curl -X POST 'localhost:9200/_snapshot/backup_repo/latest/_restore'"
```

**5. Переключение DNS (5 минут)**
```bash
# Обновить DNS записи на новый кластер
# A record: api.cinematique.com -> NEW_LOAD_BALANCER_IP

# Проверить DNS propagation
dig api.cinematique.com
```

**6. Верификация (5 минут)**
```bash
# Smoke tests
./tests/load/run-load-tests.sh smoke

# Проверить критичные endpoints
curl http://api.cinematique.com/health
curl http://api.cinematique.com/api/v1/movies
```

**Общее время**: ~30 минут  
**Потеря данных**: < 1 час (последний backup)

---

### Сценарий 2: Потеря PostgreSQL данных

#### Причины
- Ошибка в миграции
- Случайное удаление данных
- Corruption диска

#### Шаги восстановления

**1. Немедленная изоляция (2 минуты)**
```bash
# Остановить все сервисы, использующие PostgreSQL
kubectl scale deployment -n cinematique auth-service --replicas=0
kubectl scale deployment -n cinematique user-service --replicas=0
kubectl scale deployment -n cinematique movie-service --replicas=0
kubectl scale deployment -n cinematique actor-service --replicas=0
```

**2. Оценка повреждений (3 минуты)**
```bash
# Подключиться к PostgreSQL
kubectl exec -it -n cinematique postgres-0 -- psql -U cinematique

# Проверить таблицы
\dt

# Проверить количество записей
SELECT COUNT(*) FROM users;
SELECT COUNT(*) FROM movies;
SELECT COUNT(*) FROM actors;
```

**3. Восстановление из backup (10 минут)**
```bash
# Скачать последний backup
aws s3 cp s3://cinematique-backups/postgres/latest.sql.gz /tmp/

# Создать новую БД для восстановления
kubectl exec -it -n cinematique postgres-0 -- psql -U postgres -c "CREATE DATABASE cinematique_restore;"

# Восстановить данные
gunzip -c /tmp/latest.sql.gz | \
  kubectl exec -i -n cinematique postgres-0 -- psql -U cinematique -d cinematique_restore

# Проверить данные
kubectl exec -it -n cinematique postgres-0 -- psql -U cinematique -d cinematique_restore -c "SELECT COUNT(*) FROM users;"
```

**4. Переключение на восстановленную БД (5 минут)**
```bash
# Переименовать БД
kubectl exec -it -n cinematique postgres-0 -- psql -U postgres <<EOF
ALTER DATABASE cinematique RENAME TO cinematique_corrupted;
ALTER DATABASE cinematique_restore RENAME TO cinematique;
EOF
```

**5. Запуск сервисов (5 минут)**
```bash
# Запустить сервисы
kubectl scale deployment -n cinematique auth-service --replicas=3
kubectl scale deployment -n cinematique user-service --replicas=3
kubectl scale deployment -n cinematique movie-service --replicas=3
kubectl scale deployment -n cinematique actor-service --replicas=3

# Проверить health
kubectl get pods -n cinematique
```

**6. Верификация (5 минут)**
```bash
# Проверить данные через API
curl http://api.cinematique.com/api/v1/movies
curl http://api.cinematique.com/api/v1/actors

# Проверить логи
kubectl logs -n cinematique -l app=auth-service --tail=50
```

**Общее время**: ~30 минут  
**Потеря данных**: Данные с момента последнего backup

---

### Сценарий 3: Компрометация безопасности

#### Причины
- Утечка credentials
- Взлом сервиса
- Malware

#### Шаги восстановления

**1. Немедленная изоляция (5 минут)**
```bash
# Отключить внешний доступ
kubectl delete ingress -n cinematique cinematique-ingress

# Изолировать скомпрометированные поды
kubectl label pod -n cinematique <compromised-pod> quarantine=true
kubectl patch networkpolicy -n cinematique default-deny -p '{"spec":{"podSelector":{"matchLabels":{"quarantine":"true"}}}}'
```

**2. Ротация всех секретов (10 минут)**
```bash
# Сгенерировать новые секреты
./scripts/generate-secrets.sh

# Обновить Kubernetes secrets
kubectl delete secret -n cinematique postgres-secret
kubectl create secret generic postgres-secret \
  --from-literal=password=$(openssl rand -base64 32)

kubectl delete secret -n cinematique jwt-secret
kubectl create secret generic jwt-secret \
  --from-literal=secret=$(openssl rand -base64 64)

# Обновить Redis password
kubectl delete secret -n cinematique redis-secret
kubectl create secret generic redis-secret \
  --from-literal=password=$(openssl rand -base64 32)
```

**3. Пересоздание подов (10 минут)**
```bash
# Удалить все поды для загрузки новых секретов
kubectl delete pods -n cinematique --all

# Проверить запуск
kubectl get pods -n cinematique -w
```

**4. Аудит и анализ (30 минут)**
```bash
# Собрать логи за последние 24 часа
kubectl logs -n cinematique --all-containers --since=24h > incident_logs.txt

# Проверить Kubernetes audit logs
kubectl get events -n cinematique --sort-by='.lastTimestamp'

# Проверить access logs
kubectl logs -n cinematique -l app=api-gateway | grep -E "401|403|500"
```

**5. Восстановление доступа (5 минут)**
```bash
# Пересоздать Ingress с новыми правилами
kubectl apply -f k8s/ingress-secure.yaml

# Проверить доступность
curl https://api.cinematique.com/health
```

**6. Уведомление пользователей (ongoing)**
```bash
# Отправить email всем пользователям о смене паролей
# Инвалидировать все JWT токены
# Потребовать повторную аутентификацию
```

**Общее время**: ~1 час  
**Воздействие**: Все пользователи должны перелогиниться

---

### Сценарий 4: Отказ критичного сервиса (Auth Service)

#### Причины
- Bug в коде
- Memory leak
- Database connection issues

#### Шаги восстановления

**1. Быстрая диагностика (2 минуты)**
```bash
# Проверить статус подов
kubectl get pods -n cinematique -l app=auth-service

# Проверить логи
kubectl logs -n cinematique -l app=auth-service --tail=100

# Проверить метрики
kubectl top pods -n cinematique -l app=auth-service
```

**2. Откат на предыдущую версию (5 минут)**
```bash
# Проверить историю deployments
kubectl rollout history deployment/auth-service -n cinematique

# Откатиться на предыдущую версию
kubectl rollout undo deployment/auth-service -n cinematique

# Проверить статус
kubectl rollout status deployment/auth-service -n cinematique
```

**3. Если откат не помог - перезапуск (3 минуты)**
```bash
# Удалить все поды auth-service
kubectl delete pods -n cinematique -l app=auth-service

# Проверить создание новых
kubectl get pods -n cinematique -l app=auth-service -w
```

**4. Проверка зависимостей (5 минут)**
```bash
# Проверить PostgreSQL
kubectl exec -n cinematique postgres-0 -- pg_isready

# Проверить Redis
kubectl exec -n cinematique redis-0 -- redis-cli ping

# Проверить Kafka
kubectl exec -n cinematique kafka-0 -- kafka-broker-api-versions --bootstrap-server localhost:9092
```

**5. Верификация (5 минут)**
```bash
# Тест логина
curl -X POST http://api.cinematique.com/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"Test123!"}'

# Проверить метрики
curl http://api.cinematique.com/metrics | grep auth_
```

**Общее время**: ~20 минут  
**Воздействие**: Временная недоступность аутентификации

---

## Контакты для эскалации

### Уровень 1: On-Call Engineer
- **Имя**: [On-Call Rotation]
- **Телефон**: +X-XXX-XXX-XXXX
- **Email**: oncall@cinematique.com
- **Slack**: @oncall

### Уровень 2: DevOps Lead
- **Имя**: [DevOps Lead Name]
- **Телефон**: +X-XXX-XXX-XXXX
- **Email**: devops-lead@cinematique.com
- **Slack**: @devops-lead

### Уровень 3: CTO
- **Имя**: [CTO Name]
- **Телефон**: +X-XXX-XXX-XXXX
- **Email**: cto@cinematique.com
- **Slack**: @cto

### Внешние контакты
- **Cloud Provider Support**: [Support Link]
- **Database Vendor**: [Support Link]
- **Security Team**: security@cinematique.com

## Инструменты и доступы

### Критичные доступы
- [ ] Kubernetes cluster admin
- [ ] AWS/GCP/Azure console
- [ ] Database admin credentials
- [ ] DNS management
- [ ] Backup storage (S3)
- [ ] Monitoring dashboards (Grafana)
- [ ] Alerting system (PagerDuty)

### Документация
- [ ] Architecture diagrams
- [ ] Network topology
- [ ] Runbooks
- [ ] Backup locations
- [ ] Secret management procedures

## Коммуникационный план

### Внутренняя коммуникация
1. **Slack channel**: #incident-response
2. **War room**: Zoom/Google Meet link
3. **Status updates**: Каждые 15 минут

### Внешняя коммуникация
1. **Status page**: status.cinematique.com
2. **Twitter**: @cinematique_status
3. **Email**: users@cinematique.com

### Шаблон сообщения
```
[INCIDENT] Cinematique Service Disruption

Status: Investigating / Identified / Monitoring / Resolved
Impact: [Description]
Affected Services: [List]
ETA: [Time]
Updates: Every 15 minutes

We apologize for the inconvenience.
```

## Post-Mortem процесс

### В течение 24 часов после инцидента

1. **Создать Post-Mortem документ**
   - Временная шкала событий
   - Root cause analysis
   - Воздействие на пользователей
   - Что сработало хорошо
   - Что можно улучшить

2. **Провести Post-Mortem встречу**
   - Все участники инцидента
   - Без обвинений (blameless)
   - Фокус на улучшениях

3. **Создать Action Items**
   - Конкретные задачи
   - Ответственные
   - Дедлайны

4. **Обновить документацию**
   - Runbooks
   - DR план
   - Мониторинг

## Тестирование DR плана

### Ежеквартально
- [ ] Полный DR drill
- [ ] Тест восстановления из backup
- [ ] Тест переключения на backup кластер
- [ ] Обновление контактов
- [ ] Проверка доступов

### Ежемесячно
- [ ] Тест восстановления одного сервиса
- [ ] Проверка backup integrity
- [ ] Обновление runbooks

### Еженедельно
- [ ] Проверка мониторинга
- [ ] Проверка alerting
- [ ] Проверка on-call rotation

## Метрики успеха

### KPIs
- **MTTR (Mean Time To Recovery)**: < 30 минут
- **MTBF (Mean Time Between Failures)**: > 720 часов (30 дней)
- **Backup Success Rate**: > 99%
- **DR Drill Success Rate**: 100%

### Отчетность
- Ежемесячный отчет по инцидентам
- Квартальный DR drill отчет
- Годовой availability отчет

## Чек-лист готовности

- [ ] Все backup работают автоматически
- [ ] Backup тестируются регулярно
- [ ] Резервный кластер готов
- [ ] Все runbooks актуальны
- [ ] Контакты обновлены
- [ ] Доступы проверены
- [ ] Мониторинг настроен
- [ ] Alerting работает
- [ ] On-call rotation настроен
- [ ] DR план протестирован

---

**Последнее обновление**: 2024-12-07  
**Следующий пересмотр**: 2025-03-07  
**Владелец документа**: DevOps Team
