package main

import (
	"context"
	"fmt"
	"log"

	"transfer_money/internal/domain"
	"transfer_money/internal/repository"
	"transfer_money/internal/service"
)

func main() {
	ctx := context.Background()
	repo := repository.NewMemoryRepository()
	svc := service.NewWalletService(repo)

	aliceBal, _ := domain.NewMoneyOrZero(10000)
	bobBal, _ := domain.NewMoneyOrZero(5000)

	_ = repo.CreateWallet(ctx, &domain.Wallet{ID: "alice-1", Owner: "alice", Balance: aliceBal})
	_ = repo.CreateWallet(ctx, &domain.Wallet{ID: "bob-1", Owner: "bob", Balance: bobBal})

	amount, _ := domain.NewMoney(2500)
	err := svc.Transfer(ctx, "alice-1", "bob-1", amount)
	if err != nil {
		log.Fatalf("Transfer failed: %v", err)
	}

	alice, _ := repo.GetByID(ctx, "alice-1")
	bob, _ := repo.GetByID(ctx, "bob-1")
	fmt.Printf("Alice: %d cents, Bob: %d cents\n", alice.Balance.Cents(), bob.Balance.Cents())
}
