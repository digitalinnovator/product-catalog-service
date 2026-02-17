package domain

import (
	"math/big"
	"time"
)

// DomainEvent is the base interface for all domain events
type DomainEvent interface {
	EventType() string
	AggregateID() string
	OccurredAt() time.Time
}

type BaseEvent struct {
	aggregateID string
	occurredAt  time.Time
}

func (e BaseEvent) AggregateID() string {
	return e.aggregateID
}

func (e BaseEvent) OccurredAt() time.Time {
	return e.occurredAt
}

type ProductCreatedEvent struct {
	BaseEvent
	Name        string
	Description string
	Category    string
	BasePrice   *big.Rat
}

func (e ProductCreatedEvent) EventType() string {
	return "product.created"
}

type ProductUpdatedEvent struct {
	BaseEvent
	Name        *string
	Description *string
	Category    *string
}

func (e ProductUpdatedEvent) EventType() string {
	return "product.updated"
}

type ProductActivatedEvent struct {
	BaseEvent
}

func (e ProductActivatedEvent) EventType() string {
	return "product.activated"
}

type ProductDeactivatedEvent struct {
	BaseEvent
}

func (e ProductDeactivatedEvent) EventType() string {
	return "product.deactivated"
}

type ProductArchivedEvent struct {
	BaseEvent
}

func (e ProductArchivedEvent) EventType() string {
	return "product.archived"
}

type DiscountAppliedEvent struct {
	BaseEvent
	DiscountPercent *big.Rat
	StartDate       time.Time
	EndDate         time.Time
}

func (e DiscountAppliedEvent) EventType() string {
	return "product.discount.applied"
}

type DiscountRemovedEvent struct {
	BaseEvent
}

func (e DiscountRemovedEvent) EventType() string {
	return "product.discount.removed"
}
