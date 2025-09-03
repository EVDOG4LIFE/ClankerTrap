package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all application configuration
type Config struct {
	// Server configuration
	Addr string

	// Database configuration
	DBPath string

	// File processing limits
	MaxFileMB int
	MaxDimPx  int

	// Logging configuration
	LogLevel string

	// OpenTelemetry configuration (optional)
	OTELEndpoint string

	// Derived fields
	MaxFileBytes int64
}

// Load reads configuration from environment variables with sensible defaults
func Load() (*Config, error) {
	config := &Config{
		Addr:         getEnvString("ADDR", ":8080"),
		DBPath:       getEnvString("DB_PATH", "./data/app.db"),
		MaxFileMB:    getEnvInt("MAX_FILE_MB", 10),
		MaxDimPx:     getEnvInt("MAX_DIM_PX", 8000),
		LogLevel:     getEnvString("LOG_LEVEL", "info"),
		OTELEndpoint: getEnvString("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
	}

	// Validate configuration
	if err := config.validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	// Set derived fields
	config.MaxFileBytes = int64(config.MaxFileMB) * 1024 * 1024

	return config, nil
}

// validate performs basic validation on configuration values
func (c *Config) validate() error {
	if c.Addr == "" {
		return fmt.Errorf("ADDR cannot be empty")
	}

	if c.DBPath == "" {
		return fmt.Errorf("DB_PATH cannot be empty")
	}

	if c.MaxFileMB <= 0 {
		return fmt.Errorf("MAX_FILE_MB must be positive, got %d", c.MaxFileMB)
	}

	if c.MaxDimPx <= 0 {
		return fmt.Errorf("MAX_DIM_PX must be positive, got %d", c.MaxDimPx)
	}

	validLogLevels := []string{"debug", "info", "warn", "error"}
	if !contains(validLogLevels, strings.ToLower(c.LogLevel)) {
		return fmt.Errorf("LOG_LEVEL must be one of %v, got %s", validLogLevels, c.LogLevel)
	}

	return nil
}

// IsOTELEnabled returns true if OpenTelemetry should be enabled
func (c *Config) IsOTELEnabled() bool {
	return c.OTELEndpoint != ""
}

// getEnvString gets an environment variable with a default value
func getEnvString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt gets an environment variable as int with a default value
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return defaultValue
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
