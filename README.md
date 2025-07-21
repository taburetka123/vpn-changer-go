# VPN Changer (Go Implementation)

[![CI](https://github.com/taburetka123/vpn-changer-go/workflows/CI/badge.svg)](https://github.com/taburetka123/vpn-changer-go/actions/workflows/ci.yml)
[![Release](https://github.com/taburetka123/vpn-changer-go/workflows/Release/badge.svg)](https://github.com/taburetka123/vpn-changer-go/actions/workflows/release.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/taburetka123/vpn-changer-go)](https://goreportcard.com/report/github.com/taburetka123/vpn-changer-go)
[![codecov](https://codecov.io/gh/taburetka123/vpn-changer-go/branch/main/graph/badge.svg)](https://codecov.io/gh/taburetka123/vpn-changer-go)
[![Latest Release](https://img.shields.io/github/release/taburetka123/vpn-changer-go.svg)](https://github.com/taburetka123/vpn-changer-go/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A lightweight, fast VPN policy switcher for routers with telnet access, rewritten in Go for improved performance and reduced memory usage.

## Features

- **Ultra-Low Memory Usage**: ~8-12MB vs 55MB of the C# version
- **Fast Startup**: Sub-second startup time
- **Cross-Platform**: Windows, Linux, macOS support
- **System Tray Integration**: Quick policy switching from tray
- **Modern GUI**: Clean, responsive Fyne-based interface
- **Telnet Communication**: Direct router policy switching
- **Configuration Management**: JSON-based settings storage
- **Logging**: Comprehensive application logging

## Installation

### Download Pre-built Binaries (Recommended)

Download the latest release for your platform from the [releases page](https://github.com/taburetka123/vpn-changer-go/releases/latest):

| Platform | Architecture | Download |
|----------|-------------|----------|
| Windows | x64 | `vpn-changer-windows-amd64.zip` |
| Windows | ARM64 | `vpn-changer-windows-arm64.zip` |
| Linux | x64 | `vpn-changer-linux-amd64.tar.gz` |
| Linux | ARM64 | `vpn-changer-linux-arm64.tar.gz` |
| macOS | Intel | `vpn-changer-darwin-amd64.tar.gz` |
| macOS | Apple Silicon | `vpn-changer-darwin-arm64.tar.gz` |

### Building from Source

#### Prerequisites
- Go 1.21 or later

#### Build Steps

```bash
# Clone the repository
git clone https://github.com/taburetka123/vpn-changer-go.git
cd vpn-changer-go

# Build using Make (recommended)
make build

# Or build manually
go build -ldflags="-s -w" -o vpn-changer cmd/main.go

# Build for all platforms
make build-all
```

### Cross-Platform Building

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o vpn-changer.exe cmd/main.go

# Linux
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o vpn-changer cmd/main.go

# macOS
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o vpn-changer cmd/main.go
```

## Configuration

### First-Time Setup

1. Launch the application
2. Click "Settings" to configure router connection:
   - **Router IP**: Your router's IP address (e.g., 192.168.1.1)
   - **Username**: Router admin username
   - **Password**: Router admin password
   - **MAC Address**: Device MAC address to manage
   - **Telnet Port**: Usually 23 (default)

3. Test the connection using "Test Connection" button

### Configuration File

Configuration is stored in:
- **Windows**: `%APPDATA%\VpnChanger\config.json`
- **Linux/macOS**: `~/.config/vpn-changer/config.json`

Example configuration:
```json
{
  "router": {
    "hostIP": "192.168.1.1",
    "username": "admin",
    "password": "your_password",
    "macAddress": "00:00:5E:00:53:00",
    "telnetPort": 23
  },
  "policies": [
    {
      "name": "Policy1",
      "displayName": "Normal",
      "description": "Normal internet connection",
      "isDefault": true
    },
    {
      "name": "Policy2",
      "displayName": "VPN",
      "description": "VPN connection"
    }
  ],
  "currentPolicy": "Policy1",
  "startWithWindows": false,
  "startMinimized": false,
  "minimizeToTray": true
}
```

## Usage

### GUI Mode
```bash
./vpn-changer
```

### Minimized Start
```bash
./vpn-changer --minimized
```

### System Tray
- Right-click tray icon to switch policies
- Double-click to show main window
- Tooltip shows current policy status

## Development

### Project Structure
```
vpn-changer-go/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── models/
│   │   └── config.go          # Configuration models
│   ├── services/
│   │   ├── config.go          # Configuration service
│   │   ├── router.go          # Router communication
│   │   └── logging.go         # Logging service
│   ├── gui/
│   │   └── main_window.go     # Main GUI window
│   └── tray/
│       └── systray.go         # System tray integration
├── go.mod
├── go.sum
└── README.md
```

### Dependencies
- **fyne.io/fyne/v2**: Cross-platform GUI toolkit
- **github.com/getlantern/systray**: System tray integration

### Building
```bash
# Development build
go build cmd/main.go

# Optimized release build
go build -ldflags="-s -w" -o vpn-changer cmd/main.go

# Install dependencies
go mod tidy
```

## Performance Comparison

| Metric | C# WPF Version | Go Version | Improvement |
|--------|---------------|------------|-------------|
| Memory Usage | ~55MB | ~8-12MB | 78-85% reduction |
| Startup Time | ~2-3 seconds | <1 second | 60-70% faster |
| Binary Size | ~15MB (with .NET) | ~15MB standalone | Self-contained |
| CPU Usage | Medium | Very Low | Significant reduction |

## Router Compatibility

Designed for routers supporting:
- Telnet access on port 23
- Hotspot host policy management
- Commands: `ip hotspot host [MAC] policy [POLICY]`

Tested with:
- MikroTik RouterOS
- Compatible with similar router command syntax

## Troubleshooting

### Connection Issues
1. Verify telnet is enabled on router
2. Check firewall settings (port 23)
3. Confirm router credentials
4. Test connection using the built-in test feature

### Build Issues
```bash
# Update dependencies
go mod tidy

# Clear module cache
go clean -modcache

# Rebuild
go build -a cmd/main.go
```

## License

MIT License - see LICENSE file for details.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request