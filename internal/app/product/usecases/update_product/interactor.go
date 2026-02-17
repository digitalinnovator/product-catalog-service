package update_product

import (
	"context"

	"github.com/google/uuid"

	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/repo"
	"product-catalog-service/internal/pkg/clock"
	"product-catalog-service/internal/pkg/committer"
)

type Request struct {
	ProductID   string
	Name        *string
	Description *string
	Category    *string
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

func (it *Interactor) Execute(ctx context.Context, req Request) error {
	product, err := it.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	now := it.clock.Now()
	if err := product.Update(req.Name, req.Description, req.Category, now); err != nil {
		return err
	}

	if !product.Changes().HasChanges() {
		return nil
	}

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
