.PHONY: build clean test install run deps lint fmt vet

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BINARY := mumble
BUILD_DIR := bin
CMD_DIR := cmd/mumble
LDFLAGS := -ldflags "-X main.Version=$(VERSION)"

build:
	@echo "Building $(BINARY)..."
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY) ./$(CMD_DIR)

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@go clean

test:
	@echo "Running tests..."
	go test -v ./...

deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

fmt:
	@echo "Formatting code..."
	go fmt ./...

vet:
	@echo "Vetting code..."
	go vet ./...

lint:
	@echo "Linting code..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install with: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin"; \
	fi

install: build
	@echo "Installing $(BINARY)..."
	install -m 755 $(BUILD_DIR)/$(BINARY) /usr/local/bin/

uninstall:
	@echo "Uninstalling $(BINARY)..."
	rm -f /usr/local/bin/$(BINARY)

run:
	go run ./$(CMD_DIR)

help:
	@echo "Available targets:"
	@echo "  build     - Build the binary"
	@echo "  clean     - Clean build artifacts"
	@echo "  test      - Run tests"
	@echo "  deps      - Install dependencies"
	@echo "  fmt       - Format code"
	@echo "  vet       - Vet code"
	@echo "  lint      - Lint code (requires golangci-lint)"
	@echo "  install   - Install to /usr/local/bin"
	@echo "  uninstall - Remove from /usr/local/bin"
	@echo "  run       - Run the application"
	@echo "  help      - Show this help message"
