package repository

import (
	"context"
	"errors"

	"transfer_money/internal/domain"
)

var ErrFailingRepo = errors.New("failing repository: simulated failure")

// FailingRepository always returns an error (demonstrates DI / error handling).
type FailingRepository struct{}

func (FailingRepository) GetByID(ctx context.Context, id string) (*domain.Wallet, error) {
	return nil, ErrFailingRepo
}

func (FailingRepository) Update(ctx context.Context, w *domain.Wallet) error {
	return ErrFailingRepo
}
