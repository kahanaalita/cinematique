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
	sharedauth "cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/cache"
	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/database"
	httpServer "cinematique/shared/pkg/http"
	sharedkafka "cinematique/shared/pkg/kafka"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"
	"cinematique/shared/pkg/metrics"

	// Movie service packages
	"cinematique/services/movie-service/internal/movie/repository"
	"cinematique/services/movie-service/internal/movie/service"
	movieHTTP "cinematique/services/movie-service/internal/movie/transport/http"
	movieKafka "cinematique/services/movie-service/internal/movie/transport/kafka"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const serviceName = "movie-service"

func main() {
	if err := run(); err != nil {
		log.Fatalf("Failed to run service: %v", err)
	}
}

func run() error {
	// 1. Initialize logger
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

	zapLogger.Info("Starting movie service",
		zap.String("service", serviceName),
		zap.String("environment", getEnv("ENVIRONMENT", "development")),
	)

	// 2. Load configuration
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

	// 3. Initialize database connection
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		zapLogger.Error("Failed to connect to database", zap.Error(err))
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	zapLogger.Info("Database connection established")

	// 4. Initialize Redis cache
	redisCache, err := cache.NewCache(cfg.Redis)
	if err != nil {
		zapLogger.Warn("Failed to connect to Redis, service will work without cache", zap.Error(err))
		// Explicit no-op fallback: runtime keeps working without Redis.
		redisCache = nil
	} else {
		zapLogger.Info("Redis cache connected")
	}
	if redisCache != nil {
		defer redisCache.Close()
	}

	// 4.1 Initialize JWT auth middleware for admin routes
	jwtManager := sharedauth.NewJWTManager(cfg.JWT)
	tokenValidator := sharedauth.NewTokenValidator(jwtManager, "/health", "/ready", "/metrics")
	tokenBlacklist := sharedauth.NewInMemoryTokenBlacklist()
	authMiddleware := sharedauth.NewAuthMiddleware(tokenValidator, tokenBlacklist, true)

	// 5. Initialize Kafka producer
	kafkaProducer, err := messaging.NewProducer(cfg.Kafka)
	if err != nil {
		zapLogger.Error("Failed to initialize Kafka producer", zap.Error(err))
		return fmt.Errorf("failed to initialize Kafka producer: %w", err)
	}
	defer kafkaProducer.Close()

	zapLogger.Info("Kafka producer initialized")

	// 6. Initialize Kafka consumer for actor events
	kafkaConsumer, err := messaging.NewConsumer(cfg.Kafka, []string{sharedkafka.TopicActorUpdates})
	if err != nil {
		zapLogger.Warn("Failed to initialize Kafka consumer", zap.Error(err))
		// Continue without consumer - not critical
	} else {
		zapLogger.Info("Kafka consumer initialized")
		defer kafkaConsumer.Stop()
	}

	// 7. Initialize metrics collector
	_ = metrics.NewMetricsCollector(cfg.Monitoring)

	zapLogger.Info("Metrics collector initialized")

	// 8. Initialize repository layer
	// Convert pgxpool to database/sql for compatibility
	sqlDB := convertToSQLDB(db.Pool)
	migrator := repository.NewMigrator(sqlDB)
	if err := migrator.Migrate(context.Background()); err != nil {
		zapLogger.Warn("Failed to run migrations", zap.Error(err))
	} else {
		zapLogger.Info("Database migrations completed")
	}

	movieRepo := repository.NewPostgresMovieRepository(sqlDB)

	zapLogger.Info("Repository layer initialized")

	// 9. Initialize service layer
	// Используем no-op кэш, чтобы сервис продолжал работать без Redis.
	var cacheAdapter service.Cache
	if redisCache != nil {
		cacheAdapter = &cacheAdapterImpl{cache: redisCache}
	} else {
		cacheAdapter = &noCacheAdapter{}
	}

	movieService := service.NewMovieService(movieRepo, cacheAdapter)

	zapLogger.Info("Service layer initialized")

	// 10. Initialize Kafka event publisher
	kafkaEventPublisher := movieKafka.NewMovieEventPublisher(&kafkaProducerAdapter{producer: kafkaProducer})

	zapLogger.Info("Kafka event publisher initialized")

	// 11. Initialize HTTP server
	httpSrv := httpServer.NewServer(cfg.HTTP)

	// 12. Register HTTP routes
	movieHandler := movieHTTP.NewMovieHandler(movieService, authMiddleware, kafkaEventPublisher)
	registerRoutes(httpSrv, movieHandler)

	zapLogger.Info("HTTP routes registered")

	// 13. Register Kafka event handlers
	if kafkaConsumer != nil {
		eventConsumer := movieKafka.NewMovieEventConsumer(&kafkaProducerAdapter{producer: kafkaProducer})
		kafkaConsumer.RegisterHandler(sharedkafka.TopicActorUpdates, func(ctx context.Context, msg *messaging.Message) error {
			return eventConsumer.HandleActorEvent(ctx, msg.Value.([]byte))
		})
		kafkaConsumer.Start()
		zapLogger.Info("Kafka event handlers registered")
	}

	// 14. Start HTTP server in goroutine
	serverErrors := make(chan error, 1)
	go func() {
		zapLogger.Info("HTTP server starting", zap.Int("port", cfg.HTTP.Port))
		serverErrors <- httpSrv.Start()
	}()

	// 15. Wait for interrupt signal or server error
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)

	case sig := <-shutdown:
		zapLogger.Info("Shutdown signal received",
			zap.String("signal", sig.String()),
		)

		// 16. Graceful shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		zapLogger.Info("Starting graceful shutdown")

		// Stop HTTP server
		if err := httpSrv.Shutdown(ctx); err != nil {
			zapLogger.Error("HTTP server shutdown error", zap.Error(err))
			httpSrv.Stop()
		}

		// Close Kafka event publisher
		if err := kafkaEventPublisher.Close(); err != nil {
			zapLogger.Error("Kafka event publisher close error", zap.Error(err))
		}

		zapLogger.Info("Graceful shutdown completed")
	}

	return nil
}

// registerRoutes registers all HTTP routes
func registerRoutes(server *httpServer.Server, movieHandler *movieHTTP.MovieHandler) {
	engine := server.Engine()

	// Register movie routes using native Gin
	movieHandler.RegisterRoutes(engine)
}

// kafkaProducerAdapter adapts shared messaging.Producer to movie Kafka Producer interface
type kafkaProducerAdapter struct {
	producer *messaging.Producer
}

func (a *kafkaProducerAdapter) Publish(ctx context.Context, topic string, message movieKafka.Message) error {
	return a.producer.Publish(ctx, topic, string(message.Key), message.Value, message.Headers)
}

func (a *kafkaProducerAdapter) Close() error {
	return a.producer.Close()
}

// convertToSQLDB создает database/sql.DB из pgxpool для совместимости
func convertToSQLDB(pool *pgxpool.Pool) *sql.DB {
	// Получаем строку подключения из переменных окружения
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

// getEnv получает переменную окружения с значением по умолчанию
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

func (a *cacheAdapterImpl) Get(ctx context.Context, key string) (interface{}, error) {
	val, err := a.cache.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	return val, nil
}

func (a *cacheAdapterImpl) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return a.cache.Set(ctx, key, value, ttl)
}

func (a *cacheAdapterImpl) Delete(ctx context.Context, key string) error {
	return a.cache.Delete(ctx, key)
}

func (a *cacheAdapterImpl) Clear(ctx context.Context) error {
	// Redis cache не имеет метода Clear, возвращаем nil
	return nil
}

// noCacheAdapter заглушка когда Redis недоступен
type noCacheAdapter struct{}

func (a *noCacheAdapter) Get(ctx context.Context, key string) (interface{}, error) {
	return nil, fmt.Errorf("cache not available")
}

func (a *noCacheAdapter) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return nil
}

func (a *noCacheAdapter) Delete(ctx context.Context, key string) error {
	return nil
}

func (a *noCacheAdapter) Clear(ctx context.Context) error {
	return nil
}
