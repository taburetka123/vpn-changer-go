package services

import (
	"os"
	"path/filepath"
	"testing"

	"vpn-changer/internal/models"
)

func TestConfigService(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "vpn-changer-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("Failed to remove temp directory: %v", err)
		}
	}()

	// Override the config path for testing
	originalAppData := os.Getenv("APPDATA")
	if err := os.Setenv("APPDATA", tempDir); err != nil {
		t.Fatalf("Failed to set APPDATA env: %v", err)
	}
	defer func() {
		if originalAppData != "" {
			if err := os.Setenv("APPDATA", originalAppData); err != nil {
				t.Logf("Failed to restore APPDATA env: %v", err)
			}
		} else {
			if err := os.Unsetenv("APPDATA"); err != nil {
				t.Logf("Failed to unset APPDATA env: %v", err)
			}
		}
	}()

	// Test creating a new config service
	configSvc, err := NewConfigService()
	if err != nil {
		t.Fatalf("Failed to create config service: %v", err)
	}

	// Test getting the default configuration
	config := configSvc.GetConfig()
	if config == nil {
		t.Fatal("Expected config, got nil")
	}

	// Verify default values
	if config.Router.HostIP != "192.168.1.1" {
		t.Errorf("Expected default HostIP '192.168.1.1', got '%s'", config.Router.HostIP)
	}

	if len(config.Policies) != 2 {
		t.Errorf("Expected 2 default policies, got %d", len(config.Policies))
	}

	// Test updating configuration
	newConfig := *config
	newConfig.Router.HostIP = "10.0.0.1"
	newConfig.Router.Username = "testuser"

	err = configSvc.UpdateConfig(&newConfig)
	if err != nil {
		t.Errorf("Failed to update config: %v", err)
	}

	// Test retrieving updated configuration
	updatedConfig := configSvc.GetConfig()
	if updatedConfig.Router.HostIP != "10.0.0.1" {
		t.Errorf("Expected updated HostIP '10.0.0.1', got '%s'", updatedConfig.Router.HostIP)
	}

	if updatedConfig.Router.Username != "testuser" {
		t.Errorf("Expected updated Username 'testuser', got '%s'", updatedConfig.Router.Username)
	}

	// Test updating current policy
	err = configSvc.UpdateCurrentPolicy("Policy2")
	if err != nil {
		t.Errorf("Failed to update current policy: %v", err)
	}

	policyUpdatedConfig := configSvc.GetConfig()
	if policyUpdatedConfig.CurrentPolicy != "Policy2" {
		t.Errorf("Expected current policy 'Policy2', got '%s'", policyUpdatedConfig.CurrentPolicy)
	}

	// Verify config file was created
	configPath := filepath.Join(tempDir, "VpnChanger", "config.json")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Errorf("Config file was not created at %s", configPath)
	}
}

func TestDefaultConfig(t *testing.T) {
	config := models.NewDefaultConfig()

	if config == nil {
		t.Fatal("NewDefaultConfig returned nil")
	}

	// Test default router settings
	if config.Router.HostIP != "192.168.1.1" {
		t.Errorf("Expected default HostIP '192.168.1.1', got '%s'", config.Router.HostIP)
	}

	if config.Router.TelnetPort != 23 {
		t.Errorf("Expected default TelnetPort 23, got %d", config.Router.TelnetPort)
	}

	// Test default policies
	if len(config.Policies) != 2 {
		t.Errorf("Expected 2 default policies, got %d", len(config.Policies))
	}

	if config.Policies[0].Name != "Policy1" || config.Policies[0].DisplayName != "Normal" {
		t.Errorf("First policy not correctly configured")
	}

	if config.Policies[1].Name != "Policy2" || config.Policies[1].DisplayName != "VPN" {
		t.Errorf("Second policy not correctly configured")
	}

	// Test default settings
	if config.CurrentPolicy != "Policy1" {
		t.Errorf("Expected default current policy 'Policy1', got '%s'", config.CurrentPolicy)
	}

	if config.MinimizeToTray != true {
		t.Errorf("Expected MinimizeToTray to be true by default")
	}
}
