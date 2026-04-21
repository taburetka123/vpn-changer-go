package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"vpn-changer/internal/services"
)

// MainWindow represents the main application window
type MainWindow struct {
	window        fyne.Window
	app           fyne.App
	config        *services.ConfigService
	router        *services.RouterService
	startup       *services.StartupService
	logger        *services.LoggingService
	statusLabel   *widget.Label
	policyButtons []*widget.Button
}

// NewMainWindow creates a new main window
func NewMainWindow(app fyne.App, config *services.ConfigService, router *services.RouterService,
	startup *services.StartupService, logger *services.LoggingService) *MainWindow {

	window := app.NewWindow("VPN Changer")
	window.Resize(fyne.NewSize(600, 450))
	window.CenterOnScreen()

	mw := &MainWindow{
		window:      window,
		app:         app,
		config:      config,
		router:      router,
		startup:     startup,
		logger:      logger,
		statusLabel: widget.NewLabel(""),
	}

	mw.setupUI()
	mw.updateStatus()

	// Handle window close event
	window.SetCloseIntercept(func() {
		if mw.config.GetConfig().MinimizeToTray {
			mw.Hide() // Use our Hide to clear content and reduce CPU
		} else {
			app.Quit()
		}
	})

	return mw
}

// setupUI sets up the user interface
func (mw *MainWindow) setupUI() {
	// Title
	title := widget.NewLabelWithStyle("VPN Policy Switcher",
		fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	// Status
	statusContainer := container.NewVBox(
		widget.NewSeparator(),
		container.NewHBox(
			widget.NewLabel("Current Policy:"),
			mw.statusLabel,
		),
		widget.NewSeparator(),
	)

	// Policy buttons
	policyContainer := mw.createPolicyButtons()

	// Settings button
	settingsBtn := widget.NewButtonWithIcon("Settings", theme.SettingsIcon(), func() {
		mw.showSettingsDialog()
	})

	// About button
	aboutBtn := widget.NewButton("About", func() {
		mw.showAboutDialog()
	})

	// Bottom buttons
	bottomButtons := container.New(layout.NewGridLayout(2),
		settingsBtn,
		aboutBtn,
	)

	// Main content
	content := container.NewBorder(
		container.NewVBox(title, statusContainer),
		bottomButtons,
		nil,
		nil,
		container.NewPadded(policyContainer),
	)

	mw.window.SetContent(content)
}

// createPolicyButtons creates the policy switching buttons
func (mw *MainWindow) createPolicyButtons() *fyne.Container {
	config := mw.config.GetConfig()

	buttonContainer := container.NewVBox()
	mw.policyButtons = make([]*widget.Button, 0)

	for _, policy := range config.Policies {
		p := policy // Capture for closure
		btn := widget.NewButton(policy.DisplayName, func() {
			mw.switchPolicy(p.Name)
		})

		if policy.Name == config.CurrentPolicy {
			btn.Importance = widget.HighImportance
		}

		mw.policyButtons = append(mw.policyButtons, btn)
		buttonContainer.Add(btn)
	}

	return buttonContainer
}

// switchPolicy switches to the specified policy
func (mw *MainWindow) switchPolicy(policyName string) {
	mw.logger.Info(fmt.Sprintf("Switching to policy: %s", policyName))

	// Show progress dialog
	progressBar := widget.NewProgressBarInfinite()
	progress := dialog.NewCustomWithoutButtons("Switching Policy",
		container.NewVBox(
			widget.NewLabel("Connecting to router..."),
			progressBar,
		), mw.window)
	progress.Show()

	go func() {
		err := mw.router.SwitchPolicy(policyName)
		progress.Hide()

		if err != nil {
			dialog.ShowError(err, mw.window)
			mw.logger.Error("Failed to switch policy", err)
		} else {
			mw.updateStatus()
			mw.updateButtonStates()
			dialog.ShowInformation("Success",
				fmt.Sprintf("Successfully switched to %s policy", policyName),
				mw.window)
		}
	}()
}

// updateStatus updates the current status display
func (mw *MainWindow) updateStatus() {
	config := mw.config.GetConfig()
	currentPolicy := config.CurrentPolicy

	// Find display name
	displayName := currentPolicy
	for _, policy := range config.Policies {
		if policy.Name == currentPolicy {
			displayName = policy.DisplayName
			break
		}
	}

	mw.statusLabel.SetText(displayName)
}

// updateButtonStates updates the button importance states
func (mw *MainWindow) updateButtonStates() {
	config := mw.config.GetConfig()

	for i, policy := range config.Policies {
		if i < len(mw.policyButtons) {
			if policy.Name == config.CurrentPolicy {
				mw.policyButtons[i].Importance = widget.HighImportance
			} else {
				mw.policyButtons[i].Importance = widget.MediumImportance
			}
			mw.policyButtons[i].Refresh()
		}
	}
}

// showSettingsDialog shows the settings dialog
func (mw *MainWindow) showSettingsDialog() {
	ShowSettingsDialog(mw.window, mw.config, mw.router, mw.startup, mw.logger,
		func() {
			// Refresh UI after settings change
			mw.window.Content().Refresh()
			mw.setupUI()
			mw.updateStatus()
		})
}

// showAboutDialog shows the about dialog
func (mw *MainWindow) showAboutDialog() {
	dialog.ShowInformation("About VPN Changer",
		"VPN Changer v1.0.0\n\n"+
			"A simple tool to switch VPN policies on your router.\n\n"+
			"Built with Go and Fyne",
		mw.window)
}

// Show shows the main window
func (mw *MainWindow) Show() {
	// Rebuild UI content when showing (was cleared on hide to reduce CPU)
	mw.setupUI()
	mw.updateStatus()
	mw.window.Show()
}

// Hide hides the main window
func (mw *MainWindow) Hide() {
	mw.window.Hide()
	// Clear content to reduce CPU wakeups when minimized
	mw.window.SetContent(container.NewWithoutLayout())
}

// GetWindow returns the underlying Fyne window
func (mw *MainWindow) GetWindow() fyne.Window {
	return mw.window
}
