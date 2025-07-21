package gui

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"vpn-changer/internal/models"
	"vpn-changer/internal/services"
)

// MainWindow represents the main application window
type MainWindow struct {
	app          fyne.App
	window       fyne.Window
	configSvc    *services.ConfigService
	routerSvc    *services.RouterService
	logger       *services.LoggingService
	
	statusLabel  *widget.Label
	statusIcon   *widget.Icon
	policyButtons map[string]*widget.Button
	currentPolicy string
}

// NewMainWindow creates a new main window
func NewMainWindow(configSvc *services.ConfigService, routerSvc *services.RouterService, logger *services.LoggingService) *MainWindow {
	myApp := app.New()
	myApp.SetIcon(theme.ComputerIcon())
	
	window := myApp.NewWindow("VPN Changer")
	window.SetFixedSize(true)
	window.Resize(fyne.NewSize(400, 300))
	
	// Set window icon
	window.SetIcon(theme.ComputerIcon())
	
	mw := &MainWindow{
		app:           myApp,
		window:        window,
		configSvc:     configSvc,
		routerSvc:     routerSvc,
		logger:        logger,
		policyButtons: make(map[string]*widget.Button),
	}
	
	mw.setupUI()
	mw.refreshStatus()
	
	return mw
}

// setupUI creates the user interface
func (mw *MainWindow) setupUI() {
	config := mw.configSvc.GetConfig()
	
	// Status section
	mw.statusIcon = widget.NewIcon(theme.ConfirmIcon())
	mw.statusIcon.Resize(fyne.NewSize(16, 16))
	
	mw.statusLabel = widget.NewLabel("Ready")
	mw.statusLabel.Alignment = fyne.TextAlignCenter
	
	statusContainer := container.NewHBox(
		mw.statusIcon,
		mw.statusLabel,
	)
	
	// Current policy display
	currentPolicyLabel := widget.NewLabelWithStyle("Current Policy:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	mw.currentPolicy = config.CurrentPolicy
	
	// Find display name for current policy
	currentDisplayName := config.CurrentPolicy
	for _, policy := range config.Policies {
		if policy.Name == config.CurrentPolicy {
			currentDisplayName = policy.DisplayName
			break
		}
	}
	
	currentPolicyValue := widget.NewLabelWithStyle(currentDisplayName, fyne.TextAlignLeading, fyne.TextStyle{})
	currentPolicyValue.TextStyle.Bold = true
	
	// Policy buttons
	var policyButtons []fyne.CanvasObject
	for _, policy := range config.Policies {
		btn := mw.createPolicyButton(policy)
		mw.policyButtons[policy.Name] = btn
		policyButtons = append(policyButtons, btn)
	}
	
	// Settings button
	settingsBtn := widget.NewButtonWithIcon("Settings", theme.SettingsIcon(), func() {
		mw.showConfigDialog()
	})
	
	// Refresh button
	refreshBtn := widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), func() {
		mw.refreshStatus()
	})
	
	// Layout
	content := container.NewVBox(
		widget.NewSeparator(),
		statusContainer,
		widget.NewSeparator(),
		currentPolicyLabel,
		currentPolicyValue,
		widget.NewSeparator(),
		widget.NewLabelWithStyle("Switch Policy:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
	)
	
	for _, btn := range policyButtons {
		content.Add(btn)
	}
	
	content.Add(widget.NewSeparator())
	
	buttonRow := container.NewHBox(
		settingsBtn,
		refreshBtn,
	)
	content.Add(buttonRow)
	
	mw.window.SetContent(container.NewPadded(content))
	
	// Update button states
	mw.updateButtonStates()
}

// createPolicyButton creates a button for a policy
func (mw *MainWindow) createPolicyButton(policy models.PolicyConfig) *widget.Button {
	btn := widget.NewButton(policy.DisplayName, func() {
		mw.switchPolicy(policy.Name, policy.DisplayName)
	})
	
	return btn
}

// switchPolicy switches to the specified policy
func (mw *MainWindow) switchPolicy(policyName, displayName string) {
	mw.setStatus(fmt.Sprintf("Switching to %s...", displayName), false)
	mw.setButtonsEnabled(false)
	
	go func() {
		err := mw.routerSvc.SwitchPolicy(policyName)
		
		// Update UI on main thread
		if err != nil {
			mw.setStatus(fmt.Sprintf("Failed to switch to %s", displayName), false)
			mw.logger.Error("Policy switch failed", err)
			
			// Show error dialog
			dialog.ShowError(err, mw.window)
		} else {
			mw.currentPolicy = policyName
			mw.setStatus(fmt.Sprintf("Switched to %s", displayName), true)
			mw.updateButtonStates()
		}
		
		mw.setButtonsEnabled(true)
	}()
}

// refreshStatus refreshes the current policy status
func (mw *MainWindow) refreshStatus() {
	go func() {
		currentPolicy, err := mw.routerSvc.GetCurrentPolicy()
		if err != nil {
			mw.logger.Error("Failed to get current policy", err)
			return
		}
		
		mw.currentPolicy = currentPolicy
		
		// Find display name
		config := mw.configSvc.GetConfig()
		displayName := currentPolicy
		for _, policy := range config.Policies {
			if policy.Name == currentPolicy {
				displayName = policy.DisplayName
				break
			}
		}
		
		mw.setStatus(fmt.Sprintf("Current: %s", displayName), true)
		mw.updateButtonStates()
	}()
}

// setStatus updates the status display
func (mw *MainWindow) setStatus(status string, success bool) {
	mw.statusLabel.SetText(status)
	
	if success {
		mw.statusIcon.SetResource(theme.ConfirmIcon())
	} else {
		mw.statusIcon.SetResource(theme.ErrorIcon())
	}
	
	mw.statusLabel.Refresh()
	mw.statusIcon.Refresh()
}

// setButtonsEnabled enables or disables all policy buttons
func (mw *MainWindow) setButtonsEnabled(enabled bool) {
	for _, btn := range mw.policyButtons {
		if enabled {
			btn.Enable()
		} else {
			btn.Disable()
		}
	}
}

// updateButtonStates updates button states based on current policy
func (mw *MainWindow) updateButtonStates() {
	for policyName, btn := range mw.policyButtons {
		if policyName == mw.currentPolicy {
			btn.Importance = widget.HighImportance
		} else {
			btn.Importance = widget.MediumImportance
		}
		btn.Refresh()
	}
}

// showConfigDialog shows the configuration dialog
func (mw *MainWindow) showConfigDialog() {
	configWindow := mw.app.NewWindow("Configuration")
	configWindow.Resize(fyne.NewSize(500, 400))
	configWindow.SetFixedSize(true)
	
	config := mw.configSvc.GetConfig()
	
	// Router settings
	hostEntry := widget.NewEntry()
	hostEntry.SetText(config.Router.HostIP)
	
	usernameEntry := widget.NewEntry()
	usernameEntry.SetText(config.Router.Username)
	
	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetText(config.Router.Password)
	
	macEntry := widget.NewEntry()
	macEntry.SetText(config.Router.MacAddress)
	
	portEntry := widget.NewEntry()
	portEntry.SetText(fmt.Sprintf("%d", config.Router.TelnetPort))
	
	// Test connection button
	testBtn := widget.NewButton("Test Connection", func() {
		err := mw.routerSvc.TestConnection()
		if err != nil {
			dialog.ShowError(fmt.Errorf("connection test failed: %w", err), configWindow)
		} else {
			dialog.ShowInformation("Success", "Connection test successful!", configWindow)
		}
	})
	
	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Router IP:", Widget: hostEntry},
			{Text: "Username:", Widget: usernameEntry},
			{Text: "Password:", Widget: passwordEntry},
			{Text: "MAC Address:", Widget: macEntry},
			{Text: "Telnet Port:", Widget: portEntry},
			{Text: "", Widget: testBtn},
		},
	}
	
	form.OnSubmit = func() {
		// Save configuration
		newConfig := *config
		newConfig.Router.HostIP = hostEntry.Text
		newConfig.Router.Username = usernameEntry.Text
		newConfig.Router.Password = passwordEntry.Text
		newConfig.Router.MacAddress = macEntry.Text
		
		// Parse port
		if port, err := fmt.Sscanf(portEntry.Text, "%d", &newConfig.Router.TelnetPort); err != nil || port != 1 {
			dialog.ShowError(fmt.Errorf("invalid port number"), configWindow)
			return
		}
		
		err := mw.configSvc.UpdateConfig(&newConfig)
		if err != nil {
			dialog.ShowError(fmt.Errorf("failed to save configuration: %w", err), configWindow)
			return
		}
		
		dialog.ShowInformation("Success", "Configuration saved successfully!", configWindow)
		configWindow.Close()
	}
	
	form.OnCancel = func() {
		configWindow.Close()
	}
	
	configWindow.SetContent(container.NewPadded(form))
	configWindow.Show()
}

// Run starts the application
func (mw *MainWindow) Run() {
	mw.window.ShowAndRun()
}

// Close closes the application
func (mw *MainWindow) Close() {
	mw.logger.Info("Application closing")
}