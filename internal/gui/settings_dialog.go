package gui

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"vpn-changer/internal/models"
	"vpn-changer/internal/services"
)

// ShowSettingsDialog shows the settings configuration dialog
func ShowSettingsDialog(parent fyne.Window, configSvc *services.ConfigService,
	routerSvc *services.RouterService, startupSvc *services.StartupService,
	logger *services.LoggingService, onSave func()) {

	config := configSvc.GetConfig()

	// Create a copy for editing
	editConfig := *config

	// Router settings
	hostIPEntry := widget.NewEntry()
	hostIPEntry.SetText(editConfig.Router.HostIP)

	telnetPortEntry := widget.NewEntry()
	telnetPortEntry.SetText(strconv.Itoa(editConfig.Router.TelnetPort))

	usernameEntry := widget.NewEntry()
	usernameEntry.SetText(editConfig.Router.Username)

	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetText(editConfig.Router.Password)

	macAddressEntry := widget.NewEntry()
	macAddressEntry.SetText(editConfig.Router.MacAddress)

	// Test connection button
	testBtn := widget.NewButton("Test Connection", func() {
		progressBar := widget.NewProgressBarInfinite()
		progress := dialog.NewCustomWithoutButtons("Testing",
			container.NewVBox(
				widget.NewLabel("Testing connection..."),
				progressBar,
			), parent)
		progress.Show()

		go func() {
			err := routerSvc.TestConnection()
			progress.Hide()

			if err != nil {
				dialog.ShowError(err, parent)
			} else {
				dialog.ShowInformation("Success", "Connection test successful!", parent)
			}
		}()
	})

	routerForm := container.NewVBox(
		widget.NewLabelWithStyle("Router Settings", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewForm(
			widget.NewFormItem("Host IP", hostIPEntry),
			widget.NewFormItem("Telnet Port", telnetPortEntry),
			widget.NewFormItem("Username", usernameEntry),
			widget.NewFormItem("Password", passwordEntry),
			widget.NewFormItem("MAC Address", macAddressEntry),
		),
		testBtn,
		widget.NewSeparator(),
	)

	// Application settings
	minimizeToTrayCheck := widget.NewCheck("Minimize to system tray", func(checked bool) {
		editConfig.MinimizeToTray = checked
	})
	minimizeToTrayCheck.SetChecked(editConfig.MinimizeToTray)

	startWithWindowsCheck := widget.NewCheck("Start with Windows", func(checked bool) {
		editConfig.StartWithWindows = checked
	})
	startWithWindowsCheck.SetChecked(editConfig.StartWithWindows)

	appForm := container.NewVBox(
		widget.NewLabelWithStyle("Application Settings", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		minimizeToTrayCheck,
		startWithWindowsCheck,
		widget.NewSeparator(),
	)

	// Policy management
	var policyList *widget.List
	policyList = widget.NewList(
		func() int { return len(editConfig.Policies) },
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewLabel("Policy"),
				layout.NewSpacer(),
				widget.NewButton("Edit", nil),
				widget.NewButton("Delete", nil),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			c, ok := o.(*fyne.Container)
			if !ok || len(c.Objects) < 4 {
				return
			}
			label, ok := c.Objects[0].(*widget.Label)
			if !ok {
				return
			}
			editBtn, ok := c.Objects[2].(*widget.Button)
			if !ok {
				return
			}
			deleteBtn, ok := c.Objects[3].(*widget.Button)
			if !ok {
				return
			}

			policy := editConfig.Policies[i]
			label.SetText(fmt.Sprintf("%s (%s)", policy.DisplayName, policy.Name))

			editBtn.OnTapped = func() {
				showPolicyEditDialog(parent, &editConfig.Policies[i], func() {
					policyList.Refresh()
				})
			}

			deleteBtn.OnTapped = func() {
				if len(editConfig.Policies) > 1 {
					dialog.ShowConfirm("Delete Policy",
						fmt.Sprintf("Delete policy '%s'?", policy.DisplayName),
						func(ok bool) {
							if ok {
								editConfig.Policies = append(editConfig.Policies[:i], editConfig.Policies[i+1:]...)
								policyList.Refresh()
							}
						}, parent)
				} else {
					dialog.ShowInformation("Cannot Delete",
						"At least one policy must exist", parent)
				}
			}
		},
	)

	addPolicyBtn := widget.NewButton("Add Policy", func() {
		newPolicy := models.PolicyConfig{
			Name:        fmt.Sprintf("Policy%d", len(editConfig.Policies)+1),
			DisplayName: "New Policy",
		}
		showPolicyEditDialog(parent, &newPolicy, func() {
			editConfig.Policies = append(editConfig.Policies, newPolicy)
			policyList.Refresh()
		})
	})

	policySection := container.NewBorder(
		widget.NewLabelWithStyle("Policies", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		addPolicyBtn,
		nil,
		nil,
		container.NewScroll(policyList),
	)
	policySection.Resize(fyne.NewSize(400, 300)) // Increased height from 200 to 300

	// Main content
	content := container.NewVBox(
		routerForm,
		appForm,
		policySection,
	)

	// Create dialog
	d := dialog.NewCustomConfirm("Settings", "Save", "Cancel",
		container.NewScroll(content), func(save bool) {
			if save {
				// Validate inputs
				port, err := strconv.Atoi(telnetPortEntry.Text)
				if err != nil {
					dialog.ShowError(fmt.Errorf("invalid telnet port"), parent)
					return
				}

				// Update config
				editConfig.Router.HostIP = hostIPEntry.Text
				editConfig.Router.TelnetPort = port
				editConfig.Router.Username = usernameEntry.Text
				editConfig.Router.Password = passwordEntry.Text
				editConfig.Router.MacAddress = macAddressEntry.Text

				// Save config
				if err := configSvc.UpdateConfig(&editConfig); err != nil {
					dialog.ShowError(err, parent)
					return
				}

				// Update startup settings
				if err := startupSvc.SetStartupEnabled(editConfig.StartWithWindows); err != nil {
					logger.Error("Failed to update startup settings", err)
				}

				if onSave != nil {
					onSave()
				}
			}
		}, parent)

	d.Resize(fyne.NewSize(600, 700)) // Increased from 500x600 to 600x700
	d.Show()
}

// showPolicyEditDialog shows a dialog to edit a policy
func showPolicyEditDialog(parent fyne.Window, policy *models.PolicyConfig, onSave func()) {
	nameEntry := widget.NewEntry()
	nameEntry.SetText(policy.Name)

	displayNameEntry := widget.NewEntry()
	displayNameEntry.SetText(policy.DisplayName)

	form := widget.NewForm(
		widget.NewFormItem("Policy Name", nameEntry),
		widget.NewFormItem("Display Name", displayNameEntry),
	)

	d := dialog.NewCustomConfirm("Edit Policy", "Save", "Cancel", form,
		func(save bool) {
			if save {
				policy.Name = nameEntry.Text
				policy.DisplayName = displayNameEntry.Text
				if onSave != nil {
					onSave()
				}
			}
		}, parent)
	
	d.Resize(fyne.NewSize(400, 200)) // Set appropriate size for policy dialog
	d.Show()
}
