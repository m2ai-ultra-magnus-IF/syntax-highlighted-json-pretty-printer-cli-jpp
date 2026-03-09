# jpp - JSON Pretty Printer
# Cross-platform build targets

BINARY_NAME=jpp
VERSION=1.0.0
BUILD_DIR=dist

.PHONY: all build clean install uninstall test bench metrics build-all build-linux build-darwin build-windows

all: build

build:
	go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BINARY_NAME) .

# Cross-platform builds
build-all: $(BUILD_DIR) build-linux build-darwin build-windows
	@echo "All platform binaries built successfully in $(BUILD_DIR)/"

build-linux: $(BUILD_DIR)
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 .

build-darwin: $(BUILD_DIR)
	@echo "Building for macOS..."
	GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 .

build-windows: $(BUILD_DIR)
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe .

install: build
	@echo "Installing $(BINARY_NAME) to /usr/local/bin/"
	@cp $(BINARY_NAME) /usr/local/bin/$(BINARY_NAME).tmp
	@mv /usr/local/bin/$(BINARY_NAME).tmp /usr/local/bin/$(BINARY_NAME)
	@echo "Installation complete. Run 'jpp --help' to get started."

uninstall:
	@echo "Removing $(BINARY_NAME) from /usr/local/bin/"
	@rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "Uninstall complete."

clean:
	@echo "Cleaning build artifacts..."
	@rm -f $(BINARY_NAME)
	@rm -rf $(BUILD_DIR)
	@echo "Clean complete."

test:
	go test ./... -v

bench:
	go test ./... -bench=. -benchmem

metrics: build
	@echo "=========================================="
	@echo "Success Metrics Validation"
	@echo "=========================================="
	@echo ""
	@echo "1. Binary Size Check (Target: < 10MB)"
	@echo "-----------------------------------"
	@ls -lh $(BINARY_NAME) | awk '{printf "   Binary size: %s\n", $$5}'
	@SIZE=$$(stat -f%z $(BINARY_NAME) 2>/dev/null || stat -c%s $(BINARY_NAME) 2>/dev/null); \
	if [ $$SIZE -lt 10485760 ]; then \
		echo "   ✓ Binary size is under 10MB ($$SIZE bytes)"; \
	else \
		echo "   ✗ Binary size exceeds 10MB ($$SIZE bytes)"; \
		exit 1; \
	fi
	@echo ""
	@echo "2. Running Benchmark Tests"
	@echo "-----------------------------------"
	@go test -run=^$$ -bench=. -benchtime=1s -benchmem | grep -E "(Benchmark|PASS|FAIL)" || true
	@echo ""
	@echo "3. Running Metrics Tests"
	@echo "-----------------------------------"
	@go test -v -run=TestSuccessMetric
	@echo ""
	@echo "=========================================="
	@echo "Metrics validation complete!"
	@echo "=========================================="

$(BUILD_DIR):
	mkdir -p $(BUILD_DIR)
