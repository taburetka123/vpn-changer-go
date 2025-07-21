package tray

import (
	"fmt"
	"time"

	"github.com/getlantern/systray"

	"vpn-changer/internal/models"
	"vpn-changer/internal/services"
)

// SysTray manages the system tray functionality
type SysTray struct {
	configSvc *services.ConfigService
	routerSvc *services.RouterService
	logger    *services.LoggingService
	
	policyItems map[string]*systray.MenuItem
	statusItem  *systray.MenuItem
}

// NewSysTray creates a new system tray instance
func NewSysTray(configSvc *services.ConfigService, routerSvc *services.RouterService, logger *services.LoggingService) *SysTray {
	return &SysTray{
		configSvc:   configSvc,
		routerSvc:   routerSvc,
		logger:      logger,
		policyItems: make(map[string]*systray.MenuItem),
	}
}

// Run starts the system tray
func (st *SysTray) Run(onReady func(), onExit func()) {
	systray.Run(func() {
		st.onReady()
		if onReady != nil {
			onReady()
		}
	}, func() {
		st.onExit()
		if onExit != nil {
			onExit()
		}
	})
}

// onReady is called when the system tray is ready
func (st *SysTray) onReady() {
	// Set icon and tooltip (using a simple computer icon representation)
	systray.SetIcon(getIcon())
	st.updateTooltip("VPN Changer - Ready")

	// Create menu items
	st.setupMenu()
	
	// Start monitoring for policy changes
	go st.monitorPolicyChanges()
}

// onExit is called when the system tray is exiting
func (st *SysTray) onExit() {
	st.logger.Info("System tray exiting")
}

// setupMenu creates the system tray menu
func (st *SysTray) setupMenu() {
	config := st.configSvc.GetConfig()
	
	// Status item (non-clickable)
	st.statusItem = systray.AddMenuItem("Status: Ready", "Current status")
	st.statusItem.Disable()
	
	systray.AddSeparator()
	
	// Policy switching items
	for _, policy := range config.Policies {
		menuText := fmt.Sprintf("Switch to %s", policy.DisplayName)
		if policy.Name == config.CurrentPolicy {
			menuText = fmt.Sprintf("● %s (Current)", policy.DisplayName)
		}
		
		item := systray.AddMenuItem(menuText, fmt.Sprintf("Switch to %s policy", policy.DisplayName))
		st.policyItems[policy.Name] = item
		
		// Handle click events
		go st.handlePolicyClick(item, policy)
	}
	
	systray.AddSeparator()
	
	// Refresh item
	refreshItem := systray.AddMenuItem("Refresh Status", "Refresh current policy status")
	go st.handleRefreshClick(refreshItem)
	
	systray.AddSeparator()
	
	// Exit item
	exitItem := systray.AddMenuItem("Exit", "Exit VPN Changer")
	go func() {
		<-exitItem.ClickedCh
		st.logger.Info("Exit requested from system tray")
		systray.Quit()
	}()
}

// handlePolicyClick handles clicks on policy menu items
func (st *SysTray) handlePolicyClick(item *systray.MenuItem, policy models.PolicyConfig) {
	for {
		select {
		case <-item.ClickedCh:
			config := st.configSvc.GetConfig()
			if policy.Name == config.CurrentPolicy {
				continue // Already current policy
			}
			
			st.switchPolicy(policy.Name, policy.DisplayName)
		}
	}
}

// handleRefreshClick handles clicks on the refresh menu item
func (st *SysTray) handleRefreshClick(item *systray.MenuItem) {
	for {
		select {
		case <-item.ClickedCh:
			st.refreshStatus()
		}
	}
}

// switchPolicy switches to the specified policy
func (st *SysTray) switchPolicy(policyName, displayName string) {
	st.updateStatus(fmt.Sprintf("Switching to %s...", displayName))
	st.logger.Info(fmt.Sprintf("System tray: switching to policy %s", policyName))
	
	go func() {
		err := st.routerSvc.SwitchPolicy(policyName)
		if err != nil {
			st.updateStatus(fmt.Sprintf("Failed to switch to %s", displayName))
			st.logger.Error("System tray: policy switch failed", err)
		} else {
			st.updateStatus(fmt.Sprintf("Switched to %s", displayName))
			st.logger.Info(fmt.Sprintf("System tray: successfully switched to policy %s", policyName))
			st.updateMenuItems()
		}
	}()
}

// refreshStatus refreshes the current policy status
func (st *SysTray) refreshStatus() {
	go func() {
		currentPolicy, err := st.routerSvc.GetCurrentPolicy()
		if err != nil {
			st.logger.Error("System tray: failed to get current policy", err)
			return
		}
		
		// Find display name
		config := st.configSvc.GetConfig()
		displayName := currentPolicy
		for _, policy := range config.Policies {
			if policy.Name == currentPolicy {
				displayName = policy.DisplayName
				break
			}
		}
		
		st.updateStatus(fmt.Sprintf("Current: %s", displayName))
		st.updateMenuItems()
	}()
}

// updateStatus updates the status menu item
func (st *SysTray) updateStatus(status string) {
	if st.statusItem != nil {
		st.statusItem.SetTitle(fmt.Sprintf("Status: %s", status))
	}
	st.updateTooltip(fmt.Sprintf("VPN Changer - %s", status))
}

// updateTooltip updates the system tray tooltip
func (st *SysTray) updateTooltip(tooltip string) {
	systray.SetTooltip(tooltip)
}

// updateMenuItems updates the policy menu items to reflect current state
func (st *SysTray) updateMenuItems() {
	config := st.configSvc.GetConfig()
	
	for _, policy := range config.Policies {
		item := st.policyItems[policy.Name]
		if item == nil {
			continue
		}
		
		var menuText string
		if policy.Name == config.CurrentPolicy {
			menuText = fmt.Sprintf("● %s (Current)", policy.DisplayName)
		} else {
			menuText = fmt.Sprintf("Switch to %s", policy.DisplayName)
		}
		
		item.SetTitle(menuText)
	}
}

// monitorPolicyChanges monitors for policy changes
func (st *SysTray) monitorPolicyChanges() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			st.refreshStatus()
		}
	}
}

// getIcon returns a simple icon for the system tray
func getIcon() []byte {
	// This is a simple 16x16 ICO format icon (computer/router symbol)
	// In a real application, you'd want to embed a proper icon file
	return []byte{
		0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x10, 0x10, 0x10, 0x00, 0x01, 0x00, 0x04, 0x00, 0x28, 0x01,
		0x00, 0x00, 0x16, 0x00, 0x00, 0x00, 0x28, 0x00, 0x00, 0x00, 0x10, 0x00, 0x00, 0x00, 0x20, 0x00,
		0x00, 0x00, 0x01, 0x00, 0x04, 0x00, 0x00, 0x00, 0x00, 0x00, 0x80, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x80, 0x80, 0x80, 0x00, 0xFF, 0xFF, 0xFF, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x01, 0x11, 0x11, 0x11, 0x10, 0x00, 0x01, 0x11, 0x11, 0x11, 0x10, 0x00, 0x01, 0x11,
		0x11, 0x11, 0x10, 0x00, 0x01, 0x11, 0x11, 0x11, 0x10, 0x00, 0x01, 0x11, 0x11, 0x11, 0x10, 0x00,
		0x01, 0x11, 0x11, 0x11, 0x10, 0x00, 0x01, 0x11, 0x11, 0x11, 0x10, 0x00, 0x01, 0x11, 0x11, 0x11,
		0x10, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0xFF, 0xFF, 0x00, 0x00, 0xFF, 0xFF, 0x00, 0x00, 0xFF, 0xFF, 0x00, 0x00, 0xFF, 0xFF,
		0x00, 0x00, 0xFF, 0xFF, 0x00, 0x00, 0xFF, 0xFF, 0x00, 0x00, 0xFF, 0xFF, 0x00, 0x00, 0xFF, 0xFF,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	}
}