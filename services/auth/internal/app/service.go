package app

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"time"

	authv1 "github.com/mari-labs/wallet/proto/gen/go/auth/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	ErrInvalidEmail = errors.New("invalid email")
	ErrTokenExpired = errors.New("token expired")
)

type Token struct {
	Email     string
	ExpiresAt time.Time
}

type TokenStore interface {
	Save(ctx context.Context, token string, data Token) error
	Find(ctx context.Context, token string) (*Token, error)
	Delete(ctx context.Context, token string) error
}

type EmailSender interface {
	SendMagicLink(ctx context.Context, email, token string, expiresAt time.Time) error
}

type TokenGenerator interface {
	Generate() (string, error)
}

type UserRepository interface {
	Ensure(ctx context.Context, email string) error
}

type Service struct {
	store     TokenStore
	sender    EmailSender
	generator TokenGenerator
	users     UserRepository
	ttl       time.Duration
	now       func() time.Time
}

func New(store TokenStore, sender EmailSender, generator TokenGenerator, ttl time.Duration, users UserRepository) *Service {
	return &Service{
		store:     store,
		sender:    sender,
		generator: generator,
		users:     users,
		ttl:       ttl,
		now:       time.Now,
	}
}

func (s *Service) RequestMagicLink(ctx context.Context, req *authv1.RequestMagicLinkRequest) (*authv1.RequestMagicLinkResponse, error) {
	if _, err := mail.ParseAddress(req.GetEmail()); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidEmail, err)
	}

	token, err := s.generator.Generate()
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	expiresAt := s.now().Add(s.ttl)
	if err := s.store.Save(ctx, token, Token{
		Email:     req.GetEmail(),
		ExpiresAt: expiresAt,
	}); err != nil {
		return nil, fmt.Errorf("store token: %w", err)
	}

	if err := s.sender.SendMagicLink(ctx, req.GetEmail(), token, expiresAt); err != nil {
		return nil, fmt.Errorf("send magic link: %w", err)
	}

	return &authv1.RequestMagicLinkResponse{
		Token:     token,
		ExpiresAt: toProtoTimestamp(expiresAt),
	}, nil
}

func (s *Service) ExchangeMagicLink(ctx context.Context, req *authv1.ExchangeMagicLinkRequest) (*authv1.ExchangeMagicLinkResponse, error) {
	data, err := s.store.Find(ctx, req.GetToken())
	if err != nil {
		return nil, fmt.Errorf("find token: %w", err)
	}

	if s.now().After(data.ExpiresAt) {
		_ = s.store.Delete(ctx, req.GetToken())
		return nil, ErrTokenExpired
	}

	if err := s.store.Delete(ctx, req.GetToken()); err != nil {
		return nil, fmt.Errorf("delete token: %w", err)
	}

	if s.users != nil {
		if err := s.users.Ensure(ctx, data.Email); err != nil {
			return nil, fmt.Errorf("persist user: %w", err)
		}
	}

	return &authv1.ExchangeMagicLinkResponse{
		Email: data.Email,
	}, nil
}

func toProtoTimestamp(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}
