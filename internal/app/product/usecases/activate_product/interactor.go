package activate_product

import (
	"context"

	"github.com/google/uuid"

	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/app/product/repo"
	"product-catalog-service/internal/pkg/clock"
	"product-catalog-service/internal/pkg/committer"
)

type ActivateRequest struct {
	ProductID string
}

type DeactivateRequest struct {
	ProductID string
}

type ArchiveRequest struct {
	ProductID string
}

type Interactor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	enricher  *repo.EventEnricher
	committer *committer.Committer
	clock     clock.Clock
}

func NewInteractor(
	repo contracts.ProductRepository,
	outbox contracts.OutboxRepository,
	enricher *repo.EventEnricher,
	committer *committer.Committer,
	clk clock.Clock,
) *Interactor {
	return &Interactor{
		repo:      repo,
		outbox:    outbox,
		enricher:  enricher,
		committer: committer,
		clock:     clk,
	}
}

func (it *Interactor) Activate(ctx context.Context, req ActivateRequest) error {
	product, err := it.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	now := it.clock.Now()
	if err := product.Activate(now); err != nil {
		return err
	}

	return it.commitProduct(ctx, product)
}

func (it *Interactor) Deactivate(ctx context.Context, req DeactivateRequest) error {
	product, err := it.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	now := it.clock.Now()
	if err := product.Deactivate(now); err != nil {
		return err
	}

	return it.commitProduct(ctx, product)
}

func (it *Interactor) Archive(ctx context.Context, req ArchiveRequest) error {
	product, err := it.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	now := it.clock.Now()
	if err := product.Archive(now); err != nil {
		return err
	}

	return it.commitProduct(ctx, product)
}

func (it *Interactor) commitProduct(ctx context.Context, product *domain.Product) error {
	plan := committer.NewPlan()

	if mut := it.repo.UpdateMut(product); mut != nil {
		plan.Add(mut)
	}

	for _, event := range product.DomainEvents() {
		eventID := uuid.New().String()
		outboxEvent, err := it.enricher.EnrichEvent(event, eventID)
		if err != nil {
			return err
		}
		plan.Add(it.outbox.InsertMut(outboxEvent))
	}

	return it.committer.Apply(ctx, plan)
}
