package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App struct {
		Name string
		Env  string
	}
	GRPC struct {
		Addr string
	}
	MagicLinkTTL time.Duration
	Redis        struct {
		Addr     string
		Password string
		DB       int
	}
	Postgres struct {
		URL string
	}
	Email struct {
		Provider string
		From     string
		LoginURL string
		SMTP     struct {
			Host     string
			Port     int
			Username string
			Password string
		}
	}
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}
	cfg.App.Name = getEnv("APP_NAME", "auth-service")
	cfg.App.Env = getEnv("APP_ENV", "development")
	cfg.GRPC.Addr = getEnv("GRPC_ADDR", ":50051")

	ttl, err := parseDuration("AUTH_MAGIC_LINK_TTL", 15*time.Minute)
	if err != nil {
		return nil, err
	}
	cfg.MagicLinkTTL = ttl

	cfg.Redis.Addr = getEnv("REDIS_ADDR", "localhost:6379")
	cfg.Redis.Password = os.Getenv("REDIS_PASSWORD")
	cfg.Redis.DB = getEnvInt("REDIS_DB", 0)

	cfg.Postgres.URL = getEnv("POSTGRES_URL", "postgres://wallet:wallet@localhost:5432/wallet?sslmode=disable")

	cfg.Email.Provider = getEnv("EMAIL_PROVIDER", "smtp")
	cfg.Email.From = getEnv("EMAIL_FROM", "no-reply@mariwallet.local")
	cfg.Email.LoginURL = getEnv("EMAIL_LOGIN_URL", "https://app.mariwallet.com/login")
	cfg.Email.SMTP.Host = getEnv("SMTP_HOST", "mailhog")
	cfg.Email.SMTP.Port = getEnvInt("SMTP_PORT", 1025)
	cfg.Email.SMTP.Username = os.Getenv("SMTP_USERNAME")
	cfg.Email.SMTP.Password = os.Getenv("SMTP_PASSWORD")

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func parseDuration(key string, fallback time.Duration) (time.Duration, error) {
	if value := os.Getenv(key); value != "" {
		d, err := time.ParseDuration(value)
		if err != nil {
			return 0, fmt.Errorf("invalid duration for %s: %w", key, err)
		}
		return d, nil
	}
	return fallback, nil
}

func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		parsed, err := strconv.Atoi(value)
		if err == nil {
			return parsed
		}
	}
	return fallback
}
