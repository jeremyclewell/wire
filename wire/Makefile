# Wire Framework Makefile

.PHONY: all build test lint format clean help

all: format lint test build

## build: Build all CLI binaries
build:
	@echo "Building all CLI binaries..."
	@go build -o bin/wire-actor ./actor/cmd/
	@go build -o bin/wire-message ./message/cmd/
	@go build -o bin/wire-protocol ./protocol/cmd/
	@go build -o bin/wire-observer ./observer/cmd/
	@go build -o bin/wire-version ./version/cmd/
	@echo "Build complete. Binaries in ./bin/"

## test: Run all tests with coverage
test:
	@echo "Running tests..."
	@go test ./... -cover -v

## test-integration: Run integration tests only
test-integration:
	@echo "Running integration tests..."
	@go test ./integration/... -v

## lint: Run golangci-lint
lint:
	@echo "Running linter..."
	@golangci-lint run

## format: Format all Go code
format:
	@echo "Formatting code..."
	@go fmt ./...

## clean: Remove build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@go clean

## coverage: Generate coverage report
coverage:
	@echo "Generating coverage report..."
	@go test ./... -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

## help: Show this help message
help:
	@echo "Wire Framework - Available targets:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'
