package clients

import (
	"context"
	"fmt"

	notificationv1 "github.com/mari-labs/wallet/proto/gen/go/notification/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Notification struct {
	conn   *grpc.ClientConn
	client notificationv1.NotificationServiceClient
}

func NewNotification(ctx context.Context, addr string) (*Notification, error) {
	conn, err := grpc.DialContext(ctx, addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial notification service: %w", err)
	}
	return &Notification{
		conn:   conn,
		client: notificationv1.NewNotificationServiceClient(conn),
	}, nil
}

func (n *Notification) Client() notificationv1.NotificationServiceClient {
	return n.client
}

func (n *Notification) Close() error {
	return n.conn.Close()
}
