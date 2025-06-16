package domain

import (
	"context"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"time"
)

type TransactionRequest struct {
	State         string `json:"state" binding:"required,oneof=win lose"`
	Amount        string `json:"amount" binding:"required"`
	TransactionID string `json:"transactionId" binding:"required"`
}

type BalanceResponse struct {
	UserID  uint64 `json:"userId"`
	Balance string `json:"balance"`
}

type Transaction struct {
	ID            uint64          `gorm:"primaryKey;autoIncrement" json:"id"`
	TransactionID string          `gorm:"type:varchar(100);uniqueIndex;not null" json:"transaction_id"`
	Amount        decimal.Decimal `gorm:"type:numeric(20,2);not null" json:"amount"`
	State         string          `gorm:"type:varchar(10);not null" json:"state"`
	SourceType    string          `gorm:"type:varchar(50);not null" json:"source_type"`
	UserID        uint64          `gorm:"not null;index" json:"user_id"`
	CreatedAt     time.Time       `gorm:"autoCreateTime" json:"created_at"`
}

type TransactionRepo interface {
	Exists(ctx context.Context, db *gorm.DB, id string) (bool, error)
	Create(ctx context.Context, db *gorm.DB, tx Transaction) error
}
