# Стратегия резервного копирования Cinematique

## Обзор

Комплексная стратегия backup для всех критичных компонентов микросервисной архитектуры Cinematique.

## Принципы

1. **3-2-1 Rule**
   - 3 копии данных
   - 2 разных типа носителей
   - 1 копия off-site

2. **RPO (Recovery Point Objective)**: < 1 час
3. **RTO (Recovery Time Objective)**: < 30 минут
4. **Retention Policy**: 
   - Daily backups: 7 дней
   - Weekly backups: 4 недели
   - Monthly backups: 12 месяцев

## Компоненты для backup

### 1. PostgreSQL

**Критичность**: 🔴 Высокая  
**Данные**: Пользователи, фильмы, актеры, профили

#### Методы backup

##### A. pg_dump (логический backup)
```bash
# Полный backup
pg_dump -h postgres-service -U cinematique -d cinematique > backup_$(date +%Y%m%d_%H%M%S).sql

# С сжатием
pg_dump -h postgres-service -U cinematique -d cinematique | gzip > backup_$(date +%Y%m%d_%H%M%S).sql.gz

# Только схема
pg_dump -h postgres-service -U cinematique -d cinematique --schema-only > schema_$(date +%Y%m%d).sql

# Только данные
pg_dump -h postgres-service -U cinematique -d cinematique --data-only > data_$(date +%Y%m%d).sql
```

##### B. pg_basebackup (физический backup)
```bash
# Полный физический backup
pg_basebackup -h postgres-service -U replication -D /backup/base_$(date +%Y%m%d) -Fp -Xs -P
```

##### C. WAL архивирование (continuous backup)
```postgresql
-- postgresql.conf
wal_level = replica
archive_mode = on
archive_command = 'cp %p /backup/wal/%f'
```

#### Автоматизация

**CronJob для Kubernetes:**
```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: postgres-backup
  namespace: cinematique
spec:
  schedule: "0 2 * * *"  # Каждый день в 2:00
  jobTemplate:
    spec:
      template:
        spec:
          containers:
          - name: backup
            image: postgres:15
            env:
            - name: PGPASSWORD
              valueFrom:
                secretKeyRef:
                  name: postgres-secret
                  key: password
            command:
            - /bin/sh
            - -c
            - |
              pg_dump -h postgres-service -U cinematique -d cinematique | \
              gzip > /backup/postgres_$(date +%Y%m%d_%H%M%S).sql.gz
              # Upload to S3
              aws s3 cp /backup/postgres_*.sql.gz s3://cinematique-backups/postgres/
            volumeMounts:
            - name: backup-storage
              mountPath: /backup
          volumes:
          - name: backup-storage
            persistentVolumeClaim:
              claimName: backup-pvc
          restartPolicy: OnFailure
```

#### Восстановление

```bash
# Из логического backup
gunzip -c backup_20231207.sql.gz | psql -h postgres-service -U cinematique -d cinematique

# Из физического backup
# 1. Остановить PostgreSQL
# 2. Заменить data directory
# 3. Запустить PostgreSQL
```

### 2. Redis

**Критичность**: 🟡 Средняя  
**Данные**: Кэш, сессии

#### Методы backup

##### A. RDB snapshots
```bash
# Ручной snapshot
redis-cli SAVE

# Или асинхронный
redis-cli BGSAVE

# Копировать dump.rdb
cp /data/dump.rdb /backup/redis_$(date +%Y%m%d_%H%M%S).rdb
```

##### B. AOF (Append Only File)
```bash
# redis.conf
appendonly yes
appendfilename "appendonly.aof"
appendfsync everysec

# Backup AOF
cp /data/appendonly.aof /backup/redis_aof_$(date +%Y%m%d_%H%M%S).aof
```

#### Автоматизация

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: redis-backup
  namespace: cinematique
spec:
  schedule: "0 3 * * *"  # Каждый день в 3:00
  jobTemplate:
    spec:
      template:
        spec:
          containers:
          - name: backup
            image: redis:7
            command:
            - /bin/sh
            - -c
            - |
              redis-cli -h redis-service BGSAVE
              sleep 10
              cp /data/dump.rdb /backup/redis_$(date +%Y%m%d_%H%M%S).rdb
              aws s3 cp /backup/redis_*.rdb s3://cinematique-backups/redis/
            volumeMounts:
            - name: redis-data
              mountPath: /data
            - name: backup-storage
              mountPath: /backup
          restartPolicy: OnFailure
```

#### Восстановление

```bash
# 1. Остановить Redis
# 2. Заменить dump.rdb
cp backup_20231207.rdb /data/dump.rdb
# 3. Запустить Redis
```

### 3. Kafka

**Критичность**: 🟡 Средняя  
**Данные**: События, сообщения

#### Методы backup

##### A. Topic data backup
```bash
# Экспорт топика в файл
kafka-console-consumer --bootstrap-server kafka:9092 \
  --topic user-events \
  --from-beginning \
  --max-messages 1000000 > backup_user_events_$(date +%Y%m%d).json
```

##### B. MirrorMaker (репликация)
```bash
# Настройка MirrorMaker для репликации в другой кластер
kafka-mirror-maker --consumer.config consumer.properties \
  --producer.config producer.properties \
  --whitelist=".*"
```

##### C. Kafka Connect S3 Sink
```json
{
  "name": "s3-sink-connector",
  "config": {
    "connector.class": "io.confluent.connect.s3.S3SinkConnector",
    "tasks.max": "1",
    "topics": "user-events,movie-views",
    "s3.bucket.name": "cinematique-kafka-backups",
    "flush.size": "1000"
  }
}
```

#### Retention Policy

```bash
# Настройка retention в Kafka
kafka-configs --bootstrap-server kafka:9092 \
  --entity-type topics \
  --entity-name user-events \
  --alter \
  --add-config retention.ms=604800000  # 7 дней
```

### 4. Elasticsearch

**Критичность**: 🟡 Средняя  
**Данные**: Индексы поиска (можно восстановить из PostgreSQL)

#### Методы backup

##### A. Snapshot API
```bash
# Регистрация snapshot repository
curl -X PUT "localhost:9200/_snapshot/backup_repo" -H 'Content-Type: application/json' -d'
{
  "type": "fs",
  "settings": {
    "location": "/backup/elasticsearch"
  }
}'

# Создание snapshot
curl -X PUT "localhost:9200/_snapshot/backup_repo/snapshot_$(date +%Y%m%d)" -H 'Content-Type: application/json' -d'
{
  "indices": "movies,actors",
  "ignore_unavailable": true,
  "include_global_state": false
}'

# Список snapshots
curl -X GET "localhost:9200/_snapshot/backup_repo/_all"
```

#### Автоматизация

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: elasticsearch-backup
  namespace: cinematique
spec:
  schedule: "0 4 * * *"  # Каждый день в 4:00
  jobTemplate:
    spec:
      template:
        spec:
          containers:
          - name: backup
            image: curlimages/curl:latest
            command:
            - /bin/sh
            - -c
            - |
              SNAPSHOT_NAME="snapshot_$(date +%Y%m%d_%H%M%S)"
              curl -X PUT "http://elasticsearch:9200/_snapshot/backup_repo/$SNAPSHOT_NAME" \
                -H 'Content-Type: application/json' \
                -d '{"indices": "movies,actors"}'
          restartPolicy: OnFailure
```

#### Восстановление

```bash
# Восстановление из snapshot
curl -X POST "localhost:9200/_snapshot/backup_repo/snapshot_20231207/_restore" -H 'Content-Type: application/json' -d'
{
  "indices": "movies,actors",
  "ignore_unavailable": true,
  "include_global_state": false
}'
```

### 5. ClickHouse

**Критичность**: 🟢 Низкая  
**Данные**: Аналитика (можно пересчитать)

#### Методы backup

##### A. BACKUP/RESTORE (ClickHouse 22.8+)
```sql
-- Создание backup
BACKUP TABLE analytics.movie_views TO Disk('backups', 'backup_20231207.zip');

-- Восстановление
RESTORE TABLE analytics.movie_views FROM Disk('backups', 'backup_20231207.zip');
```

##### B. Экспорт в файл
```bash
# Экспорт таблицы
clickhouse-client --query="SELECT * FROM analytics.movie_views FORMAT Native" > backup_views.native

# Импорт
cat backup_views.native | clickhouse-client --query="INSERT INTO analytics.movie_views FORMAT Native"
```

### 6. Kubernetes Manifests

**Критичность**: 🔴 Высокая  
**Данные**: Конфигурация инфраструктуры

#### Методы backup

##### A. Git repository (GitOps)
```bash
# Все манифесты в Git
git add k8s/
git commit -m "Update manifests"
git push origin main
```

##### B. Velero (Kubernetes backup tool)
```bash
# Установка Velero
velero install --provider aws --bucket cinematique-k8s-backups

# Backup namespace
velero backup create cinematique-backup --include-namespaces cinematique

# Восстановление
velero restore create --from-backup cinematique-backup
```

## Скрипты автоматизации

### Главный backup скрипт

```bash
#!/bin/bash
# backup-all.sh - Полный backup всех компонентов

BACKUP_DIR="/backup/$(date +%Y%m%d_%H%M%S)"
S3_BUCKET="s3://cinematique-backups"

mkdir -p $BACKUP_DIR

# PostgreSQL
echo "Backing up PostgreSQL..."
pg_dump -h postgres-service -U cinematique -d cinematique | \
  gzip > $BACKUP_DIR/postgres.sql.gz

# Redis
echo "Backing up Redis..."
redis-cli -h redis-service BGSAVE
sleep 10
cp /data/redis/dump.rdb $BACKUP_DIR/redis.rdb

# Elasticsearch
echo "Backing up Elasticsearch..."
curl -X PUT "http://elasticsearch:9200/_snapshot/backup_repo/snapshot_$(date +%Y%m%d_%H%M%S)"

# Upload to S3
echo "Uploading to S3..."
aws s3 sync $BACKUP_DIR $S3_BUCKET/$(date +%Y%m%d_%H%M%S)/

# Cleanup old backups (keep last 7 days)
find /backup -type d -mtime +7 -exec rm -rf {} \;

echo "Backup completed successfully!"
```

### Проверка backup

```bash
#!/bin/bash
# verify-backup.sh - Проверка целостности backup

BACKUP_FILE=$1

# Проверка PostgreSQL backup
if [[ $BACKUP_FILE == *.sql.gz ]]; then
    gunzip -t $BACKUP_FILE && echo "✅ PostgreSQL backup OK" || echo "❌ Corrupted"
fi

# Проверка размера
SIZE=$(du -h $BACKUP_FILE | cut -f1)
echo "Backup size: $SIZE"

# Проверка возраста
AGE=$(find $BACKUP_FILE -mtime +1 | wc -l)
if [ $AGE -eq 0 ]; then
    echo "✅ Backup is fresh (< 24h)"
else
    echo "⚠️  Backup is old (> 24h)"
fi
```

## Мониторинг backup

### Prometheus метрики

```yaml
# backup_exporter метрики
backup_last_success_timestamp{component="postgres"}
backup_duration_seconds{component="postgres"}
backup_size_bytes{component="postgres"}
backup_status{component="postgres"}
```

### Alerting

```yaml
# prometheus-alerts.yaml
groups:
- name: backup
  rules:
  - alert: BackupFailed
    expr: backup_status{component="postgres"} == 0
    for: 1h
    annotations:
      summary: "Backup failed for {{ $labels.component }}"
      
  - alert: BackupTooOld
    expr: time() - backup_last_success_timestamp > 86400
    for: 1h
    annotations:
      summary: "Backup is older than 24h for {{ $labels.component }}"
```

## Disaster Recovery Plan

### Сценарий 1: Полная потеря PostgreSQL

1. **Создать новый PostgreSQL pod**
2. **Восстановить из последнего backup**
   ```bash
   gunzip -c latest_backup.sql.gz | psql -h new-postgres -U cinematique -d cinematique
   ```
3. **Проверить целостность данных**
4. **Переключить сервисы на новую БД**
5. **Проверить работоспособность**

**Время восстановления**: ~15-30 минут

### Сценарий 2: Потеря всего namespace

1. **Восстановить из Velero backup**
   ```bash
   velero restore create --from-backup latest-backup
   ```
2. **Восстановить данные БД**
3. **Проверить все сервисы**

**Время восстановления**: ~30-60 минут

### Сценарий 3: Потеря всего кластера

1. **Создать новый Kubernetes кластер**
2. **Применить манифесты из Git**
   ```bash
   kubectl apply -f k8s/
   ```
3. **Восстановить данные из S3**
4. **Проверить работоспособность**

**Время восстановления**: ~1-2 часа

## Тестирование восстановления

### Ежемесячный DR drill

```bash
#!/bin/bash
# dr-drill.sh - Тест восстановления

# 1. Создать тестовый namespace
kubectl create namespace dr-test

# 2. Восстановить из backup
velero restore create dr-test-restore \
  --from-backup latest-backup \
  --namespace-mappings cinematique:dr-test

# 3. Проверить данные
# 4. Удалить тестовый namespace
kubectl delete namespace dr-test
```

## Checklist

### Ежедневно
- [ ] Проверить статус автоматических backup
- [ ] Проверить размер backup
- [ ] Проверить upload в S3

### Еженедельно
- [ ] Проверить целостность backup
- [ ] Тест восстановления одной таблицы
- [ ] Проверить retention policy

### Ежемесячно
- [ ] Полный DR drill
- [ ] Проверить off-site backups
- [ ] Обновить документацию
- [ ] Проверить RTO/RPO метрики

## Дополнительные ресурсы

- [PostgreSQL Backup Best Practices](https://www.postgresql.org/docs/current/backup.html)
- [Redis Persistence](https://redis.io/docs/management/persistence/)
- [Elasticsearch Snapshot and Restore](https://www.elastic.co/guide/en/elasticsearch/reference/current/snapshot-restore.html)
- [Velero Documentation](https://velero.io/docs/)
