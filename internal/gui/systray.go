package gui

import (
	"fmt"

	"github.com/getlantern/systray"

	"vpn-changer/internal/services"
)

// SetupSystemTray sets up the system tray icon and menu
func SetupSystemTray(mainWindow *MainWindow, configSvc *services.ConfigService,
	routerSvc *services.RouterService, logger *services.LoggingService) {

	systray.SetIcon(getIconData())
	systray.SetTitle("VPN Changer")
	systray.SetTooltip("VPN Policy Switcher")

	// Add menu items
	mShow := systray.AddMenuItem("Show", "Show main window")
	systray.AddSeparator()

	// Add policy items
	config := configSvc.GetConfig()
	policyItems := make([]*systray.MenuItem, 0)

	for _, policy := range config.Policies {
		item := systray.AddMenuItem(policy.DisplayName, fmt.Sprintf("Switch to %s", policy.DisplayName))
		if policy.Name == config.CurrentPolicy {
			item.Check()
		}
		policyItems = append(policyItems, item)
	}

	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Quit the application")

	// Handle menu item clicks
	go func() {
		for {
			select {
			case <-mShow.ClickedCh:
				mainWindow.Show()

			case <-mQuit.ClickedCh:
				systray.Quit()
				mainWindow.app.Quit()
				return
			}
		}
	}()

	// Handle policy switches
	for i, item := range policyItems {
		policyName := config.Policies[i].Name
		menuItem := item

		go func() {
			for range menuItem.ClickedCh {
				logger.Info(fmt.Sprintf("Switching to policy from tray: %s", policyName))

				err := routerSvc.SwitchPolicy(policyName)
				if err != nil {
					logger.Error("Failed to switch policy from tray", err)
				} else {
					// Update menu items
					updateTrayPolicyStates(policyItems, policyName, configSvc)
					mainWindow.updateStatus()
					mainWindow.updateButtonStates()
				}
			}
		}()
	}
}

// updateTrayPolicyStates updates the checked state of policy menu items
func updateTrayPolicyStates(items []*systray.MenuItem, currentPolicy string, configSvc *services.ConfigService) {
	config := configSvc.GetConfig()
	for i, item := range items {
		if i < len(config.Policies) {
			if config.Policies[i].Name == currentPolicy {
				item.Check()
			} else {
				item.Uncheck()
			}
		}
	}
}

// getIconData returns the icon data for the system tray
func getIconData() []byte {
	// This is a simple 16x16 icon - in production you'd use a proper icon
	// For now, returning a minimal valid ICO file
	return []byte{
		0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x10, 0x10,
		0x00, 0x00, 0x01, 0x00, 0x20, 0x00, 0x68, 0x04,
		0x00, 0x00, 0x16, 0x00, 0x00, 0x00, 0x28, 0x00,
		// ... (truncated for brevity - in real app, embed proper icon)
	}
}
