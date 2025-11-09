package app

import (
	"context"
	"fmt"
	"time"

	walletv1 "github.com/mari-labs/wallet/proto/gen/go/wallet/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Ledger interface {
	GetBalances(ctx context.Context, userID string) ([]Balance, error)
	ListTransactions(ctx context.Context, userID string, pageSize int, pageToken string) ([]Transaction, string, error)
	CreateTransfer(ctx context.Context, req TransferInput) (Transaction, error)
}

type Balance struct {
	Asset  string
	Amount string
}

type Transaction struct {
	ID           string
	Asset        string
	Amount       string
	Direction    string
	Status       string
	Counterparty string
	Memo         string
	CreatedAt    time.Time
}

type TransferInput struct {
	UserID      string
	Asset       string
	Amount      string
	Destination string
	Memo        string
}

type Service struct {
	walletv1.UnimplementedWalletServiceServer
	ledger Ledger
}

func New(ledger Ledger) *Service {
	return &Service{ledger: ledger}
}

func (s *Service) GetBalance(ctx context.Context, req *walletv1.GetBalanceRequest) (*walletv1.GetBalanceResponse, error) {
	if req.GetUserId() == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	balances, err := s.ledger.GetBalances(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	resp := &walletv1.GetBalanceResponse{}
	for _, b := range balances {
		resp.Balances = append(resp.Balances, &walletv1.AssetBalance{
			Asset:  b.Asset,
			Amount: b.Amount,
		})
	}
	return resp, nil
}

func (s *Service) ListTransactions(ctx context.Context, req *walletv1.ListTransactionsRequest) (*walletv1.ListTransactionsResponse, error) {
	if req.GetUserId() == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	pageSize := int(req.GetPageSize())
	if pageSize <= 0 {
		pageSize = 50
	}
	transactions, nextToken, err := s.ledger.ListTransactions(ctx, req.GetUserId(), pageSize, req.GetPageToken())
	if err != nil {
		return nil, err
	}
	resp := &walletv1.ListTransactionsResponse{
		NextPageToken: nextToken,
	}
	for _, tx := range transactions {
		resp.Transactions = append(resp.Transactions, &walletv1.Transaction{
			Id:           tx.ID,
			Asset:        tx.Asset,
			Amount:       tx.Amount,
			Direction:    tx.Direction,
			Status:       tx.Status,
			Counterparty: tx.Counterparty,
			Memo:         tx.Memo,
			CreatedAt:    timestamppb.New(tx.CreatedAt),
		})
	}
	return resp, nil
}

func (s *Service) CreateTransfer(ctx context.Context, req *walletv1.CreateTransferRequest) (*walletv1.CreateTransferResponse, error) {
	if req.GetUserId() == "" || req.GetAsset() == "" || req.GetAmount() == "" || req.GetDestination() == "" {
		return nil, fmt.Errorf("user_id, asset, amount and destination are required")
	}
	tx, err := s.ledger.CreateTransfer(ctx, TransferInput{
		UserID:      req.GetUserId(),
		Asset:       req.GetAsset(),
		Amount:      req.GetAmount(),
		Destination: req.GetDestination(),
		Memo:        req.GetMemo(),
	})
	if err != nil {
		return nil, err
	}
	return &walletv1.CreateTransferResponse{
		TransactionId: tx.ID,
		Status:        tx.Status,
	}, nil
}
