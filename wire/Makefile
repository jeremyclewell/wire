.PHONY: build test lint format clean

# Build all binaries
build:
	go build ./...

# Run all tests
test:
	go test ./... -v

# Run linter
lint:
	golangci-lint run

# Format code
format:
	go fmt ./...

# Clean build artifacts
clean:
	go clean
	rm -rf bin/

# Run tests with coverage
coverage:
	go test ./... -cover -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
