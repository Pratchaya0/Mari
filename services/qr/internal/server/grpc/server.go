package grpc

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"

	qrv1 "github.com/mari-labs/wallet/proto/gen/go/qr/v1"
	"github.com/mari-labs/wallet/services/qr/internal/app"
	qrcodec "github.com/mari-labs/wallet/services/qr/internal/qr"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type Server struct {
	qrv1.UnimplementedQrServiceServer
	app *app.Service
}

func NewServer(app *app.Service) *Server {
	return &Server{app: app}
}

func (s *Server) Register(grpcServer *grpc.Server) {
	qrv1.RegisterQrServiceServer(grpcServer, s)
}

func (s *Server) GeneratePayment(ctx context.Context, req *qrv1.GeneratePaymentRequest) (*qrv1.GeneratePaymentResponse, error) {
	resp, err := s.app.GeneratePayment(ctx, req)
	if err != nil {
		if isValidationError(err) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, status.Error(codes.Internal, "failed to generate payment payload")
	}
	return resp, nil
}

func (s *Server) DecodePayload(ctx context.Context, req *qrv1.DecodePayloadRequest) (*qrv1.DecodePayloadResponse, error) {
	resp, err := s.app.DecodePayload(ctx, req)
	if err != nil {
		if isValidationError(err) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, status.Error(codes.Internal, "failed to decode payload")
	}
	return resp, nil
}

func isValidationError(err error) bool {
	return errors.Is(err, qrcodec.ErrInvalidChainID) ||
		errors.Is(err, qrcodec.ErrInvalidAddress) ||
		errors.Is(err, qrcodec.ErrInvalidToken) ||
		errors.Is(err, qrcodec.ErrInvalidAmount) ||
		errors.Is(err, qrcodec.ErrInvalidPayload) ||
		errors.Is(err, qrcodec.ErrInvalidBase32) ||
		errors.Is(err, qrcodec.ErrInvalidChecksum) ||
		errors.Is(err, qrcodec.ErrInvalidExpiresAt) ||
		errors.Is(err, qrcodec.ErrMemoTooLong)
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
		log.Printf("qr grpc server listening on %s", addr)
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
