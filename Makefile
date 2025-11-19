.PHONY: help build test test-unit test-integration test-cli-integration test-cli-manual serve run clean fmt lint docker-build docker-run

# Default target
help:
	@echo "Available targets:"
	@echo "  make build                 - Build the server binary (single binary with MCP and CLI)"
	@echo "  make test                  - Run all tests (unit, integration, and CLI)"
	@echo "  make test-unit             - Run unit tests only"
	@echo "  make test-integration      - Run MCP integration tests only"
	@echo "  make test-cli-integration  - Run CLI integration tests"
	@echo "  make test-cli-manual       - Run manual CLI smoke tests"
	@echo "  make serve                 - Start MCP server"
	@echo "  make run                   - Alias for serve"
	@echo "  make clean                 - Clean build artifacts"
	@echo "  make fmt                   - Format code"
	@echo "  make lint                  - Run linters"
	@echo "  make docker-build          - Build Docker image"
	@echo "  make docker-run            - Run Docker container"

# Build single binary with both MCP server and CLI
build:
	@echo "Building server with MCP and CLI support..."
	go build -o bin/server ./cmd/server

# Run all tests (unit, MCP integration, and CLI integration)
test: test-unit test-integration test-cli-integration
	@echo "All tests completed successfully"

# Run unit tests only (domain logic)
test-unit:
	@echo "Running unit tests..."
	go test -v -race ./internal/...

# Run MCP integration tests only
test-integration:
	@echo "Running MCP integration tests..."
	go test -v -race ./tests/integration/...

# Run CLI integration tests (builds binary via TestMain)
test-cli-integration:
	@echo "Running CLI integration tests..."
	@if [ -d "tests/cli" ]; then \
		go test -v ./tests/cli/...; \
	else \
		echo "No CLI integration tests found (tests/cli/ does not exist)"; \
	fi

# Manual CLI smoke tests
test-cli-manual: build
	@echo "Running manual CLI smoke tests..."
	@if [ -f "bin/server" ]; then \
		echo "\nTesting help command..."; \
		./bin/server --help || true; \
		echo "\nTesting version..."; \
		./bin/server --version || true; \
		echo "\nNote: Add your tool-specific tests here as you implement them"; \
		echo "Example:"; \
		echo "  ./bin/server search --query 'test' --limit 5"; \
		echo "  ./bin/server calculate --operation add --a 10 --b 20"; \
	else \
		echo "Binary not found. Run 'make build' first."; \
		exit 1; \
	fi

# Start MCP server (stdio transport)
serve: build
	@echo "Starting MCP server..."
	./bin/server serve

# Run the server (alias for serve)
run: serve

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
