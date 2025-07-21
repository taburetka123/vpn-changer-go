package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"fyne.io/fyne/v2/app"
	"github.com/getlantern/systray"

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
	fyneApp.SetIcon(gui.AppIcon)

	// Create main window
	mainWindow := gui.NewMainWindow(fyneApp, configSvc, routerSvc, startupSvc, logger)

	// Start system tray in a goroutine
	go func() {
		systray.Run(func() {
			gui.SetupSystemTray(mainWindow, configSvc, routerSvc, logger)
		}, func() {
			// Cleanup
		})
	}()

	// Give systray time to initialize
	time.Sleep(100 * time.Millisecond)

	// Show or hide window based on flag
	if !*minimized {
		mainWindow.Show()
	}

	// Run the app
	fyneApp.Run()
	systray.Quit()
}
