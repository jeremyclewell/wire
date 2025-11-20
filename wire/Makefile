.PHONY: all build test lint format clean help

# Default target
all: format lint test build

# Build all packages and CLI binaries
build:
	@echo "Building all packages..."
	go build ./...
	@echo "Building CLI binaries..."
	go build -o bin/wire-actor ./actor/cmd
	go build -o bin/wire-message ./message/cmd
	go build -o bin/wire-protocol ./protocol/cmd
	go build -o bin/wire-observer ./observer/cmd
	go build -o bin/wire-version ./version/cmd

# Run all tests with coverage
test:
	@echo "Running tests..."
	go test ./... -cover -v

# Run tests with detailed coverage report
test-coverage:
	@echo "Running tests with coverage report..."
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run linter (golangci-lint)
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

# Show help
help:
	@echo "Available targets:"
	@echo "  all            - Format, lint, test, and build (default)"
	@echo "  build          - Build all packages and CLI binaries"
	@echo "  test           - Run all tests with coverage"
	@echo "  test-coverage  - Run tests and generate HTML coverage report"
	@echo "  lint           - Run golangci-lint"
	@echo "  format         - Run go fmt on all packages"
	@echo "  clean          - Remove build artifacts and coverage files"
	@echo "  help           - Show this help message"
