.PHONY: build test lint format clean install

# Build all binaries
build:
	@echo "Building all CLI binaries..."
	go build -o bin/wire-actor ./actor/cmd/
	go build -o bin/wire-message ./message/cmd/
	go build -o bin/wire-protocol ./protocol/cmd/
	go build -o bin/wire-observer ./observer/cmd/
	go build -o bin/wire-version ./version/cmd/

# Run all tests
test:
	@echo "Running tests..."
	go test ./... -v -cover

# Run tests with coverage report
test-cover:
	@echo "Running tests with coverage..."
	go test ./... -cover -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

# Lint code
lint:
	@echo "Running linters..."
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

# Install binaries to GOPATH/bin
install: build
	@echo "Installing binaries..."
	cp bin/* $(GOPATH)/bin/

# Run all checks (format, lint, test)
check: format lint test

# Build and run integration tests
integration-test:
	@echo "Running integration tests..."
	go test ./integration/... -v
