package service

import (
	"context"

	"github.com/ealia28/avito-merch2025internship/internal/domain"
)

type BuyRepository interface {
	GetItemByName(ctx context.Context, name string) (int64, int32, error)
	Buy(ctx context.Context, userID int64, price int32) (bool, error)
	AddToInventory(ctx context.Context, userID int64, merchID int64) error
}

type TransactionRunner interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type buyService struct {
	repo BuyRepository
	tx   TransactionRunner
}

func NewBuyService(repo BuyRepository, tx TransactionRunner) *buyService {
	return &buyService{
		repo: repo,
		tx:   tx,
	}
}

func (s *buyService) Buy(txCtx context.Context, userID int64, item string) error {
	return s.tx.Do(txCtx, func(txCtx context.Context) error {
		merchID, price, err := s.repo.GetItemByName(txCtx, item)
		if err != nil {
			return err
		}
		buySuccess, err := s.repo.Buy(txCtx, userID, price)
		if err != nil {
			return err
		}
		if !buySuccess {
			return domain.ErrInsufficientFunds
		}
		return s.repo.AddToInventory(txCtx, userID, merchID)
	})
}
