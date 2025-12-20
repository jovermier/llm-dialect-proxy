.PHONY: help build build-minimal build-full test test-coverage run clean docker-build docker-run docker-stop install format lint check

# Default target
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Variables
BINARY_NAME=proxy
BUILD_DIR=build
DOCKER_IMAGE=llm-dialect-proxy
DOCKER_TAG=latest

# Go settings
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build settings
LDFLAGS=-ldflags "-X main.Version=$(shell git describe --tags --always --dirty) -X main.BuildTime=$(shell date -u '+%Y-%m-%d_%H:%M:%S') -X main.GitCommit=$(shell git rev-parse HEAD)"

# Build targets
build: ## Build the proxy binary
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) cmd/proxy/main.go
	@echo "Built $(BUILD_DIR)/$(BINARY_NAME)"

build-minimal: ## Build minimal binary without optional features
	@echo "Building minimal $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -tags "" -o $(BUILD_DIR)/$(BINARY_NAME)-minimal cmd/proxy/main.go
	@echo "Built $(BUILD_DIR)/$(BINARY_NAME)-minimal"

build-full: ## Build binary with all optional features
	@echo "Building full $(BINARY_NAME) with all features..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -tags "metrics,cors,tracing,auth" -o $(BUILD_DIR)/$(BINARY_NAME)-full cmd/proxy/main.go
	@echo "Built $(BUILD_DIR)/$(BINARY_NAME)-full"

build-linux: ## Build binary for Linux
	@echo "Building $(BINARY_NAME) for Linux..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux cmd/proxy/main.go
	@echo "Built $(BUILD_DIR)/$(BINARY_NAME)-linux"

# Testing
test: ## Run tests
	@echo "Running tests..."
	$(GOTEST) -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-race: ## Run tests with race detection
	@echo "Running tests with race detection..."
	$(GOTEST) -race -v ./...

# Development
run: ## Run the proxy locally
	@echo "Starting $(BINARY_NAME)..."
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) cmd/proxy/main.go
	./$(BUILD_DIR)/$(BINARY_NAME)

run-dev: ## Run in development mode with OpenRouter
	@echo "Starting $(BINARY_NAME) in development mode..."
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) cmd/proxy/main.go
	ROUTES="*::https://openrouter.ai/api/v1::passthrough::{model}::openai::openai" ./$(BUILD_DIR)/$(BINARY_NAME)

# Code quality
format: ## Format Go code
	@echo "Formatting code..."
	$(GOCMD) fmt ./...

lint: ## Run golangci-lint
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install with: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b \$$(go env GOPATH)/bin v1.54.2"; \
	fi

check: format lint test ## Run all code quality checks

# Dependencies
deps: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

deps-update: ## Update dependencies
	@echo "Updating dependencies..."
	$(GOGET) -u ./...
	$(GOMOD) tidy

# Docker
docker-build: ## Build Docker image
	@echo "Building Docker image $(DOCKER_IMAGE):$(DOCKER_TAG)..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo "Built $(DOCKER_IMAGE):$(DOCKER_TAG)"

docker-run: docker-build ## Run Docker container
	@echo "Running $(DOCKER_IMAGE):$(DOCKER_TAG)..."
	docker run --rm -it -p 8080:8080 \
		-e OPENROUTER_API_KEY=$(OPENROUTER_API_KEY) \
		-e ROUTES="*::https://openrouter.ai/api/v1::passthrough::{model}::openai::openai" \
		$(DOCKER_IMAGE):$(DOCKER_TAG)

docker-stop: ## Stop and remove Docker containers
	@echo "Stopping Docker containers..."
	docker stop $$(docker ps -q --filter "name=$(DOCKER_IMAGE)") 2>/dev/null || true
	docker rm $$(docker ps -aq --filter "name=$(DOCKER_IMAGE)") 2>/dev/null || true

docker-compose-up: ## Start services with docker-compose
	@echo "Starting services with docker-compose..."
	docker-compose up -d
	@echo "Services started. Proxy available at http://localhost:8080"

docker-compose-down: ## Stop services with docker-compose
	@echo "Stopping services with docker-compose..."
	docker-compose down

docker-compose-logs: ## Show docker-compose logs
	docker-compose logs -f

# Installation
install: build ## Install binary to GOPATH/bin
	@echo "Installing $(BINARY_NAME)..."
	$(GOBUILD) $(LDFLAGS) -o $$($(GOCMD) env GOPATH)/bin/$(BINARY_NAME) cmd/proxy/main.go
	@echo "Installed to $$($(GOCMD) env GOPATH)/bin/$(BINARY_NAME)"

# Clean
clean: ## Clean build artifacts
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

docker-clean: ## Clean Docker images and containers
	@echo "Cleaning Docker..."
	docker system prune -f
	docker volume prune -f

# Release
release: test build-linux docker-build ## Prepare a release
	@echo "Release prepared!"
	@echo "Binary: $(BUILD_DIR)/$(BINARY_NAME)-linux"
	@echo "Docker image: $(DOCKER_IMAGE):$(DOCKER_TAG)"

# Quick start
quick-start: ## Quick start for development
	@echo "Quick starting LLM Dialect Proxy..."
	@if [ -z "$(OPENROUTER_API_KEY)" ]; then \
		echo "Error: OPENROUTER_API_KEY environment variable not set"; \
		echo "Set it with: export OPENROUTER_API_KEY=your-api-key"; \
		exit 1; \
	fi
	$(MAKE) deps
	$(MAKE) build
	$(MAKE) run-dev

# Local development with Ollama
dev-ollama: ## Start with local Ollama
	@echo "Starting with Ollama support..."
	docker-compose --profile local up -d
	@echo "Services started. Ollama available at http://localhost:11434"
	@echo "Proxy available at http://localhost:8080"

# Production deployment
deploy-prod: ## Deploy to production (placeholder)
	@echo "Production deployment not yet implemented"
	@echo "Consider using Kubernetes manifests in k8s/"

# Version info
version: ## Show version information
	@echo "Version: $(shell git describe --tags --always --dirty)"
	@echo "Commit: $(shell git rev-parse HEAD)"
	@echo "Build time: $(shell date -u '+%Y-%m-%d_%H:%M:%S')"