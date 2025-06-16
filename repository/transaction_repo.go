package repository

import (
	"context"
	"entain/domain"
	"gorm.io/gorm"
)

type transactionRepo struct{}

func NewTransactionRepo() domain.TransactionRepo {
	return &transactionRepo{}
}

func (r *transactionRepo) Exists(ctx context.Context, db *gorm.DB, transactionID string) (bool, error) {
	var t domain.Transaction
	err := db.WithContext(ctx).First(&t, "transaction_id = ?", transactionID).Error
	if err == gorm.ErrRecordNotFound {
		return false, nil
	}
	return err == nil, err
}

func (r *transactionRepo) Create(ctx context.Context, db *gorm.DB, tx domain.Transaction) error {
	return db.WithContext(ctx).Create(&tx).Error
}
