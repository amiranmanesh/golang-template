# ============================================================
# Golang Template - Makefile
# ============================================================

.PHONY: help build run test clean fmt lint vet deps install dev docker-build docker-up docker-down migrate-up migrate-down

# Variables
APP_NAME := template
GO := go
GOFLAGS := -v
BUILD_DIR := ./bin
MAIN_PATH := ./main.go
DOCKER_COMPOSE := docker-compose

# Colors for terminal output
COLOR_RESET := \033[0m
COLOR_BOLD := \033[1m
COLOR_GREEN := \033[32m
COLOR_YELLOW := \033[33m
COLOR_BLUE := \033[34m

# ============================================================
# Help
# ============================================================
help: ## Show this help message
	@echo "$(COLOR_BOLD)$(COLOR_BLUE)Available commands:$(COLOR_RESET)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(COLOR_GREEN)%-15s$(COLOR_RESET) %s\n", $$1, $$2}'

# ============================================================
# Build & Run
# ============================================================
build: ## Build the application
	@echo "$(COLOR_YELLOW)Building $(APP_NAME)...$(COLOR_RESET)"
	@mkdir -p $(BUILD_DIR)
	@$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "$(COLOR_GREEN)✓ Build complete: $(BUILD_DIR)/$(APP_NAME)$(COLOR_RESET)"

run: ## Run the application
	@echo "$(COLOR_YELLOW)Running $(APP_NAME)...$(COLOR_RESET)"
	@$(GO) run $(MAIN_PATH) start

dev: ## Run in development mode with air (hot reload)
	@echo "$(COLOR_YELLOW)Starting development mode...$(COLOR_RESET)"
	@air

install: ## Install dependencies
	@echo "$(COLOR_YELLOW)Installing dependencies...$(COLOR_RESET)"
	@$(GO) mod download
	@$(GO) mod tidy
	@$(GO) mod vendor
	@echo "$(COLOR_GREEN)✓ Dependencies installed$(COLOR_RESET)"

# ============================================================
# Testing
# ============================================================
test: ## Run tests
	@echo "$(COLOR_YELLOW)Running tests...$(COLOR_RESET)"
	@$(GO) test -v ./...

test-coverage: ## Run tests with coverage
	@echo "$(COLOR_YELLOW)Running tests with coverage...$(COLOR_RESET)"
	@$(GO) test -v -coverprofile=coverage.txt -covermode=atomic ./...
	@$(GO) tool cover -html=coverage.txt -o coverage.html
	@echo "$(COLOR_GREEN)✓ Coverage report: coverage.html$(COLOR_RESET)"

bench: ## Run benchmarks
	@echo "$(COLOR_YELLOW)Running benchmarks...$(COLOR_RESET)"
	@$(GO) test -bench=. -benchmem ./...

# ============================================================
# Code Quality
# ============================================================
fmt: ## Format code
	@echo "$(COLOR_YELLOW)Formatting code...$(COLOR_RESET)"
	@$(GO) fmt ./...
	@echo "$(COLOR_GREEN)✓ Code formatted$(COLOR_RESET)"

lint: ## Run linter
	@echo "$(COLOR_YELLOW)Running linter...$(COLOR_RESET)"
	@golangci-lint run ./...

vet: ## Run go vet
	@echo "$(COLOR_YELLOW)Running go vet...$(COLOR_RESET)"
	@$(GO) vet ./...
	@echo "$(COLOR_GREEN)✓ Vet complete$(COLOR_RESET)"

check: fmt vet ## Run all code quality checks

# ============================================================
# Dependencies
# ============================================================
deps: ## Update dependencies
	@echo "$(COLOR_YELLOW)Updating dependencies...$(COLOR_RESET)"
	@$(GO) get -u ./...
	@$(GO) mod tidy
	@echo "$(COLOR_GREEN)✓ Dependencies updated$(COLOR_RESET)"

vendor: ## Vendor dependencies
	@echo "$(COLOR_YELLOW)Vendoring dependencies...$(COLOR_RESET)"
	@$(GO) mod vendor
	@echo "$(COLOR_GREEN)✓ Dependencies vendored$(COLOR_RESET)"

# ============================================================
# Docker
# ============================================================
docker-build: ## Build docker image
	@echo "$(COLOR_YELLOW)Building Docker image...$(COLOR_RESET)"
	@docker build -t $(APP_NAME):latest .
	@echo "$(COLOR_GREEN)✓ Docker image built$(COLOR_RESET)"

docker-up: ## Start docker-compose services
	@echo "$(COLOR_YELLOW)Starting Docker services...$(COLOR_RESET)"
	@$(DOCKER_COMPOSE) up -d
	@echo "$(COLOR_GREEN)✓ Docker services started$(COLOR_RESET)"

docker-down: ## Stop docker-compose services
	@echo "$(COLOR_YELLOW)Stopping Docker services...$(COLOR_RESET)"
	@$(DOCKER_COMPOSE) down
	@echo "$(COLOR_GREEN)✓ Docker services stopped$(COLOR_RESET)"

docker-logs: ## Show docker-compose logs
	@$(DOCKER_COMPOSE) logs -f

# ============================================================
# Database & Migrations
# ============================================================
migrate-up: ## Run database migrations up
	@echo "$(COLOR_YELLOW)Running migrations up...$(COLOR_RESET)"
	@$(GO) run $(MAIN_PATH) migrate up
	@echo "$(COLOR_GREEN)✓ Migrations applied$(COLOR_RESET)"

migrate-down: ## Run database migrations down
	@echo "$(COLOR_YELLOW)Running migrations down...$(COLOR_RESET)"
	@$(GO) run $(MAIN_PATH) migrate down
	@echo "$(COLOR_GREEN)✓ Migrations rolled back$(COLOR_RESET)"

migrate-create: ## Create a new migration file (use name=migration_name)
	@echo "$(COLOR_YELLOW)Creating migration: $(name)$(COLOR_RESET)"
	@$(GO) run $(MAIN_PATH) migrate create $(name)

# ============================================================
# Cleanup
# ============================================================
clean: ## Clean build artifacts
	@echo "$(COLOR_YELLOW)Cleaning build artifacts...$(COLOR_RESET)"
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.txt coverage.html
	@rm -rf tmp/
	@echo "$(COLOR_GREEN)✓ Cleanup complete$(COLOR_RESET)"

clean-all: clean ## Clean everything including vendor
	@echo "$(COLOR_YELLOW)Cleaning vendor directory...$(COLOR_RESET)"
	@rm -rf vendor/
	@echo "$(COLOR_GREEN)✓ All cleaned$(COLOR_RESET)"

# ============================================================
# Tools
# ============================================================
tools: ## Install development tools
	@echo "$(COLOR_YELLOW)Installing development tools...$(COLOR_RESET)"
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install github.com/air-verse/air@latest
	@echo "$(COLOR_GREEN)✓ Tools installed$(COLOR_RESET)"

# ============================================================
# Release
# ============================================================
release: ## Build release binaries for multiple platforms
	@echo "$(COLOR_YELLOW)Building release binaries...$(COLOR_RESET)"
	@mkdir -p $(BUILD_DIR)/release
	@GOOS=linux GOARCH=amd64 $(GO) build -o $(BUILD_DIR)/release/$(APP_NAME)-linux-amd64 $(MAIN_PATH)
	@GOOS=darwin GOARCH=amd64 $(GO) build -o $(BUILD_DIR)/release/$(APP_NAME)-darwin-amd64 $(MAIN_PATH)
	@GOOS=darwin GOARCH=arm64 $(GO) build -o $(BUILD_DIR)/release/$(APP_NAME)-darwin-arm64 $(MAIN_PATH)
	@GOOS=windows GOARCH=amd64 $(GO) build -o $(BUILD_DIR)/release/$(APP_NAME)-windows-amd64.exe $(MAIN_PATH)
	@echo "$(COLOR_GREEN)✓ Release binaries built in $(BUILD_DIR)/release/$(COLOR_RESET)"

# Default target
.DEFAULT_GOAL := help
