package service

import (
	"context"
	"errors"

	"transfer_money/internal/domain"
	"transfer_money/internal/repository"
)

var (
	ErrWalletNotFound = errors.New("wallet not found")
	ErrInsufficient   = errors.New("insufficient funds")
)

// WalletService depends only on WalletRepository (injected).
type WalletService struct {
	repo repository.WalletRepository
}

func NewWalletService(repo repository.WalletRepository) *WalletService {
	return &WalletService{repo: repo}
}

// Transfer: deduct from fromID, add to toID. Fails on invalid amount, missing wallet, or insufficient funds.
func (s *WalletService) Transfer(ctx context.Context, fromID, toID string, amount domain.Money) error {
	if amount.Cents() <= 0 {
		return domain.ErrInvalidAmount
	}
	from, err := s.repo.GetByID(ctx, fromID)
	if err != nil {
		return err
	}
	if from == nil {
		return ErrWalletNotFound
	}
	to, err := s.repo.GetByID(ctx, toID)
	if err != nil {
		return err
	}
	if to == nil {
		return ErrWalletNotFound
	}
	if from.Balance.LessThan(amount) {
		return ErrInsufficient
	}
	from.Balance = from.Balance.Sub(amount)
	to.Balance = to.Balance.Add(amount)
	if err := s.repo.Update(ctx, from); err != nil {
		return err
	}
	return s.repo.Update(ctx, to)
}
