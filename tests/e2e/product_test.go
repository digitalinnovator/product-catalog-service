package e2e

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	database "cloud.google.com/go/spanner/admin/database/apiv1"
	"cloud.google.com/go/spanner/admin/database/apiv1/databasepb"
	instance "cloud.google.com/go/spanner/admin/instance/apiv1"
	"cloud.google.com/go/spanner/admin/instance/apiv1/instancepb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/iterator"

	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/app/product/queries/get_product"
	"product-catalog-service/internal/app/product/queries/list_products"
	"product-catalog-service/internal/app/product/usecases/activate_product"
	"product-catalog-service/internal/app/product/usecases/apply_discount"
	"product-catalog-service/internal/app/product/usecases/create_product"
	"product-catalog-service/internal/app/product/usecases/update_product"
	"product-catalog-service/internal/models/m_outbox"
	"product-catalog-service/internal/pkg/clock"
	"product-catalog-service/internal/services"
)

const (
	testProject  = "test-project"
	testInstance = "test-instance"
	testDatabase = "test-database"
)

var (
	testContainer *services.Container
	spannerClient *spanner.Client
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	// Check if emulator is running
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		fmt.Println("SPANNER_EMULATOR_HOST not set, skipping E2E tests")
		os.Exit(0)
	}

	// Setup test infrastructure
	if err := setupTestInfrastructure(ctx); err != nil {
		fmt.Printf("Failed to setup test infrastructure: %v\n", err)
		os.Exit(1)
	}

	// Run tests
	code := m.Run()

	// Cleanup
	if spannerClient != nil {
		spannerClient.Close()
	}

	os.Exit(code)
}

func setupTestInfrastructure(ctx context.Context) error {
	// Create instance admin client
	instanceAdmin, err := instance.NewInstanceAdminClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create instance admin client: %w", err)
	}
	defer instanceAdmin.Close()

	// Create instance (ignore if exists)
	instancePath := fmt.Sprintf("projects/%s/instances/%s", testProject, testInstance)
	_, _ = instanceAdmin.CreateInstance(ctx, &instancepb.CreateInstanceRequest{
		Parent:     fmt.Sprintf("projects/%s", testProject),
		InstanceId: testInstance,
		Instance: &instancepb.Instance{
			Config:      fmt.Sprintf("projects/%s/instanceConfigs/emulator-config", testProject),
			DisplayName: "Test Instance",
			NodeCount:   1,
		},
	})

	// Create database admin client
	databaseAdmin, err := database.NewDatabaseAdminClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create database admin client: %w", err)
	}
	defer databaseAdmin.Close()

	// Drop and recreate database for clean state
	_ = databaseAdmin.DropDatabase(ctx, &databasepb.DropDatabaseRequest{
		Database: fmt.Sprintf("%s/databases/%s", instancePath, testDatabase),
	})

	// Create database with schema
	op, err := databaseAdmin.CreateDatabase(ctx, &databasepb.CreateDatabaseRequest{
		Parent:          instancePath,
		CreateStatement: fmt.Sprintf("CREATE DATABASE `%s`", testDatabase),
		ExtraStatements: []string{
			`CREATE TABLE products (
				product_id STRING(36) NOT NULL,
				name STRING(255) NOT NULL,
				description STRING(MAX),
				category STRING(100) NOT NULL,
				base_price_numerator INT64 NOT NULL,
				base_price_denominator INT64 NOT NULL,
				discount_percent NUMERIC,
				discount_start_date TIMESTAMP,
				discount_end_date TIMESTAMP,
				status STRING(20) NOT NULL,
				created_at TIMESTAMP NOT NULL,
				updated_at TIMESTAMP NOT NULL,
				archived_at TIMESTAMP,
			) PRIMARY KEY (product_id)`,
			`CREATE TABLE outbox_events (
				event_id STRING(36) NOT NULL,
				event_type STRING(100) NOT NULL,
				aggregate_id STRING(36) NOT NULL,
				payload JSON NOT NULL,
				status STRING(20) NOT NULL,
				created_at TIMESTAMP NOT NULL,
				processed_at TIMESTAMP,
			) PRIMARY KEY (event_id)`,
			`CREATE INDEX idx_outbox_status ON outbox_events(status, created_at)`,
			`CREATE INDEX idx_products_category ON products(category, status)`,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}

	if _, err := op.Wait(ctx); err != nil {
		return fmt.Errorf("failed to wait for database creation: %w", err)
	}

	// Create Spanner client
	dbPath := fmt.Sprintf("projects/%s/instances/%s/databases/%s", testProject, testInstance, testDatabase)
	spannerClient, err = spanner.NewClient(ctx, dbPath)
	if err != nil {
		return fmt.Errorf("failed to create Spanner client: %w", err)
	}

	// Create test container with real clock for proper event ordering
	testContainer = services.NewContainerWithClock(spannerClient, clock.NewRealClock())

	return nil
}

func cleanupProducts(t *testing.T, ctx context.Context) {
	// Delete all products and outbox events
	_, err := spannerClient.Apply(ctx, []*spanner.Mutation{
		spanner.Delete("products", spanner.AllKeys()),
		spanner.Delete("outbox_events", spanner.AllKeys()),
	})
	require.NoError(t, err)
}

func getOutboxEvents(t *testing.T, ctx context.Context, aggregateID string) []struct {
	EventType string
	Status    string
} {
	stmt := spanner.Statement{
		SQL: "SELECT event_type, status FROM outbox_events WHERE aggregate_id = @aggregateID ORDER BY created_at",
		Params: map[string]interface{}{
			"aggregateID": aggregateID,
		},
	}

	iter := spannerClient.Single().Query(ctx, stmt)
	defer iter.Stop()

	var events []struct {
		EventType string
		Status    string
	}

	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		require.NoError(t, err)

		var eventType, status string
		err = row.Columns(&eventType, &status)
		require.NoError(t, err)

		events = append(events, struct {
			EventType string
			Status    string
		}{EventType: eventType, Status: status})
	}

	return events
}

func TestProductCreationFlow(t *testing.T) {
	ctx := context.Background()
	cleanupProducts(t, ctx)

	// Test: Create product
	productID, err := testContainer.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Test Product",
		Description:          "A test product description",
		Category:             "electronics",
		BasePriceNumerator:   1999,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)
	assert.NotEmpty(t, productID)

	// Verify: Query returns correct data
	product, err := testContainer.GetProduct.Execute(ctx, get_product.Request{
		ProductID: productID,
	})
	require.NoError(t, err)
	assert.Equal(t, "Test Product", product.Name)
	assert.Equal(t, "A test product description", product.Description)
	assert.Equal(t, "electronics", product.Category)
	assert.Equal(t, int64(1999), product.BasePrice.Numerator)
	assert.Equal(t, int64(100), product.BasePrice.Denominator)
	assert.Equal(t, "draft", product.Status)

	// Verify: Outbox event was created
	events := getOutboxEvents(t, ctx, productID)
	require.Len(t, events, 1)
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, m_outbox.StatusPending, events[0].Status)
}

func TestProductUpdateFlow(t *testing.T) {
	ctx := context.Background()
	cleanupProducts(t, ctx)

	// Setup: Create product
	productID, err := testContainer.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Original Name",
		Description:          "Original description",
		Category:             "books",
		BasePriceNumerator:   2500,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	// Test: Update product
	newName := "Updated Name"
	newDesc := "Updated description"
	err = testContainer.UpdateProduct.Execute(ctx, update_product.Request{
		ProductID:   productID,
		Name:        &newName,
		Description: &newDesc,
	})
	require.NoError(t, err)

	// Verify: Query returns updated data
	product, err := testContainer.GetProduct.Execute(ctx, get_product.Request{
		ProductID: productID,
	})
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", product.Name)
	assert.Equal(t, "Updated description", product.Description)
	assert.Equal(t, "books", product.Category) // Unchanged

	// Verify: Outbox events
	events := getOutboxEvents(t, ctx, productID)
	require.Len(t, events, 2)
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, "product.updated", events[1].EventType)
}

func TestProductActivationDeactivationFlow(t *testing.T) {
	ctx := context.Background()
	cleanupProducts(t, ctx)

	// Setup: Create product
	productID, err := testContainer.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Activation Test",
		Description:          "",
		Category:             "toys",
		BasePriceNumerator:   999,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	// Test: Activate product
	err = testContainer.ActivateProduct.Activate(ctx, activate_product.ActivateRequest{
		ProductID: productID,
	})
	require.NoError(t, err)

	// Verify: Product is active
	product, err := testContainer.GetProduct.Execute(ctx, get_product.Request{
		ProductID: productID,
	})
	require.NoError(t, err)
	assert.Equal(t, "active", product.Status)

	// Test: Deactivate product
	err = testContainer.ActivateProduct.Deactivate(ctx, activate_product.DeactivateRequest{
		ProductID: productID,
	})
	require.NoError(t, err)

	// Verify: Product is inactive
	product, err = testContainer.GetProduct.Execute(ctx, get_product.Request{
		ProductID: productID,
	})
	require.NoError(t, err)
	assert.Equal(t, "inactive", product.Status)

	// Verify: Outbox events
	events := getOutboxEvents(t, ctx, productID)
	require.Len(t, events, 3)
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, "product.activated", events[1].EventType)
	assert.Equal(t, "product.deactivated", events[2].EventType)
}

func TestDiscountApplicationFlow(t *testing.T) {
	ctx := context.Background()
	cleanupProducts(t, ctx)

	// Setup: Create and activate product
	productID, err := testContainer.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Discount Test Product",
		Description:          "",
		Category:             "clothing",
		BasePriceNumerator:   10000, // $100.00
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	err = testContainer.ActivateProduct.Activate(ctx, activate_product.ActivateRequest{
		ProductID: productID,
	})
	require.NoError(t, err)

	// Test: Apply 20% discount
	now := time.Now()
	startDate := now.Add(-time.Hour)         // Started 1 hour ago
	endDate := now.Add(24 * 365 * time.Hour) // Valid for a year
	err = testContainer.ApplyDiscount.Apply(ctx, apply_discount.ApplyRequest{
		ProductID:       productID,
		DiscountPercent: big.NewRat(20, 1), // 20%
		StartDate:       startDate,
		EndDate:         endDate,
	})
	require.NoError(t, err)

	// Verify: Effective price is calculated correctly ($100 - 20% = $80)
	product, err := testContainer.GetProduct.Execute(ctx, get_product.Request{
		ProductID: productID,
	})
	require.NoError(t, err)
	assert.NotNil(t, product.Discount)
	// Effective price should be $80.00 - compare the actual value (big.Rat normalizes fractions)
	// 80/1 is the normalized form of 8000/100
	effectiveValue := float64(product.EffectivePrice.Numerator) / float64(product.EffectivePrice.Denominator)
	assert.Equal(t, float64(80), effectiveValue)

	// Verify: Outbox events
	events := getOutboxEvents(t, ctx, productID)
	require.Len(t, events, 3)
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, "product.activated", events[1].EventType)
	assert.Equal(t, "product.discount.applied", events[2].EventType)
}

func TestRemoveDiscountFlow(t *testing.T) {
	ctx := context.Background()
	cleanupProducts(t, ctx)

	// Setup: Create, activate, and apply discount
	productID, err := testContainer.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Remove Discount Test",
		Description:          "",
		Category:             "accessories",
		BasePriceNumerator:   5000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	err = testContainer.ActivateProduct.Activate(ctx, activate_product.ActivateRequest{
		ProductID: productID,
	})
	require.NoError(t, err)

	now := time.Now()
	err = testContainer.ApplyDiscount.Apply(ctx, apply_discount.ApplyRequest{
		ProductID:       productID,
		DiscountPercent: big.NewRat(10, 1),
		StartDate:       now.Add(-time.Hour),
		EndDate:         now.Add(24 * 365 * time.Hour),
	})
	require.NoError(t, err)

	// Test: Remove discount
	err = testContainer.ApplyDiscount.Remove(ctx, apply_discount.RemoveRequest{
		ProductID: productID,
	})
	require.NoError(t, err)

	// Verify: Discount is removed, price is back to base
	product, err := testContainer.GetProduct.Execute(ctx, get_product.Request{
		ProductID: productID,
	})
	require.NoError(t, err)
	assert.Nil(t, product.Discount)
	assert.Equal(t, product.BasePrice.Numerator, product.EffectivePrice.Numerator)

	// Verify: Outbox events
	events := getOutboxEvents(t, ctx, productID)
	require.Len(t, events, 4)
	assert.Equal(t, "product.discount.removed", events[3].EventType)
}

func TestBusinessRuleValidation_CannotApplyDiscountToInactiveProduct(t *testing.T) {
	ctx := context.Background()
	cleanupProducts(t, ctx)

	// Setup: Create product (draft status)
	productID, err := testContainer.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Inactive Product",
		Description:          "",
		Category:             "test",
		BasePriceNumerator:   1000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	// Test: Try to apply discount to inactive product
	now := time.Now()
	err = testContainer.ApplyDiscount.Apply(ctx, apply_discount.ApplyRequest{
		ProductID:       productID,
		DiscountPercent: big.NewRat(15, 1),
		StartDate:       now.Add(-time.Hour),
		EndDate:         now.Add(24 * 365 * time.Hour),
	})

	// Verify: Error is returned
	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func TestBusinessRuleValidation_CannotActivateAlreadyActiveProduct(t *testing.T) {
	ctx := context.Background()
	cleanupProducts(t, ctx)

	// Setup: Create and activate product
	productID, err := testContainer.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Already Active",
		Description:          "",
		Category:             "test",
		BasePriceNumerator:   1000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	err = testContainer.ActivateProduct.Activate(ctx, activate_product.ActivateRequest{
		ProductID: productID,
	})
	require.NoError(t, err)

	// Test: Try to activate again
	err = testContainer.ActivateProduct.Activate(ctx, activate_product.ActivateRequest{
		ProductID: productID,
	})

	// Verify: Error is returned
	assert.ErrorIs(t, err, domain.ErrProductAlreadyActive)
}

func TestBusinessRuleValidation_CannotDeactivateInactiveProduct(t *testing.T) {
	ctx := context.Background()
	cleanupProducts(t, ctx)

	// Setup: Create product (draft status)
	productID, err := testContainer.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "Draft Product",
		Description:          "",
		Category:             "test",
		BasePriceNumerator:   1000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	// Test: Try to deactivate a draft product
	err = testContainer.ActivateProduct.Deactivate(ctx, activate_product.DeactivateRequest{
		ProductID: productID,
	})

	// Verify: Error is returned
	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func TestArchiveProduct(t *testing.T) {
	ctx := context.Background()
	cleanupProducts(t, ctx)

	// Setup: Create product
	productID, err := testContainer.CreateProduct.Execute(ctx, create_product.Request{
		Name:                 "To Be Archived",
		Description:          "",
		Category:             "test",
		BasePriceNumerator:   1000,
		BasePriceDenominator: 100,
	})
	require.NoError(t, err)

	// Test: Archive product
	err = testContainer.ActivateProduct.Archive(ctx, activate_product.ArchiveRequest{
		ProductID: productID,
	})
	require.NoError(t, err)

	// Verify: Product is archived
	product, err := testContainer.GetProduct.Execute(ctx, get_product.Request{
		ProductID: productID,
	})
	require.NoError(t, err)
	assert.Equal(t, "archived", product.Status)

	// Verify: Outbox event
	events := getOutboxEvents(t, ctx, productID)
	require.Len(t, events, 2)
	assert.Equal(t, "product.archived", events[1].EventType)
}

func TestListProducts(t *testing.T) {
	ctx := context.Background()
	cleanupProducts(t, ctx)

	// Setup: Create and activate multiple products (ListProducts only returns active products)
	for i := 1; i <= 3; i++ {
		productID, err := testContainer.CreateProduct.Execute(ctx, create_product.Request{
			Name:                 fmt.Sprintf("Product %d", i),
			Description:          "",
			Category:             "test-category",
			BasePriceNumerator:   int64(i * 1000),
			BasePriceDenominator: 100,
		})
		require.NoError(t, err)

		// Activate the product so it shows up in list
		err = testContainer.ActivateProduct.Activate(ctx, activate_product.ActivateRequest{
			ProductID: productID,
		})
		require.NoError(t, err)
	}

	// Test: List products (only active products are returned)
	result, err := testContainer.ListProducts.Execute(ctx, list_products.Request{
		Category: "test-category",
		PageSize: 10,
	})
	require.NoError(t, err)
	assert.Len(t, result.Products, 3)
}

func TestListProductsWithPagination(t *testing.T) {
	ctx := context.Background()
	cleanupProducts(t, ctx)

	// Setup: Create and activate 5 products (ListProducts only returns active products)
	for i := 1; i <= 5; i++ {
		productID, err := testContainer.CreateProduct.Execute(ctx, create_product.Request{
			Name:                 fmt.Sprintf("Paginated Product %d", i),
			Description:          "",
			Category:             "pagination-test",
			BasePriceNumerator:   int64(i * 100),
			BasePriceDenominator: 100,
		})
		require.NoError(t, err)

		// Activate the product so it shows up in list
		err = testContainer.ActivateProduct.Activate(ctx, activate_product.ActivateRequest{
			ProductID: productID,
		})
		require.NoError(t, err)
	}

	// Test: Get first page
	result, err := testContainer.ListProducts.Execute(ctx, list_products.Request{
		Category: "pagination-test",
		PageSize: 2,
	})
	require.NoError(t, err)
	assert.Len(t, result.Products, 2)
	assert.NotEmpty(t, result.NextPageToken)

	// Test: Get second page
	result2, err := testContainer.ListProducts.Execute(ctx, list_products.Request{
		Category:  "pagination-test",
		PageSize:  2,
		PageToken: result.NextPageToken,
	})
	require.NoError(t, err)
	assert.Len(t, result2.Products, 2)
	assert.NotEmpty(t, result2.NextPageToken)

	// Test: Get last page
	result3, err := testContainer.ListProducts.Execute(ctx, list_products.Request{
		Category:  "pagination-test",
		PageSize:  2,
		PageToken: result2.NextPageToken,
	})
	require.NoError(t, err)
	assert.Len(t, result3.Products, 1)
	assert.Empty(t, result3.NextPageToken)
}
