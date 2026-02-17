package domain

import (
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProduct(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(1999, 100)

	tests := []struct {
		name        string
		productName string
		description string
		category    string
		basePrice   *Money
		wantErr     error
	}{
		{
			name:        "valid product",
			productName: "Test Product",
			description: "A test description",
			category:    "electronics",
			basePrice:   price,
			wantErr:     nil,
		},
		{
			name:        "empty name",
			productName: "",
			description: "Description",
			category:    "test",
			basePrice:   price,
			wantErr:     ErrInvalidProductName,
		},
		{
			name:        "whitespace only name",
			productName: "   ",
			description: "Description",
			category:    "test",
			basePrice:   price,
			wantErr:     ErrInvalidProductName,
		},
		{
			name:        "empty category",
			productName: "Product",
			description: "Description",
			category:    "",
			basePrice:   price,
			wantErr:     ErrInvalidCategory,
		},
		{
			name:        "nil base price uses zero",
			productName: "Product",
			description: "Description",
			category:    "test",
			basePrice:   nil,
			wantErr:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			product, err := NewProduct("test-id", tt.productName, tt.description, tt.category, tt.basePrice, now)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, product)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, product)
				assert.Equal(t, ProductStatusDraft, product.Status())
				assert.Len(t, product.DomainEvents(), 1)
			}
		})
	}
}

func TestProduct_Update(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(1000, 100)
	product, _ := NewProduct("id", "Original", "Original desc", "category", price, now)
	product.ClearEvents()

	newName := "Updated Name"
	newDesc := "Updated description"

	err := product.Update(&newName, &newDesc, nil, now.Add(time.Hour))
	require.NoError(t, err)

	assert.Equal(t, "Updated Name", product.Name())
	assert.Equal(t, "Updated description", product.Description())
	assert.Equal(t, "category", product.Category()) // Unchanged
	assert.True(t, product.Changes().Dirty(FieldName))
	assert.True(t, product.Changes().Dirty(FieldDescription))
	assert.False(t, product.Changes().Dirty(FieldCategory))
	assert.Len(t, product.DomainEvents(), 1)
}

func TestProduct_Update_NoChanges(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(1000, 100)
	product, _ := NewProduct("id", "Name", "Description", "category", price, now)
	product.ClearEvents()

	// Update with same values
	sameName := "Name"
	err := product.Update(&sameName, nil, nil, now.Add(time.Hour))
	require.NoError(t, err)

	assert.False(t, product.Changes().HasChanges())
	assert.Len(t, product.DomainEvents(), 0)
}

func TestProduct_Activate(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(1000, 100)
	product, _ := NewProduct("id", "Name", "", "category", price, now)
	product.ClearEvents()

	err := product.Activate(now.Add(time.Hour))
	require.NoError(t, err)

	assert.Equal(t, ProductStatusActive, product.Status())
	assert.True(t, product.IsActive())
	assert.True(t, product.Changes().Dirty(FieldStatus))
	assert.Len(t, product.DomainEvents(), 1)
}

func TestProduct_Activate_AlreadyActive(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(1000, 100)
	product, _ := NewProduct("id", "Name", "", "category", price, now)
	_ = product.Activate(now)

	err := product.Activate(now.Add(time.Hour))
	assert.ErrorIs(t, err, ErrProductAlreadyActive)
}

func TestProduct_Deactivate(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(1000, 100)
	product, _ := NewProduct("id", "Name", "", "category", price, now)
	_ = product.Activate(now)
	product.ClearEvents()
	product.Changes().Clear()

	err := product.Deactivate(now.Add(time.Hour))
	require.NoError(t, err)

	assert.Equal(t, ProductStatusInactive, product.Status())
	assert.False(t, product.IsActive())
	assert.Len(t, product.DomainEvents(), 1)
}

func TestProduct_Deactivate_NotActive(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(1000, 100)
	product, _ := NewProduct("id", "Name", "", "category", price, now)

	err := product.Deactivate(now.Add(time.Hour))
	assert.ErrorIs(t, err, ErrProductNotActive)
}

func TestProduct_Archive(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(1000, 100)
	product, _ := NewProduct("id", "Name", "", "category", price, now)
	product.ClearEvents()

	archiveTime := now.Add(time.Hour)
	err := product.Archive(archiveTime)
	require.NoError(t, err)

	assert.Equal(t, ProductStatusArchived, product.Status())
	assert.True(t, product.IsArchived())
	assert.NotNil(t, product.ArchivedAt())
	assert.Equal(t, archiveTime, *product.ArchivedAt())
	assert.Len(t, product.DomainEvents(), 1)
}

func TestProduct_Archive_AlreadyArchived(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(1000, 100)
	product, _ := NewProduct("id", "Name", "", "category", price, now)
	_ = product.Archive(now)

	err := product.Archive(now.Add(time.Hour))
	assert.ErrorIs(t, err, ErrProductArchived)
}

func TestProduct_ApplyDiscount(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(10000, 100) // $100
	product, _ := NewProduct("id", "Name", "", "category", price, now)
	_ = product.Activate(now)
	product.ClearEvents()
	product.Changes().Clear()

	discount, _ := NewDiscount(
		big.NewRat(20, 1),
		now.Add(-time.Hour),
		now.Add(time.Hour*24),
	)

	err := product.ApplyDiscount(discount, now)
	require.NoError(t, err)

	assert.NotNil(t, product.Discount())
	assert.True(t, product.HasActiveDiscount(now))
	assert.True(t, product.Changes().Dirty(FieldDiscount))
	assert.Len(t, product.DomainEvents(), 1)
}

func TestProduct_ApplyDiscount_NotActive(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(10000, 100)
	product, _ := NewProduct("id", "Name", "", "category", price, now)

	discount, _ := NewDiscount(
		big.NewRat(20, 1),
		now.Add(-time.Hour),
		now.Add(time.Hour*24),
	)

	err := product.ApplyDiscount(discount, now)
	assert.ErrorIs(t, err, ErrProductNotActive)
}

func TestProduct_ApplyDiscount_ExpiredDiscount(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(10000, 100)
	product, _ := NewProduct("id", "Name", "", "category", price, now)
	_ = product.Activate(now)

	// Create an expired discount (this would fail NewDiscount in normal circumstances,
	// but we test the domain logic)
	discount, _ := NewDiscount(
		big.NewRat(20, 1),
		now.Add(-48*time.Hour),
		now.Add(-24*time.Hour),
	)

	err := product.ApplyDiscount(discount, now)
	assert.ErrorIs(t, err, ErrInvalidDiscountPeriod)
}

func TestProduct_RemoveDiscount(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(10000, 100)
	product, _ := NewProduct("id", "Name", "", "category", price, now)
	_ = product.Activate(now)

	discount, _ := NewDiscount(
		big.NewRat(20, 1),
		now.Add(-time.Hour),
		now.Add(time.Hour*24),
	)
	_ = product.ApplyDiscount(discount, now)
	product.ClearEvents()
	product.Changes().Clear()

	err := product.RemoveDiscount(now)
	require.NoError(t, err)

	assert.Nil(t, product.Discount())
	assert.False(t, product.HasActiveDiscount(now))
	assert.True(t, product.Changes().Dirty(FieldDiscount))
	assert.Len(t, product.DomainEvents(), 1)
}

func TestProduct_RemoveDiscount_NoDiscount(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(10000, 100)
	product, _ := NewProduct("id", "Name", "", "category", price, now)

	err := product.RemoveDiscount(now)
	assert.ErrorIs(t, err, ErrNoDiscountToRemove)
}

func TestProduct_EffectivePrice(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(10000, 100) // $100
	product, _ := NewProduct("id", "Name", "", "category", price, now)
	_ = product.Activate(now)

	// Without discount
	effectivePrice := product.EffectivePrice(now)
	assert.True(t, effectivePrice.Equal(price))

	// With discount
	discount, _ := NewDiscount(
		big.NewRat(25, 1), // 25%
		now.Add(-time.Hour),
		now.Add(time.Hour*24),
	)
	_ = product.ApplyDiscount(discount, now)

	effectivePrice = product.EffectivePrice(now)
	expected, _ := NewMoney(7500, 100) // $75
	assert.True(t, effectivePrice.Equal(expected))
}

func TestProduct_EffectivePrice_ExpiredDiscount(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(10000, 100) // $100

	// Create product with a discount that's now expired
	discount, _ := NewDiscount(
		big.NewRat(25, 1),
		now.Add(-48*time.Hour),
		now.Add(-24*time.Hour), // Ended yesterday
	)

	product := Reconstitute(
		"id",
		"Name",
		"",
		"category",
		price,
		discount,
		ProductStatusActive,
		now.Add(-72*time.Hour),
		now.Add(-24*time.Hour),
		nil,
	)

	// Effective price should be base price since discount is expired
	effectivePrice := product.EffectivePrice(now)
	assert.True(t, effectivePrice.Equal(price))
}

func TestProduct_OperationsOnArchivedProduct(t *testing.T) {
	now := time.Now()
	price, _ := NewMoney(1000, 100)
	product, _ := NewProduct("id", "Name", "", "category", price, now)
	_ = product.Archive(now)

	// Try to update
	newName := "New Name"
	err := product.Update(&newName, nil, nil, now)
	assert.ErrorIs(t, err, ErrProductArchived)

	// Try to activate
	err = product.Activate(now)
	assert.ErrorIs(t, err, ErrProductArchived)

	// Try to apply discount
	discount, _ := NewDiscount(big.NewRat(10, 1), now, now.Add(time.Hour))
	err = product.ApplyDiscount(discount, now)
	assert.ErrorIs(t, err, ErrProductArchived)
}
