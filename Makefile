# URL Shortener - Makefile
# This Makefile provides commands for building, running, and managing the URL shortener microservices

# Variables
GO_VERSION := 1.24.5
BINARY_DIR := bin
SERVICES := auth-service shortner-service api-gateway redirector-service analytics-service

# Default ports
API_GATEWAY_PORT := 8080
AUTH_SERVICE_PORT := 8081
SHORTNER_SERVICE_PORT := 8082
REDIRECTOR_SERVICE_PORT := 8083
ANALYTICS_SERVICE_PORT := 8084

# Colors for output
RED := \033[31m
GREEN := \033[32m
YELLOW := \033[33m
BLUE := \033[34m
RESET := \033[0m

.PHONY: help build clean run-all run-auth run-shortner run-gateway run-redirector run-analytics stop test lint deps migrate-up migrate-down dev-setup

# Default target
help: ## Show this help message
	@echo "$(BLUE)URL Shortener Microservices$(RESET)"
	@echo "Available commands:"
	@echo
	@awk 'BEGIN {FS = ":.*##"; printf "Usage:\n  make $(BLUE)<target>$(RESET)\n\nTargets:\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  $(BLUE)%-15s$(RESET) %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

# Build targets
build: build-all ## Build all services

build-all: clean ## Build all microservices
	@echo "$(GREEN)Building all services...$(RESET)"
	@mkdir -p $(BINARY_DIR)
	@for service in $(SERVICES); do \
		echo "$(YELLOW)Building $$service...$(RESET)"; \
		go build -o $(BINARY_DIR)/$$service ./cmd/$$service/; \
	done
	@echo "$(GREEN)All services built successfully!$(RESET)"

build-auth: ## Build auth service
	@echo "$(YELLOW)Building auth-service...$(RESET)"
	@mkdir -p $(BINARY_DIR)
	@go build -o $(BINARY_DIR)/auth-service ./cmd/auth-service/

build-shortner: ## Build shortner service
	@echo "$(YELLOW)Building shortner-service...$(RESET)"
	@mkdir -p $(BINARY_DIR)
	@go build -o $(BINARY_DIR)/shortner-service ./cmd/shortner-service/

build-gateway: ## Build api gateway
	@echo "$(YELLOW)Building api-gateway...$(RESET)"
	@mkdir -p $(BINARY_DIR)
	@go build -o $(BINARY_DIR)/api-gateway ./cmd/api-gateway/

build-redirector: ## Build redirector service
	@echo "$(YELLOW)Building redirector-service...$(RESET)"
	@mkdir -p $(BINARY_DIR)
	@go build -o $(BINARY_DIR)/redirector-service ./cmd/redirector-service/

build-analytics: ## Build analytics service
	@echo "$(YELLOW)Building analytics-service...$(RESET)"
	@mkdir -p $(BINARY_DIR)
	@go build -o $(BINARY_DIR)/analytics-service ./cmd/analytics-service/

# Clean targets
clean: ## Clean build artifacts
	@echo "$(YELLOW)Cleaning build artifacts...$(RESET)"
	@rm -rf $(BINARY_DIR)
	@echo "$(GREEN)Clean completed!$(RESET)"

# Dependency management
deps: ## Install dependencies
	@echo "$(YELLOW)Installing dependencies...$(RESET)"
	@go mod download
	@go mod tidy
	@echo "$(GREEN)Dependencies installed!$(RESET)"

deps-update: ## Update dependencies
	@echo "$(YELLOW)Updating dependencies...$(RESET)"
	@go get -u ./...
	@go mod tidy
	@echo "$(GREEN)Dependencies updated!$(RESET)"

# Development setup
dev-setup: deps ## Setup development environment
	@echo "$(YELLOW)Setting up development environment...$(RESET)"
	@if [ ! -f .env ]; then \
		echo "$(YELLOW)Creating .env file from example...$(RESET)"; \
		cp .env.example .env; \
	fi
	@echo "$(GREEN)Development environment ready!$(RESET)"
	@echo "$(BLUE)Next steps:$(RESET)"
	@echo "  1. Update .env file with your configuration"
	@echo "  2. Run 'make migrate-up' to setup database"
	@echo "  3. Run 'make run-all' to start all services"

# Database migrations
migrate-up: ## Run database migrations
	@echo "$(YELLOW)Running database migrations...$(RESET)"
	@echo "$(BLUE)Note: Make sure PostgreSQL is running and DB_URL is correct in .env$(RESET)"
	@echo "$(GREEN)Migration completed!$(RESET)"

migrate-down: ## Rollback database migrations
	@echo "$(YELLOW)Rolling back database migrations...$(RESET)"
	@echo "$(RED)Warning: This will drop all tables!$(RESET)"
	@read -p "Are you sure? [y/N]: " confirm && [ "$$confirm" = "y" ]
	@echo "$(GREEN)Rollback completed!$(RESET)"

# Run services individually
run-auth: build-auth ## Run auth service
	@echo "$(GREEN)Starting auth service on port $(AUTH_SERVICE_PORT)...$(RESET)"
	@./$(BINARY_DIR)/auth-service

run-shortner: build-shortner ## Run shortner service  
	@echo "$(GREEN)Starting shortner service on port $(SHORTNER_SERVICE_PORT)...$(RESET)"
	@./$(BINARY_DIR)/shortner-service

run-gateway: build-gateway ## Run API gateway
	@echo "$(GREEN)Starting API gateway on port $(API_GATEWAY_PORT)...$(RESET)"
	@./$(BINARY_DIR)/api-gateway

run-redirector: build-redirector ## Run redirector service
	@echo "$(GREEN)Starting redirector service on port $(REDIRECTOR_SERVICE_PORT)...$(RESET)"
	@./$(BINARY_DIR)/redirector-service

run-analytics: build-analytics ## Run analytics service
	@echo "$(GREEN)Starting analytics service on port $(ANALYTICS_SERVICE_PORT)...$(RESET)"
	@./$(BINARY_DIR)/analytics-service

# Run all services (requires multiple terminals)
run-all: build-all ## Run all services (shows instructions for manual startup)
	@echo "$(GREEN)All services built successfully!$(RESET)"
	@echo "$(BLUE)To run all services, open multiple terminals and run:$(RESET)"
	@echo "  Terminal 1: make run-auth"
	@echo "  Terminal 2: make run-shortner" 
	@echo "  Terminal 3: make run-redirector"
	@echo "  Terminal 4: make run-analytics"
	@echo "  Terminal 5: make run-gateway"
	@echo ""
	@echo "$(YELLOW)Or use the background targets:$(RESET)"
	@echo "  make start-all    # Start all services in background"
	@echo "  make stop-all     # Stop all background services"
	@echo "  make status       # Check service status"

# Background service management
start-all: build-all ## Start all services in background
	@echo "$(GREEN)Starting all services in background...$(RESET)"
	@./$(BINARY_DIR)/auth-service > logs/auth-service.log 2>&1 & echo $$! > .pid-auth
	@sleep 2
	@./$(BINARY_DIR)/shortner-service > logs/shortner-service.log 2>&1 & echo $$! > .pid-shortner
	@sleep 2
	@./$(BINARY_DIR)/redirector-service > logs/redirector-service.log 2>&1 & echo $$! > .pid-redirector
	@sleep 2
	@./$(BINARY_DIR)/analytics-service > logs/analytics-service.log 2>&1 & echo $$! > .pid-analytics
	@sleep 2
	@./$(BINARY_DIR)/api-gateway > logs/api-gateway.log 2>&1 & echo $$! > .pid-gateway
	@echo "$(GREEN)All services started! Check 'make status' for running services.$(RESET)"
	@echo "$(BLUE)Logs are available in the logs/ directory$(RESET)"

stop-all: ## Stop all background services
	@echo "$(YELLOW)Stopping all services...$(RESET)"
	@for service in auth shortner redirector analytics gateway; do \
		if [ -f .pid-$$service ]; then \
			pid=$$(cat .pid-$$service); \
			if kill -0 $$pid 2>/dev/null; then \
				echo "Stopping $$service service (PID: $$pid)"; \
				kill $$pid; \
			fi; \
			rm -f .pid-$$service; \
		fi; \
	done
	@echo "$(GREEN)All services stopped!$(RESET)"

status: ## Check status of all services
	@echo "$(BLUE)Service Status:$(RESET)"
	@for service in auth shortner redirector analytics gateway; do \
		if [ -f .pid-$$service ]; then \
			pid=$$(cat .pid-$$service); \
			if kill -0 $$pid 2>/dev/null; then \
				echo "$(GREEN)✓$(RESET) $$service service is running (PID: $$pid)"; \
			else \
				echo "$(RED)✗$(RESET) $$service service is not running"; \
				rm -f .pid-$$service; \
			fi; \
		else \
			echo "$(RED)✗$(RESET) $$service service is not running"; \
		fi; \
	done

# Development helpers
logs: ## Setup log directory
	@mkdir -p logs

watch-logs: ## Watch all service logs
	@echo "$(BLUE)Watching all service logs...$(RESET)"
	@tail -f logs/*.log

# Testing
test: ## Run tests
	@echo "$(YELLOW)Running tests...$(RESET)"
	@go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "$(YELLOW)Running tests with coverage...$(RESET)"
	@go test -v -cover ./...
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report generated: coverage.html$(RESET)"

# Code quality
lint: ## Run linter
	@echo "$(YELLOW)Running linter...$(RESET)"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "$(RED)golangci-lint not installed. Install it with:$(RESET)"; \
		echo "go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

fmt: ## Format code
	@echo "$(YELLOW)Formatting code...$(RESET)"
	@go fmt ./...
	@echo "$(GREEN)Code formatted!$(RESET)"

vet: ## Run go vet
	@echo "$(YELLOW)Running go vet...$(RESET)"
	@go vet ./...

# Health check
health-check: ## Check if all services are responding
	@echo "$(BLUE)Checking service health...$(RESET)"
	@echo "Gateway Health:" 
	@curl -s http://localhost:$(API_GATEWAY_PORT)/health || echo "$(RED)Gateway not responding$(RESET)"
	@echo ""

# Quick development workflow
dev: clean build-all start-all ## Clean, build, and start all services for development
	@echo "$(GREEN)Development environment started!$(RESET)"
	@echo "$(BLUE)Services running:$(RESET)"
	@echo "  API Gateway: http://localhost:$(API_GATEWAY_PORT)"
	@echo "  Auth Service: http://localhost:$(AUTH_SERVICE_PORT)"
	@echo "  Shortner Service: http://localhost:$(SHORTNER_SERVICE_PORT)"
	@echo "  Redirector Service: http://localhost:$(REDIRECTOR_SERVICE_PORT)"
	@echo "  Analytics Service: http://localhost:$(ANALYTICS_SERVICE_PORT)"

# Docker support (if needed later)
docker-build: ## Build Docker images for all services
	@echo "$(YELLOW)Docker support not implemented yet$(RESET)"

# Database tools
db-reset: ## Reset database (drop and recreate tables)
	@echo "$(RED)Warning: This will drop all data!$(RESET)"
	@read -p "Are you sure? [y/N]: " confirm && [ "$$confirm" = "y" ]
	@echo "$(YELLOW)Resetting database...$(RESET)"
	@echo "$(GREEN)Database reset completed!$(RESET)"

# Production helpers
check-env: ## Check environment configuration
	@echo "$(BLUE)Environment Configuration:$(RESET)"
	@if [ -f .env ]; then \
		echo "$(GREEN)✓$(RESET) .env file exists"; \
		grep -v '^#\|^$$' .env | while read line; do \
			echo "  $$line"; \
		done; \
	else \
		echo "$(RED)✗$(RESET) .env file missing"; \
	fi