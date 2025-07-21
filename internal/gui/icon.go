package gui

import (
	"fyne.io/fyne/v2"
)

// AppIcon is the application icon
var AppIcon = &fyne.StaticResource{
	StaticName: "icon.png",
	StaticContent: []byte{
		// Minimal PNG icon data - in production, embed a proper icon
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		// ... (truncated for brevity)
	},
}

// GetAppIcon returns the application icon resource
func GetAppIcon() fyne.Resource {
	// In production, you would load a proper icon file
	// For now, using theme icon
	return fyne.NewStaticResource("app-icon", []byte{})
}
