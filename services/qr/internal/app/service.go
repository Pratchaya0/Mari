package app

import (
	"context"
	"fmt"
	"math/big"
	"time"

	qrv1 "github.com/mari-labs/wallet/proto/gen/go/qr/v1"
	"github.com/mari-labs/wallet/services/qr/internal/qr"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	now func() time.Time
}

func New() *Service {
	return &Service{
		now: time.Now,
	}
}

func (s *Service) GeneratePayment(ctx context.Context, req *qrv1.GeneratePaymentRequest) (*qrv1.GeneratePaymentResponse, error) {
	var amount *big.Int
	if req.GetAmount() != "" {
		value, ok := new(big.Int).SetString(req.GetAmount(), 10)
		if !ok {
			return nil, fmt.Errorf("amount: %w", qr.ErrInvalidAmount)
		}
		amount = value
	}

	var expiresAt time.Time
	if ts := req.GetExpiresAt(); ts != nil {
		expiresAt = ts.AsTime()
	}

	payload, err := qr.EncodePayment(qr.PaymentRequest{
		ChainID:      req.GetChainId(),
		Address:      req.GetAddress(),
		Amount:       amount,
		TokenAddress: req.GetTokenContract(),
		Memo:         req.GetMemo(),
		ExpiresAt:    expiresAt,
	}, s.now())
	if err != nil {
		return nil, err
	}

	resp := &qrv1.GeneratePaymentResponse{
		Payload: payload,
	}
	if !expiresAt.IsZero() {
		resp.ExpiresAt = timestamppb.New(expiresAt)
	}
	return resp, nil
}

func (s *Service) DecodePayload(ctx context.Context, req *qrv1.DecodePayloadRequest) (*qrv1.DecodePayloadResponse, error) {
	result, err := qr.DecodePayload(req.GetPayload(), s.now())
	if err != nil {
		return nil, err
	}

	resp := &qrv1.DecodePayloadResponse{
		Type:          "payment_request",
		ChainId:       result.ChainID,
		Address:       result.Address,
		TokenContract: result.TokenAddress,
		Memo:          result.Memo,
		Expired:       result.Expired,
	}
	if result.Amount != nil {
		resp.Amount = result.Amount.String()
	}
	if !result.ExpiresAt.IsZero() {
		resp.ExpiresAt = timestamppb.New(result.ExpiresAt)
	}
	return resp, nil
}
