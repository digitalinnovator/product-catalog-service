package domain

import (
	"errors"
	"math/big"
)

// Money represents monetary values using rational numbers for precision
type Money struct {
	amount *big.Rat
}

func NewMoney(numerator, denominator int64) (*Money, error) {
	if denominator == 0 {
		return nil, ErrInvalidMoneyDenominator
	}
	if numerator < 0 {
		return nil, ErrNegativeMoneyAmount
	}

	amount := big.NewRat(numerator, denominator)
	return &Money{amount: amount}, nil
}

func NewMoneyFromRat(amount *big.Rat) (*Money, error) {
	if amount == nil {
		return nil, errors.New("amount cannot be nil")
	}
	if amount.Sign() < 0 {
		return nil, ErrNegativeMoneyAmount
	}
	return &Money{amount: new(big.Rat).Set(amount)}, nil
}

func Zero() *Money {
	return &Money{amount: big.NewRat(0, 1)}
}

func (m *Money) Amount() *big.Rat {
	return new(big.Rat).Set(m.amount)
}

func (m *Money) Numerator() int64 {
	return m.amount.Num().Int64()
}

func (m *Money) Denominator() int64 {
	return m.amount.Denom().Int64()
}

func (m *Money) Add(other *Money) *Money {
	result := new(big.Rat).Add(m.amount, other.amount)
	return &Money{amount: result}
}

func (m *Money) Subtract(other *Money) (*Money, error) {
	result := new(big.Rat).Sub(m.amount, other.amount)
	if result.Sign() < 0 {
		return nil, ErrNegativeMoneyAmount
	}
	return &Money{amount: result}, nil
}

func (m *Money) MultiplyByPercent(percent *big.Rat) *Money {
	decimal := new(big.Rat).Quo(percent, big.NewRat(100, 1))
	result := new(big.Rat).Mul(m.amount, decimal)
	return &Money{amount: result}
}

func (m *Money) IsZero() bool {
	return m.amount.Sign() == 0
}

func (m *Money) Equal(other *Money) bool {
	if other == nil {
		return false
	}
	return m.amount.Cmp(other.amount) == 0
}

func (m *Money) GreaterThan(other *Money) bool {
	return m.amount.Cmp(other.amount) > 0
}

func (m *Money) String() string {
	return m.amount.FloatString(2)
}
