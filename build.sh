#!/bin/bash

# VPN Changer Go Build Script

set -e

echo "Building VPN Changer (Go)..."

# Clean previous builds
echo "Cleaning previous builds..."
rm -f vpn-changer vpn-changer.exe vpn-changer-linux vpn-changer-macos

# Update dependencies
echo "Updating dependencies..."
go mod tidy

# Build for current platform
echo "Building for current platform..."
go build -ldflags="-s -w" -o vpn-changer cmd/main.go

# Build for Windows
echo "Building for Windows..."
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o vpn-changer.exe cmd/main.go

# Build for Linux
echo "Building for Linux..."
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o vpn-changer-linux cmd/main.go

# Build for macOS
echo "Building for macOS..."
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o vpn-changer-macos cmd/main.go

# Show file sizes
echo ""
echo "Build complete! File sizes:"
ls -lh vpn-changer* 2>/dev/null | grep -v "build.sh" || echo "No binaries found"

echo ""
echo "Done! Binaries created:"
echo "  - vpn-changer (current platform)"
echo "  - vpn-changer.exe (Windows)"
echo "  - vpn-changer-linux (Linux)"
echo "  - vpn-changer-macos (macOS)"