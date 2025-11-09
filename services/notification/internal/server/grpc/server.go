package grpc

import (
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	notificationv1 "github.com/mari-labs/wallet/proto/gen/go/notification/v1"
	"github.com/mari-labs/wallet/services/notification/internal/app"
)

type Server struct {
	service *app.Service
}

func NewServer(service *app.Service) *Server {
	return &Server{service: service}
}

func (s *Server) Register(server *grpc.Server) {
	notificationv1.RegisterNotificationServiceServer(server, s.service)
}

func Run(ctx context.Context, addr string, srv *Server) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	grpcServer := grpc.NewServer()
	srv.Register(grpcServer)
	reflection.Register(grpcServer)

	errCh := make(chan error, 1)
	go func() {
		log.Printf("notification grpc server listening on %s", addr)
		if err := grpcServer.Serve(lis); err != nil {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		grpcServer.GracefulStop()
		return nil
	case err := <-errCh:
		return err
	}
}
