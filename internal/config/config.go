package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration.
type Config struct {
	Server   ServerConfig
	Weather  WeatherConfig
	Database DatabaseConfig
}

// ServerConfig holds HTTP server configuration.
type ServerConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// WeatherConfig holds weather API configuration.
type WeatherConfig struct {
	APIKey        string
	BaseURL       string
	Timeout       time.Duration
	MaxRetries    int
	RetryDelay    time.Duration
	FetchInterval time.Duration
	DefaultCity   string
}

// DatabaseConfig holds database configuration.
type DatabaseConfig struct {
	Path string
}

// Load loads configuration from environment variables.
// It fails fast if required configuration is missing or invalid.
func Load() (*Config, error) {
	apiKey := getEnv("WEATHER_API_KEY", "")
	if apiKey == "" {
		return nil, fmt.Errorf("WEATHER_API_KEY environment variable is required")
	}

	cfg := &Config{
		Server: ServerConfig{
			Port:            getEnv("SERVER_PORT", "8080"),
			ReadTimeout:     parseDuration("SERVER_READ_TIMEOUT", "10s"),
			WriteTimeout:    parseDuration("SERVER_WRITE_TIMEOUT", "10s"),
			ShutdownTimeout: parseDuration("SERVER_SHUTDOWN_TIMEOUT", "30s"),
		},
		Weather: WeatherConfig{
			APIKey:        apiKey,
			BaseURL:       getEnv("WEATHER_API_BASE_URL", "https://api.openweathermap.org/data/2.5"),
			Timeout:       parseDuration("WEATHER_API_TIMEOUT", "10s"),
			MaxRetries:    parseInt("WEATHER_API_MAX_RETRIES", 3),
			RetryDelay:    parseDuration("WEATHER_API_RETRY_DELAY", "1s"),
			FetchInterval: parseDuration("WEATHER_FETCH_INTERVAL", "5m"),
			DefaultCity:   getEnv("WEATHER_DEFAULT_CITY", ""),
		},
		Database: DatabaseConfig{
			Path: getEnv("DATABASE_PATH", "./data/weather.db"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// Validate validates the configuration.
func (c *Config) Validate() error {
	if c.Weather.APIKey == "" {
		return fmt.Errorf("weather API key is required")
	}
	if c.Weather.BaseURL == "" {
		return fmt.Errorf("weather API base URL is required")
	}
	if c.Weather.Timeout <= 0 {
		return fmt.Errorf("weather API timeout must be positive")
	}
	if c.Weather.MaxRetries < 0 {
		return fmt.Errorf("weather API max retries cannot be negative")
	}
	if c.Database.Path == "" {
		return fmt.Errorf("database path is required")
	}
	return nil
}

// getEnv retrieves an environment variable or returns a default value.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// parseDuration parses a duration from an environment variable or returns a default.
func parseDuration(key, defaultValue string) time.Duration {
	value := getEnv(key, defaultValue)
	duration, err := time.ParseDuration(value)
	if err != nil {
		duration, _ = time.ParseDuration(defaultValue)
	}
	return duration
}

// parseInt parses an integer from an environment variable or returns a default.
func parseInt(key string, defaultValue int) int {
	value := getEnv(key, "")
	if value == "" {
		return defaultValue
	}
	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return intValue
}
