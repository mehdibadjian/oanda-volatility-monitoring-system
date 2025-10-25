.PHONY: build run clean test fmt vet help

# Binary name
BINARY_NAME=volatility-system

# Build the application
build:
	@echo "🔨 Building $(BINARY_NAME)..."
	@go build -o $(BINARY_NAME)
	@echo "✅ Build complete"

# Run the application
run: build
	@echo "🚀 Starting system..."
	@./$(BINARY_NAME)

# Run without building (assumes already built)
start:
	@./$(BINARY_NAME)

# Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	@rm -f $(BINARY_NAME)
	@rm -f volatility_events_*.log
	@echo "✅ Clean complete"

# Run tests
test:
	@echo "🧪 Running tests..."
	@go test -v ./...

# Format code
fmt:
	@echo "📝 Formatting code..."
	@go fmt ./...
	@echo "✅ Format complete"

# Run go vet
vet:
	@echo "🔍 Running go vet..."
	@go vet ./...
	@echo "✅ Vet complete"

# Install dependencies
deps:
	@echo "📦 Installing dependencies..."
	@go mod download
	@go mod tidy
	@echo "✅ Dependencies installed"

# Check if .env is configured
check-env:
	@if [ ! -f .env ]; then \
		echo "❌ .env file not found. Copy .env.example to .env"; \
		exit 1; \
	fi
	@echo "✅ .env file exists"

# Setup project (first time)
setup:
	@echo "🔧 Setting up project..."
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo "📝 Created .env from template"; \
		echo "⚠️  Please edit .env with your OANDA credentials"; \
	else \
		echo "ℹ️  .env already exists"; \
	fi
	@go mod download
	@echo "✅ Setup complete"

# Show help
help:
	@echo "Available commands:"
	@echo "  make build      - Build the application"
	@echo "  make run        - Build and run the application"
	@echo "  make start      - Run without building"
	@echo "  make clean      - Remove build artifacts and logs"
	@echo "  make test       - Run tests"
	@echo "  make fmt        - Format code"
	@echo "  make vet        - Run go vet"
	@echo "  make deps       - Install dependencies"
	@echo "  make setup      - First-time project setup"
	@echo "  make check-env  - Verify .env configuration"
	@echo "  make help       - Show this help message"

# Default target
.DEFAULT_GOAL := help
