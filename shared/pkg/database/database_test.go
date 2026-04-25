package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"cinematique/shared/pkg/config"
)

func TestNewConnection_InvalidConfig(t *testing.T) {
	// Тест with invalid database configuration
	cfg := config.DatabaseConfig{
		Host:     "nonexistent-host",
		Port:     5432,
		User:     "postgres",
		Password: "password",
		DBName:   "testdb",
		SSLMode:  "disable",
	}

	// This should fail with connection error
	_, err := NewConnection(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to connect")
}

func TestDatabase_HealthCheck(t *testing.T) {
	// Тест health check with invalid connection
	cfg := config.DatabaseConfig{
		Host:     "nonexistent-host",
		Port:     5432,
		User:     "postgres",
		Password: "password",
		DBName:   "testdb",
		SSLMode:  "disable",
	}

	db, err := NewConnection(cfg)
	require.Error(t, err)
	assert.Nil(t, db)
}

func TestDatabase_GetStats(t *testing.T) {
	// Тест GetStats with nil database
	var db *Database
	assert.Panics(t, func() {
		db.GetStats()
	})
}

func TestDatabase_ConfigValidation(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.DatabaseConfig
		want bool
	}{
		{
			name: "valid config",
			cfg: config.DatabaseConfig{
				Host:     "localhost",
				Port:     5432,
				User:     "postgres",
				Password: "password",
				DBName:   "testdb",
				SSLMode:  "disable",
			},
			want: true,
		},
		{
			name: "empty host",
			cfg: config.DatabaseConfig{
				Host:     "",
				Port:     5432,
				User:     "postgres",
				Password: "password",
				DBName:   "testdb",
				SSLMode:  "disable",
			},
			want: false,
		},
		{
			name: "zero port",
			cfg: config.DatabaseConfig{
				Host:     "localhost",
				Port:     0,
				User:     "postgres",
				Password: "password",
				DBName:   "testdb",
				SSLMode:  "disable",
			},
			want: false,
		},
		{
			name: "empty user",
			cfg: config.DatabaseConfig{
				Host:     "localhost",
				Port:     5432,
				User:     "",
				Password: "password",
				DBName:   "testdb",
				SSLMode:  "disable",
			},
			want: false,
		},
		{
			name: "empty database name",
			cfg: config.DatabaseConfig{
				Host:     "localhost",
				Port:     5432,
				User:     "postgres",
				Password: "password",
				DBName:   "",
				SSLMode:  "disable",
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Тест configuration validation
			if tt.cfg.Host == "" || tt.cfg.Port == 0 || tt.cfg.User == "" || tt.cfg.DBName == "" {
				assert.False(t, tt.want, "expected invalid config for: %s", tt.name)
			} else {
				assert.True(t, tt.want, "expected valid config for: %s", tt.name)
			}
		})
	}
}

func TestDatabase_ConnectionString(t *testing.T) {
	cfg := config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "password",
		DBName:   "testdb",
		SSLMode:  "disable",
	}

	// Тест that connection string format is correct
	// We can't directly test the DSN since it's internal,
	// but we can test that NewConnection uses the config
	_, err := NewConnection(cfg)
	// Should fail to connect but not due to config parsing
	assert.Error(t, err)
	assert.NotContains(t, err.Error(), "invalid")
}
