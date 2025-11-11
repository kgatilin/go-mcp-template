.PHONY: help build test test-unit test-integration run clean fmt lint docker-build docker-run

# Default target
help:
	@echo "Available targets:"
	@echo "  make build             - Build the server binary"
	@echo "  make test              - Run all tests"
	@echo "  make test-unit         - Run unit tests only"
	@echo "  make test-integration  - Run integration tests only"
	@echo "  make run               - Run the server"
	@echo "  make clean             - Clean build artifacts"
	@echo "  make fmt               - Format code"
	@echo "  make lint              - Run linters"
	@echo "  make docker-build      - Build Docker image"
	@echo "  make docker-run        - Run Docker container"

# Build the server
build:
	@echo "Building server..."
	go build -o bin/server ./cmd/server

# Run all tests
test:
	@echo "Running all tests..."
	go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...

# Run unit tests only
test-unit:
	@echo "Running unit tests..."
	go test -v -race ./internal/...

# Run integration tests only
test-integration:
	@echo "Running integration tests..."
	go test -v -race ./tests/integration/...

# Run the server
run: build
	@echo "Starting server..."
	./bin/server

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.txt
	go clean

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	gofmt -s -w .

# Run linters (requires golangci-lint)
lint:
	@echo "Running linters..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed. Install it from https://golangci-lint.run/"; \
	fi

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t mcp-server-template:latest .

# Run Docker container
docker-run:
	@echo "Running Docker container..."
	docker run --rm -i mcp-server-template:latest

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod verify

# Update dependencies
deps-update:
	@echo "Updating dependencies..."
	go get -u ./...
	go mod tidy

# Generate test coverage report
coverage: test
	@echo "Generating coverage report..."
	go tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report generated: coverage.html"
