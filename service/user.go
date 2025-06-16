package service

import (
	"context"
	"entain/domain"
	"errors"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type UserService interface {
	Process(ctx context.Context, userID uint64, req domain.TransactionRequest, sourceType string) error
	GetBalance(ctx context.Context, userID uint64) (*domain.User, error)
}

type userService struct {
	userRepo domain.UserRepository
	txRepo   domain.TransactionRepo
	db       *gorm.DB
}

func NewUserService(userRepo domain.UserRepository, txRepo domain.TransactionRepo, db *gorm.DB) UserService {
	return &userService{userRepo, txRepo, db}
}

func (s *userService) Process(ctx context.Context, userID uint64, req domain.TransactionRequest, sourceType string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		exists, err := s.txRepo.Exists(ctx, tx, req.TransactionID)
		if err != nil {
			return err
		}
		if exists {
			return errors.New("transaction already exists")
		}

		u, err := s.userRepo.FindByIDForUpdate(ctx, tx, userID)
		if err != nil {
			return err
		}

		a, err := decimal.NewFromString(req.Amount)
		if err != nil {
			return err
		}

		newBal := u.Balance
		switch req.State {
		case "win":
			newBal = newBal.Add(a)
		case "lose":
			if newBal.LessThan(a) {
				return errors.New("insufficient funds")
			}
			newBal = newBal.Sub(a)
		default:
			return errors.New("invalid state")
		}

		if err = s.txRepo.Create(ctx, tx, domain.Transaction{
			TransactionID: req.TransactionID, UserID: userID, Amount: a, State: req.State, SourceType: sourceType,
		}); err != nil {
			return err
		}
		return s.userRepo.UpdateBalance(ctx, tx, userID, newBal)
	})
}

func (s *userService) GetBalance(ctx context.Context, userID uint64) (*domain.User, error) {
	return s.userRepo.FindByID(ctx, s.db, userID)
}
