package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/mari-labs/wallet/services/wallet/internal/app"
	"github.com/mari-labs/wallet/services/wallet/internal/config"
	"github.com/mari-labs/wallet/services/wallet/internal/server/grpc"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ledger := app.NewStubLedger()
	service := app.New(ledger)

	if err := grpc.Run(ctx, cfg.GRPC.Addr, grpc.NewServer(service)); err != nil {
		log.Printf("wallet grpc server error: %v", err)
		os.Exit(1)
	}
}
