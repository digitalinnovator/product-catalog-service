package repo

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"

	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/models/m_outbox"
	"product-catalog-service/internal/models/m_product"
	"product-catalog-service/internal/pkg/clock"
)

// ProductRepo implements ProductRepository for Spanner
type ProductRepo struct {
	client       *spanner.Client
	productModel *m_product.Model
	clock        clock.Clock
}

func NewProductRepo(client *spanner.Client, clk clock.Clock) *ProductRepo {
	return &ProductRepo{
		client:       client,
		productModel: m_product.NewModel(),
		clock:        clk,
	}
}

func (r *ProductRepo) FindByID(ctx context.Context, id string) (*domain.Product, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.TableName, spanner.Key{id}, m_product.AllFields())
	if err != nil {
		if spanner.ErrCode(err) == 5 { // NOT_FOUND
			return nil, domain.ErrProductNotFound
		}
		return nil, fmt.Errorf("failed to read product: %w", err)
	}

	return r.rowToProduct(row)
}

func (r *ProductRepo) rowToProduct(row *spanner.Row) (*domain.Product, error) {
	var (
		productID            string
		name                 string
		description          spanner.NullString
		category             string
		basePriceNumerator   int64
		basePriceDenominator int64
		discountPercent      spanner.NullNumeric
		discountStartDate    spanner.NullTime
		discountEndDate      spanner.NullTime
		status               string
		createdAt            time.Time
		updatedAt            time.Time
		archivedAt           spanner.NullTime
	)

	err := row.Columns(
		&productID,
		&name,
		&description,
		&category,
		&basePriceNumerator,
		&basePriceDenominator,
		&discountPercent,
		&discountStartDate,
		&discountEndDate,
		&status,
		&createdAt,
		&updatedAt,
		&archivedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scan product row: %w", err)
	}

	basePrice, err := domain.NewMoney(basePriceNumerator, basePriceDenominator)
	if err != nil {
		return nil, fmt.Errorf("failed to create base price: %w", err)
	}

	var discount *domain.Discount
	if discountPercent.Valid && discountStartDate.Valid && discountEndDate.Valid {
		discount, err = domain.NewDiscount(
			&discountPercent.Numeric,
			discountStartDate.Time,
			discountEndDate.Time,
		)
		if err != nil {
			// If discount is invalid (e.g., expired), we still load the product without it
			discount = nil
		}
	}

	var archivedAtPtr *time.Time
	if archivedAt.Valid {
		archivedAtPtr = &archivedAt.Time
	}

	descStr := ""
	if description.Valid {
		descStr = description.StringVal
	}

	return domain.Reconstitute(
		productID,
		name,
		descStr,
		category,
		basePrice,
		discount,
		domain.ProductStatus(status),
		createdAt,
		updatedAt,
		archivedAtPtr,
	), nil
}

func (r *ProductRepo) InsertMut(product *domain.Product) *spanner.Mutation {
	data := &m_product.Data{
		ProductID:            product.ID(),
		Name:                 product.Name(),
		Description:          product.Description(),
		Category:             product.Category(),
		BasePriceNumerator:   product.BasePrice().Numerator(),
		BasePriceDenominator: product.BasePrice().Denominator(),
		Status:               string(product.Status()),
		CreatedAt:            product.CreatedAt(),
		UpdatedAt:            product.UpdatedAt(),
	}

	if product.Discount() != nil {
		data.DiscountPercent = product.Discount().Percentage()
		startDate := product.Discount().StartDate()
		endDate := product.Discount().EndDate()
		data.DiscountStartDate = &startDate
		data.DiscountEndDate = &endDate
	}

	if product.ArchivedAt() != nil {
		data.ArchivedAt = product.ArchivedAt()
	}

	return r.productModel.InsertMut(data)
}

func (r *ProductRepo) UpdateMut(product *domain.Product) *spanner.Mutation {
	changes := product.Changes()
	if !changes.HasChanges() {
		return nil
	}

	updates := make(map[string]interface{})

	if changes.Dirty(domain.FieldName) {
		updates[m_product.Name] = product.Name()
	}

	if changes.Dirty(domain.FieldDescription) {
		updates[m_product.Description] = product.Description()
	}

	if changes.Dirty(domain.FieldCategory) {
		updates[m_product.Category] = product.Category()
	}

	if changes.Dirty(domain.FieldStatus) {
		updates[m_product.Status] = string(product.Status())
	}

	if changes.Dirty(domain.FieldDiscount) {
		if product.Discount() != nil {
			updates[m_product.DiscountPercent] = product.Discount().Percentage()
			updates[m_product.DiscountStartDate] = product.Discount().StartDate()
			updates[m_product.DiscountEndDate] = product.Discount().EndDate()
		} else {
			updates[m_product.DiscountPercent] = nil
			updates[m_product.DiscountStartDate] = nil
			updates[m_product.DiscountEndDate] = nil
		}
	}

	if changes.Dirty(domain.FieldArchivedAt) {
		updates[m_product.ArchivedAt] = product.ArchivedAt()
	}

	updates[m_product.UpdatedAt] = product.UpdatedAt()

	return r.productModel.UpdateMut(product.ID(), updates)
}

type OutboxRepo struct {
	model *m_outbox.Model
	clock clock.Clock
}

func NewOutboxRepo(clk clock.Clock) *OutboxRepo {
	return &OutboxRepo{
		model: m_outbox.NewModel(),
		clock: clk,
	}
}

func (r *OutboxRepo) InsertMut(event *contracts.OutboxEvent) *spanner.Mutation {
	data := &m_outbox.Data{
		EventID:     event.EventID,
		EventType:   event.EventType,
		AggregateID: event.AggregateID,
		Payload:     event.Payload,
		Status:      m_outbox.StatusPending,
		CreatedAt:   r.clock.Now(),
	}

	return r.model.InsertMut(data)
}

type ProductReadModelImpl struct {
	client *spanner.Client
	clock  clock.Clock
}

func NewProductReadModel(client *spanner.Client, clk clock.Clock) *ProductReadModelImpl {
	return &ProductReadModelImpl{
		client: client,
		clock:  clk,
	}
}

func (r *ProductReadModelImpl) GetByID(ctx context.Context, id string) (*contracts.ProductDTO, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.TableName, spanner.Key{id}, m_product.AllFields())
	if err != nil {
		if spanner.ErrCode(err) == 5 { // NOT_FOUND
			return nil, domain.ErrProductNotFound
		}
		return nil, fmt.Errorf("failed to read product: %w", err)
	}

	return r.rowToDTO(row)
}

func (r *ProductReadModelImpl) rowToDTO(row *spanner.Row) (*contracts.ProductDTO, error) {
	var (
		productID            string
		name                 string
		description          spanner.NullString
		category             string
		basePriceNumerator   int64
		basePriceDenominator int64
		discountPercent      spanner.NullNumeric
		discountStartDate    spanner.NullTime
		discountEndDate      spanner.NullTime
		status               string
		createdAt            time.Time
		updatedAt            time.Time
		archivedAt           spanner.NullTime
	)

	err := row.Columns(
		&productID,
		&name,
		&description,
		&category,
		&basePriceNumerator,
		&basePriceDenominator,
		&discountPercent,
		&discountStartDate,
		&discountEndDate,
		&status,
		&createdAt,
		&updatedAt,
		&archivedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scan product row: %w", err)
	}

	dto := &contracts.ProductDTO{
		ProductID:   productID,
		Name:        name,
		Description: description.StringVal,
		Category:    category,
		BasePrice: contracts.MoneyDTO{
			Numerator:   basePriceNumerator,
			Denominator: basePriceDenominator,
		},
		Status:    status,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}

	basePrice, _ := domain.NewMoney(basePriceNumerator, basePriceDenominator)
	effectivePrice := basePrice

	now := r.clock.Now()
	if discountPercent.Valid && discountStartDate.Valid && discountEndDate.Valid {
		discount, err := domain.NewDiscount(
			&discountPercent.Numeric,
			discountStartDate.Time,
			discountEndDate.Time,
		)
		if err == nil && discount.IsValidAt(now) {
			effectivePrice, _ = discount.ApplyTo(basePrice)
			dto.Discount = &contracts.DiscountDTO{
				Percent:   discountPercent.Numeric.FloatString(2),
				StartDate: discountStartDate.Time,
				EndDate:   discountEndDate.Time,
			}
		}
	}

	dto.EffectivePrice = contracts.MoneyDTO{
		Numerator:   effectivePrice.Numerator(),
		Denominator: effectivePrice.Denominator(),
	}

	return dto, nil
}

func (r *ProductReadModelImpl) List(ctx context.Context, filter contracts.ListFilter) (*contracts.ProductListResult, error) {
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	query := fmt.Sprintf("SELECT %s FROM %s WHERE status = @activeStatus",
		"product_id, name, description, category, base_price_numerator, base_price_denominator, "+
			"discount_percent, discount_start_date, discount_end_date, status, created_at, updated_at, archived_at",
		m_product.TableName)

	params := map[string]interface{}{
		"activeStatus": string(domain.ProductStatusActive),
	}

	if filter.Category != "" {
		query += " AND category = @category"
		params["category"] = filter.Category
	}

	if filter.PageToken != "" {
		decoded, err := base64.StdEncoding.DecodeString(filter.PageToken)
		if err == nil {
			query += " AND product_id > @lastID"
			params["lastID"] = string(decoded)
		}
	}

	query += " ORDER BY product_id LIMIT @limit"
	params["limit"] = int64(pageSize + 1) // Fetch one extra to detect next page

	stmt := spanner.Statement{SQL: query, Params: params}
	iter := r.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	products := make([]*contracts.ProductDTO, 0, pageSize)
	var lastID string

	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to iterate products: %w", err)
		}

		if len(products) >= pageSize {
			// We have more results, generate next page token
			return &contracts.ProductListResult{
				Products:      products,
				NextPageToken: base64.StdEncoding.EncodeToString([]byte(lastID)),
			}, nil
		}

		dto, err := r.rowToDTO(row)
		if err != nil {
			return nil, err
		}

		products = append(products, dto)
		lastID = dto.ProductID
	}

	return &contracts.ProductListResult{
		Products:      products,
		NextPageToken: "",
	}, nil
}

type EventEnricher struct {
	clock clock.Clock
}

func NewEventEnricher(clk clock.Clock) *EventEnricher {
	return &EventEnricher{clock: clk}
}

func (e *EventEnricher) EnrichEvent(event domain.DomainEvent, eventID string) (*contracts.OutboxEvent, error) {
	payload, err := e.eventToJSON(event)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize event: %w", err)
	}

	return &contracts.OutboxEvent{
		EventID:     eventID,
		EventType:   event.EventType(),
		AggregateID: event.AggregateID(),
		Payload:     payload,
	}, nil
}

func (e *EventEnricher) eventToJSON(event domain.DomainEvent) (string, error) {
	data := map[string]interface{}{
		"event_type":   event.EventType(),
		"aggregate_id": event.AggregateID(),
		"occurred_at":  event.OccurredAt().Format(time.RFC3339),
	}

	switch ev := event.(type) {
	case domain.ProductCreatedEvent:
		data["name"] = ev.Name
		data["description"] = ev.Description
		data["category"] = ev.Category
		if ev.BasePrice != nil {
			data["base_price"] = ev.BasePrice.FloatString(2)
		}
	case domain.ProductUpdatedEvent:
		if ev.Name != nil {
			data["name"] = *ev.Name
		}
		if ev.Description != nil {
			data["description"] = *ev.Description
		}
		if ev.Category != nil {
			data["category"] = *ev.Category
		}
	case domain.DiscountAppliedEvent:
		if ev.DiscountPercent != nil {
			data["discount_percent"] = ev.DiscountPercent.FloatString(2)
		}
		data["start_date"] = ev.StartDate.Format(time.RFC3339)
		data["end_date"] = ev.EndDate.Format(time.RFC3339)
	}

	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	return string(jsonBytes), nil
}

func ratFromNumeric(n *big.Rat) *big.Rat {
	if n == nil {
		return nil
	}
	return new(big.Rat).Set(n)
}
