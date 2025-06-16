package domain

import (
	"context"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"time"
)

type User struct {
	ID        uint64          `gorm:"primaryKey" json:"id"`
	Balance   decimal.Decimal `gorm:"type:numeric(20,2);not null"`
	CreatedAt time.Time       `gorm:"createdAt" json:"created_at"`
	UpdatedAt *time.Time      `gorm:"updatedAt" json:"updated_at"`
}

type UserRepository interface {
	FindByID(ctx context.Context, db *gorm.DB, id uint64) (*User, error)
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, id uint64) (*User, error)
	UpdateBalance(ctx context.Context, db *gorm.DB, id uint64, balance decimal.Decimal) error
}
