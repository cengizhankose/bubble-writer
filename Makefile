# Bubble Writer Makefile

.PHONY: build run clean test fmt lint install dev help

# Application name
APP_NAME := bubble-writer
BINARY := ./$(APP_NAME)

# Build configuration
BUILD_DIR := ./bin
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# Go build flags
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.Commit=$(COMMIT) -X main.BuildDate=$(BUILD_DATE)"

# Default target
help: ## Show this help message
	@echo "Bubble Writer - Typing Practice Game"
	@echo ""
	@echo "Available commands:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development
dev: ## Run in development mode with auto-reload
	@echo "🚀 Starting development server..."
	go run ./cmd/bubble-writer

run: build ## Build and run the application
	@echo "🎮 Running Bubble Writer..."
	$(BINARY)

# Building
build: ## Build the application
	@echo "🔨 Building $(APP_NAME)..."
	go build $(LDFLAGS) -o $(BINARY) ./cmd/bubble-writer

build-prod: ## Build production binary with optimizations
	@echo "🏗️ Building production binary..."
	CGO_ENABLED=1 go build -ldflags "-s -w -X main.Version=$(VERSION) -X main.Commit=$(COMMIT) -X main.BuildDate=$(BUILD_DATE)" -o $(BINARY) ./cmd/bubble-writer

install: build ## Install the application to GOBIN
	@echo "📦 Installing $(APP_NAME)..."
	go install $(LDFLAGS) ./cmd/bubble-writer

# Testing
test: ## Run all tests
	@echo "🧪 Running tests..."
	go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "📊 Running tests with coverage..."
	go test -v -cover ./...

test-coverage-html: ## Run tests with coverage and generate HTML report
	@echo "📈 Generating coverage report..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Code quality
fmt: ## Format Go code
	@echo "✨ Formatting code..."
	go fmt ./...

lint: ## Run linter
	@echo "🔍 Running linter..."
	golangci-lint run

vet: ## Run go vet
	@echo "🔎 Running go vet..."
	go vet ./...

check: fmt vet lint ## Run all code quality checks

# Cleaning
clean: ## Clean build artifacts
	@echo "🧹 Cleaning..."
	rm -f $(BINARY)
	rm -f coverage.out coverage.html
	rm -rf vendor/

# Dependencies
deps: ## Download and verify dependencies
	@echo "📦 Managing dependencies..."
	go mod download
	go mod verify
	go mod tidy

deps-update: ## Update dependencies
	@echo "⬆️ Updating dependencies..."
	go get -u ./...
	go mod tidy

# Development tools
tools-install: ## Install development tools
	@echo "🛠️ Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Documentation
docs: ## Generate documentation
	@echo "📚 Generating documentation..."
	@if [ -d "docs" ]; then echo "Documentation available in docs/"; fi

# Release
release: clean test build-prod ## Prepare a release
	@echo "🚀 Preparing release v$(VERSION)"
	@echo "Binary: $(BINARY)"
	@echo "Version: $(VERSION)"
	@echo "Commit: $(COMMIT)"
	@echo "Built: $(BUILD_DATE)"

# Configuration
config-example: ## Copy example configuration
	@echo "📄 Copying example configuration..."
	cp configs/default.yaml config.example.yaml
	@echo "Example configuration created: config.example.yaml"

# Docker (for future use)
docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	docker build -t $(APP_NAME):$(VERSION) .

docker-run: ## Run in Docker
	@echo "🐳 Running in Docker..."
	docker run --rm -it $(APP_NAME):$(VERSION)

# Development shortcuts
b: build ## Shortcut for build
r: run ## Shortcut for run
t: test ## Shortcut for test
c: clean ## Shortcut for clean

# Quick start
quick-start: deps build ## Quick setup for first-time users
	@echo "🎉 Quick setup complete!"
	@echo "Run './$(APP_NAME)' to start the application"

# Version info
version: ## Show version information
	@echo "Bubble Writer"
	@echo "Version: $(VERSION)"
	@echo "Commit: $(COMMIT)"
	@echo "Build Date: $(BUILD_DATE)"
	@echo "Go Version: $(shell go version)"

# Check Go version
check-go: ## Check if Go version is compatible
	@echo "🐹 Checking Go version..."
	@go version | grep -E "go1\.2[1-9]|go1\.[3-9][0-9]|go[2-9]" || (echo "❌ Go version 1.21+ required" && exit 1)
	@echo "✅ Go version compatible"