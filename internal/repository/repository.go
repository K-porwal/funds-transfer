package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/kshitijporwal/fundstransfer/internal/model"
)

var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrInsufficientFunds    = errors.New("insufficient funds")
	ErrAccountAlreadyExists = errors.New("account already exists")
)

type Repository interface {
	CreateAccount(ctx context.Context, accountID int64, initialBalance decimal.Decimal) error
	GetAccount(ctx context.Context, accountID int64) (model.Account, error)
	Transfer(ctx context.Context, sourceID, destinationID int64, amount decimal.Decimal) (model.Transaction, error)
}

type repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repo{db: db}
}

func (r *repo) CreateAccount(ctx context.Context, accountID int64, initialBalance decimal.Decimal) error {
	account := model.Account{
		ID:      accountID,
		Balance: initialBalance,
	}
	if err := r.db.WithContext(ctx).Create(&account).Error; err != nil {
		// Check for PostgreSQL unique constraint violation (duplicate key)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrAccountAlreadyExists
		}
		return fmt.Errorf("insert account: %w", err)
	}
	return nil
}

func (r *repo) GetAccount(ctx context.Context, accountID int64) (model.Account, error) {
	var account model.Account
	err := r.db.WithContext(ctx).First(&account, "account_id = ?", accountID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Account{}, ErrAccountNotFound
	}
	if err != nil {
		return model.Account{}, fmt.Errorf("select account: %w", err)
	}
	return account, nil
}

func (r *repo) Transfer(ctx context.Context, sourceID, destinationID int64, amount decimal.Decimal) (model.Transaction, error) {
	var transfer model.Transaction
	var err error
	const maxRetries = 3

	for attempt := 0; attempt <= maxRetries; attempt++ {
		err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var (
				source model.Account
				dest   model.Account
				err    error
			)

			// Lock accounts in a consistent order (lowest ID first) to avoid deadlocks
			if sourceID < destinationID {
				source, err = r.lockAccount(tx, sourceID)
				if err != nil {
					return err
				}
				dest, err = r.lockAccount(tx, destinationID)
				if err != nil {
					return err
				}
			} else if sourceID > destinationID {
				dest, err = r.lockAccount(tx, destinationID)
				if err != nil {
					return err
				}
				source, err = r.lockAccount(tx, sourceID)
				if err != nil {
					return err
				}
			} else {
				return fmt.Errorf("lock accounts: identical source and destination id %d", sourceID)
			}

			if source.Balance.LessThan(amount) {
				return ErrInsufficientFunds
			}

			source.Balance = source.Balance.Sub(amount)
			dest.Balance = dest.Balance.Add(amount)

			if err := tx.Model(&model.Account{}).
				Where("account_id = ?", source.ID).
				Update("balance", source.Balance).Error; err != nil {
				return fmt.Errorf("update source: %w", err)
			}
			if err := tx.Model(&model.Account{}).
				Where("account_id = ?", dest.ID).
				Update("balance", dest.Balance).Error; err != nil {
				return fmt.Errorf("update destination: %w", err)
			}

			transfer = model.Transaction{
				SourceAccountID:      sourceID,
				DestinationAccountID: destinationID,
				Amount:               amount,
			}
			if err := tx.Create(&transfer).Error; err != nil {
				return fmt.Errorf("insert transaction: %w", err)
			}

			return nil
		})
		if err == nil {
			return transfer, nil
		}
		if !isRetryableTransactionError(err) || attempt == maxRetries {
			return model.Transaction{}, err
		}

		// Simple exponential backoff
		sleep := time.Duration(1<<attempt) * 50 * time.Millisecond
		select {
		case <-ctx.Done():
			return model.Transaction{}, ctx.Err()
		case <-time.After(sleep):
		}
	}

	return model.Transaction{}, err
}

func (r *repo) lockAccount(tx *gorm.DB, accountID int64) (model.Account, error) {
	var account model.Account
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&account, "account_id = ?", accountID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Account{}, ErrAccountNotFound
	}
	if err != nil {
		return model.Account{}, fmt.Errorf("lock account %d: %w", accountID, err)
	}
	return account, nil
}

func isRetryableTransactionError(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "40001", "40P01":
			return true
		}
	}
	return false
}
