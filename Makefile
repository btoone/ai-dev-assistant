BINARY_NAME := ai
PKG := github.com/btoone/ai-dev-assistant
MAIN := .
BIN_DIR := bin
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

GO := go
GOFLAGS := -ldflags="-s -w -X main.version=$(VERSION)"

.PHONY: all build run clean install test release info

all: build

build:
	@echo "Building $(BINARY_NAME) (version $(VERSION))..."
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) -o $(BIN_DIR)/$(BINARY_NAME) $(MAIN)
	@echo "Built: $(BIN_DIR)/$(BINARY_NAME)"

run:
	@echo "Running $(BINARY_NAME)..."
	$(GO) run $(MAIN)

clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BIN_DIR)

test:
	@echo "Running tests..."
	$(GO) test ./... -v

install:
	@echo "Installing $(BINARY_NAME) globally..."
	$(GO) install $(PKG)@latest
	@echo "Installed to $$(go env GOPATH)/bin or $$(go env GOBIN)"

info:
	@echo "Go environment:"
	@echo "  - Go version: $$(go version)"
	@echo "  - Go bin: $$(go env GOBIN)"
	@echo "  - Go path: $$(go env GOPATH)"
	@echo "  - Binary name: $(BINARY_NAME)"
	@echo "  - Package: $(PKG)"
	@echo "  - Version: $(VERSION)"

release:
	@echo "Creating release with Goreleaser..."
	goreleaser release --clean

release-dry:
	@echo "Running Goreleaser in snapshot mode..."
	goreleaser release --snapshot --clean
