package apply_discount

import (
	"context"
	"math/big"
	"time"

	"github.com/google/uuid"

	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/app/product/repo"
	"product-catalog-service/internal/pkg/clock"
	"product-catalog-service/internal/pkg/committer"
)

type ApplyRequest struct {
	ProductID       string
	DiscountPercent *big.Rat
	StartDate       time.Time
	EndDate         time.Time
}

type RemoveRequest struct {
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

func (it *Interactor) Apply(ctx context.Context, req ApplyRequest) error {
	product, err := it.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	discount, err := domain.NewDiscount(req.DiscountPercent, req.StartDate, req.EndDate)
	if err != nil {
		return err
	}

	now := it.clock.Now()
	if err := product.ApplyDiscount(discount, now); err != nil {
		return err
	}

	return it.commitProduct(ctx, product)
}

func (it *Interactor) Remove(ctx context.Context, req RemoveRequest) error {
	product, err := it.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	now := it.clock.Now()
	if err := product.RemoveDiscount(now); err != nil {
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
