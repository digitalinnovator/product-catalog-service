package list_products

import (
	"context"

	"product-catalog-service/internal/app/product/contracts"
)

type Request struct {
	Category  string
	PageSize  int
	PageToken string
}

type Query struct {
	readModel contracts.ProductReadModel
}

func NewQuery(readModel contracts.ProductReadModel) *Query {
	return &Query{
		readModel: readModel,
	}
}

func (q *Query) Execute(ctx context.Context, req Request) (*contracts.ProductListResult, error) {
	filter := contracts.ListFilter{
		Category:  req.Category,
		PageSize:  req.PageSize,
		PageToken: req.PageToken,
	}

	return q.readModel.List(ctx, filter)
}
