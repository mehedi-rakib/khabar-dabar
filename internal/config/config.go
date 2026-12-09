package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	// Database
	DatabaseURL      string
	DBLogLevel       string
	DBMaxIdleConns   int
	DBMaxOpenConns   int

	// JWT
	JWTSecret             string
	JWTExpireHours        int
	JWTRefreshExpireDays  int

	// Server
	Port                  string
	ENV                   string
	LogLevel              string
	CORSAllowedOrigins    string
	RequestTimeoutSeconds int

	// WhatsApp
	WhatsAppMode                string
	WhatsAppBusinessAccountID   string
	WhatsAppAccessToken         string
	WhatsAppAPIVersion          string
	WhatsAppRetryMaxAttempts    int
	WhatsAppRetryDelaySeconds   int

	// Admin
	AdminAPIToken string
}

var config *Config

func Load() (*Config, error) {
	// Load .env file if it exists (optional)
	_ = godotenv.Load()

	cfg := &Config{
		// Database
		DatabaseURL:    getEnv("DATABASE_URL", ""),
		DBLogLevel:     getEnv("DB_LOG_LEVEL", "silent"),
		DBMaxIdleConns: getEnvInt("DB_MAX_IDLE_CONNS", 10),
		DBMaxOpenConns: getEnvInt("DB_MAX_OPEN_CONNS", 100),

		// JWT
		JWTSecret:            getEnv("JWT_SECRET", ""),
		JWTExpireHours:       getEnvInt("JWT_EXPIRE_HOURS", 24),
		JWTRefreshExpireDays: getEnvInt("JWT_REFRESH_EXPIRE_DAYS", 7),

		// Server
		Port:                  getEnv("PORT", "8080"),
		ENV:                   getEnv("ENV", "development"),
		LogLevel:              getEnv("LOG_LEVEL", "info"),
		CORSAllowedOrigins:    getEnv("CORS_ALLOWED_ORIGINS", "*"),
		RequestTimeoutSeconds: getEnvInt("REQUEST_TIMEOUT_SECONDS", 30),

		// WhatsApp
		WhatsAppMode:              getEnv("WHATSAPP_MODE", "mock"),
		WhatsAppBusinessAccountID: getEnv("WHATSAPP_BUSINESS_ACCOUNT_ID", ""),
		WhatsAppAccessToken:       getEnv("WHATSAPP_ACCESS_TOKEN", ""),
		WhatsAppAPIVersion:        getEnv("WHATSAPP_API_VERSION", "v18.0"),
		WhatsAppRetryMaxAttempts:  getEnvInt("WHATSAPP_RETRY_MAX_ATTEMPTS", 3),
		WhatsAppRetryDelaySeconds: getEnvInt("WHATSAPP_RETRY_DELAY_SECONDS", 60),

		// Admin
		AdminAPIToken: getEnv("ADMIN_API_TOKEN", ""),
	}

	// Validate required fields
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	config = cfg
	return cfg, nil
}

func Get() *Config {
	if config == nil {
		panic("config not loaded. call Load() first")
	}
	return config
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	valStr := getEnv(key, "")
	if val, err := strconv.Atoi(valStr); err == nil {
		return val
	}
	return defaultVal
}

func (c *Config) GetJWTExpireDuration() time.Duration {
	return time.Duration(c.JWTExpireHours) * time.Hour
}

func (c *Config) GetJWTRefreshExpireDuration() time.Duration {
	return time.Duration(c.JWTRefreshExpireDays) * 24 * time.Hour
}

func (c *Config) GetRequestTimeout() time.Duration {
	return time.Duration(c.RequestTimeoutSeconds) * time.Second
}

func (c *Config) IsProduction() bool {
	return c.ENV == "production"
}

func (c *Config) IsDevelopment() bool {
	return c.ENV == "development"
}
