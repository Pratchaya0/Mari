package app

import (
	"context"
	"fmt"
	"time"

	notificationv1 "github.com/mari-labs/wallet/proto/gen/go/notification/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Provider interface {
	SendEmail(ctx context.Context, to, subject, body string) (string, error)
	SendPush(ctx context.Context, deviceToken, title, body string, metadata map[string]string) (string, error)
}

type Service struct {
	notificationv1.UnimplementedNotificationServiceServer
	provider Provider
}

func New(provider Provider) *Service {
	return &Service{provider: provider}
}

func (s *Service) SendEmail(ctx context.Context, req *notificationv1.SendEmailRequest) (*notificationv1.SendNotificationResponse, error) {
	if req.GetTo() == "" || req.GetSubject() == "" || req.GetBody() == "" {
		return nil, fmt.Errorf("to, subject, and body are required")
	}
	id, err := s.provider.SendEmail(ctx, req.GetTo(), req.GetSubject(), req.GetBody())
	if err != nil {
		return nil, err
	}
	return &notificationv1.SendNotificationResponse{
		Id:         id,
		AcceptedAt: timestamppb.New(time.Now().UTC()),
	}, nil
}

func (s *Service) SendPush(ctx context.Context, req *notificationv1.SendPushRequest) (*notificationv1.SendNotificationResponse, error) {
	if req.GetDeviceToken() == "" || req.GetTitle() == "" || req.GetBody() == "" {
		return nil, fmt.Errorf("device_token, title, and body are required")
	}
	id, err := s.provider.SendPush(ctx, req.GetDeviceToken(), req.GetTitle(), req.GetBody(), req.GetMetadata())
	if err != nil {
		return nil, err
	}
	return &notificationv1.SendNotificationResponse{
		Id:         id,
		AcceptedAt: timestamppb.New(time.Now().UTC()),
	}, nil
}
