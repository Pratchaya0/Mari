package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/mari-labs/wallet/services/qr/internal/app"
	"github.com/mari-labs/wallet/services/qr/internal/config"
	"github.com/mari-labs/wallet/services/qr/internal/server/grpc"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	service := app.New()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := grpc.Run(ctx, cfg.GRPC.Addr, grpc.NewServer(service)); err != nil {
		log.Printf("grpc server error: %v", err)
		os.Exit(1)
	}
}
