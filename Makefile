.PHONY: help build run migrate seed docker-up docker-down clean test

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	@echo "Building application..."
	go build -o bin/api cmd/api/main.go

run: ## Run the application
	@echo "Running application..."
	go run cmd/api/main.go

migrate: ## Run database migrations
	@echo "Running migrations..."
	./scripts/migrate.sh

seed: ## Seed the database
	@echo "Seeding database..."
	./scripts/seed.sh

docker-up: ## Start Docker containers
	@echo "Starting Docker containers..."
	docker-compose up -d

docker-down: ## Stop Docker containers
	@echo "Stopping Docker containers..."
	docker-compose down

docker-logs: ## View Docker logs
	docker-compose logs -f api

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf bin/
	go clean

test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

dev: docker-up migrate seed ## Start development environment
	@echo "Development environment ready!"
	@echo "API running at http://http://a84d4da06939845e49fb727dbd2beb3a-1106889284.us-east-1.elb.amazonaws.com"

.DEFAULT_GOAL := help
