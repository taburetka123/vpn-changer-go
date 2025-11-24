# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

VPN Changer is a lightweight Go application for switching VPN policies on routers via telnet. It features a Fyne-based GUI, system tray integration, and cross-platform support (Windows, Linux, macOS). This is a rewrite of a C# WPF version with significant performance improvements (78-85% memory reduction).

## Build Commands

```bash
# Install dependencies
go mod tidy

# Build for current platform
make build              # Simple version without GUI
make build-gui          # GUI version

# Build for all platforms
make build-all

# Run tests
make test
make test-coverage

# Format and lint
make fmt
make lint               # Requires golangci-lint

# Run application
make run
make run-minimized      # Start minimized to tray
```

## Testing

```bash
# Run all tests with coverage
go test -v -race -coverprofile=coverage.out ./...

# Run specific package tests
go test -v ./internal/services/...
```

## Architecture

### Core Components

**Services Layer** (`internal/services/`)
- `ConfigService`: Thread-safe configuration management with JSON persistence. Config stored in `%APPDATA%\VpnChanger\config.json` (Windows) or `~/.config/vpn-changer/config.json` (Unix)
- `RouterService`: Handles telnet communication to router. Executes commands: login, `ip hotspot host [MAC] policy [POLICY]`, save config, exit
- `LoggingService`: File-based logging with console output. Logs to `%APPDATA%\VpnChanger\` or `~/.local/share/vpn-changer/`
- `SingleInstanceService`: Prevents multiple app instances using lock files
- `StartupService`: Manages Windows startup registry entries

**GUI Layer** (`internal/gui/`)
- Built with Fyne v2 for cross-platform UI
- `MainWindow`: Primary application window with policy buttons and settings
- `systray.go`: System tray integration using getlantern/systray. Provides policy switching from tray menu

**Models** (`internal/models/`)
- `AppConfig`: Complete app configuration structure
- `RouterConfig`: Router connection details (IP, username, password, MAC address, telnet port)
- `PolicyConfig`: Network policy definitions with display names and descriptions

### Application Flow

1. Entry point: `cmd/main.go` initializes services in order: logging → single instance check → config → router → startup
2. GUI and system tray run concurrently (tray in goroutine)
3. Policy switches: User clicks → `RouterService.SwitchPolicy()` → telnet connection → execute commands → update config
4. Config changes are immediately persisted to disk with thread-safe locking

### Router Communication Protocol

The app communicates with MikroTik RouterOS (and compatible routers) via telnet:
1. Connect to router IP on port 23 (configurable)
2. Send username + newline
3. Send password + newline
4. Execute: `ip hotspot host [MAC_ADDRESS] policy [POLICY_NAME]`
5. Execute: `system configuration save`
6. Send: `exit`

Sleep delays are used between commands to allow router processing time.

### Configuration Structure

```go
{
  "router": {
    "hostIP": "192.168.1.1",
    "username": "admin",
    "password": "password",
    "macAddress": "00:00:5E:00:53:00",
    "telnetPort": 23
  },
  "policies": [
    {
      "name": "Policy1",           // Internal name used in commands
      "displayName": "Normal",      // Shown in UI
      "description": "Normal internet",
      "isDefault": true
    }
  ],
  "currentPolicy": "Policy1",
  "startWithWindows": false,
  "startMinimized": false,
  "minimizeToTray": true
}
```

## Platform-Specific Notes

### Windows Build
- Uses `-H windowsgui` ldflags to hide console window
- GUI dependencies: Windows API for systray
- Startup integration via registry: `HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Run`

### Linux Build
- Requires system dependencies: `libgl1-mesa-dev`, `xorg-dev`, `libayatana-appindicator3-dev`
- Systray integration via libappindicator3

### macOS Build
- Supports both Intel (amd64) and Apple Silicon (arm64)
- Systray uses native macOS APIs

## CI/CD

GitHub Actions workflows:
- **CI** (`.github/workflows/ci.yml`): Runs tests, builds Windows binary, lints code
- **Release** (`.github/workflows/release.yml`): Creates releases with binaries for all platforms

Test job requires GUI system dependencies on Ubuntu runner.

## Common Patterns

### Thread-Safe Config Access
Always use `ConfigService.GetConfig()` which returns a copy. Use `UpdateConfig()` or `UpdateCurrentPolicy()` to persist changes.

### Error Handling in Router Service
Router communication errors are logged but may not always propagate to UI. Check logs for detailed telnet session information.

### Logging
All services receive a `*LoggingService` parameter. Use `logger.Info()`, `logger.Warn()`, `logger.Error()` with contextual prefixes like `[VPN]`.
