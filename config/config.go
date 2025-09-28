package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	Services   ServicesConfig
	Security   SecurityConfig
	Logging    LoggingConfig
	RateLimit  RateLimitConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port           string
	Host           string
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	IdleTimeout    time.Duration
	MaxHeaderBytes int
	Environment    string // development, staging, production
}

// DatabaseConfig holds database-related configuration
type DatabaseConfig struct {
	URI             string
	Database        string
	MaxPoolSize     int
	MinPoolSize     int
	MaxConnIdleTime time.Duration
	ConnectTimeout  time.Duration
}

// ServicesConfig holds background services configuration
type ServicesConfig struct {
	ExpirationCheckInterval time.Duration
	ExpirationCleanupDelay  time.Duration
	TTLVerificationInterval time.Duration
	ShutdownTimeout         time.Duration
}

// SecurityConfig holds security-related configuration
type SecurityConfig struct {
	EnableHTTPS       bool
	CertFile          string
	KeyFile           string
	AllowedOrigins    []string
	MaxRequestSize    int64
	EnableIPWhitelist bool
	AllowedIPs        []string
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level      string // debug, info, warn, error
	Format     string // json, text
	OutputFile string
}

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	APIRequestsPerMinute        int
	RoomCreationPerHour         int
	MessageSendingPerMinute     int
	LocationUpdatesPerMinute    int
	RoomJoinsPerHour           int
	WebSocketMessagesPerMinute  int
}

// Load loads configuration from environment variables
func Load() *Config {
	return LoadWithOptions(LoadOptions{})
}

// LoadOptions provides options for configuration loading
type LoadOptions struct {
	EnvFile     string // Custom .env file path
	SkipValidation bool   // Skip validation for testing
}

// LoadWithOptions loads configuration with custom options
func LoadWithOptions(opts LoadOptions) *Config {
	// Load .env file if specified or default
	envFile := opts.EnvFile
	if envFile == "" {
		envFile = ".env"
	}
	
	if err := godotenv.Load(envFile); err != nil {
		log.Printf("No %s file found, using environment variables", envFile)
	}

	config := &Config{
		Server: ServerConfig{
			Port:           getEnv("PORT", "8080"),
			Host:           getEnv("HOST", "localhost"),
			ReadTimeout:    getEnvAsDuration("SERVER_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:   getEnvAsDuration("SERVER_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:    getEnvAsDuration("SERVER_IDLE_TIMEOUT", 60*time.Second),
			MaxHeaderBytes: getEnvAsInt("SERVER_MAX_HEADER_BYTES", 1<<20), // 1MB
			Environment:    getEnv("ENVIRONMENT", "development"),
		},
		Database: DatabaseConfig{
			URI:             getEnv("MONGODB_URI", "mongodb://localhost:27017"),
			Database:        getEnv("DATABASE_NAME", "hyperlocal_chat"),
			MaxPoolSize:     getEnvAsInt("DB_MAX_POOL_SIZE", 100),
			MinPoolSize:     getEnvAsInt("DB_MIN_POOL_SIZE", 5),
			MaxConnIdleTime: getEnvAsDuration("DB_MAX_CONN_IDLE_TIME", 30*time.Minute),
			ConnectTimeout:  getEnvAsDuration("DB_CONNECT_TIMEOUT", 10*time.Second),
		},
		Services: ServicesConfig{
			ExpirationCheckInterval: getEnvAsDuration("EXPIRATION_CHECK_INTERVAL", 1*time.Minute),
			ExpirationCleanupDelay:  getEnvAsDuration("EXPIRATION_CLEANUP_DELAY", 5*time.Minute),
			TTLVerificationInterval: getEnvAsDuration("TTL_VERIFICATION_INTERVAL", 30*time.Minute),
			ShutdownTimeout:         getEnvAsDuration("SHUTDOWN_TIMEOUT", 30*time.Second),
		},
		Security: SecurityConfig{
			EnableHTTPS:       getEnvAsBool("ENABLE_HTTPS", false),
			CertFile:          getEnv("TLS_CERT_FILE", ""),
			KeyFile:           getEnv("TLS_KEY_FILE", ""),
			AllowedOrigins:    getEnvAsStringSlice("ALLOWED_ORIGINS", []string{"*"}),
			MaxRequestSize:    getEnvAsInt64("MAX_REQUEST_SIZE", 1024*1024), // 1MB
			EnableIPWhitelist: getEnvAsBool("ENABLE_IP_WHITELIST", false),
			AllowedIPs:        getEnvAsStringSlice("ALLOWED_IPS", []string{}),
		},
		Logging: LoggingConfig{
			Level:      getEnv("LOG_LEVEL", "info"),
			Format:     getEnv("LOG_FORMAT", "text"),
			OutputFile: getEnv("LOG_OUTPUT_FILE", ""),
		},
		RateLimit: RateLimitConfig{
			APIRequestsPerMinute:       getEnvAsInt("RATE_LIMIT_API_PER_MINUTE", 100),
			RoomCreationPerHour:        getEnvAsInt("RATE_LIMIT_ROOM_CREATION_PER_HOUR", 5),
			MessageSendingPerMinute:    getEnvAsInt("RATE_LIMIT_MESSAGE_SENDING_PER_MINUTE", 60),
			LocationUpdatesPerMinute:   getEnvAsInt("RATE_LIMIT_LOCATION_UPDATES_PER_MINUTE", 30),
			RoomJoinsPerHour:          getEnvAsInt("RATE_LIMIT_ROOM_JOINS_PER_HOUR", 20),
			WebSocketMessagesPerMinute: getEnvAsInt("RATE_LIMIT_WS_MESSAGES_PER_MINUTE", 60),
		},
	}

	// Validate configuration unless skipped
	if !opts.SkipValidation {
		if err := config.Validate(); err != nil {
			log.Fatalf("Configuration validation failed: %v", err)
		}
	}

	return config
}

// Validate validates the configuration
func (c *Config) Validate() error {
	// Validate server configuration
	if err := c.validateServerConfig(); err != nil {
		return fmt.Errorf("server configuration error: %w", err)
	}

	// Validate database configuration
	if err := c.validateDatabaseConfig(); err != nil {
		return fmt.Errorf("database configuration error: %w", err)
	}

	// Validate services configuration
	if err := c.validateServicesConfig(); err != nil {
		return fmt.Errorf("services configuration error: %w", err)
	}

	// Validate security configuration
	if err := c.validateSecurityConfig(); err != nil {
		return fmt.Errorf("security configuration error: %w", err)
	}

	// Validate logging configuration
	if err := c.validateLoggingConfig(); err != nil {
		return fmt.Errorf("logging configuration error: %w", err)
	}

	// Validate rate limiting configuration
	if err := c.validateRateLimitConfig(); err != nil {
		return fmt.Errorf("rate limit configuration error: %w", err)
	}

	return nil
}

// validateServerConfig validates server-specific configuration
func (c *Config) validateServerConfig() error {
	if c.Server.Port == "" {
		return fmt.Errorf("port cannot be empty")
	}

	// Validate port number
	if portNum := getEnvAsInt("PORT", 8080); portNum < 1 || portNum > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got: %d", portNum)
	}

	if c.Server.Host == "" {
		return fmt.Errorf("host cannot be empty")
	}

	// Validate environment
	validEnvs := []string{"development", "staging", "production"}
	if !contains(validEnvs, c.Server.Environment) {
		return fmt.Errorf("invalid environment: %s (must be one of: %s)", 
			c.Server.Environment, strings.Join(validEnvs, ", "))
	}

	// Validate timeouts
	if c.Server.ReadTimeout <= 0 {
		return fmt.Errorf("read timeout must be positive")
	}
	if c.Server.WriteTimeout <= 0 {
		return fmt.Errorf("write timeout must be positive")
	}
	if c.Server.IdleTimeout <= 0 {
		return fmt.Errorf("idle timeout must be positive")
	}

	// Validate max header bytes
	if c.Server.MaxHeaderBytes <= 0 {
		return fmt.Errorf("max header bytes must be positive")
	}

	return nil
}

// validateDatabaseConfig validates database-specific configuration
func (c *Config) validateDatabaseConfig() error {
	if c.Database.URI == "" {
		return fmt.Errorf("URI cannot be empty")
	}

	if c.Database.Database == "" {
		return fmt.Errorf("database name cannot be empty")
	}

	// Validate pool sizes
	if c.Database.MaxPoolSize <= 0 {
		return fmt.Errorf("max pool size must be positive")
	}
	if c.Database.MinPoolSize < 0 {
		return fmt.Errorf("min pool size cannot be negative")
	}
	if c.Database.MinPoolSize > c.Database.MaxPoolSize {
		return fmt.Errorf("min pool size (%d) cannot be greater than max pool size (%d)", 
			c.Database.MinPoolSize, c.Database.MaxPoolSize)
	}

	// Validate timeouts
	if c.Database.MaxConnIdleTime <= 0 {
		return fmt.Errorf("max connection idle time must be positive")
	}
	if c.Database.ConnectTimeout <= 0 {
		return fmt.Errorf("connect timeout must be positive")
	}

	return nil
}

// validateServicesConfig validates services-specific configuration
func (c *Config) validateServicesConfig() error {
	if c.Services.ExpirationCheckInterval <= 0 {
		return fmt.Errorf("expiration check interval must be positive")
	}
	if c.Services.ExpirationCleanupDelay < 0 {
		return fmt.Errorf("expiration cleanup delay cannot be negative")
	}
	if c.Services.TTLVerificationInterval <= 0 {
		return fmt.Errorf("TTL verification interval must be positive")
	}
	if c.Services.ShutdownTimeout <= 0 {
		return fmt.Errorf("shutdown timeout must be positive")
	}

	return nil
}

// validateSecurityConfig validates security-specific configuration
func (c *Config) validateSecurityConfig() error {
	// Validate HTTPS configuration
	if c.Security.EnableHTTPS {
		if c.Security.CertFile == "" || c.Security.KeyFile == "" {
			return fmt.Errorf("TLS cert and key files must be specified when HTTPS is enabled")
		}
	}

	// Validate max request size
	if c.Security.MaxRequestSize <= 0 {
		return fmt.Errorf("max request size must be positive")
	}

	// Validate allowed origins
	if len(c.Security.AllowedOrigins) == 0 {
		return fmt.Errorf("at least one allowed origin must be specified")
	}

	// Validate IP whitelist configuration
	if c.Security.EnableIPWhitelist && len(c.Security.AllowedIPs) == 0 {
		return fmt.Errorf("allowed IPs must be specified when IP whitelist is enabled")
	}

	return nil
}

// validateLoggingConfig validates logging-specific configuration
func (c *Config) validateLoggingConfig() error {
	validLogLevels := []string{"debug", "info", "warn", "error"}
	if !contains(validLogLevels, c.Logging.Level) {
		return fmt.Errorf("invalid log level: %s (must be one of: %s)", 
			c.Logging.Level, strings.Join(validLogLevels, ", "))
	}

	validLogFormats := []string{"json", "text"}
	if !contains(validLogFormats, c.Logging.Format) {
		return fmt.Errorf("invalid log format: %s (must be one of: %s)", 
			c.Logging.Format, strings.Join(validLogFormats, ", "))
	}

	return nil
}

// validateRateLimitConfig validates rate limiting configuration
func (c *Config) validateRateLimitConfig() error {
	if c.RateLimit.APIRequestsPerMinute <= 0 {
		return fmt.Errorf("API requests per minute must be positive")
	}
	if c.RateLimit.RoomCreationPerHour <= 0 {
		return fmt.Errorf("room creation per hour must be positive")
	}
	if c.RateLimit.MessageSendingPerMinute <= 0 {
		return fmt.Errorf("message sending per minute must be positive")
	}
	if c.RateLimit.LocationUpdatesPerMinute <= 0 {
		return fmt.Errorf("location updates per minute must be positive")
	}
	if c.RateLimit.RoomJoinsPerHour <= 0 {
		return fmt.Errorf("room joins per hour must be positive")
	}
	if c.RateLimit.WebSocketMessagesPerMinute <= 0 {
		return fmt.Errorf("WebSocket messages per minute must be positive")
	}

	return nil
}

// IsDevelopment returns true if running in development mode
func (c *Config) IsDevelopment() bool {
	return c.Server.Environment == "development"
}

// IsProduction returns true if running in production mode
func (c *Config) IsProduction() bool {
	return c.Server.Environment == "production"
}

// GetServerAddress returns the full server address
func (c *Config) GetServerAddress() string {
	return fmt.Sprintf("%s:%s", c.Server.Host, c.Server.Port)
}

// GetDatabaseConnectionString returns the full database connection string
func (c *Config) GetDatabaseConnectionString() string {
	return c.Database.URI
}

// PrintConfiguration prints the current configuration (excluding sensitive data)
func (c *Config) PrintConfiguration() {
	log.Println("=== Configuration ===")
	log.Printf("Environment: %s", c.Server.Environment)
	log.Printf("Server: %s", c.GetServerAddress())
	log.Printf("Database: %s", c.Database.Database)
	log.Printf("HTTPS Enabled: %t", c.Security.EnableHTTPS)
	log.Printf("Log Level: %s", c.Logging.Level)
	log.Printf("Log Format: %s", c.Logging.Format)
	
	if c.IsDevelopment() {
		log.Printf("Database URI: %s", c.Database.URI)
		log.Printf("Max Pool Size: %d", c.Database.MaxPoolSize)
		log.Printf("Min Pool Size: %d", c.Database.MinPoolSize)
	}
	log.Println("=====================")
}

// GetConfigSummary returns a summary of the configuration for logging
func (c *Config) GetConfigSummary() map[string]interface{} {
	summary := map[string]interface{}{
		"environment":    c.Server.Environment,
		"server_address": c.GetServerAddress(),
		"database_name":  c.Database.Database,
		"https_enabled":  c.Security.EnableHTTPS,
		"log_level":      c.Logging.Level,
		"log_format":     c.Logging.Format,
	}

	// Add development-specific details
	if c.IsDevelopment() {
		summary["database_uri"] = c.Database.URI
		summary["max_pool_size"] = c.Database.MaxPoolSize
		summary["min_pool_size"] = c.Database.MinPoolSize
	}

	return summary
}

// Helper functions

// getEnv gets an environment variable with a fallback value
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// getEnvAsInt gets an environment variable as integer with a fallback value
func getEnvAsInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
		log.Printf("Warning: Invalid integer value for %s: %s, using default: %d", key, value, fallback)
	}
	return fallback
}

// getEnvAsIntWithValidation gets an environment variable as integer with validation
func getEnvAsIntWithValidation(key string, fallback, min, max int) int {
	value := getEnvAsInt(key, fallback)
	if value < min || value > max {
		log.Printf("Warning: Value for %s (%d) is out of range [%d, %d], using default: %d", 
			key, value, min, max, fallback)
		return fallback
	}
	return value
}

// getEnvAsInt64 gets an environment variable as int64 with a fallback value
func getEnvAsInt64(key string, fallback int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intVal
		}
		log.Printf("Warning: Invalid int64 value for %s: %s, using default: %d", key, value, fallback)
	}
	return fallback
}

// getEnvAsBool gets an environment variable as boolean with a fallback value
func getEnvAsBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
		log.Printf("Warning: Invalid boolean value for %s: %s, using default: %t", key, value, fallback)
	}
	return fallback
}

// getEnvAsDuration gets an environment variable as duration with a fallback value
func getEnvAsDuration(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
		log.Printf("Warning: Invalid duration value for %s: %s, using default: %v", key, value, fallback)
	}
	return fallback
}

// getEnvAsDurationWithValidation gets an environment variable as duration with validation
func getEnvAsDurationWithValidation(key string, fallback, min, max time.Duration) time.Duration {
	value := getEnvAsDuration(key, fallback)
	if value < min || value > max {
		log.Printf("Warning: Duration for %s (%v) is out of range [%v, %v], using default: %v", 
			key, value, min, max, fallback)
		return fallback
	}
	return value
}

// getEnvAsStringSlice gets an environment variable as string slice with a fallback value
func getEnvAsStringSlice(key string, fallback []string) []string {
	if value := os.Getenv(key); value != "" {
		// Split by comma and trim whitespace
		parts := strings.Split(value, ",")
		result := make([]string, 0, len(parts))
		for _, part := range parts {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				result = append(result, trimmed)
			}
		}
		return result
	}
	return fallback
}

// getRequiredEnv gets a required environment variable or panics
func getRequiredEnv(key string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	log.Fatalf("Required environment variable %s is not set", key)
	return ""
}

// contains checks if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}