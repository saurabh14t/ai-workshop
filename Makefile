.PHONY: help build-backend build-frontend build test test-unit test-integration run-backend run-frontend docker-build docker-up docker-down clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build-backend: ## Build the backend
	@echo "Building backend..."
	cd backend && go mod download && go build -o bin/main .

build-frontend: ## Build the frontend
	@echo "Building frontend..."
	cd frontend && npm install && npm run build

build: build-backend build-frontend ## Build both backend and frontend

test-unit: ## Run unit tests
	@echo "Running unit tests..."
	cd backend && go test -v ./services/... ./handlers/...

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	cd backend && go test -v ./integration/...

test: test-unit test-integration ## Run all tests

run-backend: ## Run the backend server
	@echo "Starting backend server..."
	cd backend && go run main.go

run-frontend: ## Run the frontend dev server
	@echo "Starting frontend dev server..."
	cd frontend && npm run dev

docker-build: ## Build Docker image (combined frontend + backend)
	@echo "Building Docker image..."
	docker build -t ai-workshop:latest .

docker-up: ## Start services with docker-compose
	@echo "Starting services with docker-compose..."
	docker-compose up --build

docker-down: ## Stop services with docker-compose
	@echo "Stopping services..."
	docker-compose down

docker-test: ## Build and test Docker image
	@echo "Building and testing Docker image..."
	docker build -t ai-workshop:latest .
	@echo "Docker image built successfully"

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -rf backend/bin
	rm -rf frontend/dist
	rm -rf frontend/node_modules
	@echo "Clean complete"

install-deps: ## Install all dependencies
	@echo "Installing backend dependencies..."
	cd backend && go mod download
	@echo "Installing frontend dependencies..."
	cd frontend && npm install

