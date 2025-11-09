package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mari-labs/wallet/services/gateway/internal/clients"
	"github.com/mari-labs/wallet/services/gateway/internal/config"
	"github.com/mari-labs/wallet/services/gateway/internal/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	authClient, err := clients.NewAuth(ctx, cfg.Services.AuthAddr)
	if err != nil {
		log.Fatalf("auth client: %v", err)
	}
	defer authClient.Close()

	qrClient, err := clients.NewQR(ctx, cfg.Services.QrAddr)
	if err != nil {
		log.Fatalf("qr client: %v", err)
	}
	defer qrClient.Close()

	walletClient, err := clients.NewWallet(ctx, cfg.Services.WalletAddr)
	if err != nil {
		log.Fatalf("wallet client: %v", err)
	}
	defer walletClient.Close()

	notificationClient, err := clients.NewNotification(ctx, cfg.Services.NotificationAddr)
	if err != nil {
		log.Fatalf("notification client: %v", err)
	}
	defer notificationClient.Close()

	server := http.New(cfg, authClient.Client(), qrClient.Client(), walletClient.Client(), notificationClient.Client())

	go func() {
		log.Printf("http gateway listening on %s", cfg.HTTP.Addr)
		if err := server.Start(); err != nil {
			log.Printf("http server stopped: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("gateway: shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("gateway: graceful shutdown failed: %v", err)
		os.Exit(1)
	}
}
