package services

import (
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"product-catalog-service/internal/app/product/domain"
)

func TestPricingCalculator_CalculateEffectivePrice(t *testing.T) {
	pc := NewPricingCalculator()
	now := time.Now()

	// Create a product with base price $100
	basePrice, _ := domain.NewMoney(10000, 100)
	product, err := domain.NewProduct("test-id", "Test Product", "", "category", basePrice, now)
	require.NoError(t, err)

	// Without discount, effective price equals base price
	effectivePrice := pc.CalculateEffectivePrice(product, now)
	assert.True(t, effectivePrice.Equal(basePrice))

	// Activate product and apply discount
	_ = product.Activate(now)
	discount, _ := domain.NewDiscount(
		big.NewRat(25, 1), // 25%
		now.Add(-time.Hour),
		now.Add(24*time.Hour),
	)
	_ = product.ApplyDiscount(discount, now)

	// With 25% discount, effective price should be $75
	effectivePrice = pc.CalculateEffectivePrice(product, now)
	expected, _ := domain.NewMoney(7500, 100)
	assert.True(t, effectivePrice.Equal(expected))
}

func TestPricingCalculator_CalculateDiscountAmount(t *testing.T) {
	pc := NewPricingCalculator()
	now := time.Now()

	// Create an active product with discount
	basePrice, _ := domain.NewMoney(20000, 100) // $200
	product, _ := domain.NewProduct("test-id", "Test", "", "cat", basePrice, now)
	_ = product.Activate(now)

	discount, _ := domain.NewDiscount(
		big.NewRat(10, 1), // 10%
		now.Add(-time.Hour),
		now.Add(24*time.Hour),
	)
	_ = product.ApplyDiscount(discount, now)

	// 10% of $200 = $20
	discountAmount := pc.CalculateDiscountAmount(product, now)
	expected, _ := domain.NewMoney(2000, 100)
	assert.True(t, discountAmount.Equal(expected))
}

func TestPricingCalculator_GetPriceBreakdown(t *testing.T) {
	pc := NewPricingCalculator()
	now := time.Now()

	// Create product without discount
	basePrice, _ := domain.NewMoney(5000, 100) // $50
	product, _ := domain.NewProduct("test-id", "Test", "", "cat", basePrice, now)

	// Breakdown without discount
	breakdown := pc.GetPriceBreakdown(product, now)
	assert.True(t, breakdown.BasePrice.Equal(basePrice))
	assert.True(t, breakdown.EffectivePrice.Equal(basePrice))
	assert.True(t, breakdown.DiscountAmount.IsZero())
	assert.False(t, breakdown.HasDiscount)

	// Activate and apply 20% discount
	_ = product.Activate(now)
	discount, _ := domain.NewDiscount(
		big.NewRat(20, 1),
		now.Add(-time.Hour),
		now.Add(24*time.Hour),
	)
	_ = product.ApplyDiscount(discount, now)

	// Breakdown with discount
	breakdown = pc.GetPriceBreakdown(product, now)
	assert.True(t, breakdown.BasePrice.Equal(basePrice))
	assert.True(t, breakdown.HasDiscount)

	// $50 - 20% = $40
	expectedEffective, _ := domain.NewMoney(4000, 100)
	assert.True(t, breakdown.EffectivePrice.Equal(expectedEffective))

	// Discount amount = $10
	expectedDiscount, _ := domain.NewMoney(1000, 100)
	assert.True(t, breakdown.DiscountAmount.Equal(expectedDiscount))
}

func TestPricingCalculator_ExpiredDiscount(t *testing.T) {
	pc := NewPricingCalculator()
	now := time.Now()

	// Create product with an expired discount
	basePrice, _ := domain.NewMoney(10000, 100)
	expiredDiscount, _ := domain.NewDiscount(
		big.NewRat(50, 1),
		now.Add(-48*time.Hour),
		now.Add(-24*time.Hour), // Ended yesterday
	)

	product := domain.Reconstitute(
		"test-id",
		"Test",
		"",
		"cat",
		basePrice,
		expiredDiscount,
		domain.ProductStatusActive,
		now.Add(-72*time.Hour),
		now.Add(-24*time.Hour),
		nil,
	)

	// Effective price should be base price since discount is expired
	effectivePrice := pc.CalculateEffectivePrice(product, now)
	assert.True(t, effectivePrice.Equal(basePrice))

	// Discount amount should be zero
	discountAmount := pc.CalculateDiscountAmount(product, now)
	assert.True(t, discountAmount.IsZero())
}
