package validation

import (
	"errors"
	"strconv"

	"github.com/shopspring/decimal"
)

var (
	ErrInvalidJSONPayload    = errors.New("invalid JSON payload")
	ErrInvalidAccountID      = errors.New("account_id must be a positive integer")
	ErrInvalidAmount         = errors.New("amount must be a positive decimal value")
	ErrSameAccountIdentifier = errors.New("source_account_id and destination_account_id must differ")
)

func ValidateAccountID(id int64) error {
	if id <= 0 {
		return ErrInvalidAccountID
	}
	return nil
}

func ParseAccountIDParam(param string) (int64, error) {
	id, err := strconv.ParseInt(param, 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidAccountID
	}
	return id, nil
}

func ParseAmount(raw string) (decimal.Decimal, error) {
	amount, err := decimal.NewFromString(raw)
	if err != nil || amount.LessThanOrEqual(decimal.Zero) {
		return decimal.Decimal{}, ErrInvalidAmount
	}
	return amount, nil
}

func ParseInitialBalance(raw string) (decimal.Decimal, error) {
	balance, err := decimal.NewFromString(raw)
	if err != nil || balance.IsNegative() {
		return decimal.Decimal{}, ErrInvalidAmount
	}
	return balance, nil
}

func ValidateDistinctAccounts(sourceID, destinationID int64) error {
	if sourceID == destinationID {
		return ErrSameAccountIdentifier
	}
	return nil
}
