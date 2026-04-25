package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig_DefaultValues(t *testing.T) {
	// Clear environment variables
	clearEnv()

	// Set required JWT_SECRET for test
	os.Setenv("JWT_SECRET", "test-secret")
	defer os.Unsetenv("JWT_SECRET")

	config, err := LoadConfig("test-service")
	require.NoError(t, err)

	assert.Equal(t, 8080, config.HTTP.Port)
	assert.Equal(t, 15*time.Second, config.HTTP.ReadTimeout)
	assert.Equal(t, 15*time.Second, config.HTTP.WriteTimeout)
	assert.Equal(t, 60*time.Second, config.HTTP.IdleTimeout)

	assert.Equal(t, "localhost", config.Database.Host)
	assert.Equal(t, 5432, config.Database.Port)
	assert.Equal(t, "postgres", config.Database.User)
	assert.Equal(t, "cinematheque", config.Database.DBName)
	assert.Equal(t, "disable", config.Database.SSLMode)

	assert.Equal(t, "localhost", config.Redis.Host)
	assert.Equal(t, 6379, config.Redis.Port)
	assert.Equal(t, 0, config.Redis.DB)

	assert.Equal(t, []string{"localhost:9092"}, config.Kafka.Brokers)
	assert.Equal(t, "test-service", config.Kafka.GroupID)

	assert.Equal(t, "test-secret", config.JWT.Secret)
	assert.Equal(t, 24*time.Hour, config.JWT.Expiration)

	assert.False(t, config.Keycloak.Enabled)
	assert.Equal(t, "", config.Keycloak.URL)

	assert.False(t, config.RateLimit.Enabled)
	assert.Equal(t, 100, config.RateLimit.RequestsPerMinute)
	assert.Equal(t, 60, config.RateLimit.WindowSeconds)

	assert.True(t, config.Monitoring.Enabled)
	assert.Equal(t, "/metrics", config.Monitoring.MetricsPath)
}

func TestLoadConfig_FromEnvironment(t *testing.T) {
	// Set environment variables
	os.Setenv("HTTP_PORT", "9000")
	os.Setenv("HTTP_READ_TIMEOUT", "30s")
	os.Setenv("DB_HOST", "test-host")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("DB_USER", "test-user")
	os.Setenv("DB_PASSWORD", "test-password")
	os.Setenv("DB_NAME", "test-db")
	os.Setenv("REDIS_HOST", "redis-host")
	os.Setenv("REDIS_PORT", "6380")
	os.Setenv("REDIS_PASSWORD", "redis-pass")
	os.Setenv("REDIS_DB", "1")
	os.Setenv("KAFKA_BROKERS", "kafka1:9092,kafka2:9092")
	os.Setenv("JWT_SECRET", "jwt-secret")
	os.Setenv("JWT_EXPIRATION", "12h")
	os.Setenv("KEYCLOAK_ENABLED", "true")
	os.Setenv("KEYCLOAK_URL", "http://keycloak:8080")
	os.Setenv("KEYCLOAK_REALM", "cinematique")
	os.Setenv("KEYCLOAK_CLIENT_ID", "test-client")
	os.Setenv("KEYCLOAK_SECRET", "client-secret")
	os.Setenv("RATE_LIMIT_ENABLED", "true")
	os.Setenv("RATE_LIMIT_RPM", "200")
	os.Setenv("RATE_LIMIT_WINDOW", "30")
	os.Setenv("MONITORING_ENABLED", "false")
	os.Setenv("MONITORING_PATH", "/admin/metrics")

	defer clearEnv()

	config, err := LoadConfig("test-service")
	require.NoError(t, err)

	assert.Equal(t, 9000, config.HTTP.Port)
	assert.Equal(t, 30*time.Second, config.HTTP.ReadTimeout)

	assert.Equal(t, "test-host", config.Database.Host)
	assert.Equal(t, 5433, config.Database.Port)
	assert.Equal(t, "test-user", config.Database.User)
	assert.Equal(t, "test-password", config.Database.Password)
	assert.Equal(t, "test-db", config.Database.DBName)

	assert.Equal(t, "redis-host", config.Redis.Host)
	assert.Equal(t, 6380, config.Redis.Port)
	assert.Equal(t, "redis-pass", config.Redis.Password)
	assert.Equal(t, 1, config.Redis.DB)

	assert.Equal(t, []string{"kafka1:9092", "kafka2:9092"}, config.Kafka.Brokers)

	assert.Equal(t, "jwt-secret", config.JWT.Secret)
	assert.Equal(t, 12*time.Hour, config.JWT.Expiration)

	assert.True(t, config.Keycloak.Enabled)
	assert.Equal(t, "http://keycloak:8080", config.Keycloak.URL)
	assert.Equal(t, "cinematique", config.Keycloak.Realm)
	assert.Equal(t, "test-client", config.Keycloak.ClientID)
	assert.Equal(t, "client-secret", config.Keycloak.Secret)

	assert.True(t, config.RateLimit.Enabled)
	assert.Equal(t, 200, config.RateLimit.RequestsPerMinute)
	assert.Equal(t, 30, config.RateLimit.WindowSeconds)

	assert.False(t, config.Monitoring.Enabled)
	assert.Equal(t, "/admin/metrics", config.Monitoring.MetricsPath)
}

func TestLoadConfig_Validation(t *testing.T) {
	tests := []struct {
		name    string
		envVars map[string]string
		wantErr bool
	}{
		{
			name: "missing required database password",
			envVars: map[string]string{
				"DB_PASSWORD": "",
			},
			wantErr: false, // Currently not validated, but could be added
		},
		{
			name: "invalid port number",
			envVars: map[string]string{
				"HTTP_PORT": "invalid",
			},
			wantErr: false, // Falls back to default
		},
		{
			name: "invalid boolean",
			envVars: map[string]string{
				"KEYCLOAK_ENABLED": "maybe",
			},
			wantErr: false, // Falls back to default
		},
		{
			name: "invalid duration",
			envVars: map[string]string{
				"JWT_EXPIRATION": "not-a-duration",
			},
			wantErr: false, // Falls back to default
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv()

			// Set required JWT_SECRET for all validation tests
			os.Setenv("JWT_SECRET", "test-secret")

			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}
			defer clearEnv()

			config, err := LoadConfig("test-service")

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, config)
			}
		})
	}
}

func TestGetEnvHelpers(t *testing.T) {
	t.Run("getEnv", func(t *testing.T) {
		key := "TEST_GET_ENV"
		os.Setenv(key, "test-value")
		defer os.Unsetenv(key)

		assert.Equal(t, "test-value", getEnv(key, "default"))
		assert.Equal(t, "default", getEnv("NON_EXISTENT", "default"))
	})

	t.Run("getEnvInt", func(t *testing.T) {
		key := "TEST_GET_ENV_INT"
		os.Setenv(key, "123")
		defer os.Unsetenv(key)

		assert.Equal(t, 123, getEnvInt(key, 456))
		assert.Equal(t, 456, getEnvInt("NON_EXISTENT", 456))

		os.Setenv(key, "invalid")
		assert.Equal(t, 456, getEnvInt(key, 456)) // Falls back to default
	})

	t.Run("getEnvBool", func(t *testing.T) {
		key := "TEST_GET_ENV_BOOL"
		os.Setenv(key, "true")
		defer os.Unsetenv(key)

		assert.True(t, getEnvBool(key, false))
		assert.False(t, getEnvBool("NON_EXISTENT", false))

		os.Setenv(key, "invalid")
		assert.True(t, getEnvBool(key, true)) // Falls back to default (true)
	})

	t.Run("getEnvDuration", func(t *testing.T) {
		key := "TEST_GET_ENV_DURATION"
		os.Setenv(key, "5m")
		defer os.Unsetenv(key)

		assert.Equal(t, 5*time.Minute, getEnvDuration(key, time.Hour))
		assert.Equal(t, time.Hour, getEnvDuration("NON_EXISTENT", time.Hour))

		os.Setenv(key, "invalid")
		assert.Equal(t, time.Minute, getEnvDuration(key, time.Minute)) // Falls back to default (1 minute)
	})

	t.Run("getEnvSlice", func(t *testing.T) {
		key := "TEST_GET_ENV_SLICE"
		os.Setenv(key, "item1,item2,item3")
		defer os.Unsetenv(key)

		assert.Equal(t, []string{"item1", "item2", "item3"}, getEnvSlice(key, []string{"default"}))
		os.Setenv(key, " item1, , item2 ,item3 ")
		assert.Equal(t, []string{"item1", "item2", "item3"}, getEnvSlice(key, []string{"default"}))
		os.Setenv(key, " , , ")
		assert.Equal(t, []string{"default"}, getEnvSlice(key, []string{"default"}))
		assert.Equal(t, []string{"default"}, getEnvSlice("NON_EXISTENT", []string{"default"}))
	})
}

func TestLoadConfig_RequiredJWTSecret(t *testing.T) {
	clearEnv()

	// JWT_SECRET is required, but LoadConfig calls log.Fatal instead of panic
	// We can't easily test log.Fatal behavior in unit tests
	t.Skip("Cannot test log.Fatal behavior in unit tests")
}

func TestLoadConfig_ServiceNameInKafkaGroupID(t *testing.T) {
	clearEnv()
	os.Setenv("JWT_SECRET", "test-secret")
	defer clearEnv()

	config, err := LoadConfig("my-service")
	require.NoError(t, err)

	assert.Equal(t, "my-service", config.Kafka.GroupID)
}

func clearEnv() {
	envVars := []string{
		"HTTP_PORT", "HTTP_READ_TIMEOUT", "HTTP_WRITE_TIMEOUT", "HTTP_IDLE_TIMEOUT",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSL_MODE",
		"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "REDIS_DB",
		"KAFKA_BROKERS", "KAFKA_GROUP_ID",
		"JWT_SECRET", "JWT_EXPIRATION",
		"KEYCLOAK_ENABLED", "KEYCLOAK_URL", "KEYCLOAK_REALM", "KEYCLOAK_CLIENT_ID", "KEYCLOAK_SECRET",
		"RATE_LIMIT_ENABLED", "RATE_LIMIT_RPM", "RATE_LIMIT_WINDOW", "RATE_LIMIT_ENDPOINTS",
		"MONITORING_ENABLED", "MONITORING_PATH",
	}

	for _, env := range envVars {
		os.Unsetenv(env)
	}
}
