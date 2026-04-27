# Cinematique: детальный оставшийся план по `:K8S_Plan.md`

## Актуальный статус на 2026-04-26

Файл обновлен после сверки исходного плана `:K8S_Plan.md` с текущим состоянием проекта `/Users/kahanaalita/Desktop/cinematique`.

### Отправная точка для следующей сессии

Сессия остановлена намеренно после существенного продвижения `Задачи 2.2`. Downstream-цепочка `movie-service -> search-service -> analytics-service` доведена до рабочего runtime-состояния для Kafka/ClickHouse, а новый checkpoint сместился в отражение `views` в API `movie-service` и последующую проверку поискового индекса.

Текущее состояние:

- `Блок 1` закрыт:
  - минимальный smoke-стек поднят;
  - `user-service` и `api-gateway` подтвердили `health`;
  - `cd tests/e2e && go test ./... -run TestSmokeFlow -count=1 -v` завершился `PASS`.
- Документация `docs/E2E_TESTING_GUIDE.md` и `tests/e2e/README.md` обновлена под подтвержденный smoke baseline.
- В `Задаче 2.2` дополнительно закрыты локальные contract/runtime-gaps:
  - `search-service` больше не валит consumer на `movie-view`, если документа фильма еще нет в Elasticsearch; `404 Not Found` теперь считается мягким случаем;
  - `shared/pkg/messaging` получил тестируемый DLQ-path и больше не падает на `nil` metadata;
  - `analytics-service` получил локально подтвержденный error-path для `movie-view`;
  - `analytics-service` больше не падает на старте из-за ClickHouse DDL: nullable sorting key убран из `ORDER BY`, `ip_address` переведен в `String`.
- Локальные точечные проверки после этих правок прошли:
  - `go test ./services/search-service/internal/search/transport/kafka -count=1`
  - `go test ./services/analytics-service/internal/analytics/transport/kafka -count=1`
  - `cd shared && go test ./pkg/messaging -count=1`
  - `go test ./services/analytics-service/internal/analytics/repository -count=1`
- В `Задаче 2.2` закрыты два runtime-blocker'а в `movie-service`:
  - добавлен встроенный migrator в `services/movie-service/internal/movie/repository/migrator.go`;
  - migrator подключен на старте в `services/movie-service/cmd/server/main.go`;
  - migrator создает и поддерживает таблицы `movies` и `movie_actors` с нужными индексами;
  - `curl -sS -i http://127.0.0.1:8083/api/v1/movies` теперь возвращает `200`;
  - `curl -sS -i http://127.0.0.1:8083/api/v1/movies/movie_runtime_chain` теперь возвращает `200`.
- В `analytics-service` снят стартовый schema-gap:
  - `services/analytics-service/cmd/server/main.go` теперь вызывает `InitializeTables` перед запуском Kafka и HTTP;
  - `services/analytics-service/internal/analytics/repository/analytics_repository.go` объявляет `InitializeTables` в интерфейсе;
  - тестовый мок `MockAnalyticsRepository` в `services/analytics-service/internal/analytics/service/analytics_service_test.go` обновлен под новый контракт;
  - добавлен точечный тест `services/analytics-service/cmd/server/main_test.go` для инициализации таблиц;
  - `go test ./services/analytics-service/cmd/server -run TestInitializeAnalyticsTables -count=1` проходит;
  - `go test ./services/analytics-service/... -run '^$'` проходит.
- Runtime-проверка цепочки теперь подтверждена дальше прежнего:
  - Docker daemon восстановлен, минимальный стек поднят и проблемные сервисы пересобраны;
  - `movie-service` подтверждает публикацию `movie-view` в topic `movie-views`;
  - `search-service` получает `movie-view`, видит `404 Not Found` по отсутствующему документу и корректно логирует soft-skip без retry/DLQ;
  - `analytics-service` успешно стартует, создает таблицы и сохраняет событие просмотра;
  - в ClickHouse подтверждена запись в `analytics.movie_views` для `movie_runtime_chain`.
- Новый текущий blocker уже не в downstream:
  - `views` в API `movie-service` остается `0`, хотя событие в Kafka публикуется и аналитика получает просмотр;
  - локализован дефект гидратации `domain.Movie` в `services/movie-service/internal/movie/repository/postgres_movie_repository.go`: чтения из Postgres теряли сохраненный `views`;
  - локальная правка этого дефекта уже внесена и подтверждена тестами, но live-проверка еще не выполнена, потому что `movie-service` не был пересобран после последней правки;
  - документ `movie_runtime_chain` в Elasticsearch по-прежнему отсутствует, поэтому `search-service` пока только корректно пропускает `movie-view`, но не обновляет индекс.
- Четкий checkpoint для новой сессии:
  - пересобрать только `movie-service`: `docker compose build movie-service`;
  - перезапустить `movie-service` и повторить `GET /api/v1/movies/movie_runtime_chain`;
  - проверить, что `views` вырос в ответе `GET /api/v1/movies/:id` и в списке `GET /api/v1/movies`;
  - если `views` подтвердится на runtime, перейти к следующему пункту плана: решить, должен ли `search-service` создавать документ фильма при `movie-view` или индекс должен предварительно наполняться отдельным событием.

Файлы, измененные в этой сессии:

- `docker-compose.yaml`
- `services/auth-service/internal/auth/jwt.go`
- `services/auth-service/internal/auth/test/jwt_test.go`
- `migrations/create.sql`
- `migrations/create_test.go`
- `services/user-service/internal/user/repository/user_repository.go`
- `services/user-service/internal/user/transport/http/user_handler.go`
- `services/user-service/internal/user/transport/http/user_handler_test.go`
- `services/movie-service/cmd/server/main.go`
- `services/movie-service/cmd/server/main_test.go`
- `services/movie-service/internal/movie/repository/migrator.go`
- `services/movie-service/internal/movie/repository/migrator_test.go`
- `services/analytics-service/cmd/server/main.go`
- `services/analytics-service/cmd/server/main_test.go`
- `services/analytics-service/internal/analytics/repository/analytics_repository.go`
- `services/analytics-service/internal/analytics/service/analytics_service_test.go`

Важные runtime-наблюдения:

- `docker-compose config --quiet` ранее проходил, но остается предупреждение про устаревшее поле `version`.
- Jaeger на полном `docker-compose up -d` может конфликтовать по порту `9411` с контейнером `ardan-starter-cluster-control-plane`; для smoke использовался минимальный стек без monitoring.
- Порт `8080` ранее был занят процессом `/Users/kahanaalita/.Trash/concurrency-limiter/server`; процесс был остановлен.
- Docker daemon в текущей сессии был восстановлен; минимальный runtime-стек поднят и использовался для live-проверки.
- Elasticsearch сначала не успел стать healthy, но затем перешел в `healthy`; после этого `search-service` и `api-gateway` были дозапущены.
- Обычные `curl` без escalated sandbox могут давать ложный `connection refused`; проверять локальные сервисы лучше тем же способом, которым запускались предыдущие health checks.
- Worktree остается сильно грязным, включая много сторонних `M/D/??`; не откатывать и не трогать несвязанные изменения.
- При runtime-проверке `movie-service` выявлен неблокирующий warning: Redis cache path не умеет маршалить `*domain.Movie`.
- Для продолжения `Задачи 2.2` локально поднимались `search-service`, `analytics-service` и `auth-service`.
- Во время runtime-проверки `kafka` один раз падал на stale ZooKeeper registration (`NodeExists` для `/brokers/ids/1`); перезапуск `zookeeper` и `kafka` восстановил стек.
- Последняя локальная правка перед паузой: `PostgresMovieRepository` в `movie-service` теперь восстанавливает `views` при чтении; точечные тесты `repository` и `service` прошли через локальный `GOCACHE`.

### Проверки, выполненные при сверке и первой волне работ

| Проверка | Статус | Деталь |
| --- | --- | --- |
| `go test ./...` в корне | выполнено | проходил после исправления `generateRequestID` и concurrent map в тестовом `MockUserRepository` |
| `go test ./...` в `shared` | выполнено | проходил после добавления atomic counter в `generateRequestID` |
| `go test ./...` в `k8s` | проходит | `ok cinematique/k8s` |
| `go test ./... -run '^$'` в `tests/e2e` | выполнено | E2E-модуль собирается без запуска smoke-сценария |
| `go test ./... -run TestSmokeFlow -count=1 -v` в `tests/e2e` | не проходит | последний подтвержденный запуск упал на `404 User not found`; после него внесена и локально проверена правка `user-service`, но повторный smoke еще не запускался |
| `./run-e2e-tests.sh -run TestSmokeFlow` | не подтверждено | Docker доступен, но полный smoke E2E еще не доведен до `PASS` |

### Оценка реализации

- По наличию кода, тестов, сервисов и Kubernetes-манифестов проект реализован примерно на `65-70%` от полного `:K8S_Plan.md`.
- По подтвержденной готовности, с учетом закрытого unit baseline и еще не подтвержденного smoke E2E, проект сейчас ближе к `60-65%`.
- Runtime-ядро фаз `1-9` выглядит собранным примерно на `75-80%` по структуре, но как verified baseline его стоит считать примерно `65-70%`, пока не пройден smoke E2E.

### Что уже выполнено в первой волне

- [x] Исправлен flaky `generateRequestID`: ID теперь строится из timestamp и atomic counter.
- [x] Добавлен тест уникальности `generateRequestID` на серию из `1000` ID.
- [x] Исправлен concurrent map access в тестовом `MockUserRepository` user-service.
- [x] Подтвержден локальный test baseline: root, `shared`, `k8s`.
- [x] E2E-модуль собирается без запуска smoke-сценария.
- [x] Обновлены E2E runner/docs/setup под текущий набор сервисов и health checks.
- [x] Исправлен multi-topic Kafka consumer: при нескольких topics используется `GroupTopics`.
- [x] Контракт actor events выровнен на `actor-updates`.
- [x] Search-service теперь обрабатывает `actor-movies-updated`.
- [x] Dockerfile/build-конфигурация частично приведена к текущей структуре монорепозитория.
- [x] Для локального Docker smoke добавлены env/config fixes: `JWT_SECRET` для `user-service`, пароль ClickHouse для `analytics-service`.
- [x] JWT `auth-service` выровнен с контрактом `shared/pkg/auth`: `user_id` строкой, добавлены shared-compatible claims.
- [x] Добавлен регрессионный тест на совместимость JWT `auth-service` с shared validator.
- [x] Схема `user-service` отделена от auth-таблицы `users`: добавлена таблица `user_profiles`, repository переключен на нее.
- [x] Добавлен тест, фиксирующий наличие `user_profiles` в `migrations/create.sql`.
- [x] Добавлен fallback создания локального профиля в `user-service` при валидном токене и отсутствующем профиле.

### Что остается неподтвержденным после первой волны

- [ ] Полный `./run-e2e-tests.sh -run TestSmokeFlow` против поднятого Docker-стека.
- [ ] Runtime-подтверждение цепочек `auth-service -> user-service`, `movie-service -> search-service -> analytics-service`, `actor-service -> search-service`.
- [ ] Observability, load, chaos, production deployment и CI/CD release gates.

### Что уже есть

- Сервисы: `auth-service`, `user-service`, `movie-service`, `actor-service`, `search-service`, `analytics-service`, `api-gateway`, дополнительно `recommendation-service`.
- Shared-пакеты: `shared/pkg/auth`, `cache`, `config`, `database`, `http`, `kafka`, `keycloak`, `logger`, `messaging`, `metrics`, `middleware`, `ratelimit`, `redis`.
- Kubernetes-слой: `k8s/deployments.yaml`, `services.yaml`, `statefulsets.yaml`, `hpa.yaml`, `network-policies.yaml`, `ingress.yaml`, `configmaps.yaml`, `secrets.yaml`, `namespaces-rbac.yaml` и тесты для них.
- E2E/load/chaos структура: `tests/e2e`, `tests/load`, `tests/chaos`.
- Observability-конфиги: `prometheus`, `grafana`, `monitoring/prometheus`, `monitoring/promtail`, `monitoring/grafana`.
- Документация production-слоя: `docs/BACKUP_STRATEGY.md`, `docs/DISASTER_RECOVERY.md`, `docs/KUBERNETES_MICROSERVICES_ARCHITECTURE.md`.

### Главный вывод

Проект уже не на стадии скелета: большая часть микросервисного кода и базовой инфраструктуры есть. Основной остаток работы - не писать все с нуля, а довести проект до воспроизводимого `green baseline`: тесты, smoke E2E, проверенный monitoring/load/chaos контур и production deployment слой.

---

## Definition of Done для полного закрытия `:K8S_Plan.md`

Проект можно считать закрытым по исходному плану, когда выполнены все пункты:

1. [x] `go test ./...` в корне стабильно проходит.
2. [x] `go test ./...` в `shared` стабильно проходит.
3. [x] `go test ./...` в `k8s` стабильно проходит.
4. [ ] `go test ./...` в `tests/e2e` проходит против поднятого локального окружения.
5. [ ] `./run-e2e-tests.sh` или поддерживаемая замена проходит и описана в документации.
6. [ ] `tests/load/run-load-tests.sh smoke` проходит и сохраняет результат baseline.
7. [ ] Минимум один load-сценарий уровня `load` или `stress` выполнен и задокументирован.
8. [ ] Минимум один chaos-сценарий по pod failure и один по database failure выполнены и задокументированы.
9. [ ] В Kubernetes есть полный observability-контур: Prometheus scrape, alert rules, Grafana dashboards, Jaeger tracing, Loki/Promtail logs.
10. [ ] Для всех сервисов есть согласованный deployment path: Dockerfile, Kubernetes manifests, Helm chart или явно выбранная альтернатива.
11. [ ] GitOps слой через ArgoCD или Flux либо реализован, либо официально вынесен из текущего scope отдельным решением.
12. [ ] Secrets management через External Secrets/Vault/AWS Secrets Manager либо реализован, либо официально вынесен из текущего scope.
13. [ ] Backup/restore не только описан в docs, но имеет исполняемые manifests/scripts и проверенный restore runbook.
14. [ ] В README/docs зафиксировано, какие команды являются обязательным release gate.

---

## Блок 0. Вернуть зеленый test baseline

Это самый важный блок. Пока он не закрыт, процент готовности проекта нельзя считать подтвержденным.

### Задача 0.1. Исправить flaky `generateRequestID` — выполнено

**Проблема:** `shared/pkg/http/server.go:231` генерирует ID через `time.Now().UnixNano()`. Два быстрых вызова могут вернуть одинаковое значение, из-за чего падает `shared/pkg/http/server_test.go:283`.

**Файлы:**
- Изменить: `shared/pkg/http/server.go`
- Проверить: `shared/pkg/http/server_test.go`

**Подзадачи:**

- [x] Прочитать текущую реализацию `generateRequestID()` и соседний код middleware.
  - Команда: `nl -ba shared/pkg/http/server.go | sed -n '190,235p'`
  - Ожидание: видно, что request id используется в `requestIDMiddleware()`.

- [x] Выбрать минимальный способ сделать ID уникальным без новой внешней библиотеки.
  - Рекомендуемый вариант: добавить package-level atomic counter к timestamp.
  - Причина: это минимально, не требует UUID-зависимости и сохраняет строковый формат.

- [x] Добавить тест, который несколько раз подряд вызывает `generateRequestID()` и проверяет уникальность.
  - Файл: `shared/pkg/http/server_test.go`
  - Минимальная проверка: собрать `1000` ID в map и убедиться, что дублей нет.

- [x] Изменить реализацию `generateRequestID()`.
  - Файл: `shared/pkg/http/server.go`
  - Ожидаемая идея: `fmt.Sprintf("%d-%d", time.Now().UnixNano(), atomic.AddUint64(...))`.

- [x] Запустить точечный тест.
  - Команда: `go test ./shared/pkg/http -run TestGenerateRequestID -count=20`
  - Ожидание: `PASS`.

- [x] Запустить весь shared-модуль.
  - Команда: `cd shared && go test ./...`
  - Ожидание: `PASS`.

**Критерий готовности:** `TestGenerateRequestID` не падает при многократном запуске.

### Задача 0.2. Исправить concurrent map access в `user-service` — выполнено

**Проблема:** `MockUserRepository` из `services/user-service/internal/user/repository/user_repository_test.go` использует обычную map без синхронизации. Тест `TestUserRepository_ConcurrentAccess` параллельно читает и пишет, из-за чего корневой `go test ./...` падает.

**Файлы:**
- Изменить: `services/user-service/internal/user/repository/user_repository_test.go`
- Проверить: `services/user-service/internal/user/repository/user_repository_extended_test.go`

**Подзадачи:**

- [x] Прочитать mock repository и concurrent-тест.
  - Команды:
    - `nl -ba services/user-service/internal/user/repository/user_repository_test.go | sed -n '1,120p'`
    - `nl -ba services/user-service/internal/user/repository/user_repository_extended_test.go | sed -n '80,115p'`
  - Ожидание: видно, что `GetByID()` читает map, а `Update()` пишет в map из разных goroutine.

- [x] Добавить `sync.RWMutex` в `MockUserRepository`.
  - Минимально защитить `users`, `watchHistory`, `favorites`.
  - Не менять production repository.
  - Не менять смысл тестов.

- [x] Обернуть read methods через `RLock/RUnlock`.
  - Методы-кандидаты: `GetByID`, `GetByEmail`, `List`, методы чтения history/favorites.

- [x] Обернуть write methods через `Lock/Unlock`.
  - Методы-кандидаты: `Create`, `Update`, `Delete`, методы записи history/favorites.

- [x] Запустить точечный пакет несколько раз.
  - Команда: `go test ./services/user-service/internal/user/repository -count=20`
  - Ожидание: `PASS`, без `fatal error: concurrent map read and map write`.

- [x] Запустить весь `user-service`.
  - Команда: `go test ./services/user-service/...`
  - Ожидание: `PASS`.

**Критерий готовности:** корневой `go test ./...` больше не падает на `user-service/internal/user/repository`.

### Задача 0.3. Зафиксировать общий test baseline — выполнено

**Файлы:**
- При необходимости обновить: `README.md`
- При необходимости обновить: `tests/README.md`
- При необходимости обновить: `docs/E2E_TESTING_GUIDE.md`

**Подзадачи:**

- [x] Запустить корневые unit/integration-lite тесты.
  - Команда: `go test ./...`
  - Ожидание: `PASS`.

- [x] Запустить shared-модуль отдельно.
  - Команда: `cd shared && go test ./...`
  - Ожидание: `PASS`.

- [x] Запустить k8s-модуль отдельно.
  - Команда: `cd k8s && go test ./...`
  - Ожидание: `PASS`.

- [ ] Если часть тестов зависит от Docker/Redis/Kafka и пропускается через `t.Skip`, выписать это явно в docs.
  - Минимальная фиксация: список тестов, которые являются unit baseline, и список тестов, которые требуют внешнюю инфраструктуру.

**Критерий готовности:** три команды `go test` выше проходят и их можно использовать как обязательный local gate.

---

## Блок 1. Подтвердить smoke E2E на поднятом окружении

Сейчас `tests/e2e/smoke_flow_test.go` не прошел, потому что API Gateway не был поднят. Это не обязательно баг приложения, но это незакрытый verification gap.

### Задача 1.1. Поднять локальный стек — почти выполнено, нужен повтор health после последнего рестарта

**Файлы:**
- Проверено и частично изменено: `docker-compose.yaml`
- Проверено и изменено: `start-infrastructure.sh`
- Проверено и изменено: `run-e2e-tests.sh`
- Проверено и изменено: `tests/e2e/setup_test.go`

**Уже выполнено:**

- [x] Убран устаревший `content-service` из E2E/start scripts.
- [x] Health checks в runner/setup приведены к текущему набору сервисов.
- [x] `run-e2e-tests.sh` исправлен так, чтобы после падения тестов можно было вывести логи.
- [x] `docker-compose config --quiet` проходил после правок с предупреждением про устаревший `version`.
- [x] Dockerfile/build-конфигурация частично приведена к текущей структуре репозитория.
- [x] Минимальный стек для smoke поднимался без monitoring:
  - `postgres redis zookeeper kafka elasticsearch clickhouse auth-service user-service movie-service actor-service search-service recommendation-service analytics-service api-gateway`
- [x] Health checks до последней правки подтверждались для gateway и сервисов.
- [x] После последней правки `user-service` был пересобран и перезапущен.
- [ ] После последнего перезапуска `user-service` health checks были начаты, но прерваны пользователем; нужно повторить.
- [ ] Полный запуск Docker-стека еще не подтвержден как стабильный `PASS` из-за monitoring/Jaeger port conflict.

**Подзадачи:**

- [x] Проверить, какой способ запуска считается поддерживаемым.
  - Команды:
    - `sed -n '1,220p' README.md`
    - `sed -n '1,220p' docs/E2E_TESTING_GUIDE.md`
    - `sed -n '1,220p' run-e2e-tests.sh`
  - Ожидание: есть один основной путь запуска.

- [x] Поднять инфраструктуру.
  - Команда-кандидат: `docker-compose up -d`
  - Проверка: `docker-compose ps`
  - Фактический путь: минимальный стек без monitoring.
  - Ожидание: Postgres, Redis, Kafka, Elasticsearch, ClickHouse, API Gateway и сервисы запущены или явно описано, какие сервисы стартуют отдельно.

- [ ] Проверить health API Gateway после последнего рестарта `user-service`.
  - Команда: `curl -fsS http://localhost:8080/health`
  - Ожидание: HTTP 200.

- [ ] Проверить health ключевых сервисов после последнего рестарта `user-service`.
  - Auth, user, movie, search, analytics.
  - Ожидание: каждый сервис либо отвечает health endpoint, либо доступен через gateway.

**Критерий готовности:** `http://localhost:8080/health` стабильно отвечает до запуска E2E.

### Задача 1.2. Прогнать smoke E2E — выполнено

**Файлы:**
- Проверить: `tests/e2e/smoke_flow_test.go`
- Проверить: `tests/e2e/setup_test.go`
- Проверить: `tests/e2e/README.md`

**Последний подтвержденный результат:**

- Команда:
  - `cd tests/e2e && go test ./... -run TestSmokeFlow -count=1 -v`
- Результат:
  - health всех сервисов прошел;
  - регистрация прошла;
  - логин прошел;
  - профиль доступен;
  - поиск фильмов прошел;
  - realtime analytics прошел;
  - сценарий завершился `PASS`.
- По пути был найден не кодовый runtime-blocker:
  - `kafka` не стартовал из-за stale ephemeral node `/brokers/ids/1` в Zookeeper;
  - после истечения старой session хватило `docker-compose up -d kafka`, затем были дозапущены зависимые сервисы.

**Подзадачи:**

- [x] Запустить E2E модуль.
  - Команда: `cd tests/e2e && go test ./... -run TestSmokeFlow -count=1 -v`
  - Ожидание: `PASS`.

- [x] Если тест падает на регистрации, сверить route в `auth-service` и `api-gateway`.
  - Проверить:
    - `services/auth-service/internal/handler/auth_handler.go`
    - `services/api-gateway/internal/gateway/transport/http/gateway_handler.go`
  - Ожидание: route регистрации в тесте совпадает с route gateway.

- [x] Если тест падает на профиле, проверить цепочку `auth-service -> user-service`.
  - Проверить:
    - `services/auth-service/internal/auth/event_publisher.go`
    - `services/user-service/internal/user/transport/kafka/user_event_handler.go`
    - `services/user-service/internal/user/transport/http/user_profile_handler.go`
  - Найдено:
    - JWT contract mismatch исправлен.
    - Таблица `user_profiles` добавлена, repository переключен на нее.
    - Kafka-событие `user-registration` не успело создать профиль до `GET /users/profile`.
    - Добавлен fallback lazy creation профиля по данным токена.
  - Ожидание: после регистрации пользовательский профиль доступен через gateway.

- [x] Если тест падает на поиске, проверить route поиска.
  - Проверить:
    - `services/search-service/internal/search/transport/http/search_handler.go`
    - `services/search-service/internal/transport/http/handlers.go`
    - `services/api-gateway/internal/gateway/transport/http/gateway_handler.go`
  - Ожидание: `/api/v1/content/movies/search?q=smoke` возвращает HTTP 200.

- [x] Если тест падает на analytics realtime, проверить route analytics.
  - Проверить:
    - `services/analytics-service/internal/analytics/transport/http/analytics_handler.go`
    - `services/api-gateway/internal/gateway/transport/http/gateway_handler.go`
  - Ожидание: `/api/v1/analytics/realtime` возвращает HTTP 200.

**Критерий готовности:** `TestSmokeFlow` проходит против локально поднятого стека.

### Задача 1.3. Зафиксировать E2E baseline в документации — выполнено

**Файлы:**
- Изменено: `docs/E2E_TESTING_GUIDE.md`
- Изменено: `tests/e2e/README.md`
- При необходимости изменить: `README.md`

**Уже выполнено:**

- [x] Документация E2E обновлена под текущие сервисы и порты.
- [x] README E2E обновлен под текущий запуск.
- [x] Документация подтверждена полным `TestSmokeFlow PASS`.

**Подзадачи:**

- [x] Описать точную команду запуска окружения.
- [x] Описать точную команду запуска smoke E2E.
- [x] Описать обязательные env-переменные, если они нужны.
- [x] Описать, какие сервисы должны быть healthy до запуска E2E.
- [x] Добавить troubleshooting для ошибки `API Gateway is not ready after 30 retries`.

**Критерий готовности:** новый разработчик может поднять стек и запустить smoke E2E по документации без чтения исходников.

---

## Блок 2. Довести межсервисные runtime-цепочки

### Задача 2.1. Проверить `auth-service -> user-service` через `user-registration` — подтверждено runtime

**Файлы:**
- `services/auth-service/internal/auth/event_publisher.go`
- `services/auth-service/cmd/main.go`
- `services/user-service/internal/user/transport/kafka/user_event_handler.go`
- `services/user-service/internal/user/transport/kafka/user_registration_handler_test.go`
- `shared/pkg/kafka/kafka.go`

**Подзадачи:**

- [x] Убедиться, что topic name один и тот же: `user-registration`.
- [x] Проверить payload события регистрации.
- [x] Проверить, что user-service создает локальный профиль.
- [ ] Добавить или обновить integration-style тест на полный путь события без реального Kafka, если текущего теста недостаточно.
- [x] Проверить этот путь в smoke E2E после поднятия окружения.

**Критерий готовности:** регистрация через gateway приводит к доступному `/api/v1/users/profile`.

### Задача 2.2. Проверить `movie-service -> search-service -> analytics-service` — в работе, основной runtime blocker сместился в `movie-service` views/read-model

**Файлы:**
- `services/movie-service/internal/movie/transport/kafka/movie_events.go`
- `services/search-service/internal/search/transport/kafka/search_event_handler.go`
- `services/analytics-service/internal/analytics/transport/kafka/analytics_event_handler.go`
- `shared/pkg/kafka/kafka.go`

**Подзадачи:**

- [x] Убедиться, что topic `movie-views` используется одинаково во всех сервисах.
- [x] Проверить, что movie-service публикует событие просмотра.
- [x] Проверить, что search-service корректно обрабатывает `movie-views` в реальном runtime.
- [x] Проверить, что search-service поддерживает `movie_rating_updated`.
- [x] Проверить, что analytics-service принимает текущий payload `movie-views` на уровне обработчика.
- [x] Подтвердить запись `movie-view` в ClickHouse на живом runtime.
- [ ] Добавить E2E или integration smoke на просмотр фильма, если текущий `smoke_flow` не покрывает эту цепочку.

**Текущий статус:**

- Локально исправлен контракт `movie-view`: `movie-service` теперь публикует актуальный `views`, а не только `movie_id`.
- `search-service` локально и на runtime подтвержден на soft-skip сценарии: если документа фильма нет в Elasticsearch, `movie-view` не валит consumer и не уходит в DLQ.
- `analytics-service` локально и на runtime подтвержден на успешной обработке `movie-view`:
  - таблицы ClickHouse создаются на старте;
  - nullable sorting key убран из `ORDER BY`;
  - `ip_address` хранится как `String`, поэтому реальный payload больше не валит insert.
- Добавлен встроенный migrator `movie-service`, который создает `movies` и `movie_actors`; он вызывается на старте сервиса.
- После правок прошли:
  - `go test ./services/movie-service/internal/movie/repository -run 'TestMigrator' -count=1`
  - `go test ./services/movie-service/cmd/server -run TestRunMigrationsUsesMovieRepositoryMigrator -count=1`
  - `go test ./services/movie-service/internal/movie/transport/kafka -count=1`
  - `go test ./services/movie-service/internal/movie/transport/http -count=1`
  - `go test ./services/movie-service/... -run '^$'`
  - `go test ./services/search-service/internal/search/transport/kafka -count=1`
  - `go test ./services/analytics-service/internal/analytics/transport/kafka -count=1`
  - `cd shared && go test ./pkg/messaging -count=1`
  - `go test ./services/analytics-service/internal/analytics/repository -count=1`
- Подтверждено runtime:
  - `GET /api/v1/movies` в `movie-service` возвращает `200`;
  - `GET /api/v1/movies/:id` возвращает `200`;
  - после `GET /api/v1/movies/movie_runtime_chain` значение `views` в Postgres увеличивается до `1`;
  - `movie-service` публикует событие в topic `movie-views`.
- Дополнительно подтверждено на runtime:
  - `search-service` получает `movie-view`, видит `404 Not Found` и корректно логирует `Skipping movie view metrics update for missing search document`;
  - `analytics-service` успешно обрабатывает `movie-view`;
  - в ClickHouse появляется запись в `analytics.movie_views` для `movie_runtime_chain`.
- Новый текущий blocker:
  - `views` в ответах `movie-service` все еще остается `0`, хотя просмотр доходит до Kafka и ClickHouse;
  - локализован дефект в `services/movie-service/internal/movie/repository/postgres_movie_repository.go`: чтение из Postgres собирало `domain.Movie` через `NewMovie(...)` и теряло сохраненный `views`;
  - локальная правка уже внесена, но live-проверка еще не выполнена, потому что `movie-service` нужно пересобрать на новом коде.
- Следующий шаг:
  - пересобрать `movie-service`;
  - повторить `GET /api/v1/movies/movie_runtime_chain`;
  - проверить отражение `views` в API;
  - затем решить отдельный оставшийся gap: должен ли search index создаваться до `movie-view` через upstream-событие или нужен upsert при обработке просмотра.

**Критерий готовности:** просмотр фильма обновляет `views` в API `movie-service`, публикуется в Kafka, не ломает `search-service` и сохраняется в `analytics-service`.

### Задача 2.3. Проверить `actor-service -> search-service` через `actor-updates` — частично выполнено

**Файлы:**
- `services/actor-service/internal/actor/transport/kafka/actor_events.go`
- `services/search-service/internal/search/transport/kafka/search_event_handler.go`
- `shared/pkg/kafka/kafka.go`

**Подзадачи:**

- [x] Проверить, публикует ли actor-service `actor-updates`.
- [x] Проверить, слушает ли search-service `actor-updates`.
- [x] Проверить формат payload actor update.
- [x] Добавить тест обработки actor update в search-service, если покрытие неполное.
- [ ] Проверить, что после изменения актера поиск актеров возвращает обновленные данные.

**Критерий готовности:** actor updates синхронизируются в search index.

---

## Блок 3. Довести observability из фазы 10

Сейчас есть конфиги Prometheus/Grafana/Promtail и docker-compose для Jaeger/Loki, но не видно полного Kubernetes-ready контура.

### Задача 3.1. Метрики сервисов

**Файлы:**
- `shared/pkg/metrics/prometheus.go`
- `shared/pkg/http/server.go`
- `shared/pkg/middleware/metrics.go`
- service handlers в `services/*/internal/**/transport/http/*handler*.go`

**Подзадачи:**

- [ ] Проверить, что каждый сервис отдает `/metrics`.
- [ ] Проверить, что `/metrics` не требует пользовательской авторизации.
- [ ] Проверить стандартные метрики HTTP duration/status/path/method.
- [ ] Добавить отсутствующий metrics middleware в сервисы, где его нет.
- [ ] Запустить unit-тесты shared metrics.
  - Команда: `cd shared && go test ./pkg/metrics ./pkg/middleware ./pkg/http`
  - Ожидание: `PASS`.

**Критерий готовности:** каждый сервис имеет scrape endpoint с валидным Prometheus output.

### Задача 3.2. ServiceMonitor для Kubernetes

**Файлы:**
- Создать: `k8s/servicemonitors.yaml`
- Создать или изменить: `k8s/servicemonitors_test.go`
- Проверить: `services/api-gateway/internal/gateway/servicemonitor_impl.go`

**Подзадачи:**

- [ ] Решить, используется ли Prometheus Operator.
  - Если да: добавить `kind: ServiceMonitor`.
  - Если нет: зафиксировать альтернативу через `prometheus.yml` scrape configs.

- [ ] Добавить ServiceMonitor для каждого сервиса:
  - `auth-service`
  - `user-service`
  - `movie-service`
  - `actor-service`
  - `search-service`
  - `analytics-service`
  - `api-gateway`
  - `recommendation-service`, если он входит в текущий scope.

- [ ] Добавить тест манифеста.
  - Проверить наличие `apiVersion: monitoring.coreos.com/v1`.
  - Проверить наличие `kind: ServiceMonitor`.
  - Проверить selector labels для каждого сервиса.
  - Проверить endpoint path `/metrics`.

- [ ] Запустить k8s-тесты.
  - Команда: `cd k8s && go test ./...`
  - Ожидание: `PASS`.

**Критерий готовности:** Prometheus в Kubernetes может автоматически scrape все сервисы.

### Задача 3.3. Alert rules

**Файлы:**
- Изменить: `monitoring/prometheus/rules/cinematique.yml`
- Проверить: `prometheus/prometheus.yml`
- Проверить: `monitoring/prometheus/prometheus.yml`

**Подзадачи:**

- [ ] Добавить alert на недоступность сервиса.
- [ ] Добавить alert на высокий процент 5xx.
- [ ] Добавить alert на p95 latency выше выбранного порога.
- [ ] Добавить alert на Kafka consumer lag, если метрика доступна.
- [ ] Добавить alert на Redis/Postgres/Elasticsearch/ClickHouse health, если метрики доступны.
- [ ] Проверить YAML синтаксис.

**Критерий готовности:** alerts покрывают availability, latency и error rate.

### Задача 3.4. Grafana dashboards

**Файлы:**
- Изменить: `grafana/dashboards/cinematique-dashboard.json`
- При необходимости создать отдельные dashboards в `monitoring/dashboards/`

**Подзадачи:**

- [ ] Проверить, что dashboard открывается в Grafana без JSON ошибок.
- [ ] Добавить панели по каждому сервису: RPS, latency, 2xx/4xx/5xx, CPU/memory.
- [ ] Добавить панели по инфраструктуре: Postgres, Redis, Kafka, Elasticsearch, ClickHouse.
- [ ] Добавить панели по бизнес-событиям: регистрации, просмотры фильмов, поиски, ошибки auth.
- [ ] Проверить datasource provisioning.

**Критерий готовности:** dashboard показывает состояние сервиса и инфраструктуры без ручной настройки.

### Задача 3.5. Jaeger tracing в Kubernetes

**Файлы:**
- Создать: `k8s/jaeger.yaml` или `monitoring/jaeger/jaeger.yaml`
- Изменить: service deployments в `k8s/deployments.yaml` или `services/*/k8s/deployment.yaml`
- Проверить: `services/api-gateway/internal/gateway/jaeger_impl.go`

**Подзадачи:**

- [ ] Добавить Kubernetes manifest для Jaeger collector/query/all-in-one.
- [ ] Добавить env-переменные tracing endpoint в сервисы.
- [ ] Проверить propagation headers через API Gateway.
- [ ] Добавить тест или smoke-инструкцию: запрос через gateway создает trace.
- [ ] Документировать, где смотреть Jaeger UI.

**Критерий готовности:** запрос через gateway виден в Jaeger с переходом между минимум двумя сервисами.

### Задача 3.6. Loki/Promtail logs в Kubernetes

**Файлы:**
- Создать: `k8s/loki.yaml` или `monitoring/loki/loki.yaml`
- Создать: `k8s/promtail.yaml` или `monitoring/promtail/promtail.yaml`
- Проверить: `monitoring/promtail/promtail-config.yaml`
- Проверить: `services/api-gateway/internal/gateway/loki_impl.go`

**Подзадачи:**

- [ ] Добавить Loki deployment/service.
- [ ] Добавить Promtail DaemonSet.
- [ ] Проверить labels: namespace, pod, container, service.
- [ ] Подключить Loki datasource в Grafana.
- [ ] Добавить smoke-инструкцию: выполнить запрос и найти лог по `request_id`.

**Критерий готовности:** логи всех pod доступны в Grafana Explore по service/request_id.

---

## Блок 4. Довести load testing из фазы 11

### Задача 4.1. Сделать smoke load baseline

**Файлы:**
- `tests/load/run-load-tests.sh`
- `tests/load/scenarios/smoke.js`
- `tests/load/utils/config.js`
- `tests/load/README.md`

**Подзадачи:**

- [ ] Проверить, установлен ли `k6`.
  - Команда: `k6 version`
  - Ожидание: версия k6 или понятная инструкция установки.

- [ ] Поднять локальный стек.
  - Команда: `docker-compose up -d`
  - Ожидание: API Gateway отвечает на `/health`.

- [ ] Запустить smoke load.
  - Команда: `cd tests/load && ./run-load-tests.sh smoke`
  - Ожидание: тест проходит, результат сохраняется в `tests/load/results/...`.

- [ ] Зафиксировать baseline в `tests/load/README.md`.
  - Указать дату запуска.
  - Указать окружение.
  - Указать RPS, latency p95, error rate.

**Критерий готовности:** smoke load можно повторить и сравнить с baseline.

### Задача 4.2. Проверить сервисные load-сценарии

**Файлы:**
- `tests/load/services/auth-service.js`
- `tests/load/services/user-service.js`
- `tests/load/services/movie-service.js`
- `tests/load/services/actor-service.js`
- `tests/load/services/search-service.js`
- `tests/load/services/analytics-service.js`

**Подзадачи:**

- [ ] Запустить auth сценарий.
  - Команда: `cd tests/load && ./run-load-tests.sh service auth`

- [ ] Запустить user сценарий.
  - Команда: `cd tests/load && ./run-load-tests.sh service user`

- [ ] Запустить movie сценарий.
  - Команда: `cd tests/load && ./run-load-tests.sh service movie`

- [ ] Запустить actor сценарий.
  - Команда: `cd tests/load && ./run-load-tests.sh service actor`

- [ ] Запустить search сценарий.
  - Команда: `cd tests/load && ./run-load-tests.sh service search`

- [ ] Запустить analytics сценарий.
  - Команда: `cd tests/load && ./run-load-tests.sh service analytics`

- [ ] Для каждого падения определить: проблема сценария, route mismatch, данные фикстур или реальный runtime bug.

**Критерий готовности:** каждый сервисный сценарий либо проходит, либо имеет оформленную issue/task с точной причиной.

### Задача 4.3. Проверить autoscaling/load в Kubernetes

**Файлы:**
- `k8s/hpa.yaml`
- `k8s/hpa_test.go`
- `services/*/k8s/hpa.yaml`

**Подзадачи:**

- [ ] Поднять Kubernetes окружение через kind/minikube.
- [ ] Применить manifests.
  - Команда: `kubectl apply -f k8s/`

- [ ] Проверить HPA.
  - Команда: `kubectl get hpa -A`
  - Ожидание: HPA созданы для сервисов.

- [ ] Запустить нагрузочный сценарий.
  - Команда: `cd tests/load && ./run-load-tests.sh load`

- [ ] Проверить scaling.
  - Команда: `kubectl get pods -A -w`
  - Ожидание: replica count увеличивается при нагрузке, если metrics-server/custom metrics настроены.

**Критерий готовности:** автоскейлинг либо работает, либо documented gap явно вынесен в production backlog.

---

## Блок 5. Довести chaos testing из фазы 11

### Задача 5.1. Pod failure scenario

**Файлы:**
- `tests/chaos/scripts/run-pod-chaos.sh`
- `tests/chaos/README.md`

**Подзадачи:**

- [ ] Поднять Kubernetes окружение.
- [ ] Убедиться, что readiness/liveness probes настроены.
  - Проверить: `k8s/deployments.yaml`, `services/*/k8s/deployment.yaml`.

- [ ] Запустить pod chaos.
  - Команда: `cd tests/chaos && ./scripts/run-pod-chaos.sh`

- [ ] Проверить восстановление pod.
  - Команда: `kubectl get pods -A`

- [ ] Проверить, что smoke endpoint продолжает отвечать или восстанавливается за ожидаемое время.

- [ ] Записать результат в `tests/chaos/README.md`.

**Критерий готовности:** отказ pod не ломает систему дольше согласованного recovery window.

### Задача 5.2. Database failure scenario

**Файлы:**
- `tests/chaos/scripts/run-db-chaos.sh`
- `tests/chaos/README.md`
- `k8s/statefulsets.yaml`

**Подзадачи:**

- [ ] Проверить StatefulSet/PVC для Postgres.
- [ ] Запустить DB chaos.
  - Команда: `cd tests/chaos && ./scripts/run-db-chaos.sh`

- [ ] Проверить поведение сервисов при недоступной базе.
- [ ] Проверить восстановление соединений после возврата базы.
- [ ] Проверить отсутствие потери критичных данных в тестовом сценарии.
- [ ] Записать результат и known gaps.

**Критерий готовности:** сервисы корректно деградируют и восстанавливаются после отказа базы.

### Задача 5.3. Network partition scenario

**Файлы:**
- Создать: `tests/chaos/scripts/run-network-chaos.sh`
- Изменить: `tests/chaos/README.md`

**Подзадачи:**

- [ ] Выбрать инструмент: Kubernetes NetworkPolicy toggle, `tc`, Chaos Mesh или Litmus.
- [ ] Зафиксировать выбранный инструмент в README.
- [ ] Смоделировать разрыв между API Gateway и одним downstream service.
- [ ] Проверить timeout/retry поведение gateway.
- [ ] Проверить, что ошибки логируются и метрики растут.
- [ ] Вернуть сеть и проверить recovery.

**Критерий готовности:** network partition имеет воспроизводимый сценарий и измеримый recovery result.

---

## Блок 6. Довести Kubernetes/Deployment слой из фаз 8-9

### Задача 6.1. Синхронизировать root manifests и service manifests

**Файлы:**
- Root manifests: `k8s/*.yaml`
- Service manifests: `services/*/k8s/*.yaml`

**Подзадачи:**

- [ ] Сравнить root `k8s/deployments.yaml` с `services/*/k8s/deployment.yaml`.
- [ ] Решить, какой набор является источником истины.
- [ ] Убрать расхождения по labels/selectors.
- [ ] Проверить ports, env vars, probes, resources.
- [ ] Обновить k8s-тесты под выбранный источник истины.
- [ ] Запустить `cd k8s && go test ./...`.

**Критерий готовности:** нет двух расходящихся способов деплоя одного сервиса.

### Задача 6.2. Проверить Secrets/ConfigMaps

**Файлы:**
- `k8s/configmaps.yaml`
- `k8s/secrets.yaml`
- `k8s/configmaps-secrets_test.go`
- `services/*/k8s/configmap.yaml`
- `services/*/k8s/secrets.yaml`

**Подзадачи:**

- [ ] Проверить все обязательные env vars для каждого сервиса.
- [ ] Проверить, что секреты не хранятся в plain text там, где нужен production mode.
- [ ] Решить, текущие `Secret` manifests предназначены для dev или prod.
- [ ] Для production добавить задачу на External Secrets в блок 7.
- [ ] Обновить тесты, чтобы они проверяли обязательные ключи.

**Критерий готовности:** dev secrets работают локально, production secrets имеют отдельный безопасный путь.

### Задача 6.3. Проверить Ingress/API Gateway

**Файлы:**
- `k8s/ingress.yaml`
- `k8s/ingress_test.go`
- `services/api-gateway/internal/gateway/transport/http/gateway_handler.go`

**Подзадачи:**

- [ ] Проверить routing ко всем сервисам из исходного плана.
- [ ] Проверить CORS headers.
- [ ] Проверить rate limiting annotations или gateway middleware.
- [ ] Проверить SSL termination настройки.
- [ ] Проверить public/private endpoints.
- [ ] Обновить ingress-тесты.

**Критерий готовности:** внешний трафик идет через один поддерживаемый вход и соблюдает auth/rate-limit правила.

---

## Блок 7. Production deployment из фазы 12

### Задача 7.1. Helm charts

**Текущее состояние:** директория `services/auth-service/helm` есть, но файлов Helm chart не найдено. Для остальных сервисов charts не обнаружены.

**Файлы:**
- Создать: `helm/cinematique/Chart.yaml`
- Создать: `helm/cinematique/values.yaml`
- Создать: `helm/cinematique/templates/*.yaml`
- При необходимости перенести/удалить пустой или неиспользуемый `services/auth-service/helm`

**Подзадачи:**

- [ ] Решить структуру Helm: один umbrella chart или chart на каждый сервис.
  - Рекомендуемый минимум: umbrella chart `helm/cinematique`.

- [ ] Добавить `Chart.yaml`.
- [ ] Добавить `values.yaml` с image tags, resources, env, ingress, autoscaling.
- [ ] Перенести deployment/service/configmap/hpa шаблоны.
- [ ] Добавить values для `dev`, `staging`, `prod`, если реально нужны разные окружения.
- [ ] Проверить шаблоны.
  - Команда: `helm template cinematique ./helm/cinematique`
  - Ожидание: YAML рендерится без ошибок.

- [ ] Добавить lint.
  - Команда: `helm lint ./helm/cinematique`
  - Ожидание: `0 chart(s) failed`.

**Критерий готовности:** все сервисы можно отрендерить и установить через Helm.

### Задача 7.2. GitOps через ArgoCD или Flux

**Текущее состояние:** ArgoCD/Flux manifests не найдены.

**Файлы:**
- Создать один из вариантов:
  - `gitops/argocd/applications/cinematique.yaml`
  - или `gitops/flux/cinematique.yaml`
- Изменить: `docs/README.md` или создать `docs/GITOPS.md`

**Подзадачи:**

- [ ] Выбрать ArgoCD или Flux.
  - Рекомендуемый вариант для явных Application manifests: ArgoCD.

- [ ] Создать Application для `dev`.
- [ ] Создать Application для `staging`, если окружение реально используется.
- [ ] Создать Application для `prod`, если production входит в scope.
- [ ] Настроить source path на Helm chart или raw manifests.
- [ ] Описать sync policy.
- [ ] Описать rollback.
- [ ] Проверить dry-run.

**Критерий готовности:** кластер может синхронизировать Cinematique из Git без ручного `kubectl apply`.

### Задача 7.3. External Secrets / Vault

**Текущее состояние:** production-grade external secrets не найдены.

**Файлы:**
- Создать: `k8s/external-secrets.yaml` или `helm/cinematique/templates/external-secrets.yaml`
- Создать: `docs/SECRETS_MANAGEMENT.md`

**Подзадачи:**

- [ ] Выбрать backend: Vault, AWS Secrets Manager или другой текущий стандарт команды.
- [ ] Описать список секретов по сервисам.
- [ ] Добавить `SecretStore`/`ClusterSecretStore`.
- [ ] Добавить `ExternalSecret` для каждого сервиса.
- [ ] Убрать production secrets из plain Kubernetes Secret manifests.
- [ ] Оставить dev secrets отдельно и явно пометить как dev-only.

**Критерий готовности:** production secrets не лежат в Git в виде значений.

### Задача 7.4. Backup automation

**Текущее состояние:** backup strategy описан в `docs/BACKUP_STRATEGY.md`, но исполняемые Kubernetes manifests/scripts в проекте не выделены как готовый контур.

**Файлы:**
- Создать: `k8s/backup/postgres-cronjob.yaml`
- Создать: `k8s/backup/redis-cronjob.yaml`
- Создать: `k8s/backup/elasticsearch-cronjob.yaml`
- Создать: `scripts/backup/verify-backup.sh`
- Изменить: `docs/BACKUP_STRATEGY.md`

**Подзадачи:**

- [ ] Реализовать Postgres backup CronJob.
- [ ] Реализовать Redis snapshot backup CronJob.
- [ ] Реализовать Elasticsearch snapshot job.
- [ ] Описать S3 bucket/retention/env vars.
- [ ] Добавить backup verification script.
- [ ] Добавить alert на отсутствие успешного backup.
- [ ] Выполнить тестовый backup в dev/staging.

**Критерий готовности:** backup запускается автоматически и имеет проверку целостности.

### Задача 7.5. Disaster recovery drill

**Файлы:**
- Изменить: `docs/DISASTER_RECOVERY.md`
- Создать: `scripts/dr/restore-postgres.sh`
- Создать: `scripts/dr/restore-redis.sh`
- Создать: `scripts/dr/restore-elasticsearch.sh`

**Подзадачи:**

- [ ] Подготовить restore scripts для ключевых хранилищ.
- [ ] Провести restore в отдельном namespace или dev-кластере.
- [ ] Измерить RTO/RPO.
- [ ] Зафиксировать фактические результаты в `docs/DISASTER_RECOVERY.md`.
- [ ] Добавить checklist регулярной проверки восстановления.

**Критерий готовности:** восстановление проверено практикой, а не только описано.

---

## Блок 8. CI/CD и release gates

### Задача 8.1. Обновить CI под текущую структуру монорепозитория

**Файлы:**
- `.github/workflows/ci.yml`
- `Makefile`

**Подзадачи:**

- [ ] Проверить, что CI запускает root tests.
- [ ] Проверить, что CI запускает `shared` tests.
- [ ] Проверить, что CI запускает `k8s` tests.
- [ ] Проверить, что CI не требует поднятого E2E окружения для обычного PR, если оно не поднимается в workflow.
- [ ] Добавить отдельный job для E2E, если окружение можно поднять через docker-compose.
- [ ] Добавить build matrix для всех актуальных сервисов, включая `api-gateway` и `recommendation-service`, если они входят в scope.

**Критерий готовности:** CI отражает реальный monorepo layout и не дает ложного green.

### Задача 8.2. Линтер и форматирование

**Файлы:**
- `.golangci.yml`
- `Makefile`

**Подзадачи:**

- [ ] Запустить `make lint`.
- [ ] Если `golangci-lint` не установлен, описать установку в README.
- [ ] Исправить только ошибки, относящиеся к текущему scope.
- [ ] Добавить CI job, если он не работает.

**Критерий готовности:** lint является обязательной и воспроизводимой проверкой.

### Задача 8.3. Release checklist

**Файлы:**
- Создать: `docs/RELEASE_CHECKLIST.md`

**Подзадачи:**

- [ ] Добавить обязательные unit команды.
- [ ] Добавить E2E команду.
- [ ] Добавить load smoke команду.
- [ ] Добавить Kubernetes validation команду.
- [ ] Добавить rollback шаги.
- [ ] Добавить ссылки на backup/DR docs.

**Критерий готовности:** перед релизом есть один короткий список обязательных действий.

---

## Рекомендуемый порядок выполнения

1. [x] Блок 0: вернуть `go test` baseline.
2. [ ] Блок 1: поднять окружение и подтвердить smoke E2E.
3. [ ] Блок 2: закрыть межсервисные runtime-цепочки, которые проявятся в E2E.
4. [ ] Блок 3: довести observability.
5. [ ] Блок 4: прогнать load baseline.
6. [ ] Блок 5: прогнать chaos baseline.
7. [ ] Блок 6: выровнять Kubernetes manifests.
8. [ ] Блок 7: довести production deployment.
9. [ ] Блок 8: закрепить все в CI/CD и release checklist.

---

## Минимальный ближайший milestone

Если нужно быстро поднять готовность проекта с текущих `60-65%` до примерно `70%`, достаточно закрыть:

1. [x] Задача 0.1: `generateRequestID`.
2. [x] Задача 0.2: concurrent map в test mock.
3. [x] Задача 0.3: `go test ./...`, `shared`, `k8s`.
4. [ ] Задача 1.1: поднятый локальный стек.
5. [ ] Задача 1.2: проходящий `TestSmokeFlow`.
6. [ ] Задача 1.3: документация smoke baseline, подтвержденная полным smoke-прогоном.

После этого можно честно считать runtime-минимум подтвержденным, а не только собранным по файлам.
