package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// ServiceConfig - общая конфигурация для микросервисов
type ServiceConfig struct {
	// HTTP сервер
	HTTP HTTPConfig `json:"http"`

	// База данных
	Database DatabaseConfig `json:"database"`

	// Redis
	Redis RedisConfig `json:"redis"`

	// Kafka
	Kafka KafkaConfig `json:"kafka"`

	// JWT (для Auth Service)
	JWT JWTConfig `json:"jwt"`

	// Keycloak (опционально)
	Keycloak KeycloakConfig `json:"keycloak"`

	// Rate limiting
	RateLimit RateLimitConfig `json:"rate_limit"`

	// Monitoring
	Monitoring MonitoringConfig `json:"monitoring"`
}

// HTTPConfig - конфигурация HTTP сервера
type HTTPConfig struct {
	Port         int           `json:"port"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
	IdleTimeout  time.Duration `json:"idle_timeout"`
}

// DatabaseConfig - конфигурация базы данных
type DatabaseConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"db_name"`
	SSLMode  string `json:"ssl_mode"`
}

// RedisConfig - конфигурация Redis
type RedisConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	DB       int    `json:"db"`
}

// KafkaConfig - конфигурация Kafka
type KafkaConfig struct {
	Brokers []string `json:"brokers"`
	GroupID string   `json:"group_id"`
}

// JWTConfig - конфигурация JWT
type JWTConfig struct {
	Secret     string        `json:"secret"`
	Expiration time.Duration `json:"expiration"`
}

// KeycloakConfig - конфигурация Keycloak
type KeycloakConfig struct {
	Enabled  bool   `json:"enabled"`
	URL      string `json:"url"`
	Realm    string `json:"realm"`
	ClientID string `json:"client_id"`
	Secret   string `json:"secret"`
}

// RateLimitConfig - конфигурация rate limiting
type RateLimitConfig struct {
	Enabled             bool     `json:"enabled"`
	RequestsPerMinute   int      `json:"requests_per_minute"`
	WindowSeconds       int      `json:"window_seconds"`
	RestrictedEndpoints []string `json:"restricted_endpoints"`
}

// MonitoringConfig - конфигурация мониторинга
type MonitoringConfig struct {
	Enabled     bool   `json:"enabled"`
	MetricsPath string `json:"metrics_path"`
}

// LoadConfig - загружает конфигурацию из environment variables
func LoadConfig(serviceName string) (*ServiceConfig, error) {
	config := &ServiceConfig{
		HTTP: HTTPConfig{
			Port:         getEnvInt("HTTP_PORT", 8080),
			ReadTimeout:  getEnvDuration("HTTP_READ_TIMEOUT", 15*time.Second),
			WriteTimeout: getEnvDuration("HTTP_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:  getEnvDuration("HTTP_IDLE_TIMEOUT", 60*time.Second),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "cinematheque"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		Kafka: KafkaConfig{
			Brokers: getEnvSlice("KAFKA_BROKERS", []string{"localhost:9092"}),
			GroupID: getEnv("KAFKA_GROUP_ID", serviceName),
		},
		JWT: JWTConfig{
			Secret:     getJWTSecret(),
			Expiration: getEnvDuration("JWT_EXPIRATION", 24*time.Hour),
		},
		Keycloak: KeycloakConfig{
			Enabled:  getEnvBool("KEYCLOAK_ENABLED", false),
			URL:      getEnv("KEYCLOAK_URL", ""),
			Realm:    getEnv("KEYCLOAK_REALM", ""),
			ClientID: getEnv("KEYCLOAK_CLIENT_ID", ""),
			Secret:   getEnv("KEYCLOAK_SECRET", ""),
		},
		RateLimit: RateLimitConfig{
			Enabled:             getEnvBool("RATE_LIMIT_ENABLED", false),
			RequestsPerMinute:   getEnvInt("RATE_LIMIT_RPM", 100),
			WindowSeconds:       getEnvInt("RATE_LIMIT_WINDOW", 60),
			RestrictedEndpoints: getEnvSlice("RATE_LIMIT_ENDPOINTS", []string{}),
		},
		Monitoring: MonitoringConfig{
			Enabled:     getEnvBool("MONITORING_ENABLED", true),
			MetricsPath: getEnv("MONITORING_PATH", "/metrics"),
		},
	}

	if requiresJWTSecret(serviceName) && config.JWT.Secret == "" {
		return nil, fmt.Errorf("required environment variable JWT_SECRET is not set for %s", serviceName)
	}

	return config, nil
}

// Вспомогательные функции для работы с environment variables
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getEnvSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		items := strings.Split(value, ",")
		result := make([]string, 0, len(items))
		for _, item := range items {
			trimmed := strings.TrimSpace(item)
			if trimmed != "" {
				result = append(result, trimmed)
			}
		}
		if len(result) > 0 {
			return result
		}
	}
	return defaultValue
}

func getJWTSecret() string {
	if value := os.Getenv("JWT_SECRET"); value != "" {
		return value
	}
	return os.Getenv("JWT_SECRET_KEY")
}

func requiresJWTSecret(serviceName string) bool {
	switch serviceName {
	case "auth-service", "api-gateway", "user-service":
		return true
	default:
		return false
	}
}

// getEnvRequired возвращает значение обязательной переменной окружения или завершает программу
func getEnvRequired(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("❌ CRITICAL: Required environment variable %s is not set. Application cannot start.", key)
	}
	return value
}
