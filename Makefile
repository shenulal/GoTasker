.PHONY: help build run test clean docker-build docker-run docker-stop deps lint

# Variables
APP_NAME=gotasker
BINARY_DIR=bin
BINARY=$(BINARY_DIR)/$(APP_NAME)
MAIN_PATH=./cmd/server
DOCKER_IMAGE=$(APP_NAME):latest

# Default target
help:
	@echo "GoTasker - Task Management API"
	@echo ""
	@echo "Available targets:"
	@echo "  make build        - Build the application binary"
	@echo "  make run          - Run the application"
	@echo "  make test         - Run all tests"
	@echo "  make test-verbose - Run tests with verbose output"
	@echo "  make test-cover   - Run tests with coverage report"
	@echo "  make clean        - Remove build artifacts"
	@echo "  make deps         - Download dependencies"
	@echo "  make lint         - Run linter (requires golangci-lint)"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run with Docker Compose"
	@echo "  make docker-stop  - Stop Docker containers"
	@echo "  make docker-clean - Remove Docker containers and volumes"

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BINARY_DIR)
	@go build -o $(BINARY) $(MAIN_PATH)
	@echo "Build complete: $(BINARY)"

# Run the application
run:
	@echo "Running $(APP_NAME)..."
	@go run $(MAIN_PATH)

# Run with seed data
run-seed:
	@echo "Running $(APP_NAME) with seed data..."
	@SEED_DATA=true go run $(MAIN_PATH)

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies updated"

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with verbose output
test-verbose:
	@echo "Running tests (verbose)..."
	@go test -v -race ./...

# Run tests with coverage
test-cover:
	@echo "Running tests with coverage..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BINARY_DIR)
	@rm -f *.db *.sqlite *.sqlite3
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .
	@echo "Docker image built: $(DOCKER_IMAGE)"

# Run with Docker Compose
docker-run:
	@echo "Starting with Docker Compose..."
	@docker-compose up -d
	@echo "Application started. Access at http://localhost:8080"

# Stop Docker containers
docker-stop:
	@echo "Stopping Docker containers..."
	@docker-compose down
	@echo "Containers stopped"

# Clean Docker resources
docker-clean:
	@echo "Cleaning Docker resources..."
	@docker-compose down -v
	@docker rmi $(DOCKER_IMAGE) 2>/dev/null || true
	@echo "Docker resources cleaned"

# Install development tools
install-tools:
	@echo "Installing development tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Tools installed"

