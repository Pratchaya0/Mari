package config

import (
	"os"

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
	Email struct {
		From string
	}
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}
	cfg.App.Name = getEnv("APP_NAME", "notification-service")
	cfg.App.Env = getEnv("APP_ENV", "development")
	cfg.GRPC.Addr = getEnv("GRPC_ADDR", ":50054")
	cfg.Email.From = getEnv("EMAIL_FROM", "no-reply@mariwallet.local")
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
