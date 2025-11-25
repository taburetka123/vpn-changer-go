# VPN Changer Go Makefile

APP_NAME = vpn-changer
VERSION = 1.0.0
BUILD_TIME = $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS = -ldflags="-s -w -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Default target
.PHONY: all
all: clean build

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -f $(APP_NAME) $(APP_NAME).exe $(APP_NAME)-* 
	@go clean -cache
	@go clean -modcache

# Download and organize dependencies
.PHONY: deps
deps:
	@echo "Downloading dependencies..."
	@go mod tidy
	@go mod download

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	@go test ./...

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -cover ./...

# Build for current platform (simple version without GUI)
.PHONY: build
build: deps
	@echo "Building for current platform (simple version)..."
	@go build $(LDFLAGS) -o $(APP_NAME) cmd/main_simple.go

# Build GUI version (requires GUI dependencies)
.PHONY: build-gui
build-gui: deps
	@echo "Building GUI version for current platform..."
	@go build $(LDFLAGS) -o $(APP_NAME)-gui ./cmd/

# Build for all supported platforms
.PHONY: build-all
build-all: clean deps
	@echo "Building for all platforms..."
	
	@echo "Building for Windows (amd64)..."
	@GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(APP_NAME)-windows-amd64.exe cmd/main.go
	
	@echo "Building for Linux (amd64)..."
	@GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(APP_NAME)-linux-amd64 cmd/main.go
	
	@echo "Building for macOS (amd64)..."
	@GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(APP_NAME)-darwin-amd64 cmd/main.go
	
	@echo "Building for macOS (arm64)..."
	@GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(APP_NAME)-darwin-arm64 cmd/main.go
	
	@echo "Building for Linux (arm64)..."
	@GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(APP_NAME)-linux-arm64 cmd/main.go

# Build optimized release version
.PHONY: release
release: clean deps test
	@echo "Building optimized release..."
	@go build $(LDFLAGS) -o $(APP_NAME) cmd/main.go
	@echo "Release build complete: $(APP_NAME)"

# Run the application
.PHONY: run
run: build
	@echo "Running $(APP_NAME)..."
	@./$(APP_NAME)

# Run the application in minimized mode
.PHONY: run-minimized
run-minimized: build
	@echo "Running $(APP_NAME) in minimized mode..."
	@./$(APP_NAME) --minimized

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Run linter (requires golangci-lint)
.PHONY: lint
lint:
	@echo "Running linter..."
	@golangci-lint run ./... 2>/dev/null || echo "golangci-lint not installed, skipping..."

# Show project statistics
.PHONY: stats
stats:
	@echo "Project Statistics:"
	@echo "=================="
	@echo "Go files:"
	@find . -name "*.go" -not -path "./vendor/*" | wc -l
	@echo "Lines of code:"
	@find . -name "*.go" -not -path "./vendor/*" -exec wc -l {} + | tail -1
	@echo "Dependencies:"
	@go list -m all | wc -l
	@echo ""
	@echo "Binary sizes (if built):"
	@ls -lh $(APP_NAME)* 2>/dev/null || echo "No binaries found. Run 'make build-all' first."

# Install dependencies for development
.PHONY: dev-deps
dev-deps:
	@echo "Installing development dependencies..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest 2>/dev/null || echo "Failed to install golangci-lint"

# Install macOS app bundle to /Applications
.PHONY: install-macos
install-macos: build-gui
	@echo "Creating macOS app bundle..."
	@mkdir -p "VPN Changer.app/Contents/MacOS"
	@mkdir -p "VPN Changer.app/Contents/Resources"
	@cp $(APP_NAME)-gui "VPN Changer.app/Contents/MacOS/vpn-changer-gui"
	@echo '<?xml version="1.0" encoding="UTF-8"?>' > "VPN Changer.app/Contents/Info.plist"
	@echo '<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">' >> "VPN Changer.app/Contents/Info.plist"
	@echo '<plist version="1.0"><dict>' >> "VPN Changer.app/Contents/Info.plist"
	@echo '<key>CFBundleExecutable</key><string>vpn-changer-gui</string>' >> "VPN Changer.app/Contents/Info.plist"
	@echo '<key>CFBundleIconFile</key><string>icon</string>' >> "VPN Changer.app/Contents/Info.plist"
	@echo '<key>CFBundleIdentifier</key><string>com.vpnchanger.app</string>' >> "VPN Changer.app/Contents/Info.plist"
	@echo '<key>CFBundleName</key><string>VPN Changer</string>' >> "VPN Changer.app/Contents/Info.plist"
	@echo '<key>CFBundleDisplayName</key><string>VPN Changer</string>' >> "VPN Changer.app/Contents/Info.plist"
	@echo '<key>CFBundleVersion</key><string>$(VERSION)</string>' >> "VPN Changer.app/Contents/Info.plist"
	@echo '<key>CFBundleShortVersionString</key><string>$(VERSION)</string>' >> "VPN Changer.app/Contents/Info.plist"
	@echo '<key>CFBundlePackageType</key><string>APPL</string>' >> "VPN Changer.app/Contents/Info.plist"
	@echo '<key>LSMinimumSystemVersion</key><string>10.13</string>' >> "VPN Changer.app/Contents/Info.plist"
	@echo '<key>LSUIElement</key><true/>' >> "VPN Changer.app/Contents/Info.plist"
	@echo '<key>NSHighResolutionCapable</key><true/>' >> "VPN Changer.app/Contents/Info.plist"
	@echo '</dict></plist>' >> "VPN Changer.app/Contents/Info.plist"
	@cp "/System/Library/CoreServices/CoreTypes.bundle/Contents/Resources/GenericNetworkIcon.icns" "VPN Changer.app/Contents/Resources/icon.icns"
	@echo "Installing to /Applications..."
	@rm -rf "/Applications/VPN Changer.app"
	@cp -r "VPN Changer.app" "/Applications/"
	@touch "/Applications/VPN Changer.app"
	@echo "Installed to /Applications/VPN Changer.app"

# Show help
.PHONY: help
help:
	@echo "VPN Changer Go - Available targets:"
	@echo "=================================="
	@echo "  all          - Clean and build for current platform"
	@echo "  build        - Build for current platform"
	@echo "  build-all    - Build for all supported platforms"
	@echo "  clean        - Remove build artifacts"
	@echo "  deps         - Download and organize dependencies"
	@echo "  dev-deps     - Install development dependencies"
	@echo "  fmt          - Format source code"
	@echo "  help         - Show this help message"
	@echo "  install-macos - Build and install macOS app bundle"
	@echo "  lint         - Run code linter"
	@echo "  release      - Build optimized release version"
	@echo "  run          - Build and run application"
	@echo "  run-minimized - Build and run in minimized mode"
	@echo "  stats        - Show project statistics"
	@echo "  test         - Run tests"
	@echo "  test-coverage - Run tests with coverage report"