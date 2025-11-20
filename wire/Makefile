# Wire Framework Makefile

.PHONY: all build test lint format clean install help

# Default target
all: format lint test build

# Build all CLI binaries
build:
	@echo "Building all packages..."
	go build ./...
	@echo "Building CLI binaries..."
	go build -o bin/wire-actor ./actor/cmd
	go build -o bin/wire-message ./message/cmd
	go build -o bin/wire-protocol ./protocol/cmd
	go build -o bin/wire-observer ./observer/cmd
	go build -o bin/wire-version ./version/cmd

# Run all tests with verbose output
test:
	@echo "Running tests..."
	go test ./... -run . -v

# Run tests with coverage
coverage:
	@echo "Running tests with coverage..."
	go test ./... -cover -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Lint code
lint:
	@echo "Running linter..."
	golangci-lint run

# Format code
format:
	@echo "Formatting code..."
	go fmt ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean

# Install CLI binaries to $GOPATH/bin
install:
	@echo "Installing CLI binaries..."
	go install ./actor/cmd
	go install ./message/cmd
	go install ./protocol/cmd
	go install ./observer/cmd
	go install ./version/cmd

# Run go mod tidy
tidy:
	@echo "Tidying dependencies..."
	go mod tidy

# Help target
help:
	@echo "Wire Framework Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  all       - Format, lint, test, and build (default)"
	@echo "  build     - Build all packages and CLI binaries"
	@echo "  test      - Run all tests with verbose output"
	@echo "  coverage  - Run tests with coverage report"
	@echo "  lint      - Run golangci-lint"
	@echo "  format    - Format all Go code"
	@echo "  clean     - Remove build artifacts"
	@echo "  install   - Install CLI binaries to \$$GOPATH/bin"
	@echo "  tidy      - Run go mod tidy"
	@echo "  help      - Show this help message"
