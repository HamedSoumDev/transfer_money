package domain

import "errors"

var (
	ErrInvalidAmount = errors.New("amount must be positive")
)

// Money is amount in smallest unit (cents) to avoid floating-point issues.
type Money struct {
	cents int64
}

// NewMoney validates and creates Money for transfers; rejects zero or negative.
func NewMoney(cents int64) (Money, error) {
	if cents <= 0 {
		return Money{}, ErrInvalidAmount
	}
	return Money{cents: cents}, nil
}

// NewMoneyOrZero for balances (allows zero, e.g. new wallet).
func NewMoneyOrZero(cents int64) (Money, error) {
	if cents < 0 {
		return Money{}, ErrInvalidAmount
	}
	return Money{cents: cents}, nil
}

func (m Money) Cents() int64 { return m.cents }

func (m Money) Add(other Money) Money {
	return Money{cents: m.cents + other.cents}
}

// Sub: caller must ensure m >= other.
func (m Money) Sub(other Money) Money {
	return Money{cents: m.cents - other.cents}
}

func (m Money) LessThan(other Money) bool {
	return m.cents < other.cents
}
