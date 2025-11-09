package clients

import (
	"context"
	"fmt"

	qrv1 "github.com/mari-labs/wallet/proto/gen/go/qr/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type QR struct {
	conn   *grpc.ClientConn
	client qrv1.QrServiceClient
}

func NewQR(ctx context.Context, addr string) (*QR, error) {
	conn, err := grpc.DialContext(ctx, addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial qr service: %w", err)
	}
	return &QR{
		conn:   conn,
		client: qrv1.NewQrServiceClient(conn),
	}, nil
}

func (q *QR) Client() qrv1.QrServiceClient {
	return q.client
}

func (q *QR) Close() error {
	return q.conn.Close()
}
