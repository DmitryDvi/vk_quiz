package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port string
	Env  string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	VKClientID    string
	VKRedirectURI string

	SessionDuration   time.Duration
	SessionCookieName string
	CookieDomain      string
	CookieSecure      bool

	FrontendURL string

	UploadsDir    string
	MaxUploadSize int64
}

func Load() *Config {
	return &Config{
		Port: getEnv("PORT", "8080"),
		Env:  getEnv("ENV", "development"),

		DBHost:     getEnv("DB_HOST", "db"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("POSTGRES_USER", "quiz"),
		DBPassword: getEnv("POSTGRES_PASSWORD", "quiz_dev"),
		DBName:     getEnv("POSTGRES_DB", "quiz"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		VKClientID:    getEnv("VK_CLIENT_ID", ""),
		VKRedirectURI: getEnv("VK_REDIRECT_URI", "http://localhost/login"),

		SessionDuration:   getDurationEnv("SESSION_DURATION", 7*24*time.Hour),
		SessionCookieName: "session_id",
		CookieDomain:      getEnv("SESSION_COOKIE_DOMAIN", ""),
		CookieSecure:      getBoolEnv("SESSION_COOKIE_SECURE", false),

		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:3000"),

		UploadsDir:    getEnv("UPLOADS_DIR", "./uploads"),
		MaxUploadSize: getIntEnv("MAX_UPLOAD_SIZE", 5*1024*1024),
	}
}

func (c *Config) IsDevelopment() bool { return c.Env == "development" }
func (c *Config) IsProduction() bool  { return c.Env == "production" }

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getIntEnv(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return i
		}
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func getBoolEnv(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		return v == "true" || v == "1"
	}
	return fallback
}
