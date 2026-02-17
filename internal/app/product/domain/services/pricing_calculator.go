package services

import (
	"product-catalog-service/internal/app/product/domain"
	"time"
)

type PricingCalculator struct{}

func NewPricingCalculator() *PricingCalculator {
	return &PricingCalculator{}
}

func (pc *PricingCalculator) CalculateEffectivePrice(product *domain.Product, at time.Time) *domain.Money {
	return product.EffectivePrice(at)
}

func (pc *PricingCalculator) CalculateDiscountAmount(product *domain.Product, at time.Time) *domain.Money {
	if product.Discount() == nil || !product.Discount().IsValidAt(at) {
		return domain.Zero()
	}

	return product.Discount().CalculateDiscount(product.BasePrice())
}

type PriceBreakdown struct {
	BasePrice      *domain.Money
	DiscountAmount *domain.Money
	EffectivePrice *domain.Money
	HasDiscount    bool
}

func (pc *PricingCalculator) GetPriceBreakdown(product *domain.Product, at time.Time) *PriceBreakdown {
	hasDiscount := product.HasActiveDiscount(at)

	breakdown := &PriceBreakdown{
		BasePrice:      product.BasePrice(),
		EffectivePrice: product.EffectivePrice(at),
		HasDiscount:    hasDiscount,
	}

	if hasDiscount {
		breakdown.DiscountAmount = pc.CalculateDiscountAmount(product, at)
	} else {
		breakdown.DiscountAmount = domain.Zero()
	}

	return breakdown
}
