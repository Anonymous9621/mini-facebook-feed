.PHONY: help build run test clean docker-build docker-run swagger fmt lint

# Variables
APP_NAME=mini-facebook-feed
DOCKER_IMAGE=$(APP_NAME):latest
PORT=3000

# Colors for output
GREEN=\033[0;32m
YELLOW=\033[0;33m
NC=\033[0m # No Color

## help: Display this help message
help:
	@echo "$(GREEN)Available commands:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'

## install: Install dependencies
install:
	@echo "$(GREEN)Installing dependencies...$(NC)"
	go mod download
	go mod tidy
	go install github.com/swaggo/swag/cmd/swag@latest

## build: Build the application
build: ## Build the Go binary
	@echo "$(GREEN)Building application...$(NC)"
	go build -o bin/api ./cmd/api

## run: Run the application
run: ## Run the application locally
	@echo "$(GREEN)Starting application...$(NC)"
	go run ./cmd/api/main.go

## test: Run unit tests
test: ## Run all tests
	@echo "$(GREEN)Running tests...$(NC)"
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report generated: coverage.html$(NC)"

## test-short: Run tests without coverage
test-short: ## Run tests without coverage
	@echo "$(GREEN)Running tests...$(NC)"
	go test -v ./...

## swagger: Generate Swagger documentation
swagger: ## Generate Swagger docs
	@echo "$(GREEN)Generating Swagger documentation...$(NC)"
	swag init -g cmd/api/main.go -o docs
	@echo "$(GREEN)Swagger docs generated in ./docs$(NC)"

## fmt: Format code
fmt: ## Format Go code
	@echo "$(GREEN)Formatting code...$(NC)"
	go fmt ./...

## lint: Run linter
lint: ## Run golangci-lint
	@echo "$(GREEN)Running linter...$(NC)"
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "$(YELLOW)golangci-lint not installed. Install it from https://golangci-lint.run/$(NC)"; \
	fi

## vet: Run go vet
vet: ## Run go vet
	@echo "$(GREEN)Running go vet...$(NC)"
	go vet ./...

## clean: Clean build artifacts
clean: ## Clean build files
	@echo "$(GREEN)Cleaning...$(NC)"
	rm -rf bin/
	rm -rf docs/
	rm -f coverage.out coverage.html

## docker-build: Build Docker image
docker-build: ## Build Docker image
	@echo "$(GREEN)Building Docker image...$(NC)"
	docker build -t $(DOCKER_IMAGE) .

## docker-run: Run application in Docker
docker-run: ## Run Docker container
	@echo "$(GREEN)Starting Docker container...$(NC)"
	docker run -p $(PORT):$(PORT) --name $(APP_NAME) --rm $(DOCKER_IMAGE)

## docker-stop: Stop Docker container
docker-stop: ## Stop Docker container
	@echo "$(GREEN)Stopping Docker container...$(NC)"
	docker stop $(APP_NAME)

## docker-clean: Remove Docker image
docker-clean: ## Remove Docker image
	@echo "$(GREEN)Removing Docker image...$(NC)"
	docker rmi $(DOCKER_IMAGE)

## dev: Run application in development mode with hot reload
dev: ## Run with air (hot reload)
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "$(YELLOW)air not installed. Install it with: go install github.com/cosmtrek/air@latest$(NC)"; \
		echo "$(YELLOW)Running without hot reload...$(NC)"; \
		$(MAKE) run; \
	fi

## check: Run all checks (fmt, vet, lint, test)
check: fmt vet lint test ## Run all checks

## all: Build and run the application
all: build run ## Build and run

# Default target
.DEFAULT_GOAL := help