package gui

import (
	"fmt"

	"fyne.io/fyne/v2"

	"vpn-changer/internal/services"
)

// CreateSystemTrayMenu creates the system tray menu using Fyne's native support
func CreateSystemTrayMenu(mainWindow *MainWindow, configSvc *services.ConfigService,
	routerSvc *services.RouterService, logger *services.LoggingService) *fyne.Menu {

	config := configSvc.GetConfig()

	// Create menu items slice
	items := make([]*fyne.MenuItem, 0)

	// Add "Show" menu item
	showItem := fyne.NewMenuItem("Show", func() {
		mainWindow.Show()
	})
	items = append(items, showItem)

	// Add separator
	items = append(items, fyne.NewMenuItemSeparator())

	// Add policy menu items
	for _, policy := range config.Policies {
		policyName := policy.Name
		displayName := policy.DisplayName

		item := fyne.NewMenuItem(displayName, func() {
			logger.Info(fmt.Sprintf("Switching to policy from tray: %s", policyName))

			err := routerSvc.SwitchPolicy(policyName)
			if err != nil {
				logger.Error("Failed to switch policy from tray", err)
			} else {
				mainWindow.updateStatus()
				mainWindow.updateButtonStates()
			}
		})

		// Mark current policy as checked
		if policy.Name == config.CurrentPolicy {
			item.Checked = true
		}

		items = append(items, item)
	}

	// Add separator before Quit
	items = append(items, fyne.NewMenuItemSeparator())

	// Add "Quit" menu item
	quitItem := fyne.NewMenuItem("Quit", func() {
		mainWindow.app.Quit()
	})
	items = append(items, quitItem)

	// Create and return the menu
	return fyne.NewMenu("VPN Changer", items...)
}
