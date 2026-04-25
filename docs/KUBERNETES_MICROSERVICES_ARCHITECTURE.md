# Архитектура микросервисов Cinematique в Kubernetes

## Общая структура Kubernetes кластера

```
┌─────────────────────────────────────────────────────────────────────┐
│                    KUBERNETES CLUSTER                               │
│                                                                     │
│  ┌─────────────────────────────────────────────────────────────┐    │
│  │                    NAMESPACE: cinematique-prod              │   │
│  │                                                             │    │
│  │  ┌─────────────────┐  ┌─────────────────┐  ┌──────────────┐ │    │
│  │  │   API Gateway   │  │   User Service  │  │ Movie Service│ │    │
│  │  │   (Ingress)     │  │   (Deployment)  │  │ (Deployment) │ │    │
│  │  │                 │  │                 │  │              │ │    │
│  │  │ Nginx/Envoy     │  │ Go App          │  │ Go App       │ │    │
│  │  │ Port: 80,443    │  │ Port: 8080      │  │ Port: 8080   │ │    │
│  │  └─────────────────┘  └─────────────────┘  └──────────────┘ │    │
│  │           │                   │                   │         │    │
│  │  ┌─────────────────┐  ┌─────────────────┐  ┌──────────────┐ │    │
│  │  │  Actor Service  │  │   Auth Service   │  │Search Service│ │   │
│  │  │  (Deployment)   │  │  (Deployment)    │  │ (Deployment)│ │    │
│  │  │                 │  │                  │  │              │ │    │
│  │  │ Go App          │  │ Go App + Keycloak│  │ ElasticSearch│ │    │
│  │  │ Port: 8080      │  │ Port: 8080       │  │ Port: 9200   │ │    │
│  │  └─────────────────┘  └─────────────────┘  └──────────────┘ │    │
│  │           │                   │                   │         │    │
│  │  ┌─────────────────┐  ┌─────────────────┐  ┌──────────────┐ │    │
│  │  │Analytics Service│  │   PostgreSQL     │  │    Redis     │ │    │
│  │  │  (Deployment)   │  │  (StatefulSet)   │  │(StatefulSet) │ │    │
│  │  │                 │  │                  │  │              │ │    │
│  │  │ ClickHouse      │  │ Port: 5432       │  │ Port: 6379   │ │    │
│  │  │ Port: 8123      │  │                  │  │              │ │    │
│  │  └─────────────────┘  └─────────────────┘  └──────────────┘ │    │
│  │           │                   │                   │         │    │
│  │  ┌─────────────────┐  ┌─────────────────┐  ┌──────────────┐ │    │
│  │  │     Kafka       │  │     Keycloak     │  │  Prometheus  │ │    │
│  │  │ (StatefulSet)   │  │ (StatefulSet)    │  │(Deployment) │ │    │
│  │  │                 │  │                  │  │              │ │    │
│  │  │ Port: 9092      │  │ Port: 8080       │  │ Port: 9090   │ │    │
│  │  └─────────────────┘  └─────────────────┘  └──────────────┘ │    │
│  │           │                   │                   │         │    │
│  │  ┌─────────────────┐  ┌─────────────────┐  ┌──────────────┐ │    │
│  │  │     Grafana     │  │     Jaeger       │  │     Loki     │ │    │
│  │  │  (Deployment)   │  │  (Deployment)    │  │(Deployment) │ │    │
│  │  │                 │  │                  │  │              │ │    │
│  │  │ Port: 3000      │  │ Port: 16686      │  │ Port: 3100   │ │    │
│  │  └─────────────────┘  └─────────────────┘  └──────────────┘ │    │
│  └─────────────────────────────────────────────────────────────┘    │
│                                                                     │
│  ┌─────────────────────────────────────────────────────────────┐    │
│  │              NAMESPACE: cinematique-monitoring               │    │
│  │                                                             │    │
│  │  ┌─────────────────┐  ┌─────────────────┐  ┌──────────────┐ │    │
│  │  │  AlertManager   │  │   Node Exporter │  │  Kube State  │ │    │
│  │  │  (Deployment)   │  │ (DaemonSet)      │  │ Metrics      │ │    │
│  │  │                 │  │                  │  │ (Deployment) │ │    │
│  │  │ Port: 9093      │  │ Port: 9100       │  │ Port: 8080   │ │    │
│  │  └─────────────────┘  └─────────────────┘  └──────────────┘ │    │
│  └─────────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────┘
```

## Детальная схема взаимодействия сервисов

```
EXTERNAL TRAFFIC
       │
       ▼
┌─────────────────┐
│   INGRESS       │
│   (NGINX/ENVOY) │
│   Port: 80/443  │
└─────────────────┘
       │
       ├───/api/v1/movies─────▶ Movie Service
       │                      │
       ├───/api/v1/actors────▶ Actor Service
       │                      │
       ├───/api/v1/auth──────▶ Auth Service
       │                      │
       ├───/api/v1/users─────▶ User Service
       │                      │
       └───/api/v1/search────▶ Search Service
                              │
                              ▼
                    ┌─────────────────┐
                    │   SERVICES      │
                    │   INTERACTION   │
                    └─────────────────┘
                              │
        ┌─────────────────────┼─────────────────────┐
        │                     │                     │
        ▼                     ▼                     ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│   PostgreSQL    │  │      REDIS      │  │      KAFKA      │
│   (StatefulSet)  │  │  (StatefulSet)  │  │  (StatefulSet)  │
│   Port: 5432    │  │   Port: 6379    │  │   Port: 9092    │
└─────────────────┘  └─────────────────┘  └─────────────────┘
        │                     │                     │
        │                     │                     │
        │                     │                     ▼
        │                     │            ┌─────────────────┐
        │                     │            │   EVENTS        │
        │                     │            │   user-registration│
        │                     │            │   movie-views    │
        │                     │            │   movie-searches │
        │                     │            └─────────────────┘
        │                     │                     │
        │                     │                     │
        ▼                     ▼                     ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│   Keycloak      │  │  ElasticSearch  │  │  ClickHouse      │
│ (StatefulSet)   │  │ (StatefulSet)   │  │ (StatefulSet)   │
│   Port: 8080    │  │   Port: 9200    │  │   Port: 8123    │
└─────────────────┘  └─────────────────┘  └─────────────────┘
```

## Поток данных в микросервисной архитектуре

```
USER REQUEST FLOW:
┌─────────────┐    ┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   Client    │───▶│ API Gateway │───▶│ Auth Service│───▶│   Keycloak  │
│  Browser    │    │   Ingress   │    │ (JWT Valid) │    │   OAuth2    │
└─────────────┘    └─────────────┘    └─────────────┘    └─────────────┘
                           │
                           ▼
                    ┌─────────────┐    ┌─────────────┐    ┌─────────────┐
                    │   Service   │───▶│ PostgreSQL  │◀───│   Redis     │
                    │ (Movie/Actor│    │   Database  │    │    Cache    │
                    │  /User/etc) │    │             │    │             │
                    └─────────────┘    └─────────────┘    └─────────────┘
                           │
                           ▼
                    ┌─────────────┐    ┌─────────────┐    ┌─────────────┐
                    │   Kafka     │───▶│   Search    │◀───│ Elastic     │
                    │   Events    │    │   Service   │    │ Search      │
                    │             │    │             │    │             │
                    └─────────────┘    └─────────────┘    └─────────────┘
                           │
                           ▼
                    ┌─────────────┐    ┌─────────────┐    ┌─────────────┐
                    │   Analytics  │◀───│ ClickHouse  │◀───│  Grafana    │
                    │   Service   │    │   Database  │    │ Dashboard   │
                    │             │    │             │    │             │
                    └─────────────┘    └─────────────┘    └─────────────┘
```

## Kubernetes ресурсы для каждого сервиса

### Movie Service

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: movie-service
  namespace: cinematique-prod
  labels:
    app: movie-service
    version: v1.0.0
spec:
  replicas: 3
  selector:
    matchLabels:
      app: movie-service
  template:
    metadata:
      labels:
        app: movie-service
        version: v1.0.0
    spec:
      containers:
      - name: movie-service
        image: cinematique/movie-service:v1.0.0
        ports:
        - containerPort: 8080
          name: http
        env:
        - name: DB_HOST
          value: "postgres-service"
        - name: DB_PORT
          value: "5432"
        - name: DB_NAME
          value: "cinematheque"
        - name: DB_USER
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: username
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: password
        - name: REDIS_HOST
          value: "redis-service"
        - name: REDIS_PORT
          value: "6379"
        - name: KAFKA_BROKERS
          value: "kafka-service:9092"
        - name: KAFKA_MOVIE_VIEWS_TOPIC
          value: "movie-views"
        - name: KAFKA_MOVIE_SEARCHES_TOPIC
          value: "movie-searches"
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: movie-service
  namespace: cinematique-prod
  labels:
    app: movie-service
spec:
  selector:
    app: movie-service
  ports:
  - name: http
    port: 8080
    targetPort: 8080
    protocol: TCP
  type: ClusterIP
---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: movie-service-hpa
  namespace: cinematique-prod
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: movie-service
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

### Actor Service

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: actor-service
  namespace: cinematique-prod
  labels:
    app: actor-service
    version: v1.0.0
spec:
  replicas: 2
  selector:
    matchLabels:
      app: actor-service
  template:
    metadata:
      labels:
        app: actor-service
        version: v1.0.0
    spec:
      containers:
      - name: actor-service
        image: cinematique/actor-service:v1.0.0
        ports:
        - containerPort: 8080
          name: http
        env:
        - name: DB_HOST
          value: "postgres-service"
        - name: DB_PORT
          value: "5432"
        - name: DB_NAME
          value: "cinematheque"
        - name: DB_USER
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: username
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: password
        - name: REDIS_HOST
          value: "redis-service"
        - name: REDIS_PORT
          value: "6379"
        - name: KAFKA_BROKERS
          value: "kafka-service:9092"
        resources:
          requests:
            memory: "64Mi"
            cpu: "50m"
          limits:
            memory: "256Mi"
            cpu: "200m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: actor-service
  namespace: cinematique-prod
  labels:
    app: actor-service
spec:
  selector:
    app: actor-service
  ports:
  - name: http
    port: 8080
    targetPort: 8080
    protocol: TCP
  type: ClusterIP
```

### User Service

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: user-service
  namespace: cinematique-prod
  labels:
    app: user-service
    version: v1.0.0
spec:
  replicas: 2
  selector:
    matchLabels:
      app: user-service
  template:
    metadata:
      labels:
        app: user-service
        version: v1.0.0
    spec:
      containers:
      - name: user-service
        image: cinematique/user-service:v1.0.0
        ports:
        - containerPort: 8080
          name: http
        env:
        - name: DB_HOST
          value: "postgres-service"
        - name: DB_PORT
          value: "5432"
        - name: DB_NAME
          value: "cinematheque"
        - name: DB_USER
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: username
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: password
        - name: KAFKA_BROKERS
          value: "kafka-service:9092"
        - name: KAFKA_USER_REGISTRATION_TOPIC
          value: "user-registration"
        resources:
          requests:
            memory: "64Mi"
            cpu: "50m"
          limits:
            memory: "256Mi"
            cpu: "200m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: user-service
  namespace: cinematique-prod
  labels:
    app: user-service
spec:
  selector:
    app: user-service
  ports:
  - name: http
    port: 8080
    targetPort: 8080
    protocol: TCP
  type: ClusterIP
```

### Auth Service

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: auth-service
  namespace: cinematique-prod
  labels:
    app: auth-service
    version: v1.0.0
spec:
  replicas: 2
  selector:
    matchLabels:
      app: auth-service
  template:
    metadata:
      labels:
        app: auth-service
        version: v1.0.0
    spec:
      containers:
      - name: auth-service
        image: cinematique/auth-service:v1.0.0
        ports:
        - containerPort: 8080
          name: http
        env:
        - name: KEYCLOAK_URL
          value: "http://keycloak-service:8080/auth"
        - name: KEYCLOAK_REALM
          value: "cinematique"
        - name: KEYCLOAK_CLIENT_ID
          valueFrom:
            secretKeyRef:
              name: keycloak-secret
              key: client-id
        - name: KEYCLOAK_CLIENT_SECRET
          valueFrom:
            secretKeyRef:
              name: keycloak-secret
              key: client-secret
        - name: REDIS_HOST
          value: "redis-service"
        - name: REDIS_PORT
          value: "6379"
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: jwt-secret
              key: secret
        resources:
          requests:
            memory: "64Mi"
            cpu: "50m"
          limits:
            memory: "256Mi"
            cpu: "200m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: auth-service
  namespace: cinematique-prod
  labels:
    app: auth-service
spec:
  selector:
    app: auth-service
  ports:
  - name: http
    port: 8080
    targetPort: 8080
    protocol: TCP
  type: ClusterIP
```

### Search Service

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: search-service
  namespace: cinematique-prod
  labels:
    app: search-service
    version: v1.0.0
spec:
  replicas: 2
  selector:
    matchLabels:
      app: search-service
  template:
    metadata:
      labels:
        app: search-service
        version: v1.0.0
    spec:
      containers:
      - name: search-service
        image: cinematique/search-service:v1.0.0
        ports:
        - containerPort: 9200
          name: http
        env:
        - name: ELASTICSEARCH_HOSTS
          value: "http://elasticsearch-service:9200"
        - name: KAFKA_BROKERS
          value: "kafka-service:9092"
        - name: KAFKA_MOVIE_UPDATES_TOPIC
          value: "movie-updates"
        - name: KAFKA_ACTOR_UPDATES_TOPIC
          value: "actor-updates"
        resources:
          requests:
            memory: "256Mi"
            cpu: "100m"
          limits:
            memory: "1Gi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /_cluster/health
            port: 9200
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /_cluster/health
            port: 9200
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: search-service
  namespace: cinematique-prod
  labels:
    app: search-service
spec:
  selector:
    app: search-service
  ports:
  - name: http
    port: 9200
    targetPort: 9200
    protocol: TCP
  type: ClusterIP
```

### PostgreSQL StatefulSet

```yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgres
  namespace: cinematique-prod
  labels:
    app: postgres
spec:
  serviceName: postgres-service
  replicas: 1
  selector:
    matchLabels:
      app: postgres
  template:
    metadata:
      labels:
        app: postgres
    spec:
      containers:
      - name: postgres
        image: postgres:13
        ports:
        - containerPort: 5432
          name: postgres
        env:
        - name: POSTGRES_DB
          value: "cinematheque"
        - name: POSTGRES_USER
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: username
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: password
        - name: PGDATA
          value: /var/lib/postgresql/data/pgdata
        resources:
          requests:
            memory: "256Mi"
            cpu: "100m"
          limits:
            memory: "1Gi"
            cpu: "500m"
        volumeMounts:
        - name: postgres-storage
          mountPath: /var/lib/postgresql/data
        - name: postgres-config
          mountPath: /etc/postgresql/postgresql.conf
          subPath: postgresql.conf
        livenessProbe:
          exec:
            command:
            - pg_isready
            - -U
            - postgres
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          exec:
            command:
            - pg_isready
            - -U
            - postgres
          initialDelaySeconds: 5
          periodSeconds: 5
      volumes:
      - name: postgres-config
        configMap:
          name: postgres-config
  volumeClaimTemplates:
  - metadata:
      name: postgres-storage
    spec:
      accessModes: ["ReadWriteOnce"]
      storageClassName: "standard"
      resources:
        requests:
          storage: 10Gi
---
apiVersion: v1
kind: Service
metadata:
  name: postgres-service
  namespace: cinematique-prod
  labels:
    app: postgres
spec:
  selector:
    app: postgres
  ports:
  - name: postgres
    port: 5432
    targetPort: 5432
    protocol: TCP
  type: ClusterIP
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: postgres-config
  namespace: cinematique-prod
data:
  postgresql.conf: |
    # PostgreSQL configuration file
    listen_addresses = '*'
    port = 5432
    max_connections = 100
    shared_buffers = 128MB
    effective_cache_size = 4GB
    maintenance_work_mem = 64MB
    checkpoint_completion_target = 0.9
    wal_buffers = 16MB
    default_statistics_target = 100
    random_page_cost = 1.1
    effective_io_concurrency = 200
```

### Redis StatefulSet

```yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: redis
  namespace: cinematique-prod
  labels:
    app: redis
spec:
  serviceName: redis-service
  replicas: 1
  selector:
    matchLabels:
      app: redis
  template:
    metadata:
      labels:
        app: redis
    spec:
      containers:
      - name: redis
        image: redis:7-alpine
        ports:
        - containerPort: 6379
          name: redis
        command:
        - redis-server
        - --appendonly
        - "yes"
        - --requirepass
        - $(REDIS_PASSWORD)
        env:
        - name: REDIS_PASSWORD
          valueFrom:
            secretKeyRef:
              name: redis-secret
              key: password
        resources:
          requests:
            memory: "128Mi"
            cpu: "50m"
          limits:
            memory: "512Mi"
            cpu: "200m"
        volumeMounts:
        - name: redis-storage
          mountPath: /data
        livenessProbe:
          exec:
            command:
            - redis-cli
            - ping
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          exec:
            command:
            - redis-cli
            - ping
          initialDelaySeconds: 5
          periodSeconds: 5
  volumeClaimTemplates:
  - metadata:
      name: redis-storage
    spec:
      accessModes: ["ReadWriteOnce"]
      storageClassName: "standard"
      resources:
        requests:
          storage: 5Gi
---
apiVersion: v1
kind: Service
metadata:
  name: redis-service
  namespace: cinematique-prod
  labels:
    app: redis
spec:
  selector:
    app: redis
  ports:
  - name: redis
    port: 6379
    targetPort: 6379
    protocol: TCP
  type: ClusterIP
```

### Kafka StatefulSet

```yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: kafka
  namespace: cinematique-prod
  labels:
    app: kafka
spec:
  serviceName: kafka-service
  replicas: 1
  selector:
    matchLabels:
      app: kafka
  template:
    metadata:
      labels:
        app: kafka
    spec:
      containers:
      - name: kafka
        image: confluentinc/cp-kafka:7.0.1
        ports:
        - containerPort: 9092
          name: kafka
        env:
        - name: KAFKA_BROKER_ID
          value: "1"
        - name: KAFKA_ZOOKEEPER_CONNECT
          value: "zookeeper-service:2181"
        - name: KAFKA_ADVERTISED_LISTENERS
          value: "PLAINTEXT://kafka-service:9092"
        - name: KAFKA_LISTENER_SECURITY_PROTOCOL_MAP
          value: "PLAINTEXT:PLAINTEXT"
        - name: KAFKA_INTER_BROKER_LISTENER_NAME
          value: "PLAINTEXT"
        - name: KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR
          value: "1"
        - name: KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS
          value: "3000"
        resources:
          requests:
            memory: "512Mi"
            cpu: "200m"
          limits:
            memory: "2Gi"
            cpu: "1000m"
        volumeMounts:
        - name: kafka-storage
          mountPath: /var/lib/kafka/data
        livenessProbe:
          exec:
            command:
            - kafka-broker-api-versions
            - --bootstrap-server
            - localhost:9092
          initialDelaySeconds: 60
          periodSeconds: 30
        readinessProbe:
          exec:
            command:
            - kafka-topics
            - --bootstrap-server
            - localhost:9092
            - --list
          initialDelaySeconds: 30
          periodSeconds: 10
  volumeClaimTemplates:
  - metadata:
      name: kafka-storage
    spec:
      accessModes: ["ReadWriteOnce"]
      storageClassName: "standard"
      resources:
        requests:
          storage: 10Gi
---
apiVersion: v1
kind: Service
metadata:
  name: kafka-service
  namespace: cinematique-prod
  labels:
    app: kafka
spec:
  selector:
    app: kafka
  ports:
  - name: kafka
    port: 9092
    targetPort: 9092
    protocol: TCP
  type: ClusterIP
```

### Zookeeper StatefulSet

```yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: zookeeper
  namespace: cinematique-prod
  labels:
    app: zookeeper
spec:
  serviceName: zookeeper-service
  replicas: 1
  selector:
    matchLabels:
      app: zookeeper
  template:
    metadata:
      labels:
        app: zookeeper
    spec:
      containers:
      - name: zookeeper
        image: confluentinc/cp-zookeeper:7.0.1
        ports:
        - containerPort: 2181
          name: zookeeper
        env:
        - name: ZOOKEEPER_CLIENT_PORT
          value: "2181"
        - name: ZOOKEEPER_TICK_TIME
          value: "2000"
        resources:
          requests:
            memory: "256Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "200m"
        volumeMounts:
        - name: zookeeper-storage
          mountPath: /var/lib/zookeeper/data
        livenessProbe:
          exec:
            command:
            - zkServer.sh
            - status
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          exec:
            command:
            - echo
            - "ruok"
            - | nc localhost 2181
          initialDelaySeconds: 5
          periodSeconds: 5
  volumeClaimTemplates:
  - metadata:
      name: zookeeper-storage
    spec:
      accessModes: ["ReadWriteOnce"]
      storageClassName: "standard"
      resources:
        requests:
          storage: 5Gi
---
apiVersion: v1
kind: Service
metadata:
  name: zookeeper-service
  namespace: cinematique-prod
  labels:
    app: zookeeper
spec:
  selector:
    app: zookeeper
  ports:
  - name: zookeeper
    port: 2181
    targetPort: 2181
    protocol: TCP
  type: ClusterIP
```

### Ingress Controller

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: cinematique-ingress
  namespace: cinematique-prod
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
    nginx.ingress.kubernetes.io/rate-limit: "100"
    nginx.ingress.kubernetes.io/rate-limit-window: "1m"
spec:
  tls:
  - hosts:
    - api.cinematique.com
    secretName: cinematique-tls
  rules:
  - host: api.cinematique.com
    http:
      paths:
      - path: /api/v1/movies
        pathType: Prefix
        backend:
          service:
            name: movie-service
            port:
              number: 8080
      - path: /api/v1/actors
        pathType: Prefix
        backend:
          service:
            name: actor-service
            port:
              number: 8080
      - path: /api/v1/auth
        pathType: Prefix
        backend:
          service:
            name: auth-service
            port:
              number: 8080
      - path: /api/v1/users
        pathType: Prefix
        backend:
          service:
            name: user-service
            port:
              number: 8080
      - path: /api/v1/search
        pathType: Prefix
        backend:
          service:
            name: search-service
            port:
              number: 9200
      - path: /api/v1/health
        pathType: Prefix
        backend:
          service:
            name: health-check-service
            port:
              number: 8080
```

### Secrets

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: postgres-secret
  namespace: cinematique-prod
type: Opaque
data:
  username: cG9zdGdyZXM=  # postgres
  password: cGFzc3dvcmQ=  # password
---
apiVersion: v1
kind: Secret
metadata:
  name: redis-secret
  namespace: cinematique-prod
type: Opaque
data:
  password: cmVkaXNwYXNz  # redispass
---
apiVersion: v1
kind: Secret
metadata:
  name: keycloak-secret
  namespace: cinematique-prod
type: Opaque
data:
  client-id: Y2luZW1hdGlxdWUtY2xpZW50  # cinematique-client
  client-secret: Y2xpZW50LXNlY3JldA==  # client-secret
---
apiVersion: v1
kind: Secret
metadata:
  name: jwt-secret
  namespace: cinematique-prod
type: Opaque
data:
  secret: and0LXNlY3JldC1rZXktZm9yLWNpbmVtYXRpcXVl  # jwt-secret-key-for-cinematique
```

### Namespaces

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: cinematique-prod
  labels:
    name: cinematique-prod
    environment: production
---
apiVersion: v1
kind: Namespace
metadata:
  name: cinematique-staging
  labels:
    name: cinematique-staging
    environment: staging
---
apiVersion: v1
kind: Namespace
metadata:
  name: cinematique-monitoring
  labels:
    name: cinematique-monitoring
    environment: monitoring
```

### Network Policies

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: cinematique-network-policy
  namespace: cinematique-prod
spec:
  podSelector: {}
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          name: cinematique-prod
    - namespaceSelector:
        matchLabels:
          name: ingress-nginx
  - ports:
    - protocol: TCP
      port: 8080
    - protocol: TCP
      port: 9200
  egress:
  - to:
    - namespaceSelector:
        matchLabels:
          name: cinematique-prod
  - to: []
    ports:
    - protocol: TCP
      port: 53
    - protocol: UDP
      port: 53
  - to:
    - namespaceSelector:
        matchLabels:
          name: kube-system
    ports:
    - protocol: TCP
      port: 443
```

### Resource Quotas

```yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: cinematique-quota
  namespace: cinematique-prod
spec:
  hard:
    requests.cpu: "4"
    requests.memory: 8Gi
    limits.cpu: "8"
    limits.memory: 16Gi
    persistentvolumeclaims: "10"
    pods: "20"
    services: "10"
    secrets: "10"
    configmaps: "10"
```

## Monitoring Configuration

### Prometheus ServiceMonitor

```yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: cinematique-metrics
  namespace: cinematique-prod
  labels:
    app: cinematique
spec:
  selector:
    matchLabels:
      monitoring: enabled
  endpoints:
  - port: metrics
    interval: 30s
    path: /metrics
```

### Grafana Dashboard ConfigMap

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: cinematique-grafana-dashboard
  namespace: cinematique-monitoring
  labels:
    grafana_dashboard: "1"
data:
  cinematique-dashboard.json: |
    {
      "dashboard": {
        "title": "Cinematique Microservices Dashboard",
        "panels": [
          {
            "title": "Movie Service Requests",
            "type": "graph",
            "targets": [
              {
                "expr": "rate(http_requests_total{service=\"movie-service\"}[5m])",
                "legendFormat": "{{method}} {{path}}"
              }
            ]
          },
          {
            "title": "Actor Service Requests",
            "type": "graph",
            "targets": [
              {
                "expr": "rate(http_requests_total{service=\"actor-service\"}[5m])",
                "legendFormat": "{{method}} {{path}}"
              }
            ]
          },
          {
            "title": "Database Connections",
            "type": "singlestat",
            "targets": [
              {
                "expr": "pg_stat_database_numbackends{datname=\"cinematheque\"}",
                "legendFormat": "Active Connections"
              }
            ]
          },
          {
            "title": "Kafka Messages",
            "type": "graph",
            "targets": [
              {
                "expr": "rate(kafka_server_brokertopicmetrics_messagesin_total[5m])",
                "legendFormat": "{{topic}}"
              }
            ]
          }
        ]
      }
    }
```

## Преимущества этой архитектуры в K8s

1. **Изоляция**: Каждый сервис в отдельном поде с собственными ресурсами
2. **Масштабируемость**: HPA для каждого сервиса independently
3. **Отказоустойчивость**: Pod restart, replica sets, health checks
4. **Ресурсы**: Resource limits и requests per service
5. **Сетевая политика**: NetworkPolicies для безопасности
6. **Мониторинг**: Prometheus + Grafana per service
7. **Логирование**: Centralized logging с Loki
8. **Трассировка**: Distributed tracing с Jaeger
9. **Конфигурация**: ConfigMaps и Secrets
10. **CI/CD**: GitOps с ArgoCD или Flux

## Deployment Strategy

### Развертывание по этапам:

1. **Phase 1: Infrastructure**
   - Создание namespaces
   - Развертывание PostgreSQL, Redis, Kafka
   - Настройка мониторинга

2. **Phase 2: Core Services**
   - Auth Service
   - User Service
   - API Gateway

3. **Phase 3: Business Services**
   - Movie Service
   - Actor Service
   - Search Service

4. **Phase 4: Analytics**
   - Analytics Service
   - Дашборды и метрики

5. **Phase 5: Optimization**
   - Service Mesh (Istio/Linkerd)
   - Advanced monitoring
   - Performance tuning

### Команды для развертывания:

```bash
# Создание namespaces
kubectl apply -f namespaces.yaml

# Развертывание инфраструктуры
kubectl apply -f postgres.yaml
kubectl apply -f redis.yaml
kubectl apply -f kafka.yaml

# Развертывание сервисов
kubectl apply -f auth-service.yaml
kubectl apply -f user-service.yaml
kubectl apply -f movie-service.yaml
kubectl apply -f actor-service.yaml
kubectl apply -f search-service.yaml

# Настройка ingress
kubectl apply -f ingress.yaml

# Настройка мониторинга
kubectl apply -f monitoring.yaml
```

### Проверка развертывания:

```bash
# Проверка статуса подов
kubectl get pods -n cinematique-prod

# Проверка сервисов
kubectl get services -n cinematique-prod

# Проверка ingress
kubectl get ingress -n cinematique-prod

# Проверка HPA
kubectl get hpa -n cinematique-prod

# Логи сервисов
kubectl logs -f deployment/movie-service -n cinematique-prod
```

Эта архитектура обеспечивает полную декомпозицию монолитного приложения cinematique на микросервисы с использованием всех преимуществ Kubernetes: автоматическое масштабирование, самовосстановление, обнаружение сервисов и распределенную нагрузку.
