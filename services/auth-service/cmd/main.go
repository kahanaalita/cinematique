package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"cinematique/services/auth-service/internal/auth"
	"cinematique/services/auth-service/internal/handler"
	"cinematique/services/auth-service/internal/repository"
	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/database"
	"cinematique/shared/pkg/logger"
	"cinematique/shared/pkg/messaging"
)

func main() {
	// Загрузка конфигурации
	cfg, err := config.LoadConfig("auth-service")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Подключение к базе данных

	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Инициализация репозитория
	userRepo := repository.NewUserRepository(db)

	// Инициализация логгера
	_, err = logger.InitLogger(logger.LogConfig{
		Level:      "info",
		Format:     "json",
		Service:    "auth-service",
		Production: false,
	})
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}

	// Инициализация JWT сервиса
	jwtService := auth.NewJWTService(cfg.JWT.Secret, cfg.JWT.Expiration)

	// Инициализация сервиса аутентификации
	authService := auth.NewAuthService(userRepo, jwtService)
	if producer, err := messaging.NewProducer(cfg.Kafka); err != nil {
		log.Printf("Kafka producer init failed: %v", err)
	} else {
		defer producer.Close()
		authService.WithEventPublisher(auth.NewKafkaEventPublisher(producer, getUserRegistrationTopic()))
	}
	log.Println("Using local authentication only")

	// Инициализация обработчиков
	authHandler := handler.NewAuthHandler(authService)

	// Настройка роутера
	router := setupRouter(authHandler, cfg)

	// Создание HTTP сервера
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.HTTP.Port),
		Handler:      router,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		IdleTimeout:  cfg.HTTP.IdleTimeout,
	}

	// Канал для graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	// Запуск сервера в отдельной горутине
	go func() {
		log.Printf("Starting auth service on port %d", cfg.HTTP.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Ожидание сигнала завершения
	<-done
	log.Println("Shutting down server...")

	// Graceful shutdown с таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func setupRouter(authHandler *handler.AuthHandler, cfg *config.ServiceConfig) *gin.Engine {
	// Установка режима Gin
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	router := gin.New()

	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// CORS middleware (для разработки)
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Auth endpoints
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", authHandler.Logout)
			auth.POST("/validate", authHandler.ValidateToken)
			auth.POST("/validate-universal", authHandler.ValidateTokenUniversal)
			auth.POST("/validate-keycloak", authHandler.ValidateKeycloakToken)
			auth.POST("/refresh", authHandler.RefreshToken)
		}

		// Health check
		api.GET("/health", authHandler.HealthCheck)
		api.GET("/ready", authHandler.ReadyCheck)
	}

	if cfg != nil && cfg.Monitoring.Enabled {
		router.GET(cfg.Monitoring.MetricsPath, gin.WrapH(promhttp.Handler()))
	}

	return router
}

func getUserRegistrationTopic() string {
	if topic := os.Getenv("KAFKA_USER_REGISTRATION_TOPIC"); topic != "" {
		return topic
	}
	return "user-registration"
}
