.PHONY: build test lint format clean help

help:
	@echo "Wire Framework Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  build   - Build all binaries"
	@echo "  test    - Run all tests"
	@echo "  lint    - Run golangci-lint"
	@echo "  format  - Format all Go code"
	@echo "  clean   - Remove build artifacts"

build:
	@echo "Building Wire framework..."
	go build ./...

test:
	@echo "Running tests..."
	go test ./... -run . -v

lint:
	@echo "Running golangci-lint..."
	golangci-lint run

format:
	@echo "Formatting Go code..."
	go fmt ./...

clean:
	@echo "Cleaning build artifacts..."
	go clean
	rm -f coverage.out
