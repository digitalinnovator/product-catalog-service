package domain

import (
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDiscount(t *testing.T) {
	now := time.Now()
	start := now.Add(-24 * time.Hour)
	end := now.Add(24 * time.Hour)

	tests := []struct {
		name       string
		percentage *big.Rat
		startDate  time.Time
		endDate    time.Time
		wantErr    error
	}{
		{
			name:       "valid discount",
			percentage: big.NewRat(20, 1),
			startDate:  start,
			endDate:    end,
			wantErr:    nil,
		},
		{
			name:       "100% discount",
			percentage: big.NewRat(100, 1),
			startDate:  start,
			endDate:    end,
			wantErr:    nil,
		},
		{
			name:       "nil percentage",
			percentage: nil,
			startDate:  start,
			endDate:    end,
			wantErr:    ErrInvalidDiscountPercent,
		},
		{
			name:       "zero percentage",
			percentage: big.NewRat(0, 1),
			startDate:  start,
			endDate:    end,
			wantErr:    ErrInvalidDiscountPercent,
		},
		{
			name:       "negative percentage",
			percentage: big.NewRat(-10, 1),
			startDate:  start,
			endDate:    end,
			wantErr:    ErrInvalidDiscountPercent,
		},
		{
			name:       "over 100% discount",
			percentage: big.NewRat(101, 1),
			startDate:  start,
			endDate:    end,
			wantErr:    ErrInvalidDiscountPercent,
		},
		{
			name:       "start date after end date",
			percentage: big.NewRat(20, 1),
			startDate:  end,
			endDate:    start,
			wantErr:    ErrInvalidDiscountPeriod,
		},
		{
			name:       "same start and end date",
			percentage: big.NewRat(20, 1),
			startDate:  now,
			endDate:    now,
			wantErr:    ErrInvalidDiscountPeriod,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			discount, err := NewDiscount(tt.percentage, tt.startDate, tt.endDate)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, discount)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, discount)
			}
		})
	}
}

func TestDiscount_IsValidAt(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC)

	discount, err := NewDiscount(big.NewRat(20, 1), start, end)
	require.NoError(t, err)

	tests := []struct {
		name     string
		time     time.Time
		expected bool
	}{
		{
			name:     "before start",
			time:     time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
			expected: false,
		},
		{
			name:     "at start",
			time:     start,
			expected: true,
		},
		{
			name:     "during discount",
			time:     time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC),
			expected: true,
		},
		{
			name:     "at end",
			time:     end,
			expected: true,
		},
		{
			name:     "after end",
			time:     time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, discount.IsValidAt(tt.time))
		})
	}
}

func TestDiscount_ApplyTo(t *testing.T) {
	discount, err := NewDiscount(
		big.NewRat(20, 1), // 20%
		time.Now().Add(-time.Hour),
		time.Now().Add(time.Hour),
	)
	require.NoError(t, err)

	price, _ := NewMoney(10000, 100) // $100.00

	discountedPrice, err := discount.ApplyTo(price)
	require.NoError(t, err)

	// $100 - 20% = $80
	expected, _ := NewMoney(8000, 100)
	assert.True(t, discountedPrice.Equal(expected))
	assert.Equal(t, "80.00", discountedPrice.String())
}

func TestDiscount_CalculateDiscount(t *testing.T) {
	discount, err := NewDiscount(
		big.NewRat(25, 1), // 25%
		time.Now().Add(-time.Hour),
		time.Now().Add(time.Hour),
	)
	require.NoError(t, err)

	price, _ := NewMoney(20000, 100) // $200.00

	discountAmount := discount.CalculateDiscount(price)

	// 25% of $200 = $50
	expected, _ := NewMoney(5000, 100)
	assert.True(t, discountAmount.Equal(expected))
	assert.Equal(t, "50.00", discountAmount.String())
}

func TestDiscount_IsExpired(t *testing.T) {
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	pastEnd := time.Date(2020, 12, 31, 0, 0, 0, 0, time.UTC)

	discount, err := NewDiscount(big.NewRat(10, 1), past, pastEnd)
	require.NoError(t, err)

	now := time.Now()
	assert.True(t, discount.IsExpired(now))
	assert.False(t, discount.IsExpired(past.Add(time.Hour)))
}

func TestDiscount_IsFuture(t *testing.T) {
	future := time.Now().Add(24 * time.Hour)
	futureEnd := time.Now().Add(48 * time.Hour)

	discount, err := NewDiscount(big.NewRat(10, 1), future, futureEnd)
	require.NoError(t, err)

	now := time.Now()
	assert.True(t, discount.IsFuture(now))
	assert.False(t, discount.IsFuture(future.Add(time.Hour)))
}
