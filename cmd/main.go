package main

import (
	"flag"
	"fmt"
	"os"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/driver/desktop"

	"vpn-changer/internal/gui"
	"vpn-changer/internal/services"
)

var (
	minimized = flag.Bool("minimized", false, "Start application minimized")
)

func main() {
	flag.Parse()

	// Initialize logging service
	logger, err := services.NewLoggingService()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logging: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := logger.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to close logger: %v\n", err)
		}
	}()

	// Check single instance
	singleInstance := services.NewSingleInstanceService(logger)
	if !singleInstance.TryLock() {
		logger.Info("Another instance is already running, exiting")
		os.Exit(0)
	}
	defer singleInstance.Release()

	// Initialize configuration service
	configSvc, err := services.NewConfigService()
	if err != nil {
		logger.Error("Failed to initialize configuration", err)
		os.Exit(1)
	}

	// Initialize router service
	routerSvc := services.NewRouterService(configSvc, logger)

	// Initialize startup service
	startupSvc := services.NewStartupService(logger)

	// Create the Fyne app
	fyneApp := app.New()
	fyneApp.SetIcon(gui.GetAppIcon())

	// Add lifecycle listener to ensure clean exit on macOS with system tray
	fyneApp.Lifecycle().SetOnStopped(func() {
		logger.Info("Application stopping, forcing exit")
		os.Exit(0)
	})

	// Create main window
	mainWindow := gui.NewMainWindow(fyneApp, configSvc, routerSvc, startupSvc, logger)

	// Set up system tray using Fyne's built-in support
	if desk, ok := fyneApp.(desktop.App); ok {
		// Set system tray icon
		desk.SetSystemTrayIcon(gui.GetSystemTrayIcon())
		// Set system tray menu
		menu := gui.CreateSystemTrayMenu(mainWindow, configSvc, routerSvc, logger)
		desk.SetSystemTrayMenu(menu)
	}

	// Show or hide window based on flag
	if !*minimized {
		mainWindow.Show()
	}

	// Run the app
	fyneApp.Run()
}
