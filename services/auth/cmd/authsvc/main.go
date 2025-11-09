package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mari-labs/wallet/services/auth/internal/app"
	"github.com/mari-labs/wallet/services/auth/internal/config"
	"github.com/mari-labs/wallet/services/auth/internal/email"
	"github.com/mari-labs/wallet/services/auth/internal/server/grpc"
	"github.com/mari-labs/wallet/services/auth/internal/store"
	"github.com/mari-labs/wallet/services/auth/internal/user"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer redisClient.Close()

	tokenStore := store.NewRedisStore(redisClient)

	pool, err := pgxpool.New(ctx, cfg.Postgres.URL)
	if err != nil {
		log.Fatalf("postgres connection: %v", err)
	}
	defer pool.Close()

	userRepo := user.NewRepository(pool)
	initCtx, cancelInit := context.WithTimeout(ctx, 10*time.Second)
	if err := userRepo.Init(initCtx); err != nil {
		cancelInit()
		log.Fatalf("init postgres: %v", err)
	}
	cancelInit()

	emailSender, err := buildEmailSender(cfg)
	if err != nil {
		log.Fatalf("email sender: %v", err)
	}

	tokenGenerator := app.NewRandomTokenGenerator()
	service := app.New(tokenStore, emailSender, tokenGenerator, cfg.MagicLinkTTL, userRepo)

	if err := grpc.Run(ctx, cfg.GRPC.Addr, grpc.NewServer(service)); err != nil {
		log.Printf("grpc server error: %v", err)
		os.Exit(1)
	}
}

func buildEmailSender(cfg *config.Config) (app.EmailSender, error) {
	switch cfg.Email.Provider {
	case "smtp":
		sender, err := email.NewSMTPSender(
			cfg.Email.SMTP.Host,
			cfg.Email.SMTP.Port,
			cfg.Email.SMTP.Username,
			cfg.Email.SMTP.Password,
			cfg.Email.From,
			cfg.Email.LoginURL,
		)
		if err != nil {
			return nil, err
		}
		return sender, nil
	default:
		return email.NewLoggerSender(nil), nil
	}
}
