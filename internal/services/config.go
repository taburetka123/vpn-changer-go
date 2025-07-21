package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"vpn-changer/internal/models"
)

// ConfigService manages application configuration
type ConfigService struct {
	config     *models.AppConfig
	configPath string
	mu         sync.RWMutex
}

// NewConfigService creates a new configuration service
func NewConfigService() (*ConfigService, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	// Use AppData on Windows, .config on Unix-like systems
	var configDir string
	if os.Getenv("APPDATA") != "" {
		configDir = filepath.Join(os.Getenv("APPDATA"), "VpnChanger")
	} else {
		configDir = filepath.Join(homeDir, ".config", "vpn-changer")
	}

	// Create config directory if it doesn't exist
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, err
	}

	configPath := filepath.Join(configDir, "config.json")

	service := &ConfigService{
		configPath: configPath,
	}

	if err := service.loadConfig(); err != nil {
		// If config doesn't exist or is invalid, create default
		service.config = models.NewDefaultConfig()
		if err := service.SaveConfig(); err != nil {
			return nil, err
		}
	}

	return service, nil
}

// GetConfig returns the current configuration (thread-safe)
func (cs *ConfigService) GetConfig() *models.AppConfig {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	
	// Return a copy to prevent external modification
	configCopy := *cs.config
	configCopy.Policies = make([]models.PolicyConfig, len(cs.config.Policies))
	copy(configCopy.Policies, cs.config.Policies)
	
	return &configCopy
}

// SaveConfig saves the configuration to disk (thread-safe)
func (cs *ConfigService) SaveConfig() error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	data, err := json.MarshalIndent(cs.config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(cs.configPath, data, 0644)
}

// UpdateConfig updates the configuration and saves it (thread-safe)
func (cs *ConfigService) UpdateConfig(config *models.AppConfig) error {
	cs.mu.Lock()
	cs.config = config
	cs.mu.Unlock()

	return cs.SaveConfig()
}

// UpdateCurrentPolicy updates only the current policy and saves
func (cs *ConfigService) UpdateCurrentPolicy(policyName string) error {
	cs.mu.Lock()
	cs.config.CurrentPolicy = policyName
	cs.mu.Unlock()

	return cs.SaveConfig()
}

// loadConfig loads configuration from disk
func (cs *ConfigService) loadConfig() error {
	data, err := os.ReadFile(cs.configPath)
	if err != nil {
		return err
	}

	config := &models.AppConfig{}
	if err := json.Unmarshal(data, config); err != nil {
		return err
	}

	cs.config = config
	return nil
}