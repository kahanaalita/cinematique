package database

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"

	"cinematique/shared/pkg/config"
)

// NewSQLConnection создает database/sql подключение с pgx драйвером
// Используется для обратной совместимости с кодом использующим database/sql
func NewSQLConnection(cfg config.DatabaseConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	// Используем pgx драйвер через database/sql интерфейс
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Настройки пула подключений (аналогично internal/postgres)
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * 60) // 5 минут в секундах
	db.SetConnMaxIdleTime(2 * 60) // 2 минуты в секундах

	// Проверка подключения
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return db, nil
}

// ConfigFromEnv создает DatabaseConfig из переменных окружения
// Для совместимости с internal/postgres.GetConfig()
func ConfigFromEnv() config.DatabaseConfig {
	return config.DatabaseConfig{
		Host:     getEnvOrDefault("DB_HOST", "localhost"),
		Port:     getEnvIntOrDefault("DB_PORT", 5432),
		User:     getEnvOrDefault("DB_USER", "postgres"),
		Password: getEnvOrDefault("DB_PASSWORD", ""),
		DBName:   getEnvOrDefault("DB_NAME", "cinematheque"),
		SSLMode:  getEnvOrDefault("DB_SSLMODE", "disable"),
	}
}
