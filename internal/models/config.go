package models

// RouterConfig holds router connection configuration
type RouterConfig struct {
	HostIP      string `json:"hostIP"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	MacAddress  string `json:"macAddress"`
	TelnetPort  int    `json:"telnetPort"`
}

// PolicyConfig represents a network policy
type PolicyConfig struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Description string `json:"description"`
	IsDefault   bool   `json:"isDefault"`
}

// AppConfig holds the complete application configuration
type AppConfig struct {
	Router           RouterConfig    `json:"router"`
	Policies         []PolicyConfig  `json:"policies"`
	CurrentPolicy    string          `json:"currentPolicy"`
	StartWithWindows bool            `json:"startWithWindows"`
	StartMinimized   bool            `json:"startMinimized"`
	MinimizeToTray   bool            `json:"minimizeToTray"`
}

// NewDefaultConfig creates a new configuration with default values
func NewDefaultConfig() *AppConfig {
	return &AppConfig{
		Router: RouterConfig{
			HostIP:     "192.168.1.1",
			Username:   "admin",
			Password:   "CHANGEME",
			MacAddress: "00:00:00:00:00:00",
			TelnetPort: 23,
		},
		Policies: []PolicyConfig{
			{
				Name:        "Policy1",
				DisplayName: "Normal",
				Description: "Normal internet connection",
				IsDefault:   true,
			},
			{
				Name:        "Policy2",
				DisplayName: "VPN",
				Description: "VPN connection",
			},
		},
		CurrentPolicy:    "Policy1",
		StartWithWindows: false,
		StartMinimized:   false,
		MinimizeToTray:   true,
	}
}