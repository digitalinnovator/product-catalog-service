package domain

import (
	"math/big"
	"time"
)

// Discount represents a time-bound percentage discount
type Discount struct {
	percentage *big.Rat
	startDate  time.Time
	endDate    time.Time
}

func NewDiscount(percentage *big.Rat, startDate, endDate time.Time) (*Discount, error) {
	if percentage == nil {
		return nil, ErrInvalidDiscountPercent
	}

	zero := big.NewRat(0, 1)
	hundred := big.NewRat(100, 1)

	if percentage.Cmp(zero) <= 0 || percentage.Cmp(hundred) > 0 {
		return nil, ErrInvalidDiscountPercent
	}

	if !startDate.Before(endDate) {
		return nil, ErrInvalidDiscountPeriod
	}

	return &Discount{
		percentage: new(big.Rat).Set(percentage),
		startDate:  startDate,
		endDate:    endDate,
	}, nil
}

func (d *Discount) Percentage() *big.Rat {
	return new(big.Rat).Set(d.percentage)
}

func (d *Discount) PercentageFloat() float64 {
	f, _ := d.percentage.Float64()
	return f
}

func (d *Discount) StartDate() time.Time {
	return d.startDate
}

func (d *Discount) EndDate() time.Time {
	return d.endDate
}

func (d *Discount) IsValidAt(t time.Time) bool {
	return !t.Before(d.startDate) && !t.After(d.endDate)
}

func (d *Discount) IsExpired(t time.Time) bool {
	return t.After(d.endDate)
}

func (d *Discount) IsFuture(t time.Time) bool {
	return t.Before(d.startDate)
}

func (d *Discount) CalculateDiscount(price *Money) *Money {
	return price.MultiplyByPercent(d.percentage)
}

func (d *Discount) ApplyTo(price *Money) (*Money, error) {
	discountAmount := d.CalculateDiscount(price)
	return price.Subtract(discountAmount)
}
