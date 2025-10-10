# Makefile for imposition-cli

# Variables
BINARY_NAME=imposition-cli
VERSION=0.1.0
BUILD_DIR=bin
GO_FILES=$(shell find . -name '*.go' -not -path './vendor/*')

# Default target
.PHONY: all
all: clean build

# Build the binary
.PHONY: build
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -ldflags "-X github.com/samdwyer/imposition-cli/cmd.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME) ./main.go

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -rf dist/

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...

# Run tests with coverage report
.PHONY: test-coverage
test-coverage: test
	@echo "Generating coverage report..."
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
.PHONY: lint
lint:
	@echo "Linting code..."
	golangci-lint run

# Vet code
.PHONY: vet
vet:
	@echo "Vetting code..."
	go vet ./...

# Run all quality checks
.PHONY: check
check: fmt vet lint test

# Install dependencies
.PHONY: deps
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Install development tools
.PHONY: dev-tools
dev-tools:
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run the application in development mode
.PHONY: run
run: build
	@echo "Running $(BINARY_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME)

# Show version
.PHONY: version
version:
	@echo "$(BINARY_NAME) version $(VERSION)"

# Cross-compile for multiple platforms
.PHONY: build-all
build-all: clean
	@echo "Cross-compiling for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	# Linux amd64
	GOOS=linux GOARCH=amd64 go build -ldflags "-X github.com/samdwyer/imposition-cli/cmd.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./main.go
	# Linux arm64
	GOOS=linux GOARCH=arm64 go build -ldflags "-X github.com/samdwyer/imposition-cli/cmd.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 ./main.go
	# macOS amd64
	GOOS=darwin GOARCH=amd64 go build -ldflags "-X github.com/samdwyer/imposition-cli/cmd.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ./main.go
	# macOS arm64
	GOOS=darwin GOARCH=arm64 go build -ldflags "-X github.com/samdwyer/imposition-cli/cmd.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 ./main.go
	# Windows amd64
	GOOS=windows GOARCH=amd64 go build -ldflags "-X github.com/samdwyer/imposition-cli/cmd.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./main.go

# Help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  all          - Clean and build"
	@echo "  build        - Build the binary"
	@echo "  clean        - Clean build artifacts"
	@echo "  test         - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  fmt          - Format code"
	@echo "  lint         - Lint code"
	@echo "  vet          - Vet code"
	@echo "  check        - Run all quality checks"
	@echo "  deps         - Install dependencies"
	@echo "  dev-tools    - Install development tools"
	@echo "  run          - Build and run the application"
	@echo "  version      - Show version"
	@echo "  build-all    - Cross-compile for multiple platforms"
	@echo "  help         - Show this help"