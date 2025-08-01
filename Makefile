# Go Web App Boilerplate Makefile

# Variables
APP_NAME := go-web-app
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "v1.0.0")
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || echo "unknown")
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME) -X main.gitCommit=$(GIT_COMMIT)"

# Directories
BUILD_DIR := build
CMD_DIR := cmd/server
PKG_DIR := pkg
CONFIGS_DIR := configs

# Go related variables
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod
GOFMT := $(GOCMD) fmt
GOVET := $(GOCMD) vet

# Binary names
BINARY_NAME := $(APP_NAME)
BINARY_UNIX := $(BINARY_NAME)_unix
BINARY_WINDOWS := $(BINARY_NAME).exe

# Legacy services (keeping for backward compatibility)
SERVICES := log-service auth-service user-service member-service inventory-service

.PHONY: all build run clean install deps help

# Default target
all: clean deps fmt vet test build

# Help target
help:
	@echo "Available targets:"
	@echo "  build          - Build the main application"
	@echo "  build-services - Build legacy services"
	@echo "  build-linux    - Build for Linux"
	@echo "  build-windows  - Build for Windows"
	@echo "  build-mac      - Build for macOS"
	@echo "  build-all      - Build for all platforms"
	@echo "  clean          - Clean build artifacts"
	@echo "  deps           - Download dependencies"
	@echo "  deps-update    - Update dependencies"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage"
	@echo "  test-race      - Run tests with race detection"
	@echo "  fmt            - Format code"
	@echo "  vet            - Run go vet"
	@echo "  lint           - Run golangci-lint"
	@echo "  security       - Run security checks"
	@echo "  run            - Run the main application"
	@echo "  run-dev        - Run in development mode"
	@echo "  run-prod       - Run in production mode"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run Docker container"
	@echo "  install-tools  - Install development tools"

# Build targets
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./$(CMD_DIR)

# Legacy services build (backward compatibility)
build-services:
	@echo "Building all legacy services..."
	@mkdir -p bin
	@for service in $(SERVICES); do \
		if [ -d "./cmd/$$service" ]; then \
			echo "Building $$service..."; \
			go build -o bin/$$service ./cmd/$$service; \
		fi; \
	done
	@echo "All services built successfully."

build-linux:
	@echo "Building for Linux..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_UNIX) ./$(CMD_DIR)

build-windows:
	@echo "Building for Windows..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_WINDOWS) ./$(CMD_DIR)

build-mac:
	@echo "Building for macOS..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)_darwin ./$(CMD_DIR)

build-all: build-linux build-windows build-mac

# Clean target
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Cleaned."

# Dependencies
deps:
	@echo "Installing Go dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy
	$(GOMOD) verify
	@echo "Dependencies installed."

deps-update:
	@echo "Updating dependencies..."
	$(GOGET) -u ./...
	$(GOMOD) tidy

# Testing
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-race:
	@echo "Running tests with race detection..."
	$(GOTEST) -v -race ./...

test-bench:
	@echo "Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

# Code quality
fmt:
	@echo "Formatting code..."
	$(GOFMT) ./...

vet:
	@echo "Running go vet..."
	$(GOVET) ./...

lint:
	@echo "Running golangci-lint..."
	@which golangci-lint > /dev/null 2>&1 || (echo "golangci-lint not installed. Run 'make install-tools'" && exit 1)
	golangci-lint run

security:
	@echo "Running security checks..."
	@which gosec > /dev/null 2>&1 || (echo "gosec not installed. Run 'make install-tools'" && exit 1)
	gosec ./...

# Run targets
run: build
	@echo "Running $(APP_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME) -config=$(CONFIGS_DIR)/config.yaml

run-dev:
	@echo "Running in development mode..."
	$(GOCMD) run ./$(CMD_DIR) -config=$(CONFIGS_DIR)/config.yaml

run-prod:
	@echo "Running in production mode..."
	$(GOCMD) run ./$(CMD_DIR) -config=$(CONFIGS_DIR)/config.prod.yaml

# Legacy service run (backward compatibility)
run-service:
	@if [ -z "$(service)" ]; then \
		echo "Usage: make run-service service=<service-name>"; \
		echo "Available services: $(SERVICES)"; \
		exit 1; \
	fi
	@if [ ! -f "./bin/$(service)" ]; then \
		echo "Service $(service) not built. Run 'make build-services' first."; \
		exit 1; \
	fi
	@echo "Running $(service)..."
	@./bin/$(service)

# Docker targets
docker-build:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):$(VERSION) .
	docker tag $(APP_NAME):$(VERSION) $(APP_NAME):latest

docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 --env-file .env $(APP_NAME):latest

# Development tools installation
install-tools:
	@echo "Installing development tools..."
	$(GOGET) github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	$(GOGET) github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	$(GOGET) github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Legacy install target (backward compatibility)
install: install-tools

# Code generation
generate:
	@echo "Generating code..."
	$(GOCMD) generate ./...

# Development workflow
dev: deps fmt vet test run-dev

# CI/CD workflow
ci: deps fmt vet lint security test-coverage build

# Legacy service targets (backward compatibility)
run-log-service:
	$(MAKE) run-service service=log-service

run-auth-service:
	$(MAKE) run-service service=auth-service

run-user-service:
	$(MAKE) run-service service=user-service

run-member-service:
	$(MAKE) run-service service=member-service

run-inventory-service:
	$(MAKE) run-service service=inventory-service