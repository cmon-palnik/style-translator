# Variable definitions
BINARY_NAME=style-intent-translator
PORT=8080

.PHONY: all build run test clean tidy help

all: test build

help: ## Display this help screen
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

tidy: ## Clean and verify Go modules
	@echo "Checking and tidying Go modules..."
	go mod tidy

test: tidy ## Run all tests (Unit and Integration)
	@echo "Running tests..."
	go test -v ./...

build: test ## Compile the application into a single binary (includes embedded frontend)
	@echo "Building production binary..."
	go build -o $(BINARY_NAME) main.go

run: ## Start the application in development mode
	@echo "Starting application on http://localhost:$(PORT)..."
	@if [ ! -f .env ]; then \
		echo "Warning: .env file missing. Creating from .env.example..."; \
		cp .env.example .env; \
	fi
	go run main.go

clean: ## Remove built binary artifacts
	@echo "Cleaning build artifacts..."
	rm -f $(BINARY_NAME)