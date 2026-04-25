package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"cinematique/services/user-service/internal/user/repository"
	"cinematique/services/user-service/internal/user/service"
	usertransport "cinematique/services/user-service/internal/user/transport/http"
	"cinematique/services/user-service/internal/user/transport/kafka"
	"cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/cache"
	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/database"
	httpshared "cinematique/shared/pkg/http"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"
	"cinematique/shared/pkg/metrics"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("user-service")
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logConfig := logger.LogConfig{
		Level:      "info",
		Format:     "json",
		Service:    "user-service",
		Production: false,
	}
	log, err := logger.InitLogger(logConfig)
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	log.Info("Starting User Service",
		zap.String("version", "1.0.0"),
		zap.String("service", "user-service"),
	)

	// Initialize database
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Initialize cache
	cacheClient, err := cache.NewCache(cfg.Redis)
	if err != nil {
		log.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer cacheClient.Close()

	// Initialize Kafka producer
	kafkaProducer, err := messaging.NewProducer(cfg.Kafka)
	if err != nil {
		log.Fatal("Failed to create Kafka producer", zap.Error(err))
	}
	defer kafkaProducer.Close()

	// Initialize Kafka consumer
	kafkaConsumer, err := messaging.NewConsumer(cfg.Kafka, []string{
		"user-events",
		"auth-events",
		"user-registration",
		"notification-events",
	})
	if err != nil {
		log.Fatal("Failed to create Kafka consumer", zap.Error(err))
	}
	defer kafkaConsumer.Stop()

	// Initialize JWT manager
	jwtManager := auth.NewJWTManager(cfg.JWT)
	tokenValidator := auth.NewTokenValidator(jwtManager, "/health", "/ready", "/metrics")

	// Initialize token blacklist
	tokenBlacklist := auth.NewInMemoryTokenBlacklist()

	// Initialize metrics collector
	metricsCollector := metrics.NewMetricsCollector(cfg.Monitoring)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db, cacheClient)

	// Initialize services
	userService := service.NewUserService(userRepo, kafkaProducer, cacheClient, jwtManager, tokenBlacklist)

	// Initialize HTTP transport
	httpServer := httpshared.NewServer(cfg.HTTP)
	userHandler := usertransport.NewUserHandler(userService, jwtManager, tokenValidator, tokenBlacklist)
	userHandler.RegisterRoutes(httpServer.Engine())

	// Initialize Kafka transport
	kafkaHandler := kafka.NewUserEventHandler(userService)
	kafkaHandler.RegisterHandlers(kafkaConsumer)

	// Start metrics server
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	metricsConfig := metrics.DefaultMetricsConfig()
	metricsConfig.Port = 9090 // Default metrics port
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
		cancel() // Cancel context to stop metrics server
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

		log.Info("User service stopped gracefully")
	}
}
