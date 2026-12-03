package config

import (
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// APIConfig holds connection settings for an external HTTP API.
type APIConfig struct {
	BaseURL string
	APIKey  string
	Timeout time.Duration
}

// Config holds all application configuration loaded from environment variables.
type Config struct {
	AppEnv    string
	Port      string
	LogLevel  slog.Level
	SourceAPI APIConfig
	TargetAPI APIConfig
}

// Load reads environment variables (and optional .env file) into Config.
func Load() *Config {
	_ = godotenv.Load()

	timeout := time.Duration(getEnvInt("HTTP_TIMEOUT_SECONDS", 15)) * time.Second

	return &Config{
		AppEnv:   getEnv("APP_ENV", "development"),
		Port:     getEnv("PORT", "8080"),
		LogLevel: parseLogLevel(getEnv("LOG_LEVEL", "info")),
		SourceAPI: APIConfig{
			BaseURL: getEnv("SOURCE_API_BASE_URL", ""),
			APIKey:  getEnv("SOURCE_API_KEY", ""),
			Timeout: timeout,
		},
		TargetAPI: APIConfig{
			BaseURL: getEnv("TARGET_API_BASE_URL", ""),
			APIKey:  getEnv("TARGET_API_KEY", ""),
			Timeout: timeout,
		},
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		if parsed, err := strconv.Atoi(val); err == nil {
			return parsed
		}
	}
	return fallback
}

func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
