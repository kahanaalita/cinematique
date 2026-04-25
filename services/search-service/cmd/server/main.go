package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"go.uber.org/zap"

	"cinematique/services/search-service/internal/search/repository"
	"cinematique/services/search-service/internal/search/service"
	searchhttp "cinematique/services/search-service/internal/search/transport/http"
	searchkafka "cinematique/services/search-service/internal/search/transport/kafka"
	"cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/cache"
	"cinematique/shared/pkg/config"
	sharedhttp "cinematique/shared/pkg/http"
	sharedkafka "cinematique/shared/pkg/kafka"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"
	"cinematique/shared/pkg/metrics"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("search-service")
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log, err := logger.InitLogger(logger.LogConfig{
		Level:      "info",
		Format:     "json",
		Service:    "search-service",
		Production: false,
	})
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	log.Info("Starting Search Service",
		zap.String("version", "1.0.0"),
		zap.String("service", "search-service"),
	)

	// Initialize Elasticsearch client
	esConfig := elasticsearch.Config{
		Addresses: []string{fmt.Sprintf("http://%s:%d", cfg.Database.Host, cfg.Database.Port)},
		Username:  cfg.Database.User,
		Password:  cfg.Database.Password,
	}

	esClient, err := elasticsearch.NewClient(esConfig)
	if err != nil {
		log.Warn("Could not connect to Elasticsearch, using nil client", zap.Error(err))
		esClient = nil
	} else {
		log.Info("Connected to Elasticsearch successfully")
	}

	// Initialize cache (optional)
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

	// Initialize Kafka producer
	kafkaProducer, err := messaging.NewProducer(cfg.Kafka)
	if err != nil {
		log.Fatal("Failed to create Kafka producer", zap.Error(err))
	}
	defer kafkaProducer.Close()

	// Initialize Kafka consumer
	kafkaConsumer, err := messaging.NewConsumer(cfg.Kafka, []string{
		"movie-events",
		"movie-views",
		sharedkafka.TopicActorUpdates,
	})
	if err != nil {
		log.Fatal("Failed to create Kafka consumer", zap.Error(err))
	}
	defer kafkaConsumer.Stop()

	// JWT manager не используется в search-service
	jwtManager := auth.NewJWTManager(cfg.JWT)
	tokenValidator := auth.NewTokenValidator(jwtManager, "/health", "/ready", "/metrics")
	tokenBlacklist := auth.NewInMemoryTokenBlacklist()
	authMiddleware := auth.NewAuthMiddleware(tokenValidator, tokenBlacklist, true)

	// Initialize metrics collector
	metricsCollector := metrics.NewMetricsCollector(cfg.Monitoring)

	// Initialize search repository
	searchRepo := repository.NewSearchRepository(esClient)
	if err := searchRepo.CreateIndices(context.Background()); err != nil {
		log.Warn("Failed to create search indices", zap.Error(err))
	} else {
		log.Info("Search indices are ready")
	}

	// Initialize cache adapter
	var cacheAdapter service.Cache
	if cacheClient != nil {
		cacheAdapter = service.NewCacheAdapter(cacheClient)
	}

	// Initialize search service
	searchService := service.NewSearchService(searchRepo, cacheAdapter)

	// Initialize Kafka event handlers
	searchEventHandler := searchkafka.NewSearchEventHandler(searchService)
	searchEventHandler.RegisterHandlers(kafkaConsumer)
	kafkaConsumer.Start()
	log.Info("Kafka event handlers registered")

	// Initialize HTTP transport
	httpServer := sharedhttp.NewServer(cfg.HTTP)
	searchHandler := searchhttp.NewSearchHandler(searchService, authMiddleware)
	searchHandler.RegisterRoutes(httpServer.Engine())

	// Start metrics server
	metricsCtx, metricsCancel := context.WithCancel(context.Background())
	defer metricsCancel()

	metricsConfig := metrics.DefaultMetricsConfig()
	metricsConfig.Port = 9090 // Стандартный порт для метрик
	go func() {
		if err := metricsCollector.StartMetricsServer(metricsCtx, metricsConfig); err != nil {
			log.Error("Metrics server error", zap.Error(err))
		}
	}()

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
		metricsCancel() // Cancel context to stop metrics server
		return

	case sig := <-sigChan:
		log.Info("Received shutdown signal", zap.String("signal", sig.String()))

		// Graceful shutdown
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()

		// Stop HTTP server
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Error("Error shutting down HTTP server", zap.Error(err))
		}

		// Cancel metrics server context
		metricsCancel()

		log.Info("Search service stopped gracefully")
	}
}
