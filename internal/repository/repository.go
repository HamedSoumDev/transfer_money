package repository

import (
	"context"

	"transfer_money/internal/domain"
)

// WalletRepository defines persistence for wallets. The service depends only on this interface.
type WalletRepository interface {
	GetByID(ctx context.Context, id string) (*domain.Wallet, error)
	Update(ctx context.Context, w *domain.Wallet) error
}
