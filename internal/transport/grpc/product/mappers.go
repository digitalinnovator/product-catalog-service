package product

import (
	"math/big"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/usecases/apply_discount"
	"product-catalog-service/internal/app/product/usecases/create_product"
	"product-catalog-service/internal/app/product/usecases/update_product"
	pb "product-catalog-service/proto/product/v1"
)

func mapToCreateProductRequest(req *pb.CreateProductRequest) create_product.Request {
	var num, denom int64 = 0, 1
	if req.BasePrice != nil {
		num = req.BasePrice.Numerator
		denom = req.BasePrice.Denominator
		if denom == 0 {
			denom = 1
		}
	}

	return create_product.Request{
		Name:                 req.Name,
		Description:          req.Description,
		Category:             req.Category,
		BasePriceNumerator:   num,
		BasePriceDenominator: denom,
	}
}

func mapToUpdateProductRequest(req *pb.UpdateProductRequest) update_product.Request {
	appReq := update_product.Request{
		ProductID: req.ProductId,
	}

	if req.Name != nil {
		appReq.Name = req.Name
	}
	if req.Description != nil {
		appReq.Description = req.Description
	}
	if req.Category != nil {
		appReq.Category = req.Category
	}

	return appReq
}

func mapToApplyDiscountRequest(req *pb.ApplyDiscountRequest) (apply_discount.ApplyRequest, error) {
	percent := new(big.Rat)
	if _, ok := percent.SetString(req.DiscountPercent); !ok {
		percent.SetFloat64(0)
	}

	var startDate, endDate time.Time
	if req.StartDate != nil {
		startDate = req.StartDate.AsTime()
	}
	if req.EndDate != nil {
		endDate = req.EndDate.AsTime()
	}

	return apply_discount.ApplyRequest{
		ProductID:       req.ProductId,
		DiscountPercent: percent,
		StartDate:       startDate,
		EndDate:         endDate,
	}, nil
}

func mapProductDTOToProto(dto *contracts.ProductDTO) *pb.Product {
	if dto == nil {
		return nil
	}

	product := &pb.Product{
		ProductId:   dto.ProductID,
		Name:        dto.Name,
		Description: dto.Description,
		Category:    dto.Category,
		BasePrice: &pb.Money{
			Numerator:   dto.BasePrice.Numerator,
			Denominator: dto.BasePrice.Denominator,
		},
		EffectivePrice: &pb.Money{
			Numerator:   dto.EffectivePrice.Numerator,
			Denominator: dto.EffectivePrice.Denominator,
		},
		Status:    dto.Status,
		CreatedAt: timestamppb.New(dto.CreatedAt),
		UpdatedAt: timestamppb.New(dto.UpdatedAt),
	}

	if dto.Discount != nil {
		product.Discount = &pb.Discount{
			Percent:   dto.Discount.Percent,
			StartDate: timestamppb.New(dto.Discount.StartDate),
			EndDate:   timestamppb.New(dto.Discount.EndDate),
		}
	}

	return product
}

func mapProductListToProto(result *contracts.ProductListResult) *pb.ListProductsReply {
	if result == nil {
		return &pb.ListProductsReply{}
	}

	products := make([]*pb.Product, 0, len(result.Products))
	for _, dto := range result.Products {
		products = append(products, mapProductDTOToProto(dto))
	}

	return &pb.ListProductsReply{
		Products:      products,
		NextPageToken: result.NextPageToken,
	}
}
