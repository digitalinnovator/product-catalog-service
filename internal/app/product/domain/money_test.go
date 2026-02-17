package domain

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name        string
		numerator   int64
		denominator int64
		wantErr     error
	}{
		{
			name:        "valid money",
			numerator:   1999,
			denominator: 100,
			wantErr:     nil,
		},
		{
			name:        "zero amount",
			numerator:   0,
			denominator: 1,
			wantErr:     nil,
		},
		{
			name:        "zero denominator",
			numerator:   100,
			denominator: 0,
			wantErr:     ErrInvalidMoneyDenominator,
		},
		{
			name:        "negative amount",
			numerator:   -100,
			denominator: 1,
			wantErr:     ErrNegativeMoneyAmount,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money, err := NewMoney(tt.numerator, tt.denominator)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, money)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, money)
			}
		})
	}
}

func TestMoney_Add(t *testing.T) {
	m1, _ := NewMoney(1000, 100) // $10.00
	m2, _ := NewMoney(500, 100)  // $5.00

	result := m1.Add(m2)

	// $10 + $5 = $15
	expected, _ := NewMoney(1500, 100)
	assert.True(t, result.Equal(expected))
	assert.Equal(t, "15.00", result.String())
}

func TestMoney_Subtract(t *testing.T) {
	m1, _ := NewMoney(1000, 100) // $10.00
	m2, _ := NewMoney(300, 100)  // $3.00

	result, err := m1.Subtract(m2)
	require.NoError(t, err)

	// $10 - $3 = $7
	expected, _ := NewMoney(700, 100)
	assert.True(t, result.Equal(expected))
	assert.Equal(t, "7.00", result.String())
}

func TestMoney_SubtractNegativeResult(t *testing.T) {
	m1, _ := NewMoney(300, 100)  // $3.00
	m2, _ := NewMoney(1000, 100) // $10.00

	_, err := m1.Subtract(m2)
	assert.ErrorIs(t, err, ErrNegativeMoneyAmount)
}

func TestMoney_MultiplyByPercent(t *testing.T) {
	price, _ := NewMoney(10000, 100) // $100.00
	percent := big.NewRat(20, 1)     // 20%

	result := price.MultiplyByPercent(percent)

	// 20% of $100 = $20
	expected, _ := NewMoney(2000, 100)
	assert.True(t, result.Equal(expected))
	assert.Equal(t, "20.00", result.String())
}

func TestMoney_Equal(t *testing.T) {
	m1, _ := NewMoney(1000, 100)
	m2, _ := NewMoney(1000, 100)
	m3, _ := NewMoney(2000, 200) // Same value, different representation

	assert.True(t, m1.Equal(m2))
	assert.True(t, m1.Equal(m3))
}

func TestMoney_GreaterThan(t *testing.T) {
	m1, _ := NewMoney(1000, 100)
	m2, _ := NewMoney(500, 100)

	assert.True(t, m1.GreaterThan(m2))
	assert.False(t, m2.GreaterThan(m1))
}

func TestMoney_IsZero(t *testing.T) {
	zero := Zero()
	nonZero, _ := NewMoney(100, 1)

	assert.True(t, zero.IsZero())
	assert.False(t, nonZero.IsZero())
}

func TestMoney_String(t *testing.T) {
	m, _ := NewMoney(1999, 100)
	assert.Equal(t, "19.99", m.String())
}
