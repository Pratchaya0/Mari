package qr

import (
	"math/big"
	"testing"
	"time"
)

func TestEncodeDecodePayment(t *testing.T) {
	now := time.Unix(1_700_000_000, 0).UTC()
	expiry := now.Add(10 * time.Minute)
	amount := big.NewInt(0).Mul(big.NewInt(5), big.NewInt(1e17))

	payload, err := EncodePayment(PaymentRequest{
		ChainID:      1,
		Address:      "0x1234567890abcdef1234567890abcdef12345678",
		Amount:       amount,
		TokenAddress: "",
		Memo:         "Coffee",
		ExpiresAt:    expiry,
	}, now)
	if err != nil {
		t.Fatalf("EncodePayment: %v", err)
	}

	decoded, err := DecodePayload(payload, now)
	if err != nil {
		t.Fatalf("DecodePayload: %v", err)
	}

	if decoded.ChainID != 1 {
		t.Fatalf("expected chain id 1, got %d", decoded.ChainID)
	}
	if decoded.Address != "0x1234567890abcdef1234567890abcdef12345678" {
		t.Fatalf("unexpected address %s", decoded.Address)
	}
	if decoded.Memo != "Coffee" {
		t.Fatalf("unexpected memo %s", decoded.Memo)
	}
	if decoded.TokenAddress != "" {
		t.Fatalf("unexpected token %s", decoded.TokenAddress)
	}
	if decoded.Amount == nil || decoded.Amount.Cmp(amount) != 0 {
		t.Fatalf("unexpected amount %v", decoded.Amount)
	}
	if decoded.ExpiresAt.IsZero() || !decoded.ExpiresAt.Equal(expiry) {
		t.Fatalf("unexpected expiry %v", decoded.ExpiresAt)
	}
	if decoded.Expired {
		t.Fatalf("expected not expired")
	}
}

func TestDecodeExpired(t *testing.T) {
	issuedAt := time.Unix(1_700_000_000, 0).UTC()
	expires := issuedAt.Add(5 * time.Minute)

	payload, err := EncodePayment(PaymentRequest{
		ChainID:   1,
		Address:   "0x1234567890abcdef1234567890abcdef12345678",
		Memo:      "",
		ExpiresAt: expires,
	}, issuedAt)
	if err != nil {
		t.Fatalf("EncodePayment: %v", err)
	}

	decoded, err := DecodePayload(payload, expires.Add(time.Minute))
	if err != nil {
		t.Fatalf("DecodePayload: %v", err)
	}
	if !decoded.Expired {
		t.Fatalf("expected expired=true")
	}
}

func TestEncodeInvalidMemoLength(t *testing.T) {
	now := time.Now()
	req := PaymentRequest{
		ChainID:   1,
		Address:   "0x1234567890abcdef1234567890abcdef12345678",
		Memo:      string(make([]byte, maxMemoLength+1)),
		ExpiresAt: now.Add(time.Hour),
	}
	if _, err := EncodePayment(req, now); err == nil {
		t.Fatalf("expected error for memo length")
	}
}
