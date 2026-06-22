# SMS Gateway Go Client - Makefile

.PHONY: help build test test-verbose test-race test-coverage lint clean fmt tidy docs

help:
	@echo "SMS Gateway Go Client - Available Commands"
	@echo "=========================================="
	@echo "make build          - Build the package"
	@echo "make test           - Run all tests"
	@echo "make test-verbose   - Run tests with verbose output"
	@echo "make test-race      - Run tests with race detector"
	@echo "make test-coverage  - Run tests with coverage report"
	@echo "make lint           - Run linter"
	@echo "make fmt            - Format code"
	@echo "make tidy           - Tidy dependencies"
	@echo "make clean          - Remove build artifacts"
	@echo "make docs           - Generate documentation"

build:
	@echo "Building SMS Gateway Go Client..."
	go build ./...

test:
	@echo "Running tests..."
	go test -v ./...

test-verbose:
	@echo "Running tests with verbose output..."
	go test -v -count=1 ./...

test-race:
	@echo "Running tests with race detector..."
	go test -race -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint:
	@echo "Running linter..."
	go fmt ./...
	go vet ./...

fmt:
	@echo "Formatting code..."
	go fmt ./...

tidy:
	@echo "Tidying dependencies..."
	go mod tidy

clean:
	@echo "Cleaning up..."
	rm -f coverage.out coverage.html
	go clean -x

docs:
	@echo "Generating documentation..."
	@echo "Documentation available in README.md"
	@echo "Setup guide available in SETUP.md"
	@echo "Contributing guide available in CONTRIBUTING.md"

all: tidy lint test build
	@echo "All checks passed!"
