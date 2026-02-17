.PHONY: proto build run test migrate clean emulator-up emulator-down

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOMOD=$(GOCMD) mod

# Proto parameters
PROTO_DIR=proto
PROTO_OUT=.

# Spanner emulator
SPANNER_EMULATOR_HOST=localhost:9010
SPANNER_PROJECT=test-project
SPANNER_INSTANCE=test-instance
SPANNER_DATABASE=test-database

# Build the server
build:
	$(GOBUILD) -o bin/server ./cmd/server

# Run the server
run:
	SPANNER_EMULATOR_HOST=$(SPANNER_EMULATOR_HOST) $(GOCMD) run ./cmd/server

# Generate proto files
proto:
	protoc --go_out=$(PROTO_OUT) --go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_OUT) --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/product/v1/*.proto

# Run tests
test:
	SPANNER_EMULATOR_HOST=$(SPANNER_EMULATOR_HOST) $(GOTEST) -v ./...

# Run E2E tests
test-e2e:
	SPANNER_EMULATOR_HOST=$(SPANNER_EMULATOR_HOST) $(GOTEST) -v ./tests/e2e/...

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Start Spanner emulator
emulator-up:
	docker-compose up -d

# Stop Spanner emulator
emulator-down:
	docker-compose down

# Create Spanner instance and database
setup-db:
	@echo "Creating Spanner instance..."
	gcloud config configurations create emulator --no-activate 2>/dev/null || true
	gcloud config configurations activate emulator
	gcloud config set auth/disable_credentials true
	gcloud config set project $(SPANNER_PROJECT)
	gcloud config set api_endpoint_overrides/spanner http://$(SPANNER_EMULATOR_HOST)/
	gcloud spanner instances create $(SPANNER_INSTANCE) \
		--config=emulator-config \
		--description="Test Instance" \
		--nodes=1 2>/dev/null || true
	gcloud spanner databases create $(SPANNER_DATABASE) \
		--instance=$(SPANNER_INSTANCE) 2>/dev/null || true

# Run migrations
migrate:
	@echo "Running migrations..."
	gcloud spanner databases ddl update $(SPANNER_DATABASE) \
		--instance=$(SPANNER_INSTANCE) \
		--ddl-file=migrations/001_initial_schema.sql

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f proto/product/v1/*.pb.go
