package contracts

import (
	"context"
	"time"
)

// ProductReadModel provides read-only access to products
type ProductReadModel interface {
	GetByID(ctx context.Context, id string) (*ProductDTO, error)
	List(ctx context.Context, filter ListFilter) (*ProductListResult, error)
}

type ProductDTO struct {
	ProductID      string
	Name           string
	Description    string
	Category       string
	BasePrice      MoneyDTO
	EffectivePrice MoneyDTO
	Discount       *DiscountDTO
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type MoneyDTO struct {
	Numerator   int64
	Denominator int64
}

type DiscountDTO struct {
	Percent   string
	StartDate time.Time
	EndDate   time.Time
}

type ListFilter struct {
	Category  string
	PageSize  int
	PageToken string
}

type ProductListResult struct {
	Products      []*ProductDTO
	NextPageToken string
}
