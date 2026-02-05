.PHONY: build run test clean install help docker-build docker-run docker-up docker-down docker-logs

# Variables
BINARY_NAME=flights-api
MAIN_PATH=main.go
DOCKER_IMAGE=flights-api

# Build the application
build:
	@echo "Building..."
	@go build -o $(BINARY_NAME) $(MAIN_PATH)
	@echo "Build complete: $(BINARY_NAME)"

# Run the application
run:
	@echo "Starting server..."
	@go run $(MAIN_PATH)

# Run with verbose logging
run-verbose:
	@echo "Starting server with verbose logging..."
	@GIN_MODE=debug go run $(MAIN_PATH)

# Install dependencies
install:
	@echo "Installing dependencies..."
	@GOSUMDB=off go mod download
	@go mod tidy
	@echo "Dependencies installed"

# Test the API
test:
	@echo "Running tests..."
	@go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f $(BINARY_NAME)
	@go clean
	@echo "Clean complete"

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Lint code (requires golangci-lint)
lint:
	@echo "Linting code..."
	@golangci-lint run

# Docker commands
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .
	@echo "Docker image built: $(DOCKER_IMAGE)"

docker-run:
	@echo "Running Docker container..."
	@docker run -p 8080:8080 $(DOCKER_IMAGE)

docker-up:
	@echo "Starting services with docker-compose..."
	@docker-compose up -d
	@echo "Services started. API available at http://localhost:8080"

docker-down:
	@echo "Stopping services..."
	@docker-compose down
	@echo "Services stopped"

docker-logs:
	@echo "Showing logs..."
	@docker-compose logs -f

docker-clean:
	@echo "Cleaning Docker resources..."
	@docker-compose down -v
	@docker rmi $(DOCKER_IMAGE) 2>/dev/null || true
	@echo "Docker resources cleaned"

# Show help
help:
	@echo "Available commands:"
	@echo ""
	@echo "Build & Run:"
	@echo "  make build        - Build the application"
	@echo "  make run          - Run the application"
	@echo "  make run-verbose  - Run with verbose logging"
	@echo ""
	@echo "Development:"
	@echo "  make install      - Install dependencies"
	@echo "  make test         - Run tests"
	@echo "  make fmt          - Format code"
	@echo "  make lint         - Lint code"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run Docker container"
	@echo "  make docker-up    - Start with docker-compose"
	@echo "  make docker-down   - Stop docker-compose services"
	@echo "  make docker-logs  - View docker-compose logs"
	@echo "  make docker-clean - Clean Docker resources"
	@echo ""
	@echo "Cleanup:"
	@echo "  make clean        - Clean build artifacts"
	@echo ""
	@echo "  make help         - Show this help message"
