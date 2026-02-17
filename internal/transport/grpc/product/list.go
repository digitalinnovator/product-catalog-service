package product

import (
	"context"

	"product-catalog-service/internal/app/product/queries/list_products"
	pb "product-catalog-service/proto/product/v1"
)

func (h *Handler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsReply, error) {
	result, err := h.queries.ListProducts.Execute(ctx, list_products.Request{
		Category:  req.Category,
		PageSize:  int(req.PageSize),
		PageToken: req.PageToken,
	})
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return mapProductListToProto(result), nil
}
