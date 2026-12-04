package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// APIConfig holds connection settings for an external HTTP API.
type APIConfig struct {
	BaseURL string
	APIKey  string
	Timeout time.Duration
}

// CallbackConfig configura el puente del callback de WhatsApp (Gupshup) hacia
// el API de EVA (NewVersion / Migracion.Api).
type CallbackConfig struct {
	// DefaultURL es la URL base del API de EVA a la que se reenvia el callback
	// cuando el indicativo del pais no tiene ruta propia. Ej: https://api.recamier.com:8447
	DefaultURL string
	// Routes asigna una URL base por indicativo de pais (country_code del
	// payload), igual que hace Seguridad.API con los tenants. Ej: 57 -> Colombia.
	Routes map[string]string
	// Path es la ruta del callback en el API de EVA.
	Path string
	// Token opcional: si tiene valor, el callback debe traer ?token=<valor>.
	Token string
	// Timeout de la llamada al API de EVA.
	Timeout time.Duration
	// MaxBodyBytes limita el tamano del payload aceptado.
	MaxBodyBytes int64
}

// Config holds all application configuration loaded from environment variables.
type Config struct {
	AppEnv    string
	Port      string
	LogLevel  slog.Level
	SourceAPI APIConfig
	TargetAPI APIConfig
	Callback  CallbackConfig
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
		Callback: CallbackConfig{
			DefaultURL: strings.TrimRight(getEnv("CALLBACK_TARGET_URL", ""), "/"),
			Routes:     ParseRoutes(getEnv("CALLBACK_ROUTES", "")),
			Path:       "/" + strings.TrimLeft(getEnv("CALLBACK_TARGET_PATH", "/api/WhatsApp/callback"), "/"),
			Token:      getEnv("CALLBACK_TOKEN", ""),
			// Por debajo del WriteTimeout del servidor (30 s), para responder a Gupshup
			// con un 502 claro antes de que se corte la conexion.
			Timeout:      time.Duration(getEnvInt("CALLBACK_TIMEOUT_SECONDS", 25)) * time.Second,
			MaxBodyBytes: int64(getEnvInt("CALLBACK_MAX_BODY_KB", 1024)) * 1024,
		},
	}
}

// ParseRoutes lee "57=https://a.com;51=https://b.com" (tambien acepta comas)
// como indicativo -> URL base. Las entradas mal escritas se ignoran.
func ParseRoutes(texto string) map[string]string {
	rutas := map[string]string{}
	for _, parte := range strings.FieldsFunc(texto, func(r rune) bool { return r == ';' || r == ',' }) {
		clave, valor, ok := strings.Cut(parte, "=")
		clave = strings.TrimPrefix(strings.TrimSpace(clave), "+")
		valor = strings.TrimRight(strings.TrimSpace(valor), "/")
		if ok && clave != "" && valor != "" {
			rutas[clave] = valor
		}
	}
	return rutas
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
