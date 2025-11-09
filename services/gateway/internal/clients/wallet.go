package clients

import (
	"context"
	"fmt"

	walletv1 "github.com/mari-labs/wallet/proto/gen/go/wallet/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Wallet struct {
	conn   *grpc.ClientConn
	client walletv1.WalletServiceClient
}

func NewWallet(ctx context.Context, addr string) (*Wallet, error) {
	conn, err := grpc.DialContext(ctx, addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial wallet service: %w", err)
	}
	return &Wallet{
		conn:   conn,
		client: walletv1.NewWalletServiceClient(conn),
	}, nil
}

func (w *Wallet) Client() walletv1.WalletServiceClient {
	return w.client
}

func (w *Wallet) Close() error {
	return w.conn.Close()
}
