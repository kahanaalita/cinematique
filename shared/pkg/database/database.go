package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"cinematique/shared/pkg/config"
	"cinematique/shared/pkg/logger"
)

// Config - конфигурация подключения к базе данных
type Config struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"db_name"`
	SSLMode  string `json:"ssl_mode"`
}

// Database - обертка над pgxpool с дополнительными методами
type Database struct {
	Pool *pgxpool.Pool
}

// NewConnection - создает новое подключение к PostgreSQL с pgxpool
func NewConnection(cfg config.DatabaseConfig) (*Database, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Проверка подключения
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.GetLogger().Info("Successfully connected to database",
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
		zap.String("dbname", cfg.DBName),
	)

	return &Database{Pool: pool}, nil
}

// Close - закрывает подключение к базе данных
func (d *Database) Close() {
	if d.Pool != nil {
		d.Pool.Close()
		logger.GetLogger().Info("Database connection pool closed")
	}
}

// HealthCheck - проверка здоровья базы данных
func (d *Database) HealthCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return d.Pool.Ping(ctx)
}

// GetStats - возвращает статистику пула соединений
func (d *Database) GetStats() *pgxpool.Stat {
	return d.Pool.Stat()
}

// AcquireConn - получает соединение из пула
func (d *Database) AcquireConn(ctx context.Context) (*pgxpool.Conn, error) {
	return d.Pool.Acquire(ctx)
}

// BeginTransaction - начинает транзакцию
func (d *Database) BeginTransaction(ctx context.Context) (pgx.Tx, error) {
	return d.Pool.Begin(ctx)
}

// QueryRow executes a query that returns a single row
func (d *Database) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	return d.Pool.QueryRow(ctx, sql, args...)
}

// Query executes a query that returns multiple rows
func (d *Database) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	return d.Pool.Query(ctx, sql, args...)
}

// Exec executes a command that doesn't return rows
func (d *Database) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	return d.Pool.Exec(ctx, sql, args...)
}
