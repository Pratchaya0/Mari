package app

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type StubLedger struct{}

func NewStubLedger() *StubLedger {
	return &StubLedger{}
}

func (s *StubLedger) GetBalances(ctx context.Context, userID string) ([]Balance, error) {
	_ = ctx
	return []Balance{
		{Asset: "ETH", Amount: "0"},
		{Asset: "USDC", Amount: "0"},
	}, nil
}

func (s *StubLedger) ListTransactions(ctx context.Context, userID string, pageSize int, pageToken string) ([]Transaction, string, error) {
	_ = ctx
	_ = userID
	_ = pageToken
	if pageSize <= 0 {
		return nil, "", nil
	}
	return []Transaction{}, "", nil
}

func (s *StubLedger) CreateTransfer(ctx context.Context, input TransferInput) (Transaction, error) {
	_ = ctx
	if input.Amount == "0" {
		return Transaction{}, fmt.Errorf("amount must be greater than zero")
	}
	return Transaction{
		ID:        uuid.NewString(),
		Asset:     input.Asset,
		Amount:    input.Amount,
		Direction: "debit",
		Status:    "PENDING",
		Memo:      input.Memo,
		CreatedAt: time.Now().UTC(),
	}, nil
}
