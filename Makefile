.PHONY: build test lint format clean

build:
	go build ./...

test:
	go test ./... -v

lint:
	golangci-lint run

format:
	go fmt ./...

clean:
	go clean
	rm -f coverage.out
