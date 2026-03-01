package domain

// Wallet: ID, owner, balance (cents via Money).
type Wallet struct {
	ID      string
	Owner   string
	Balance Money
}
