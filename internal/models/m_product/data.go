package m_product

import (
	"math/big"
	"time"

	"cloud.google.com/go/spanner"
)

type Data struct {
	ProductID            string
	Name                 string
	Description          string
	Category             string
	BasePriceNumerator   int64
	BasePriceDenominator int64
	DiscountPercent      *big.Rat
	DiscountStartDate    *time.Time
	DiscountEndDate      *time.Time
	Status               string
	CreatedAt            time.Time
	UpdatedAt            time.Time
	ArchivedAt           *time.Time
}

type Model struct{}

func NewModel() *Model {
	return &Model{}
}

func (m *Model) InsertMut(data *Data) *spanner.Mutation {
	columns := []string{
		ProductID,
		Name,
		Description,
		Category,
		BasePriceNumerator,
		BasePriceDenominator,
		Status,
		CreatedAt,
		UpdatedAt,
	}

	values := []interface{}{
		data.ProductID,
		data.Name,
		data.Description,
		data.Category,
		data.BasePriceNumerator,
		data.BasePriceDenominator,
		data.Status,
		data.CreatedAt,
		data.UpdatedAt,
	}

	if data.DiscountPercent != nil {
		columns = append(columns, DiscountPercent, DiscountStartDate, DiscountEndDate)
		values = append(values, data.DiscountPercent, data.DiscountStartDate, data.DiscountEndDate)
	}

	if data.ArchivedAt != nil {
		columns = append(columns, ArchivedAt)
		values = append(values, data.ArchivedAt)
	}

	return spanner.Insert(TableName, columns, values)
}

func (m *Model) UpdateMut(productID string, updates map[string]interface{}) *spanner.Mutation {
	if len(updates) == 0 {
		return nil
	}

	columns := []string{ProductID}
	values := []interface{}{productID}

	for col, val := range updates {
		columns = append(columns, col)
		values = append(values, val)
	}

	return spanner.Update(TableName, columns, values)
}

func (m *Model) DeleteMut(productID string) *spanner.Mutation {
	return spanner.Delete(TableName, spanner.Key{productID})
}
