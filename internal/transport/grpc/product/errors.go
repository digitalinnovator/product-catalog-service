package product

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"product-catalog-service/internal/app/product/domain"
)

func mapDomainErrorToGRPC(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, domain.ErrProductNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, domain.ErrInvalidProductName),
		errors.Is(err, domain.ErrInvalidCategory),
		errors.Is(err, domain.ErrInvalidMoneyDenominator),
		errors.Is(err, domain.ErrNegativeMoneyAmount),
		errors.Is(err, domain.ErrInvalidMoneyFormat),
		errors.Is(err, domain.ErrInvalidDiscountPercent),
		errors.Is(err, domain.ErrInvalidDiscountPeriod),
		errors.Is(err, domain.ErrInvalidInput):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, domain.ErrProductNotActive),
		errors.Is(err, domain.ErrProductAlreadyActive),
		errors.Is(err, domain.ErrProductArchived),
		errors.Is(err, domain.ErrDiscountNotActive),
		errors.Is(err, domain.ErrDiscountAlreadyExists),
		errors.Is(err, domain.ErrNoDiscountToRemove):
		return status.Error(codes.FailedPrecondition, err.Error())

	case errors.Is(err, domain.ErrProductAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())

	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
