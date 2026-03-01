package repository

import (
	"context"
	"sync"

	"transfer_money/internal/domain"
)

// MemoryRepository implements WalletRepository in-memory (tests/demos).
type MemoryRepository struct {
	mu      sync.RWMutex
	wallets map[string]*domain.Wallet
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		wallets: make(map[string]*domain.Wallet),
	}
}

// GetByID returns a copy so callers don't mutate stored data.
func (r *MemoryRepository) GetByID(ctx context.Context, id string) (*domain.Wallet, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	w, ok := r.wallets[id]
	if !ok {
		return nil, nil
	}
	cp := *w
	return &cp, nil
}

func (r *MemoryRepository) Update(ctx context.Context, w *domain.Wallet) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *w
	r.wallets[w.ID] = &cp
	return nil
}

func (r *MemoryRepository) CreateWallet(ctx context.Context, w *domain.Wallet) error {
	return r.Update(ctx, w)
}
