.PHONY: help build run test test-strict test-db-setup test-db-teardown clean docker-up docker-down migrate

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

build: ## Build the application
	go build -o bin/api cmd/api/main.go

run: ## Run the application locally
	go run cmd/api/main.go

test: ## Run unit tests (skips if test DB unavailable)
	go test -v -race -coverprofile=coverage.out ./...

test-strict: ## Run tests in strict mode (fails if test DB unavailable)
	TEST_STRICT_MODE=true go test -v -race -coverprofile=coverage.out ./...

test-db-teardown: ## Drop test database
	PGPASSWORD=postgres dropdb -h localhost -U postgres ticket_booking_test || echo "Database doesn't exist or already dropped"

test-coverage: test ## Run tests and show coverage
	go tool cover -html=coverage.out

clean: ## Clean build artifacts
	rm -rf bin/
	rm -f coverage.out

docker-up: ## Start all services with Docker Compose
	docker-compose up -d

docker-down: ## Stop all services
	docker-compose down

docker-logs: ## View logs from Docker services
	docker-compose logs -f

docker-rebuild: ## Rebuild and restart Docker services
	docker-compose down
	docker-compose up -d --build

deps: ## Download dependencies
	go mod download
	go mod tidy

lint: ## Run linter
	golangci-lint run ./...

migrate: ## Run database migrations (requires running DB)
	@echo "Migrations run automatically on application start"

.DEFAULT_GOAL := help

