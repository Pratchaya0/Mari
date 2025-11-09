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
	Database struct {
		URL string
	}
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}
	cfg.App.Name = getEnv("APP_NAME", "wallet-service")
	cfg.App.Env = getEnv("APP_ENV", "development")
	cfg.GRPC.Addr = getEnv("GRPC_ADDR", ":50053")
	cfg.Database.URL = getEnv("POSTGRES_URL", "postgres://wallet:wallet@localhost:5432/wallet?sslmode=disable")
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
