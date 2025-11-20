# Wire Framework Makefile

.PHONY: all build test lint format clean help

all: format lint test build

## build: Build all packages and binaries
build:
	@echo "Building all packages..."
	go build ./...

## test: Run all tests with coverage
test:
	@echo "Running tests..."
	go test ./... -run . -v -cover

## lint: Run linters and static analysis
lint:
	@echo "Running golangci-lint..."
	golangci-lint run

## format: Format all Go code
format:
	@echo "Formatting code..."
	go fmt ./...

## clean: Remove build artifacts
clean:
	@echo "Cleaning build artifacts..."
	go clean
	rm -f coverage.out

## help: Display this help message
help:
	@echo "Available targets:"
	@grep -E '^##' Makefile | sed 's/^## //'
