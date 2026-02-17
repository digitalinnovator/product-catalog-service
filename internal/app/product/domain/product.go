package domain

import (
	"strings"
	"time"
)

// ProductStatus represents the lifecycle state of a product
type ProductStatus string

const (
	ProductStatusDraft    ProductStatus = "draft"
	ProductStatusActive   ProductStatus = "active"
	ProductStatusInactive ProductStatus = "inactive"
	ProductStatusArchived ProductStatus = "archived"
)

type Product struct {
	id          string
	name        string
	description string
	category    string
	basePrice   *Money
	discount    *Discount
	status      ProductStatus
	createdAt   time.Time
	updatedAt   time.Time
	archivedAt  *time.Time

	changes *ChangeTracker
	events  []DomainEvent
}

func NewProduct(id, name, description, category string, basePrice *Money, now time.Time) (*Product, error) {
	if strings.TrimSpace(name) == "" {
		return nil, ErrInvalidProductName
	}
	if strings.TrimSpace(category) == "" {
		return nil, ErrInvalidCategory
	}
	if basePrice == nil {
		basePrice = Zero()
	}

	p := &Product{
		id:          id,
		name:        strings.TrimSpace(name),
		description: strings.TrimSpace(description),
		category:    strings.TrimSpace(category),
		basePrice:   basePrice,
		status:      ProductStatusDraft,
		createdAt:   now,
		updatedAt:   now,
		changes:     NewChangeTracker(),
		events:      make([]DomainEvent, 0),
	}

	p.events = append(p.events, ProductCreatedEvent{
		BaseEvent: BaseEvent{
			aggregateID: id,
			occurredAt:  now,
		},
		Name:        p.name,
		Description: p.description,
		Category:    p.category,
		BasePrice:   p.basePrice.Amount(),
	})

	return p, nil
}

func Reconstitute(
	id, name, description, category string,
	basePrice *Money,
	discount *Discount,
	status ProductStatus,
	createdAt, updatedAt time.Time,
	archivedAt *time.Time,
) *Product {
	return &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		discount:    discount,
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		archivedAt:  archivedAt,
		changes:     NewChangeTracker(),
		events:      make([]DomainEvent, 0),
	}
}

func (p *Product) ID() string {
	return p.id
}

func (p *Product) Name() string {
	return p.name
}

func (p *Product) Description() string {
	return p.description
}

func (p *Product) Category() string {
	return p.category
}

func (p *Product) BasePrice() *Money {
	return p.basePrice
}

func (p *Product) Discount() *Discount {
	return p.discount
}

func (p *Product) Status() ProductStatus {
	return p.status
}

func (p *Product) CreatedAt() time.Time {
	return p.createdAt
}

func (p *Product) UpdatedAt() time.Time {
	return p.updatedAt
}

func (p *Product) ArchivedAt() *time.Time {
	return p.archivedAt
}

func (p *Product) Changes() *ChangeTracker {
	return p.changes
}

func (p *Product) DomainEvents() []DomainEvent {
	return p.events
}

func (p *Product) ClearEvents() {
	p.events = make([]DomainEvent, 0)
}

func (p *Product) IsActive() bool {
	return p.status == ProductStatusActive
}

func (p *Product) IsArchived() bool {
	return p.status == ProductStatusArchived
}

func (p *Product) Update(name, description, category *string, now time.Time) error {
	if p.IsArchived() {
		return ErrProductArchived
	}

	var updatedName, updatedDesc, updatedCat *string

	if name != nil && strings.TrimSpace(*name) != "" {
		trimmed := strings.TrimSpace(*name)
		if trimmed != p.name {
			p.name = trimmed
			p.changes.MarkDirty(FieldName)
			updatedName = &trimmed
		}
	}

	if description != nil {
		trimmed := strings.TrimSpace(*description)
		if trimmed != p.description {
			p.description = trimmed
			p.changes.MarkDirty(FieldDescription)
			updatedDesc = &trimmed
		}
	}

	if category != nil && strings.TrimSpace(*category) != "" {
		trimmed := strings.TrimSpace(*category)
		if trimmed != p.category {
			p.category = trimmed
			p.changes.MarkDirty(FieldCategory)
			updatedCat = &trimmed
		}
	}

	if p.changes.HasChanges() {
		p.updatedAt = now
		p.events = append(p.events, ProductUpdatedEvent{
			BaseEvent: BaseEvent{
				aggregateID: p.id,
				occurredAt:  now,
			},
			Name:        updatedName,
			Description: updatedDesc,
			Category:    updatedCat,
		})
	}

	return nil
}

func (p *Product) Activate(now time.Time) error {
	if p.IsArchived() {
		return ErrProductArchived
	}
	if p.status == ProductStatusActive {
		return ErrProductAlreadyActive
	}

	p.status = ProductStatusActive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)

	p.events = append(p.events, ProductActivatedEvent{
		BaseEvent: BaseEvent{
			aggregateID: p.id,
			occurredAt:  now,
		},
	})

	return nil
}

func (p *Product) Deactivate(now time.Time) error {
	if p.IsArchived() {
		return ErrProductArchived
	}
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}

	p.status = ProductStatusInactive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)

	p.events = append(p.events, ProductDeactivatedEvent{
		BaseEvent: BaseEvent{
			aggregateID: p.id,
			occurredAt:  now,
		},
	})

	return nil
}

func (p *Product) Archive(now time.Time) error {
	if p.IsArchived() {
		return ErrProductArchived
	}

	p.status = ProductStatusArchived
	p.archivedAt = &now
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.changes.MarkDirty(FieldArchivedAt)

	p.events = append(p.events, ProductArchivedEvent{
		BaseEvent: BaseEvent{
			aggregateID: p.id,
			occurredAt:  now,
		},
	})

	return nil
}

func (p *Product) ApplyDiscount(discount *Discount, now time.Time) error {
	if p.IsArchived() {
		return ErrProductArchived
	}
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}
	if discount == nil {
		return ErrInvalidDiscountPercent
	}

	if discount.IsExpired(now) {
		return ErrInvalidDiscountPeriod
	}

	p.discount = discount
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)

	p.events = append(p.events, DiscountAppliedEvent{
		BaseEvent: BaseEvent{
			aggregateID: p.id,
			occurredAt:  now,
		},
		DiscountPercent: discount.Percentage(),
		StartDate:       discount.StartDate(),
		EndDate:         discount.EndDate(),
	})

	return nil
}

func (p *Product) RemoveDiscount(now time.Time) error {
	if p.IsArchived() {
		return ErrProductArchived
	}
	if p.discount == nil {
		return ErrNoDiscountToRemove
	}

	p.discount = nil
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)

	p.events = append(p.events, DiscountRemovedEvent{
		BaseEvent: BaseEvent{
			aggregateID: p.id,
			occurredAt:  now,
		},
	})

	return nil
}

func (p *Product) EffectivePrice(now time.Time) *Money {
	if p.discount == nil || !p.discount.IsValidAt(now) {
		return p.basePrice
	}

	discountedPrice, err := p.discount.ApplyTo(p.basePrice)
	if err != nil {
		return p.basePrice
	}

	return discountedPrice
}

func (p *Product) HasActiveDiscount(now time.Time) bool {
	return p.discount != nil && p.discount.IsValidAt(now)
}
