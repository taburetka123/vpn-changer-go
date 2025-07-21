package services

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// StartupService manages Windows startup integration
type StartupService struct {
	logger *LoggingService
}

// NewStartupService creates a new startup service
func NewStartupService(logger *LoggingService) *StartupService {
	return &StartupService{
		logger: logger,
	}
}

// EnableStartup enables the application to start with Windows
func (ss *StartupService) EnableStartup() error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("startup integration only supported on Windows")
	}

	executablePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	// Add to Windows startup registry
	cmd := exec.Command("reg", "add", 
		"HKEY_CURRENT_USER\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Run", 
		"/v", "VpnChanger", 
		"/t", "REG_SZ", 
		"/d", fmt.Sprintf(`"%s" --minimized`, executablePath), 
		"/f")

	if err := cmd.Run(); err != nil {
		ss.logger.Error("Failed to add startup registry entry", err)
		return fmt.Errorf("failed to add startup registry entry: %w", err)
	}

	ss.logger.Info("Successfully enabled Windows startup")
	return nil
}

// DisableStartup disables the application from starting with Windows
func (ss *StartupService) DisableStartup() error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("startup integration only supported on Windows")
	}

	// Remove from Windows startup registry
	cmd := exec.Command("reg", "delete", 
		"HKEY_CURRENT_USER\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Run", 
		"/v", "VpnChanger", 
		"/f")

	if err := cmd.Run(); err != nil {
		// Don't treat this as an error if the key doesn't exist
		ss.logger.Info("Startup registry entry was not present or already removed")
	} else {
		ss.logger.Info("Successfully disabled Windows startup")
	}

	return nil
}

// IsStartupEnabled checks if the application is set to start with Windows
func (ss *StartupService) IsStartupEnabled() bool {
	if runtime.GOOS != "windows" {
		return false
	}

	cmd := exec.Command("reg", "query", 
		"HKEY_CURRENT_USER\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Run", 
		"/v", "VpnChanger")

	err := cmd.Run()
	return err == nil
}

// SetStartupEnabled enables or disables startup based on the parameter
func (ss *StartupService) SetStartupEnabled(enabled bool) error {
	if enabled {
		return ss.EnableStartup()
	} else {
		return ss.DisableStartup()
	}
}

// GetAutoStartPath returns the path for auto-start configuration on different platforms
func (ss *StartupService) GetAutoStartPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	switch runtime.GOOS {
	case "windows":
		return "Registry: HKEY_CURRENT_USER\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Run", nil
	case "linux":
		autostartDir := filepath.Join(homeDir, ".config", "autostart")
		return filepath.Join(autostartDir, "vpn-changer.desktop"), nil
	case "darwin":
		return filepath.Join(homeDir, "Library", "LaunchAgents", "com.vpnchanger.plist"), nil
	default:
		return "", fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// EnableLinuxAutostart creates a .desktop file for Linux autostart
func (ss *StartupService) EnableLinuxAutostart() error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("Linux autostart only supported on Linux")
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	autostartDir := filepath.Join(homeDir, ".config", "autostart")
	if err := os.MkdirAll(autostartDir, 0755); err != nil {
		return err
	}

	executablePath, err := os.Executable()
	if err != nil {
		return err
	}

	desktopContent := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=VPN Changer
Comment=VPN policy switcher
Exec=%s --minimized
Icon=network-vpn
StartupNotify=false
NoDisplay=true
Hidden=false
X-GNOME-Autostart-enabled=true
`, executablePath)

	desktopPath := filepath.Join(autostartDir, "vpn-changer.desktop")
	return os.WriteFile(desktopPath, []byte(desktopContent), 0644)
}

// DisableLinuxAutostart removes the Linux autostart desktop file
func (ss *StartupService) DisableLinuxAutostart() error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("Linux autostart only supported on Linux")
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	desktopPath := filepath.Join(homeDir, ".config", "autostart", "vpn-changer.desktop")
	if err := os.Remove(desktopPath); err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}