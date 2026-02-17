package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "product-catalog-service/proto/product/v1"
)

func (h *Handler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductReply, error) {
	if err := validateCreateRequest(req); err != nil {
		return nil, err
	}

	productID, err := h.commands.CreateProduct.Execute(ctx, mapToCreateProductRequest(req))
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.CreateProductReply{ProductId: productID}, nil
}

func validateCreateRequest(req *pb.CreateProductRequest) error {
	if req.Name == "" {
		return status.Error(codes.InvalidArgument, "name is required")
	}
	if req.Category == "" {
		return status.Error(codes.InvalidArgument, "category is required")
	}
	if req.BasePrice == nil {
		return status.Error(codes.InvalidArgument, "base_price is required")
	}
	if req.BasePrice.Denominator == 0 {
		return status.Error(codes.InvalidArgument, "base_price denominator cannot be zero")
	}
	return nil
}
