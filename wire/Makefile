.PHONY: build test lint format clean all

all: format lint test build

build:
	@echo "Building all packages..."
	go build ./...

test:
	@echo "Running tests..."
	go test ./... -v -cover

lint:
	@echo "Running linter..."
	golangci-lint run

format:
	@echo "Formatting code..."
	go fmt ./...

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	go clean ./...

coverage:
	@echo "Generating coverage report..."
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
