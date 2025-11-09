package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App struct {
		Name string
		Env  string
	}
	HTTP struct {
		Addr         string
		ReadTimeout  time.Duration
		WriteTimeout time.Duration
	}
	Services struct {
		AuthAddr         string
		QrAddr           string
		WalletAddr       string
		NotificationAddr string
	}
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}
	cfg.App.Name = getEnv("APP_NAME", "gateway-service")
	cfg.App.Env = getEnv("APP_ENV", "development")
	cfg.HTTP.Addr = getEnv("HTTP_ADDR", ":8080")
	cfg.HTTP.ReadTimeout, _ = parseDuration("HTTP_READ_TIMEOUT", 10*time.Second)
	cfg.HTTP.WriteTimeout, _ = parseDuration("HTTP_WRITE_TIMEOUT", 10*time.Second)
	cfg.Services.AuthAddr = getEnv("AUTH_SERVICE_ADDR", "localhost:50051")
	cfg.Services.QrAddr = getEnv("QR_SERVICE_ADDR", "localhost:50052")
	cfg.Services.WalletAddr = getEnv("WALLET_SERVICE_ADDR", "localhost:50053")
	cfg.Services.NotificationAddr = getEnv("NOTIFICATION_SERVICE_ADDR", "localhost:50054")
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
			return 0, err
		}
		return d, nil
	}
	return fallback, nil
}
