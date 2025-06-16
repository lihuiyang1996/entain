package repository

import (
	"context"
	"entain/domain"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type userRepo struct{}

func NewUserRepo() domain.UserRepository {
	return &userRepo{}
}

func (r *userRepo) FindByID(ctx context.Context, db *gorm.DB, id uint64) (*domain.User, error) {
	var u domain.User
	if err := db.WithContext(ctx).First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepo) FindByIDForUpdate(ctx context.Context, db *gorm.DB, id uint64) (*domain.User, error) {
	var user domain.User
	if err := db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) UpdateBalance(ctx context.Context, db *gorm.DB, id uint64, balance decimal.Decimal) error {
	return db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", id).Update("balance", balance).Error
}
