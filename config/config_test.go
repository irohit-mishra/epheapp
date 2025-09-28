package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	// Test loading with default values
	config := LoadWithOptions(LoadOptions{SkipValidation: true})
	
	assert.Equal(t, "8080", config.Server.Port)
	assert.Equal(t, "localhost", config.Server.Host)
	assert.Equal(t, "development", config.Server.Environment)
	assert.Equal(t, "mongodb://localhost:27017", config.Database.URI)
	assert.Equal(t, "hyperlocal_chat", config.Database.Database)
}

func TestLoadWithEnvironmentVariables(t *testing.T) {
	// Set environment variables
	os.Setenv("PORT", "9000")
	os.Setenv("HOST", "0.0.0.0")
	os.Setenv("ENVIRONMENT", "production")
	os.Setenv("MONGODB_URI", "mongodb://prod-server:27017")
	os.Setenv("DATABASE_NAME", "prod_chat")
	
	defer func() {
		// Clean up
		os.Unsetenv("PORT")
		os.Unsetenv("HOST")
		os.Unsetenv("ENVIRONMENT")
		os.Unsetenv("MONGODB_URI")
		os.Unsetenv("DATABASE_NAME")
	}()
	
	config := LoadWithOptions(LoadOptions{SkipValidation: true})
	
	assert.Equal(t, "9000", config.Server.Port)
	assert.Equal(t, "0.0.0.0", config.Server.Host)
	assert.Equal(t, "production", config.Server.Environment)
	assert.Equal(t, "mongodb://prod-server:27017", config.Database.URI)
	assert.Equal(t, "prod_chat", config.Database.Database)
}

func TestValidateServerConfig(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		expectError bool
	}{
		{
			name: "valid server config",
			config: &Config{
				Server: ServerConfig{
					Port:           "8080",
					Host:           "localhost",
					Environment:    "development",
					ReadTimeout:    15 * time.Second,
					WriteTimeout:   15 * time.Second,
					IdleTimeout:    60 * time.Second,
					MaxHeaderBytes: 1024 * 1024,
				},
			},
			expectError: false,
		},
		{
			name: "empty port",
			config: &Config{
				Server: ServerConfig{
					Port:           "",
					Host:           "localhost",
					Environment:    "development",
					ReadTimeout:    15 * time.Second,
					WriteTimeout:   15 * time.Second,
					IdleTimeout:    60 * time.Second,
					MaxHeaderBytes: 1024 * 1024,
				},
			},
			expectError: true,
		},
		{
			name: "invalid environment",
			config: &Config{
				Server: ServerConfig{
					Port:           "8080",
					Host:           "localhost",
					Environment:    "invalid",
					ReadTimeout:    15 * time.Second,
					WriteTimeout:   15 * time.Second,
					IdleTimeout:    60 * time.Second,
					MaxHeaderBytes: 1024 * 1024,
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.validateServerConfig()
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateDatabaseConfig(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		expectError bool
	}{
		{
			name: "valid database config",
			config: &Config{
				Database: DatabaseConfig{
					URI:             "mongodb://localhost:27017",
					Database:        "test_db",
					MaxPoolSize:     100,
					MinPoolSize:     5,
					MaxConnIdleTime: 30 * time.Minute,
					ConnectTimeout:  10 * time.Second,
				},
			},
			expectError: false,
		},
		{
			name: "empty URI",
			config: &Config{
				Database: DatabaseConfig{
					URI:             "",
					Database:        "test_db",
					MaxPoolSize:     100,
					MinPoolSize:     5,
					MaxConnIdleTime: 30 * time.Minute,
					ConnectTimeout:  10 * time.Second,
				},
			},
			expectError: true,
		},
		{
			name: "min pool size greater than max",
			config: &Config{
				Database: DatabaseConfig{
					URI:             "mongodb://localhost:27017",
					Database:        "test_db",
					MaxPoolSize:     5,
					MinPoolSize:     10,
					MaxConnIdleTime: 30 * time.Minute,
					ConnectTimeout:  10 * time.Second,
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.validateDatabaseConfig()
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateRateLimitConfig(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		expectError bool
	}{
		{
			name: "valid rate limit config",
			config: &Config{
				RateLimit: RateLimitConfig{
					APIRequestsPerMinute:       100,
					RoomCreationPerHour:        5,
					MessageSendingPerMinute:    60,
					LocationUpdatesPerMinute:   30,
					RoomJoinsPerHour:          20,
					WebSocketMessagesPerMinute: 60,
				},
			},
			expectError: false,
		},
		{
			name: "zero API rate limit",
			config: &Config{
				RateLimit: RateLimitConfig{
					APIRequestsPerMinute:       0,
					RoomCreationPerHour:        5,
					MessageSendingPerMinute:    60,
					LocationUpdatesPerMinute:   30,
					RoomJoinsPerHour:          20,
					WebSocketMessagesPerMinute: 60,
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.validateRateLimitConfig()
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConfigUtilityMethods(t *testing.T) {
	config := &Config{
		Server: ServerConfig{
			Port:        "8080",
			Host:        "localhost",
			Environment: "development",
		},
		Database: DatabaseConfig{
			URI:      "mongodb://localhost:27017",
			Database: "test_db",
		},
	}

	assert.Equal(t, "localhost:8080", config.GetServerAddress())
	assert.Equal(t, "mongodb://localhost:27017", config.GetDatabaseConnectionString())
	assert.True(t, config.IsDevelopment())
	assert.False(t, config.IsProduction())

	// Test config summary
	summary := config.GetConfigSummary()
	assert.Equal(t, "development", summary["environment"])
	assert.Equal(t, "localhost:8080", summary["server_address"])
	assert.Equal(t, "test_db", summary["database_name"])
}

func TestGetEnvHelpers(t *testing.T) {
	// Test getEnv
	os.Setenv("TEST_STRING", "test_value")
	assert.Equal(t, "test_value", getEnv("TEST_STRING", "default"))
	assert.Equal(t, "default", getEnv("NON_EXISTENT", "default"))
	os.Unsetenv("TEST_STRING")

	// Test getEnvAsInt
	os.Setenv("TEST_INT", "42")
	assert.Equal(t, 42, getEnvAsInt("TEST_INT", 0))
	assert.Equal(t, 0, getEnvAsInt("NON_EXISTENT", 0))
	os.Unsetenv("TEST_INT")

	// Test getEnvAsBool
	os.Setenv("TEST_BOOL", "true")
	assert.True(t, getEnvAsBool("TEST_BOOL", false))
	assert.False(t, getEnvAsBool("NON_EXISTENT", false))
	os.Unsetenv("TEST_BOOL")

	// Test getEnvAsDuration
	os.Setenv("TEST_DURATION", "5m")
	assert.Equal(t, 5*time.Minute, getEnvAsDuration("TEST_DURATION", time.Second))
	assert.Equal(t, time.Second, getEnvAsDuration("NON_EXISTENT", time.Second))
	os.Unsetenv("TEST_DURATION")

	// Test getEnvAsStringSlice
	os.Setenv("TEST_SLICE", "a,b,c")
	expected := []string{"a", "b", "c"}
	assert.Equal(t, expected, getEnvAsStringSlice("TEST_SLICE", []string{}))
	os.Unsetenv("TEST_SLICE")
}

func TestFullValidation(t *testing.T) {
	// Create a complete valid configuration
	config := &Config{
		Server: ServerConfig{
			Port:           "8080",
			Host:           "localhost",
			Environment:    "development",
			ReadTimeout:    15 * time.Second,
			WriteTimeout:   15 * time.Second,
			IdleTimeout:    60 * time.Second,
			MaxHeaderBytes: 1024 * 1024,
		},
		Database: DatabaseConfig{
			URI:             "mongodb://localhost:27017",
			Database:        "test_db",
			MaxPoolSize:     100,
			MinPoolSize:     5,
			MaxConnIdleTime: 30 * time.Minute,
			ConnectTimeout:  10 * time.Second,
		},
		Services: ServicesConfig{
			ExpirationCheckInterval: 1 * time.Minute,
			ExpirationCleanupDelay:  5 * time.Minute,
			TTLVerificationInterval: 30 * time.Minute,
			ShutdownTimeout:         30 * time.Second,
		},
		Security: SecurityConfig{
			EnableHTTPS:       false,
			CertFile:          "",
			KeyFile:           "",
			AllowedOrigins:    []string{"*"},
			MaxRequestSize:    1024 * 1024,
			EnableIPWhitelist: false,
			AllowedIPs:        []string{},
		},
		Logging: LoggingConfig{
			Level:      "info",
			Format:     "text",
			OutputFile: "",
		},
		RateLimit: RateLimitConfig{
			APIRequestsPerMinute:       100,
			RoomCreationPerHour:        5,
			MessageSendingPerMinute:    60,
			LocationUpdatesPerMinute:   30,
			RoomJoinsPerHour:          20,
			WebSocketMessagesPerMinute: 60,
		},
	}

	err := config.Validate()
	require.NoError(t, err)
}