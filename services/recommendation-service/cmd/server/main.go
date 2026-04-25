package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"cinematique/services/recommendation-service/internal/recommendation/repository"
	"cinematique/services/recommendation-service/internal/recommendation/service"
	httpTransport "cinematique/services/recommendation-service/internal/recommendation/transport/http"
	kafkaTransport "cinematique/services/recommendation-service/internal/recommendation/transport/kafka"
	"cinematique/shared/pkg/cache"
	"cinematique/shared/pkg/config"
	sharedHttp "cinematique/shared/pkg/http"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"
	"cinematique/shared/pkg/metrics"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("recommendation-service")
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log, err := logger.InitLogger(logger.LogConfig{
		Level:      "info",
		Format:     "json",
		Service:    "recommendation-service",
		Production: false,
	})
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	log.Info("Starting Recommendation Service",
		zap.String("version", "1.0.0"),
		zap.String("service", "recommendation-service"),
	)

	// Initialize Redis cache
	cacheClient, err := cache.NewCache(cfg.Redis)
	if err != nil {
		log.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer cacheClient.Close()

	// Initialize Kafka consumer
	kafkaConsumer, err := messaging.NewConsumer(cfg.Kafka, []string{
		"user-interactions",
	})
	if err != nil {
		log.Fatal("Failed to create Kafka consumer", zap.Error(err))
	}
	defer kafkaConsumer.Stop()

	// Initialize metrics collector
	metricsCollector := metrics.NewMetricsCollector(cfg.Monitoring)

	// Create cache adapter
	cacheAdapter := &cacheAdapterImpl{cache: cacheClient}

	// Initialize repository
	recommendationRepo := repository.NewRecommendationRepository(cacheAdapter, log)

	// Initialize recommendation engine
	recommendationEngine := service.NewRecommendationEngine(recommendationRepo, log)

	// Initialize HTTP transport
	httpServer := sharedHttp.NewServer(cfg.HTTP)
	httpHandler := httpTransport.NewRecommendationHandler(recommendationEngine, log)
	httpHandler.RegisterRoutes(httpServer.Engine())

	// Initialize Kafka transport
	kafkaHandler := kafkaTransport.NewInteractionConsumer(recommendationEngine, log)
	kafkaHandler.RegisterHandlers(kafkaConsumer)

	// Start metrics server
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	metricsConfig := metrics.DefaultMetricsConfig()
	metricsConfig.Port = 9090 // Стандартный порт для метрик
	go func() {
		if err := metricsCollector.StartMetricsServer(ctx, metricsConfig); err != nil {
			log.Error("Metrics server error", zap.Error(err))
		}
	}()

	// Start Kafka consumer
	kafkaConsumer.Start()

	// Start HTTP server
	serverChan := make(chan error, 1)
	go func() {
		log.Info("Starting HTTP server", zap.Int("port", cfg.HTTP.Port))
		if err := httpServer.Start(); err != nil {
			serverChan <- err
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverChan:
		log.Error("HTTP server error", zap.Error(err))
		cancel()
		os.Exit(1)

	case sig := <-sigChan:
		log.Info("Received shutdown signal", zap.String("signal", sig.String()))

		// Graceful shutdown
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()

		// Stop HTTP server
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Error("Error shutting down HTTP server", zap.Error(err))
		}

		// Stop Kafka consumer
		kafkaConsumer.Stop()

		// Cancel metrics server context
		cancel()

		log.Info("Recommendation service stopped gracefully")
	}
}

// cacheAdapterImpl адаптер для совместимости cache интерфейсов
type cacheAdapterImpl struct {
	cache *cache.Cache
}

func (c *cacheAdapterImpl) Get(ctx context.Context, key string) (string, error) {
	if c.cache == nil {
		return "", fmt.Errorf("cache not available")
	}
	return c.cache.Get(ctx, key)
}

func (c *cacheAdapterImpl) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	if c.cache == nil {
		return fmt.Errorf("cache not available")
	}
	return c.cache.Set(ctx, key, value, ttl)
}

func (c *cacheAdapterImpl) Delete(ctx context.Context, key string) error {
	if c.cache == nil {
		return fmt.Errorf("cache not available")
	}
	return c.cache.Delete(ctx, key)
}
