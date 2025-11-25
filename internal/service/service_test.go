package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/kshitijporwal/fundstransfer/internal/model"
	"github.com/kshitijporwal/fundstransfer/internal/service"
)

type stubRepo struct {
	createErr error
	getResp   model.Account
	getErr    error
	txResp    model.Transaction
	txErr     error
}

func (s *stubRepo) CreateAccount(ctx context.Context, accountID int64, initialBalance decimal.Decimal) error {
	return s.createErr
}

func (s *stubRepo) GetAccount(ctx context.Context, accountID int64) (model.Account, error) {
	if s.getErr != nil {
		return model.Account{}, s.getErr
	}
	return s.getResp, nil
}

func (s *stubRepo) Transfer(ctx context.Context, sourceID, destinationID int64, amount decimal.Decimal) (model.Transaction, error) {
	if s.txErr != nil {
		return model.Transaction{}, s.txErr
	}
	return s.txResp, nil
}

func TestCreateAccountValidation(t *testing.T) {
	svc := service.New(&stubRepo{})
	err := svc.CreateAccount(context.Background(), 0, decimal.NewFromInt(10))
	if !errors.Is(err, service.ErrInvalidID) {
		t.Fatalf("expected ErrInvalidID, got %v", err)
	}

	err = svc.CreateAccount(context.Background(), 1, decimal.NewFromInt(-1))
	if !errors.Is(err, service.ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
}

func TestTransferValidation(t *testing.T) {
	svc := service.New(&stubRepo{})

	_, err := svc.Transfer(context.Background(), 1, 1, decimal.NewFromInt(10))
	if !errors.Is(err, service.ErrSameAccount) {
		t.Fatalf("expected ErrSameAccount, got %v", err)
	}

	_, err = svc.Transfer(context.Background(), 1, 2, decimal.Zero)
	if !errors.Is(err, service.ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}

	_, err = svc.Transfer(context.Background(), -1, 2, decimal.NewFromInt(10))
	if !errors.Is(err, service.ErrInvalidID) {
		t.Fatalf("expected ErrInvalidID, got %v", err)
	}
}

func TestTransferSuccess(t *testing.T) {
	want := model.Transaction{ID: 42}
	svc := service.New(&stubRepo{txResp: want})

	got, err := svc.Transfer(context.Background(), 1, 2, decimal.NewFromInt(5))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != want.ID {
		t.Fatalf("expected transaction ID %d, got %d", want.ID, got.ID)
	}
}
