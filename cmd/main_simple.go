package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"vpn-changer/internal/services"
)

var (
	Version   = "dev"
	BuildTime = "unknown"
)

func main() {
	// Parse command line flags
	version := flag.Bool("version", false, "Show version information")
	testConfig := flag.Bool("test-config", false, "Test configuration service")
	flag.Parse()

	// Handle version flag
	if *version {
		fmt.Printf("VPN Changer Go v%s\n", Version)
		fmt.Printf("Built: %s\n", BuildTime)
		os.Exit(0)
	}

	// Initialize logging service
	logger, err := services.NewLoggingService()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logging service: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Info(fmt.Sprintf("VPN Changer Go v%s starting up (built: %s)", Version, BuildTime))

	// Ensure single instance
	singleInstance := services.NewSingleInstanceService(logger)
	if !singleInstance.TryLock() {
		logger.Info("Another instance is already running, waiting...")
		if !singleInstance.WaitForPreviousInstance(3 * time.Second) {
			fmt.Fprintf(os.Stderr, "VPN Changer is already running.\n")
			logger.Info("Exiting due to another running instance")
			os.Exit(1)
		}
	}
	defer singleInstance.Release()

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

	// Test configuration if requested
	if *testConfig {
		fmt.Println("Testing configuration...")
		fmt.Printf("Router IP: %s\n", config.Router.HostIP)
		fmt.Printf("Router Port: %d\n", config.Router.TelnetPort)
		fmt.Printf("Current Policy: %s\n", config.CurrentPolicy)
		fmt.Printf("Policies: %d configured\n", len(config.Policies))
		
		// Test router connection
		fmt.Println("Testing router connection...")
		if err := routerSvc.TestConnection(); err != nil {
			fmt.Printf("Connection test failed: %v\n", err)
		} else {
			fmt.Println("Connection test successful!")
		}
	}

	logger.Info("Application startup complete")
}