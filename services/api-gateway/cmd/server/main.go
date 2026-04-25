package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"cinematique/services/api-gateway/internal/gateway"
	gatewayhttp "cinematique/services/api-gateway/internal/gateway/transport/http"
	"cinematique/shared/pkg/auth"
	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/http"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"
	"cinematique/shared/pkg/metrics"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("api-gateway")
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log, err := logger.InitLogger(logger.LogConfig{
		Level:  "info",
		Format: "json",
	})
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	log.Info("Starting API Gateway",
		zap.String("version", "1.0.0"),
	)

	// Initialize Kafka producer for downstream communication
	kafkaProducer, err := messaging.NewProducer(cfg.Kafka)
	if err != nil {
		log.Fatal("Failed to create Kafka producer", zap.Error(err))
	}
	defer kafkaProducer.Close()

	// Initialize Kafka consumer for upstream events
	kafkaConsumer, err := messaging.NewConsumer(cfg.Kafka, []string{
		"user-events",
		"recommendation-events",
		"auth-events",
	})
	if err != nil {
		log.Fatal("Failed to create Kafka consumer", zap.Error(err))
	}
	defer kafkaConsumer.Stop()

	// Initialize JWT manager
	jwtManager := auth.NewJWTManager(cfg.JWT)
	tokenValidator := auth.NewTokenValidator(jwtManager, "/health", "/ready", "/metrics")
	tokenBlacklist := auth.NewInMemoryTokenBlacklist()
	authMiddleware := auth.NewAuthMiddleware(tokenValidator, tokenBlacklist, true)

	// Initialize metrics collector
	metricsCollector := metrics.NewMetricsCollector(cfg.Monitoring)

	// Initialize HTTP server
	httpServer := http.NewServer(cfg.HTTP)

	// Initialize gateway services
	gatewayServices := gateway.NewServices(cfg, kafkaProducer)

	// Initialize HTTP transport
	gatewayHandler := gatewayhttp.NewGatewayHandler(
		gatewayServices,
		jwtManager,
		authMiddleware,
		metricsCollector,
	)
	gatewayHandler.RegisterRoutes(httpServer.Engine())

	// Initialize Kafka transport
	// kafkaHandler := gatewayKafka.NewGatewayEventHandler(gatewayServices)
	// kafkaHandler.RegisterHandlers(kafkaConsumer)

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
		log.Info("Starting API Gateway server", zap.Int("port", cfg.HTTP.Port))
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

		log.Info("API Gateway stopped gracefully")
	}
}
