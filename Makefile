# Terminal Art Gallery Makefile
# Build, run, test, and manage the project.

# Variables
BIN_DIR := bin
GALLERY_BIN := $(BIN_DIR)/gallery
SERVER_BIN := $(BIN_DIR)/server
GO := go
GOFLAGS := -v

# Default target
.PHONY: all
all: build

# Build all binaries
.PHONY: build
build: build-gallery build-server
	@echo "✅ All binaries built successfully"

# Build the TUI application
.PHONY: build-gallery
build-gallery:
	@echo "🔨 Building gallery TUI..."
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) -o $(GALLERY_BIN) ./cmd/gallery
	@echo "   → $(GALLERY_BIN)"

# Build the server
.PHONY: build-server
build-server:
	@echo "🔨 Building API server..."
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) -o $(SERVER_BIN) ./cmd/server
	@echo "   → $(SERVER_BIN)"

# Run the TUI application
.PHONY: run
run:
	@echo "🎨 Starting Terminal Art Gallery..."
	$(GO) run ./cmd/gallery

# Run the API server
.PHONY: run-server
run-server:
	@echo "🌐 Starting Terminal Art Gallery API server..."
	$(GO) run ./cmd/server

# Run tests
.PHONY: test
test:
	@echo "🧪 Running tests..."
	$(GO) test ./... -v -cover

# Run tests with race detection
.PHONY: test-race
test-race:
	@echo "🧪 Running tests with race detection..."
	$(GO) test ./... -v -race -cover

# Download dependencies
.PHONY: deps
deps:
	@echo "📦 Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy

# Verify code compiles
.PHONY: vet
vet:
	@echo "🔍 Running go vet..."
	$(GO) vet ./...

# Format code
.PHONY: fmt
fmt:
	@echo "✨ Formatting code..."
	$(GO) fmt ./...

# Clean build artifacts
.PHONY: clean
clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf $(BIN_DIR)
	rm -rf gallery/ai-generated
	rm -rf data
	@echo "✅ Clean complete"

# Install binaries to GOPATH/bin
.PHONY: install
install:
	@echo "📥 Installing to GOPATH..."
	$(GO) install ./cmd/gallery
	$(GO) install ./cmd/server
	@echo "✅ Installed to $(shell go env GOPATH)/bin"

# Show help
.PHONY: help
help:
	@echo "Terminal Art Gallery - Makefile targets:"
	@echo ""
	@echo "  build          Build all binaries"
	@echo "  build-gallery  Build the TUI application"
	@echo "  build-server   Build the API server"
	@echo "  run            Run the TUI application"
	@echo "  run-server     Run the API server"
	@echo "  test           Run all tests"
	@echo "  test-race      Run tests with race detection"
	@echo "  deps           Download and tidy dependencies"
	@echo "  vet            Run go vet"
	@echo "  fmt            Format code"
	@echo "  clean          Remove build artifacts"
	@echo "  install        Install to GOPATH/bin"
	@echo "  help           Show this help message"
