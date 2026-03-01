package service

import (
	"context"
	"testing"

	"transfer_money/internal/domain"
	"transfer_money/internal/repository"
)

func TestTransfer_Success(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemoryRepository()
	svc := NewWalletService(repo)

	bal, _ := domain.NewMoneyOrZero(10000)
	from := &domain.Wallet{ID: "w1", Owner: "alice", Balance: bal}
	to := &domain.Wallet{ID: "w2", Owner: "bob", Balance: domain.Money{}}
	_ = repo.CreateWallet(ctx, from)
	_ = repo.CreateWallet(ctx, to)

	amount, _ := domain.NewMoney(2500)
	err := svc.Transfer(ctx, "w1", "w2", amount)
	if err != nil {
		t.Fatalf("Transfer: %v", err)
	}

	from2, _ := repo.GetByID(ctx, "w1")
	to2, _ := repo.GetByID(ctx, "w2")
	if from2.Balance.Cents() != 7500 {
		t.Errorf("from balance = %d, want 7500", from2.Balance.Cents())
	}
	if to2.Balance.Cents() != 2500 {
		t.Errorf("to balance = %d, want 2500", to2.Balance.Cents())
	}
}

func TestTransfer_InsufficientFunds(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemoryRepository()
	svc := NewWalletService(repo)

	bal, _ := domain.NewMoneyOrZero(1000)
	from := &domain.Wallet{ID: "w1", Owner: "alice", Balance: bal}
	to := &domain.Wallet{ID: "w2", Owner: "bob", Balance: domain.Money{}}
	_ = repo.CreateWallet(ctx, from)
	_ = repo.CreateWallet(ctx, to)

	amount, _ := domain.NewMoney(2000)
	err := svc.Transfer(ctx, "w1", "w2", amount)
	if err != ErrInsufficient {
		t.Fatalf("Transfer: got %v, want ErrInsufficient", err)
	}

	from2, _ := repo.GetByID(ctx, "w1")
	if from2.Balance.Cents() != 1000 {
		t.Errorf("balance should be unchanged: got %d", from2.Balance.Cents())
	}
}

func TestTransfer_InvalidAmount(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemoryRepository()
	svc := NewWalletService(repo)

	// Zero allowed for balance (NewMoneyOrZero) but Transfer rejects it.
	amount, _ := domain.NewMoneyOrZero(0)
	err := svc.Transfer(ctx, "w1", "w2", amount)
	if err != domain.ErrInvalidAmount {
		t.Fatalf("Transfer: got %v, want ErrInvalidAmount", err)
	}
}

func TestTransfer_WalletNotFound(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemoryRepository()
	_ = repo.CreateWallet(ctx, &domain.Wallet{ID: "w1", Owner: "alice", Balance: domain.Money{}})
	svc := NewWalletService(repo)

	amount, _ := domain.NewMoney(100)
	err := svc.Transfer(ctx, "w1", "missing", amount)
	if err != ErrWalletNotFound {
		t.Fatalf("Transfer: got %v, want ErrWalletNotFound", err)
	}
	err = svc.Transfer(ctx, "missing", "w1", amount)
	if err != ErrWalletNotFound {
		t.Fatalf("Transfer: got %v, want ErrWalletNotFound", err)
	}
}

// TestTransfer_WithFailingRepository: same service with different repo (DI).
func TestTransfer_WithFailingRepository(t *testing.T) {
	ctx := context.Background()
	repo := &repository.FailingRepository{}
	svc := NewWalletService(repo)

	amount, _ := domain.NewMoney(100)
	err := svc.Transfer(ctx, "w1", "w2", amount)
	if err != repository.ErrFailingRepo {
		t.Fatalf("Transfer with failing repo: got %v, want ErrFailingRepo", err)
	}
}
