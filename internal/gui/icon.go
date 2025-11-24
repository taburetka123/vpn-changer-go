package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// AppIcon returns the application icon
var AppIcon fyne.Resource = nil

// GetAppIcon returns the app icon (called after app init)
func GetAppIcon() fyne.Resource {
	if AppIcon == nil {
		AppIcon = theme.ComputerIcon()
	}
	return AppIcon
}

// GetSystemTrayIcon returns a system tray icon resource
func GetSystemTrayIcon() fyne.Resource {
	return theme.ComputerIcon()
}
