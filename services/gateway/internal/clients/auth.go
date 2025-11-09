package clients

import (
	"context"
	"fmt"

	authv1 "github.com/mari-labs/wallet/proto/gen/go/auth/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Auth struct {
	conn   *grpc.ClientConn
	client authv1.AuthServiceClient
}

func NewAuth(ctx context.Context, addr string) (*Auth, error) {
	conn, err := grpc.DialContext(ctx, addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial auth service: %w", err)
	}
	return &Auth{
		conn:   conn,
		client: authv1.NewAuthServiceClient(conn),
	}, nil
}

func (a *Auth) Client() authv1.AuthServiceClient {
	return a.client
}

func (a *Auth) Close() error {
	return a.conn.Close()
}
