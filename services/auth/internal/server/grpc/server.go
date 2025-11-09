package grpc

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"

	authv1 "github.com/mari-labs/wallet/proto/gen/go/auth/v1"
	"github.com/mari-labs/wallet/services/auth/internal/app"
	"github.com/mari-labs/wallet/services/auth/internal/store"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type Server struct {
	authv1.UnimplementedAuthServiceServer
	app *app.Service
}

func NewServer(app *app.Service) *Server {
	return &Server{app: app}
}

func (s *Server) Register(grpcServer *grpc.Server) {
	authv1.RegisterAuthServiceServer(grpcServer, s)
}

func (s *Server) RequestMagicLink(ctx context.Context, req *authv1.RequestMagicLinkRequest) (*authv1.RequestMagicLinkResponse, error) {
	res, err := s.app.RequestMagicLink(ctx, req)
	if err != nil {
		if errors.Is(err, app.ErrInvalidEmail) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, status.Error(codes.Internal, "failed to request magic link")
	}
	return res, nil
}

func (s *Server) ExchangeMagicLink(ctx context.Context, req *authv1.ExchangeMagicLinkRequest) (*authv1.ExchangeMagicLinkResponse, error) {
	res, err := s.app.ExchangeMagicLink(ctx, req)
	if err != nil {
		if errors.Is(err, store.ErrTokenNotFound) {
			return nil, status.Error(codes.NotFound, "token not found")
		}
		if errors.Is(err, app.ErrTokenExpired) {
			return nil, status.Error(codes.FailedPrecondition, "token expired")
		}
		return nil, status.Error(codes.Internal, "failed to exchange token")
	}
	return res, nil
}

func Run(ctx context.Context, addr string, s *Server) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	grpcServer := grpc.NewServer()
	s.Register(grpcServer)
	reflection.Register(grpcServer)

	errCh := make(chan error, 1)
	go func() {
		log.Printf("auth grpc server listening on %s", addr)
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
