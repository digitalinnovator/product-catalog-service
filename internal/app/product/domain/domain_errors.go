package domain

import "errors"

var (
	ErrProductNotFound      = errors.New("product not found")
	ErrProductNotActive     = errors.New("product is not active")
	ErrProductAlreadyActive = errors.New("product is already active")
	ErrProductArchived      = errors.New("product is archived")
	ErrProductAlreadyExists = errors.New("product already exists")
	ErrInvalidProductName   = errors.New("invalid product name")
	ErrInvalidCategory      = errors.New("invalid category")

	ErrInvalidMoneyDenominator = errors.New("money denominator cannot be zero")
	ErrNegativeMoneyAmount     = errors.New("money amount cannot be negative")
	ErrInvalidMoneyFormat      = errors.New("invalid money format")

	ErrInvalidDiscountPercent = errors.New("discount percentage must be between 0 and 100")
	ErrInvalidDiscountPeriod  = errors.New("discount start date must be before end date")
	ErrDiscountNotActive      = errors.New("discount is not active at the current time")
	ErrDiscountAlreadyExists  = errors.New("product already has an active discount")
	ErrNoDiscountToRemove     = errors.New("product has no discount to remove")

	ErrInvalidInput = errors.New("invalid input")
)
