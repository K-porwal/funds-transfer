package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/kshitijporwal/fundstransfer/internal/model"
	"github.com/kshitijporwal/fundstransfer/internal/repository"
)

var (
	ErrInvalidAmount = errors.New("amount must be greater than zero")
	ErrSameAccount   = errors.New("source and destination accounts must differ")
	ErrInvalidID     = errors.New("account id must be positive")
)

type Service interface {
	CreateAccount(ctx context.Context, accountID int64, initialBalance decimal.Decimal) error
	GetAccount(ctx context.Context, accountID int64) (model.Account, error)
	Transfer(ctx context.Context, sourceID, destinationID int64, amount decimal.Decimal) (model.Transaction, error)
}

type service struct {
	repo repository.Repository
}

func New(repo repository.Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateAccount(ctx context.Context, accountID int64, initialBalance decimal.Decimal) error {
	if accountID <= 0 {
		return ErrInvalidID
	}
	if initialBalance.IsNegative() {
		return ErrInvalidAmount
	}
	return s.repo.CreateAccount(ctx, accountID, initialBalance)
}

func (s *service) GetAccount(ctx context.Context, accountID int64) (model.Account, error) {
	if accountID <= 0 {
		return model.Account{}, ErrInvalidID
	}
	return s.repo.GetAccount(ctx, accountID)
}

func (s *service) Transfer(ctx context.Context, sourceID, destinationID int64, amount decimal.Decimal) (model.Transaction, error) {
	if sourceID <= 0 || destinationID <= 0 {
		return model.Transaction{}, ErrInvalidID
	}
	if sourceID == destinationID {
		return model.Transaction{}, ErrSameAccount
	}
	if amount.LessThanOrEqual(decimal.Zero) {
		return model.Transaction{}, ErrInvalidAmount
	}

	tx, err := s.repo.Transfer(ctx, sourceID, destinationID, amount)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("transfer: %w", err)
	}
	return tx, nil
}
