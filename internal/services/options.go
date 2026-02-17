package services

import (
	"cloud.google.com/go/spanner"

	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/queries/get_product"
	"product-catalog-service/internal/app/product/queries/list_products"
	"product-catalog-service/internal/app/product/repo"
	"product-catalog-service/internal/app/product/usecases/activate_product"
	"product-catalog-service/internal/app/product/usecases/apply_discount"
	"product-catalog-service/internal/app/product/usecases/create_product"
	"product-catalog-service/internal/app/product/usecases/update_product"
	"product-catalog-service/internal/pkg/clock"
	"product-catalog-service/internal/pkg/committer"
	grpchandler "product-catalog-service/internal/transport/grpc/product"
)

// Container holds application dependencies
type Container struct {
	SpannerClient *spanner.Client
	Clock         clock.Clock
	Committer     *committer.Committer

	ProductRepo contracts.ProductRepository
	OutboxRepo  contracts.OutboxRepository
	ReadModel   contracts.ProductReadModel
	Enricher    *repo.EventEnricher

	CreateProduct   *create_product.Interactor
	UpdateProduct   *update_product.Interactor
	ActivateProduct *activate_product.Interactor
	ApplyDiscount   *apply_discount.Interactor

	GetProduct   *get_product.Query
	ListProducts *list_products.Query

	ProductHandler *grpchandler.Handler
}

func NewContainer(spannerClient *spanner.Client) *Container {
	c := &Container{}

	c.SpannerClient = spannerClient
	c.Clock = clock.NewRealClock()
	c.Committer = committer.NewCommitter(spannerClient)

	c.ProductRepo = repo.NewProductRepo(spannerClient, c.Clock)
	c.OutboxRepo = repo.NewOutboxRepo(c.Clock)
	c.ReadModel = repo.NewProductReadModel(spannerClient, c.Clock)
	c.Enricher = repo.NewEventEnricher(c.Clock)

	c.CreateProduct = create_product.NewInteractor(
		c.ProductRepo,
		c.OutboxRepo,
		c.Enricher,
		c.Committer,
		c.Clock,
	)

	c.UpdateProduct = update_product.NewInteractor(
		c.ProductRepo,
		c.OutboxRepo,
		c.Enricher,
		c.Committer,
		c.Clock,
	)

	c.ActivateProduct = activate_product.NewInteractor(
		c.ProductRepo,
		c.OutboxRepo,
		c.Enricher,
		c.Committer,
		c.Clock,
	)

	c.ApplyDiscount = apply_discount.NewInteractor(
		c.ProductRepo,
		c.OutboxRepo,
		c.Enricher,
		c.Committer,
		c.Clock,
	)

	c.GetProduct = get_product.NewQuery(c.ReadModel)
	c.ListProducts = list_products.NewQuery(c.ReadModel)

	c.ProductHandler = grpchandler.NewHandler(
		grpchandler.Commands{
			CreateProduct:   c.CreateProduct,
			UpdateProduct:   c.UpdateProduct,
			ActivateProduct: c.ActivateProduct,
			ApplyDiscount:   c.ApplyDiscount,
		},
		grpchandler.Queries{
			GetProduct:   c.GetProduct,
			ListProducts: c.ListProducts,
		},
	)

	return c
}

func NewContainerWithClock(spannerClient *spanner.Client, clk clock.Clock) *Container {
	c := &Container{}

	c.SpannerClient = spannerClient
	c.Clock = clk
	c.Committer = committer.NewCommitter(spannerClient)

	c.ProductRepo = repo.NewProductRepo(spannerClient, c.Clock)
	c.OutboxRepo = repo.NewOutboxRepo(c.Clock)
	c.ReadModel = repo.NewProductReadModel(spannerClient, c.Clock)
	c.Enricher = repo.NewEventEnricher(c.Clock)

	c.CreateProduct = create_product.NewInteractor(
		c.ProductRepo,
		c.OutboxRepo,
		c.Enricher,
		c.Committer,
		c.Clock,
	)

	c.UpdateProduct = update_product.NewInteractor(
		c.ProductRepo,
		c.OutboxRepo,
		c.Enricher,
		c.Committer,
		c.Clock,
	)

	c.ActivateProduct = activate_product.NewInteractor(
		c.ProductRepo,
		c.OutboxRepo,
		c.Enricher,
		c.Committer,
		c.Clock,
	)

	c.ApplyDiscount = apply_discount.NewInteractor(
		c.ProductRepo,
		c.OutboxRepo,
		c.Enricher,
		c.Committer,
		c.Clock,
	)

	c.GetProduct = get_product.NewQuery(c.ReadModel)
	c.ListProducts = list_products.NewQuery(c.ReadModel)

	c.ProductHandler = grpchandler.NewHandler(
		grpchandler.Commands{
			CreateProduct:   c.CreateProduct,
			UpdateProduct:   c.UpdateProduct,
			ActivateProduct: c.ActivateProduct,
			ApplyDiscount:   c.ApplyDiscount,
		},
		grpchandler.Queries{
			GetProduct:   c.GetProduct,
			ListProducts: c.ListProducts,
		},
	)

	return c
}
