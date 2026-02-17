package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"product-catalog-service/internal/app/product/usecases/activate_product"
	"product-catalog-service/internal/app/product/usecases/apply_discount"
	pb "product-catalog-service/proto/product/v1"
)

func (h *Handler) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.UpdateProductReply, error) {
	if err := validateUpdateRequest(req); err != nil {
		return nil, err
	}

	if err := h.commands.UpdateProduct.Execute(ctx, mapToUpdateProductRequest(req)); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.UpdateProductReply{}, nil
}

func (h *Handler) ActivateProduct(ctx context.Context, req *pb.ActivateProductRequest) (*pb.ActivateProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.commands.ActivateProduct.Activate(ctx, activate_product.ActivateRequest{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.ActivateProductReply{}, nil
}

func (h *Handler) DeactivateProduct(ctx context.Context, req *pb.DeactivateProductRequest) (*pb.DeactivateProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.commands.ActivateProduct.Deactivate(ctx, activate_product.DeactivateRequest{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.DeactivateProductReply{}, nil
}

func (h *Handler) ArchiveProduct(ctx context.Context, req *pb.ArchiveProductRequest) (*pb.ArchiveProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.commands.ActivateProduct.Archive(ctx, activate_product.ArchiveRequest{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.ArchiveProductReply{}, nil
}

func (h *Handler) ApplyDiscount(ctx context.Context, req *pb.ApplyDiscountRequest) (*pb.ApplyDiscountReply, error) {
	if err := validateApplyDiscountRequest(req); err != nil {
		return nil, err
	}

	appReq, err := mapToApplyDiscountRequest(req)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.commands.ApplyDiscount.Apply(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.ApplyDiscountReply{}, nil
}

func (h *Handler) RemoveDiscount(ctx context.Context, req *pb.RemoveDiscountRequest) (*pb.RemoveDiscountReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.commands.ApplyDiscount.Remove(ctx, apply_discount.RemoveRequest{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.RemoveDiscountReply{}, nil
}

func validateUpdateRequest(req *pb.UpdateProductRequest) error {
	if req.ProductId == "" {
		return status.Error(codes.InvalidArgument, "product_id is required")
	}
	return nil
}

func validateApplyDiscountRequest(req *pb.ApplyDiscountRequest) error {
	if req.ProductId == "" {
		return status.Error(codes.InvalidArgument, "product_id is required")
	}
	if req.DiscountPercent == "" {
		return status.Error(codes.InvalidArgument, "discount_percent is required")
	}
	if req.StartDate == nil {
		return status.Error(codes.InvalidArgument, "start_date is required")
	}
	if req.EndDate == nil {
		return status.Error(codes.InvalidArgument, "end_date is required")
	}
	return nil
}
