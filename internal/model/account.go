package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type Account struct {
	ID        int64           `gorm:"primaryKey;column:account_id"`
	Balance   decimal.Decimal `gorm:"type:numeric(20,5);not null;check:balance >= 0"`
	CreatedAt time.Time       `gorm:"autoCreateTime"`
	UpdatedAt time.Time       `gorm:"autoUpdateTime"`
}

func (Account) TableName() string {
	return "accounts"
}

type Transaction struct {
	ID                   int64           `gorm:"primaryKey"`
	SourceAccountID      int64           `gorm:"column:source_account_id;not null;index:idx_transactions_source"`
	DestinationAccountID int64           `gorm:"column:destination_account_id;not null;index:idx_transactions_destination"`
	Amount               decimal.Decimal `gorm:"type:numeric(20,5);not null;check:amount > 0"`
	CreatedAt            time.Time       `gorm:"autoCreateTime"`
}

func (Transaction) TableName() string {
	return "transactions"
}
