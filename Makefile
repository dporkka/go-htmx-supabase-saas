.PHONY: build run test clean docker-build docker-run dev install lint format migrate

# Variables
APP_NAME=saas-platform
MAIN_FILE=cmd/api/main.go
BUILD_DIR=build

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_FILE)
	@echo "Build complete: $(BUILD_DIR)/$(APP_NAME)"

# Run the application
run:
	@go run $(MAIN_FILE)

# Run in development mode with hot reload
dev:
	@air -c .air.toml

# Run tests
test:
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@go test -cover -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@echo "Cleaned build artifacts"

# Install dependencies
install:
	@go mod download
	@go mod tidy

# Run linter
lint:
	@golangci-lint run ./...

# Format code
format:
	@go fmt ./...

# Build Docker image
docker-build:
	@docker build -t $(APP_NAME):latest .

# Run Docker container
docker-run:
	@docker-compose up -d

# Stop Docker containers
docker-stop:
	@docker-compose down

# View logs
docker-logs:
	@docker-compose logs -f app

# Database migrations
migrate-up:
	@supabase db push

migrate-down:
	@supabase db reset

# Generate mocks for testing
generate:
	@go generate ./...

# Run security scan
security:
	@gosec ./...

# Run all checks
check: format lint test security
	@echo "All checks passed!"

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  run            - Run the application"
	@echo "  dev            - Run with hot reload (requires air)"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  clean          - Clean build artifacts"
	@echo "  install        - Install dependencies"
	@echo "  lint           - Run linter"
	@echo "  format         - Format code"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run Docker containers"
	@echo "  docker-stop    - Stop Docker containers"
	@echo "  docker-logs    - View Docker logs"
	@echo "  migrate-up     - Run database migrations"
	@echo "  migrate-down   - Rollback database migrations"
	@echo "  generate       - Generate mocks and code"
	@echo "  security       - Run security scan"
	@echo "  check          - Run all checks"
