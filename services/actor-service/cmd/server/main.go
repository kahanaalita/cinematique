package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	// Shared packages
	"cinematique/shared/pkg/cache"
	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/database"
	httpServer "cinematique/shared/pkg/http"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"
	"cinematique/shared/pkg/metrics"

	// Actor service packages
	"cinematique/services/actor-service/internal/actor/repository"
	"cinematique/services/actor-service/internal/actor/service"
	actorHTTP "cinematique/services/actor-service/internal/actor/transport/http"
	actorKafka "cinematique/services/actor-service/internal/actor/transport/kafka"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const serviceName = "actor-service"

func main() {
	if err := run(); err != nil {
		log.Fatalf("Failed to run service: %v", err)
	}
}

func run() error {
	// 1. Инициализировать логгер
	logConfig := logger.LogConfig{
		Level:      getEnv("LOG_LEVEL", "info"),
		Format:     getEnv("LOG_FORMAT", "json"),
		Service:    serviceName,
		Production: getEnv("ENVIRONMENT", "development") == "production",
	}

	zapLogger, err := logger.InitLogger(logConfig)
	if err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}
	defer zapLogger.Sync()

	zapLogger.Info("Starting actor service",
		zap.String("service", serviceName),
		zap.String("environment", getEnv("ENVIRONMENT", "development")),
	)

	// 2. Загрузить конфигурацию
	cfg, err := config.LoadConfig(serviceName)
	if err != nil {
		zapLogger.Error("Failed to load configuration", zap.Error(err))
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	zapLogger.Info("Configuration loaded",
		zap.Int("http_port", cfg.HTTP.Port),
		zap.String("db_host", cfg.Database.Host),
		zap.Int("db_port", cfg.Database.Port),
		zap.Strings("kafka_brokers", cfg.Kafka.Brokers),
	)

	// 3. Инициализировать подключение к базе данных
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		zapLogger.Error("Failed to connect to database", zap.Error(err))
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	zapLogger.Info("Database connection established")

	// 4. Запустить миграции базы данных
	sqlDB := convertToSQLDB(db)
	migrator := repository.NewMigrator(sqlDB)
	if err := migrator.Migrate(context.Background()); err != nil {
		zapLogger.Warn("Failed to run migrations", zap.Error(err))
	} else {
		zapLogger.Info("Database migrations completed")
	}

	// 5. Инициализировать Redis кэш
	redisCache, err := cache.NewCache(cfg.Redis)
	if err != nil {
		zapLogger.Warn("Failed to connect to Redis, service will work without cache", zap.Error(err))
		redisCache = nil
	} else {
		zapLogger.Info("Redis cache connected")
	}
	if redisCache != nil {
		defer redisCache.Close()
	}

	// 6. Инициализировать Kafka продюсер
	kafkaProducer, err := messaging.NewProducer(cfg.Kafka)
	if err != nil {
		zapLogger.Error("Failed to initialize Kafka producer", zap.Error(err))
		return fmt.Errorf("failed to initialize Kafka producer: %w", err)
	}
	defer kafkaProducer.Close()

	zapLogger.Info("Kafka producer initialized")

	// 7. Инициализировать Kafka потребитель для событий фильмов
	kafkaConsumer, err := messaging.NewConsumer(cfg.Kafka, []string{"movie-events"})
	if err != nil {
		zapLogger.Warn("Failed to initialize Kafka consumer", zap.Error(err))
	} else {
		zapLogger.Info("Kafka consumer initialized")
		defer kafkaConsumer.Stop()
	}

	// 8. Инициализировать сборщик метрик
	_ = metrics.NewMetricsCollector(cfg.Monitoring)

	zapLogger.Info("Metrics collector initialized")

	// 9. Инициализировать слой репозиториев
	actorRepo := repository.NewPostgresActorRepository(sqlDB)

	zapLogger.Info("Repository layer initialized")

	// 10. Инициализировать слой сервисов
	var cacheAdapter service.Cache
	if redisCache != nil {
		cacheAdapter = &cacheAdapterImpl{cache: redisCache}
	} else {
		cacheAdapter = &noCacheAdapter{}
	}

	actorService := service.NewActorService(actorRepo, cacheAdapter)

	zapLogger.Info("Service layer initialized")

	// 11. Инициализировать Kafka публикатор событий
	actorEventPublisher := actorKafka.NewActorEventPublisher(&kafkaProducerAdapter{producer: kafkaProducer})

	zapLogger.Info("Kafka event publisher initialized")

	// 12. Инициализировать HTTP сервер
	httpSrv := httpServer.NewServer(cfg.HTTP)

	// 13. Зарегистрировать HTTP маршруты
	actorHandler := actorHTTP.NewActorHandler(actorService, actorEventPublisher)
	registerRoutes(httpSrv, actorHandler)

	zapLogger.Info("HTTP routes registered")

	// 14. Зарегистрировать обработчики событий Kafka
	if kafkaConsumer != nil {
		// Обработка событий от movie-service
		kafkaConsumer.RegisterHandler("movie-events", func(ctx context.Context, msg *messaging.Message) error {
			zapLogger.Debug("Received movie event", zap.String("key", msg.Key))
			return nil
		})
		kafkaConsumer.Start()
		zapLogger.Info("Kafka event handlers registered")
	}

	// 15. Запустить HTTP сервер в горутине
	serverErrors := make(chan error, 1)
	go func() {
		zapLogger.Info("HTTP server starting", zap.Int("port", cfg.HTTP.Port))
		serverErrors <- httpSrv.Start()
	}()

	// 16. Ожидать сигнал прерывания или ошибку сервера
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)

	case sig := <-shutdown:
		zapLogger.Info("Shutdown signal received",
			zap.String("signal", sig.String()),
		)

		// 17. Graceful shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		zapLogger.Info("Starting graceful shutdown")

		if err := httpSrv.Shutdown(ctx); err != nil {
			zapLogger.Error("HTTP server shutdown error", zap.Error(err))
			httpSrv.Stop()
		}

		// Kafka event publisher не требует явного закрытия

		zapLogger.Info("Graceful shutdown completed")
	}

	return nil
}

// registerRoutes registers all HTTP routes
func registerRoutes(server *httpServer.Server, actorHandler *actorHTTP.ActorHandler) {
	engine := server.Engine()

	// Register actor routes using native Gin
	actorHandler.RegisterRoutes(engine)
}

// kafkaProducerAdapter adapts shared messaging.Producer to actor Kafka Producer interface
type kafkaProducerAdapter struct {
	producer *messaging.Producer
}

func (a *kafkaProducerAdapter) Publish(ctx context.Context, topic string, key string, message interface{}) error {
	return a.producer.Publish(ctx, topic, key, message, nil)
}

func (a *kafkaProducerAdapter) Close() error {
	return a.producer.Close()
}

// convertToSQLDB converts pgxpool to database/sql
func convertToSQLDB(db *database.Database) *sql.DB {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", ""),
		getEnv("DB_NAME", "cinematheque"),
		getEnv("DB_SSL_MODE", "disable"),
	)

	sqlDB, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatalf("Failed to open SQL connection: %v", err)
	}

	return sqlDB
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// cacheAdapterImpl адаптирует shared/pkg/cache.Cache к service.Cache интерфейсу
type cacheAdapterImpl struct {
	cache *cache.Cache
}

func (a *cacheAdapterImpl) Get(key string) (interface{}, error) {
	val, err := a.cache.Get(context.Background(), key)
	if err != nil {
		return nil, err
	}
	return val, nil
}

func (a *cacheAdapterImpl) Set(key string, value interface{}, expiration time.Duration) error {
	return a.cache.Set(context.Background(), key, value, expiration)
}

func (a *cacheAdapterImpl) Delete(key string) error {
	return a.cache.Delete(context.Background(), key)
}

// noCacheAdapter заглушка когда Redis недоступен
type noCacheAdapter struct{}

func (a *noCacheAdapter) Get(key string) (interface{}, error) {
	return nil, fmt.Errorf("cache not available")
}

func (a *noCacheAdapter) Set(key string, value interface{}, expiration time.Duration) error {
	return nil
}

func (a *noCacheAdapter) Delete(key string) error {
	return nil
}
