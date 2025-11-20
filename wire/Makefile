# Makefile for Wire Framework
# Verily, this file doth contain targets for building, testing, and maintaining the Wire framework

.PHONY: all build test lint format clean help

# Default target
all: format lint test build

# Build all binaries
build:
	@echo "Building all packages..."
	go build ./...
	@echo "Build complete!"

# Run all tests
test:
	@echo "Running tests with verbose output..."
	go test ./... -run . -v

# Run tests with coverage
coverage:
	@echo "Running tests with coverage..."
	go test ./... -cover -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Lint code
lint:
	@echo "Running golangci-lint..."
	golangci-lint run

# Format code
format:
	@echo "Formatting code..."
	go fmt ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f coverage.out coverage.html
	rm -rf bin/
	@echo "Clean complete!"

# Install CLI tools
install:
	@echo "Installing CLI tools..."
	go install ./actor/cmd/...
	go install ./message/cmd/...
	go install ./protocol/cmd/...
	go install ./observer/cmd/...
	go install ./version/cmd/...
	@echo "Installation complete!"

# Run quick tests (no verbose)
test-quick:
	@echo "Running tests quietly..."
	go test ./... -run .

# Help target
help:
	@echo "Wire Framework Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  all         - Format, lint, test, and build (default)"
	@echo "  build       - Build all packages"
	@echo "  test        - Run all tests with verbose output"
	@echo "  test-quick  - Run all tests quietly"
	@echo "  coverage    - Run tests with coverage report"
	@echo "  lint        - Run golangci-lint"
	@echo "  format      - Format code with go fmt"
	@echo "  clean       - Remove build artifacts"
	@echo "  install     - Install CLI tools"
	@echo "  help        - Show this help message"
