# Makefile for Picotador

.PHONY: help build test run clean docker-build docker-run setup lint fmt vet

# Default target
help:
	@echo "Picotador - YouTube Shorts Automation"
	@echo ""
	@echo "Available targets:"
	@echo "  build        - Build the binary"
	@echo "  test         - Run unit tests"
	@echo "  test-int     - Run integration tests (requires PostgreSQL)"
	@echo "  run          - Run the application"
	@echo "  clean        - Clean build artifacts"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run   - Run with Docker Compose"
	@echo "  setup        - Run setup script"
	@echo "  lint         - Run linter (golangci-lint)"
	@echo "  fmt          - Format code"
	@echo "  vet          - Run go vet"
	@echo "  deps         - Download dependencies"

# Build the binary
build:
	@echo "🔨 Building Picotador..."
	@go build -o bin/picotador cmd/picotador/main.go
	@echo "✅ Build complete: bin/picotador"

# Run unit tests
test:
	@echo "🧪 Running unit tests..."
	@go test ./internal/... -v -count=1

# Run integration tests
test-int:
	@echo "🧪 Running integration tests..."
	@go test -v -run TestIntegration -count=1

# Run all tests
test-all: test test-int

# Run the application
run: build
	@echo "🚀 Starting Picotador..."
	@./bin/picotador configs/config.yaml

# Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	@rm -rf bin/
	@go clean -cache
	@echo "✅ Clean complete"

# Build Docker image
docker-build:
	@echo "🐳 Building Docker image..."
	@docker build -t picotador:latest .
	@echo "✅ Docker image built: picotador:latest"

# Run with Docker Compose
docker-run:
	@echo "🐳 Starting with Docker Compose..."
	@docker-compose up -d
	@echo "✅ Started. View logs with: docker-compose logs -f"

# Stop Docker Compose
docker-stop:
	@echo "🛑 Stopping Docker Compose..."
	@docker-compose down

# Run setup script
setup:
	@echo "⚙️  Running setup..."
	@chmod +x scripts/setup.sh
	@./scripts/setup.sh

# Download dependencies
deps:
	@echo "📦 Downloading dependencies..."
	@go mod tidy
	@go mod verify

# Format code
fmt:
	@echo "🎨 Formatting code..."
	@go fmt ./...
	@echo "✅ Formatting complete"

# Run go vet
vet:
	@echo "🔍 Running go vet..."
	@go vet ./...
	@echo "✅ Vet complete"

# Run linter (requires golangci-lint)
lint:
	@echo "🔍 Running linter..."
	@golangci-lint run ./...
	@echo "✅ Lint complete"

# Generate mocks (if using mockgen)
mocks:
	@echo "🎭 Generating mocks..."
	@go generate ./...
	@echo "✅ Mocks generated"

# Install development tools
install-tools:
	@echo "🛠️  Installing development tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install github.com/vektra/mockery/v2@latest
	@echo "✅ Tools installed"

# Database migration (if using migrate tool)
migrate-up:
	@echo "⬆️  Running migrations up..."
	@migrate -path migrations -database "postgres://picotador:picotador_password@localhost:5432/picotador?sslmode=disable" up

migrate-down:
	@echo "⬇️  Running migrations down..."
	@migrate -path migrations -database "postgres://picotador:picotador_password@localhost:5432/picotador?sslmode=disable" down

# Default target
.DEFAULT_GOAL := help