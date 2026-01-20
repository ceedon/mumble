.PHONY: build clean test install run deps lint fmt vet whisper whisper-clean model-download

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BINARY := mumble
BUILD_DIR := bin
CMD_DIR := cmd/mumble
LDFLAGS := -ldflags "-X main.Version=$(VERSION)"

# Whisper.cpp configuration
WHISPER_DIR := third_party/whisper.cpp
WHISPER_REPO := https://github.com/ggerganov/whisper.cpp.git
WHISPER_LIB := $(WHISPER_DIR)/libwhisper.a

# CGO flags for whisper.cpp
export CGO_ENABLED := 1
export CGO_CFLAGS := -I$(CURDIR)/$(WHISPER_DIR)/include -I$(CURDIR)/$(WHISPER_DIR)/ggml/include
export CGO_LDFLAGS := -L$(CURDIR)/$(WHISPER_DIR) -lwhisper -lggml -lggml-base -lggml-cpu -lm -lstdc++ -fopenmp

# Model configuration
MODEL_DIR := $(HOME)/.local/share/mumble/models
MODEL_SIZE ?= base
MODEL_FILE := ggml-$(MODEL_SIZE).bin
MODEL_URL := https://huggingface.co/ggerganov/whisper.cpp/resolve/main/$(MODEL_FILE)

# Default target
all: whisper build

build: $(WHISPER_LIB)
	@echo "Building $(BINARY)..."
	@mkdir -p $(BUILD_DIR)
	go build -tags whisper $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY) ./$(CMD_DIR)

# Build without whisper (for testing non-whisper code)
build-stub:
	@echo "Building $(BINARY) (stub mode, no whisper.cpp required)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY) ./$(CMD_DIR)

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@go clean

# Clean everything including whisper.cpp
clean-all: clean whisper-clean

test: $(WHISPER_LIB)
	@echo "Running tests (with whisper.cpp)..."
	go test -tags whisper -v ./...

# Run tests without whisper.cpp (stub mode)
test-stub:
	@echo "Running tests (stub mode, no whisper.cpp required)..."
	go test -v ./...

# Run tests without whisper integration tests
test-unit:
	@echo "Running unit tests..."
	go test -v -short ./...

deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

fmt:
	@echo "Formatting code..."
	go fmt ./...

vet: $(WHISPER_LIB)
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

run: build
	./$(BUILD_DIR)/$(BINARY)

# Whisper.cpp build targets
whisper: $(WHISPER_LIB)

$(WHISPER_DIR):
	@echo "Cloning whisper.cpp..."
	@mkdir -p third_party
	git clone --depth 1 $(WHISPER_REPO) $(WHISPER_DIR)

$(WHISPER_LIB): $(WHISPER_DIR)
	@echo "Building whisper.cpp static library..."
	@cd $(WHISPER_DIR) && \
		cmake -B build -DBUILD_SHARED_LIBS=OFF -DWHISPER_BUILD_EXAMPLES=OFF -DWHISPER_BUILD_TESTS=OFF && \
		cmake --build build --config Release -j$$(nproc) && \
		cp build/src/libwhisper.a . && \
		cp build/ggml/src/libggml*.a .
	@echo "whisper.cpp built successfully"

whisper-clean:
	@echo "Cleaning whisper.cpp..."
	@rm -rf $(WHISPER_DIR)

# Model download targets
model-download:
	@echo "Downloading whisper model ($(MODEL_SIZE))..."
	@mkdir -p $(MODEL_DIR)
	@if [ -f "$(MODEL_DIR)/$(MODEL_FILE)" ]; then \
		echo "Model already exists: $(MODEL_DIR)/$(MODEL_FILE)"; \
	else \
		echo "Downloading from $(MODEL_URL)..."; \
		curl -L -o "$(MODEL_DIR)/$(MODEL_FILE)" "$(MODEL_URL)"; \
		echo "Model downloaded to: $(MODEL_DIR)/$(MODEL_FILE)"; \
	fi

model-download-tiny:
	@$(MAKE) model-download MODEL_SIZE=tiny

model-download-base:
	@$(MAKE) model-download MODEL_SIZE=base

model-download-small:
	@$(MAKE) model-download MODEL_SIZE=small

model-list:
	@echo "Available models in $(MODEL_DIR):"
	@ls -lh $(MODEL_DIR)/*.bin 2>/dev/null || echo "  No models downloaded yet"
	@echo ""
	@echo "Download a model with: make model-download MODEL_SIZE=<tiny|base|small|medium|large>"

# Development helpers
dev-setup: deps whisper model-download-base
	@echo "Development environment ready!"
	@echo "  - Dependencies installed"
	@echo "  - whisper.cpp built"
	@echo "  - Base model downloaded"

help:
	@echo "Mumble - Real-time audio transcription"
	@echo ""
	@echo "Build targets:"
	@echo "  all          - Build whisper.cpp and mumble (default)"
	@echo "  build        - Build the mumble binary (requires whisper.cpp)"
	@echo "  build-stub   - Build without whisper.cpp (stub mode)"
	@echo "  clean        - Clean build artifacts"
	@echo "  clean-all    - Clean everything including whisper.cpp"
	@echo ""
	@echo "Whisper targets:"
	@echo "  whisper      - Build whisper.cpp static library"
	@echo "  whisper-clean- Remove whisper.cpp sources"
	@echo ""
	@echo "Model targets:"
	@echo "  model-download       - Download model (MODEL_SIZE=base)"
	@echo "  model-download-tiny  - Download tiny model (~75MB)"
	@echo "  model-download-base  - Download base model (~142MB)"
	@echo "  model-download-small - Download small model (~466MB)"
	@echo "  model-list          - List downloaded models"
	@echo ""
	@echo "Development:"
	@echo "  dev-setup    - Full development setup"
	@echo "  test         - Run all tests (requires whisper.cpp)"
	@echo "  test-stub    - Run tests without whisper.cpp"
	@echo "  test-unit    - Run unit tests only (no integration)"
	@echo "  deps         - Install Go dependencies"
	@echo "  fmt          - Format code"
	@echo "  vet          - Vet code"
	@echo "  lint         - Lint code"
	@echo ""
	@echo "Installation:"
	@echo "  install      - Install to /usr/local/bin"
	@echo "  uninstall    - Remove from /usr/local/bin"
