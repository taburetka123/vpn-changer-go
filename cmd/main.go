package main

import (
	"flag"
	"fmt"
	"os"

	"vpn-changer/internal/gui"
	"vpn-changer/internal/services"
)

func main() {
	// Parse command line flags
	minimized := flag.Bool("minimized", false, "Start application minimized to system tray")
	flag.Parse()

	// Initialize logging service
	logger, err := services.NewLoggingService()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logging service: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Info("VPN Changer starting up")

	// Initialize configuration service
	configSvc, err := services.NewConfigService()
	if err != nil {
		logger.Error("Failed to initialize configuration service", err)
		fmt.Fprintf(os.Stderr, "Failed to initialize configuration service: %v\n", err)
		os.Exit(1)
	}

	// Initialize router service
	routerSvc := services.NewRouterService(configSvc, logger)

	// Initialize startup service
	startupSvc := services.NewStartupService(logger)

	// Test if we can load configuration
	config := configSvc.GetConfig()
	if config == nil {
		logger.Error("Failed to load configuration", nil)
		fmt.Fprintf(os.Stderr, "Failed to load configuration\n")
		os.Exit(1)
	}

	// Handle Windows startup setting
	if config.StartWithWindows {
		if err := startupSvc.SetStartupEnabled(true); err != nil {
			logger.Error("Failed to enable Windows startup", err)
		}
	}

	logger.Info("All services initialized successfully")

	// Create and run the main window
	mainWindow := gui.NewMainWindow(configSvc, routerSvc, logger)
	
	// Handle minimized start
	if *minimized || config.StartMinimized {
		logger.Info("Starting in minimized mode")
		// Note: System tray implementation will be added separately
	}

	logger.Info("Starting GUI application")
	mainWindow.Run()
	
	logger.Info("Application shutdown complete")
}