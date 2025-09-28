package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig_DefaultValues(t *testing.T) {
	// Clear environment variables to test defaults
	os.Clearenv()

	config := LoadConfig()

	assert.Equal(t, "localhost:27017", config.MongoURI)
	assert.Equal(t, "hyperlocal_chat", config.DatabaseName)
	assert.Equal(t, ":8080", config.ServerAddress)
	assert.Equal(t, "production", config.Environment)
	assert.Equal(t, 30*time.Second, config.ReadTimeout)
	assert.Equal(t, 30*time.Second, config.WriteTimeout)
	assert.Equal(t, 60*time.Second, config.IdleTimeout)
	assert.Equal(t, 100, config.MaxConnections)
}

func TestLoadConfig_EnvironmentVariables(t *testing.T) {
	// Set environment variables
	os.Setenv("MONGO_URI", "mongodb://test:27017")
	os.Setenv("DATABASE_NAME", "test_db")
	os.Setenv("SERVER_ADDRESS", ":9090")
	os.Setenv("ENVIRONMENT", "development")
	os.Setenv("READ_TIMEOUT", "45")
	os.Setenv("WRITE_TIMEOUT", "45")
	os.Setenv("IDLE_TIMEOUT", "90")
	os.Setenv("MAX_CONNECTIONS", "200")

	defer func() {
		// Clean up environment variables
		os.Unsetenv("MONGO_URI")
		os.Unsetenv("DATABASE_NAME")
		os.Unsetenv("SERVER_ADDRESS")
		os.Unsetenv("ENVIRONMENT")
		os.Unsetenv("READ_TIMEOUT")
		os.Unsetenv("WRITE_TIMEOUT")
		os.Unsetenv("IDLE_TIMEOUT")
		os.Unsetenv("MAX_CONNECTIONS")
	}()

	config := LoadConfig()

	assert.Equal(t, "mongodb://test:27017", config.MongoURI)
	assert.Equal(t, "test_db", config.DatabaseName)
	assert.Equal(t, ":9090", config.ServerAddress)
	assert.Equal(t, "development", config.Environment)
	assert.Equal(t, 45*time.Second, config.ReadTimeout)
	assert.Equal(t, 45*time.Second, config.WriteTimeout)
	assert.Equal(t, 90*time.Second, config.IdleTimeout)
	assert.Equal(t, 200, config.MaxConnections)
}

func TestLoadConfig_InvalidTimeoutValues(t *testing.T) {
	// Set invalid timeout values
	os.Setenv("READ_TIMEOUT", "invalid")
	os.Setenv("WRITE_TIMEOUT", "-10")
	os.Setenv("IDLE_TIMEOUT", "0")

	defer func() {
		os.Unsetenv("READ_TIMEOUT")
		os.Unsetenv("WRITE_TIMEOUT")
		os.Unsetenv("IDLE_TIMEOUT")
	}()

	config := LoadConfig()

	// Should fall back to defaults for invalid values
	assert.Equal(t, 30*time.Second, config.ReadTimeout)
	assert.Equal(t, 30*time.Second, config.WriteTimeout)
	assert.Equal(t, 60*time.Second, config.IdleTimeout)
}

func TestLoadConfig_InvalidMaxConnections(t *testing.T) {
	// Set invalid max connections value
	os.Setenv("MAX_CONNECTIONS", "invalid")

	defer func() {
		os.Unsetenv("MAX_CONNECTIONS")
	}()

	config := LoadConfig()

	// Should fall back to default for invalid value
	assert.Equal(t, 100, config.MaxConnections)
}

func TestConfig_IsDevelopment(t *testing.T) {
	tests := []struct {
		environment string
		expected    bool
	}{
		{"development", true},
		{"dev", true},
		{"Development", true},
		{"DEV", true},
		{"production", false},
		{"prod", false},
		{"staging", false},
		{"test", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.environment, func(t *testing.T) {
			config := &Config{Environment: tt.environment}
			assert.Equal(t, tt.expected, config.IsDevelopment())
		})
	}
}

func TestConfig_IsProduction(t *testing.T) {
	tests := []struct {
		environment string
		expected    bool
	}{
		{"production", true},
		{"prod", true},
		{"Production", true},
		{"PROD", true},
		{"development", false},
		{"dev", false},
		{"staging", false},
		{"test", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.environment, func(t *testing.T) {
			config := &Config{Environment: tt.environment}
			assert.Equal(t, tt.expected, config.IsProduction())
		})
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name        string
		config      Config
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			config: Config{
				MongoURI:       "mongodb://localhost:27017",
				DatabaseName:   "test_db",
				ServerAddress:  ":8080",
				Environment:    "development",
				ReadTimeout:    30 * time.Second,
				WriteTimeout:   30 * time.Second,
				IdleTimeout:    60 * time.Second,
				MaxConnections: 100,
			},
			expectError: false,
		},
		{
			name: "empty mongo URI",
			config: Config{
				MongoURI:     "",
				DatabaseName: "test_db",
			},
			expectError: true,
			errorMsg:    "MongoURI cannot be empty",
		},
		{
			name: "empty database name",
			config: Config{
				MongoURI:     "mongodb://localhost:27017",
				DatabaseName: "",
			},
			expectError: true,
			errorMsg:    "DatabaseName cannot be empty",
		},
		{
			name: "invalid server address",
			config: Config{
				MongoURI:      "mongodb://localhost:27017",
				DatabaseName:  "test_db",
				ServerAddress: "invalid",
			},
			expectError: true,
			errorMsg:    "ServerAddress must start with :",
		},
		{
			name: "zero read timeout",
			config: Config{
				MongoURI:      "mongodb://localhost:27017",
				DatabaseName:  "test_db",
				ServerAddress: ":8080",
				ReadTimeout:   0,
			},
			expectError: true,
			errorMsg:    "ReadTimeout must be positive",
		},
		{
			name: "zero max connections",
			config: Config{
				MongoURI:       "mongodb://localhost:27017",
				DatabaseName:   "test_db",
				ServerAddress:  ":8080",
				ReadTimeout:    30 * time.Second,
				WriteTimeout:   30 * time.Second,
				IdleTimeout:    60 * time.Second,
				MaxConnections: 0,
			},
			expectError: true,
			errorMsg:    "MaxConnections must be positive",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGetEnvAsInt(t *testing.T) {
	tests := []struct {
		name         string
		envValue     string
		defaultValue int
		expected     int
	}{
		{"valid integer", "42", 10, 42},
		{"empty value", "", 10, 10},
		{"invalid integer", "invalid", 10, 10},
		{"negative integer", "-5", 10, -5},
		{"zero", "0", 10, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("TEST_ENV", tt.envValue)
			defer os.Unsetenv("TEST_ENV")

			result := getEnvAsInt("TEST_ENV", tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetEnvAsDuration(t *testing.T) {
	tests := []struct {
		name         string
		envValue     string
		defaultValue time.Duration
		expected     time.Duration
	}{
		{"valid duration", "30", 10 * time.Second, 30 * time.Second},
		{"empty value", "", 10 * time.Second, 10 * time.Second},
		{"invalid duration", "invalid", 10 * time.Second, 10 * time.Second},
		{"zero duration", "0", 10 * time.Second, 0 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("TEST_ENV", tt.envValue)
			defer os.Unsetenv("TEST_ENV")

			result := getEnvAsDuration("TEST_ENV", tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConfig_String(t *testing.T) {
	config := &Config{
		MongoURI:       "mongodb://localhost:27017",
		DatabaseName:   "test_db",
		ServerAddress:  ":8080",
		Environment:    "development",
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   30 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxConnections: 100,
	}

	str := config.String()
	assert.Contains(t, str, "MongoURI: mongodb://localhost:27017")
	assert.Contains(t, str, "DatabaseName: test_db")
	assert.Contains(t, str, "ServerAddress: :8080")
	assert.Contains(t, str, "Environment: development")
}

// Benchmark tests
func BenchmarkLoadConfig(b *testing.B) {
	for i := 0; i < b.N; i++ {
		LoadConfig()
	}
}

func BenchmarkConfigValidate(b *testing.B) {
	config := LoadConfig()
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		config.Validate()
	}
}