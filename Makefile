.PHONY: help build test clean run example

help: ## Display this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

build: ## Build the example application
	go build -o bin/example.exe ./example

test: ## Run tests
	go test -v ./opayo/...

clean: ## Clean build artifacts
	rm -rf bin/
	go clean

run: build ## Build and run the example
	./bin/example.exe

example: ## Run the example without building binary
	go run ./example/main.go

deps: ## Download dependencies
	go mod download
	go mod tidy

fmt: ## Format code
	go fmt ./...

vet: ## Run go vet
	go vet ./...

lint: fmt vet ## Run formatters and linters

all: clean deps lint test build ## Run all checks and build
