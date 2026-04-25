package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"cinematique/services/analytics-service/internal/analytics/repository"
	"cinematique/services/analytics-service/internal/analytics/service"
	analyticshttp "cinematique/services/analytics-service/internal/analytics/transport/http"
	"cinematique/services/analytics-service/internal/analytics/transport/kafka"
	"cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/cache"
	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/http"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"
	"cinematique/shared/pkg/metrics"

	"github.com/ClickHouse/clickhouse-go/v2"
)

func main() {
	// Загрузить конфигурацию
	cfg, err := config.LoadConfig("analytics-service")
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Инициализировать логгер
	log, err := logger.InitLogger(logger.LogConfig{
		Level:      "info",
		Format:     "json",
		Service:    "analytics-service",
		Production: false,
	})
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	log.Info("Starting Analytics Service",
		zap.String("version", "1.0.0"),
		zap.String("service", "analytics-service"),
	)

	// Инициализировать подключение к ClickHouse
	clickhouseDB, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{getEnv("CLICKHOUSE_HOST", "localhost:9000")},
		Auth: clickhouse.Auth{
			Database: getEnv("CLICKHOUSE_DATABASE", "analytics"),
			Username: getEnv("CLICKHOUSE_USERNAME", "default"),
			Password: getEnv("CLICKHOUSE_PASSWORD", ""),
		},
		Settings: clickhouse.Settings{
			"max_execution_time": 60,
		},
		DialTimeout: 30 * time.Second,
	})
	if err != nil {
		log.Fatal("Failed to create ClickHouse connection", zap.Error(err))
	}
	defer clickhouseDB.Close()

	// Тест подключения к ClickHouse
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := clickhouseDB.Ping(ctx); err != nil {
		log.Fatal("Failed to connect to ClickHouse", zap.Error(err))
	}

	log.Info("Connected to ClickHouse successfully")

	// Инициализировать репозиторий аналитики
	analyticsRepo := repository.NewAnalyticsRepository(clickhouseDB)

	if err := initializeAnalyticsTables(context.Background(), analyticsRepo); err != nil {
		log.Fatal("Failed to initialize analytics tables", zap.Error(err))
	}

	// Инициализировать кэш (опционально)
	var cacheClient *cache.Cache
	if cfg.Redis.Host != "" {
		cacheClient, err = cache.NewCache(cfg.Redis)
		if err != nil {
			log.Warn("Failed to connect to Redis, continuing without cache", zap.Error(err))
		} else {
			defer cacheClient.Close()
			log.Info("Connected to Redis cache")
		}
	}

	// Инициализировать Kafka продюсер
	kafkaProducer, err := messaging.NewProducer(cfg.Kafka)
	if err != nil {
		log.Fatal("Failed to create Kafka producer", zap.Error(err))
	}
	defer kafkaProducer.Close()

	// Инициализировать Kafka потребитель
	kafkaConsumer, err := messaging.NewConsumer(cfg.Kafka, []string{
		"movie-events",
		"movie-views",
		"user-events",
		"recommendation-events",
		"rating-events",
		"favorite-events",
		"search-events",
	})
	if err != nil {
		log.Fatal("Failed to create Kafka consumer", zap.Error(err))
	}
	defer kafkaConsumer.Stop()

	jwtManager := auth.NewJWTManager(cfg.JWT)
	tokenValidator := auth.NewTokenValidator(jwtManager, "/health", "/ready", "/metrics")
	tokenBlacklist := auth.NewInMemoryTokenBlacklist()
	authMiddleware := auth.NewAuthMiddleware(tokenValidator, tokenBlacklist, true)

	// Инициализировать сборщик метрик
	metricsCollector := metrics.NewMetricsCollector(cfg.Monitoring)

	// Инициализировать сервис аналитики
	analyticsService := service.NewAnalyticsService(analyticsRepo, cacheClient)

	// Инициализировать HTTP транспорт
	httpServer := http.NewServer(cfg.HTTP)
	analyticsHandler := analyticshttp.NewAnalyticsHandler(analyticsService, authMiddleware)
	analyticsHandler.RegisterRoutes(httpServer.Engine())

	// Инициализировать обработчик событий Kafka
	eventHandler := kafka.NewAnalyticsEventHandler(analyticsService)
	eventHandler.RegisterHandlers(*kafkaConsumer)

	// Запустить сервер метрик
	metricsCtx, metricsCancel := context.WithCancel(context.Background())
	defer metricsCancel()

	metricsConfig := metrics.DefaultMetricsConfig()
	metricsConfig.Port = 9090 // Стандартный порт для метрик
	go func() {
		if err := metricsCollector.StartMetricsServer(metricsCtx, metricsConfig); err != nil {
			log.Error("Metrics server error", zap.Error(err))
		}
	}()

	// Запустить Kafka потребитель
	kafkaConsumer.Start()

	// Запустить HTTP сервер
	serverChan := make(chan error, 1)
	go func() {
		log.Info("Starting HTTP server", zap.Int("port", cfg.HTTP.Port))
		if err := httpServer.Start(); err != nil {
			serverChan <- err
		}
	}()

	// Ожидать сигнал прерывания
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverChan:
		log.Error("HTTP server error", zap.Error(err))
		metricsCancel() // Cancel context to stop metrics server
		os.Exit(1)

	case sig := <-sigChan:
		log.Info("Received shutdown signal", zap.String("signal", sig.String()))

		// Graceful shutdown
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()

		// Остановить HTTP сервер
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Error("Error shutting down HTTP server", zap.Error(err))
		}

		// Остановить Kafka потребитель
		kafkaConsumer.Stop()

		// Cancel metrics server context
		metricsCancel()

		log.Info("Analytics service stopped gracefully")
	}
}

// getEnv получает переменную окружения с значением по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func initializeAnalyticsTables(ctx context.Context, repo interface {
	InitializeTables(context.Context) error
}) error {
	if err := repo.InitializeTables(ctx); err != nil {
		return fmt.Errorf("failed to initialize analytics tables: %w", err)
	}

	return nil
}
