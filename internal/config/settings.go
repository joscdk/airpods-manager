package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Settings represents the application configuration
type Settings struct {
	// Window settings
	WindowWidth  int `json:"window_width"`
	WindowHeight int `json:"window_height"`
	WindowX      int `json:"window_x"`
	WindowY      int `json:"window_y"`
	
	// Notification settings
	LowBatteryThreshold     int  `json:"low_battery_threshold"`
	NotificationsEnabled    bool `json:"notifications_enabled"`
	ConnectionNotifications bool `json:"connection_notifications"`
	ModeChangeNotifications bool `json:"mode_change_notifications"`
	
	// Application settings
	AutoStart          bool   `json:"auto_start"`
	StartMinimized     bool   `json:"start_minimized"`
	UpdateInterval     int    `json:"update_interval_seconds"`
	MagicPodsCoreePath string `json:"magic_pods_core_path"`
	
	// Theme settings
	DarkMode bool `json:"dark_mode"`
}

const (
	DefaultConfigDir         = "airpods-manager"
	DefaultConfigFile        = "settings.json"
	DefaultWindowWidth       = 480
	DefaultWindowHeight      = 600
	DefaultLowBatteryThreshold = 20
	DefaultUpdateInterval    = 5
	DefaultMagicPodsCoreePath = "/usr/local/bin/MagicPodsCore"
)

// DefaultSettings returns a Settings struct with default values
func DefaultSettings() *Settings {
	return &Settings{
		WindowWidth:             DefaultWindowWidth,
		WindowHeight:            DefaultWindowHeight,
		WindowX:                 -1, // -1 means center on screen
		WindowY:                 -1,
		LowBatteryThreshold:     DefaultLowBatteryThreshold,
		NotificationsEnabled:    true,
		ConnectionNotifications: true,
		ModeChangeNotifications: false, // Disabled by default to avoid spam
		AutoStart:               false,
		StartMinimized:          false,
		UpdateInterval:          DefaultUpdateInterval,
		MagicPodsCoreePath:      DefaultMagicPodsCoreePath,
		DarkMode:                false,
	}
}

// LoadSettings loads settings from the config file
func LoadSettings() (*Settings, error) {
	configPath, err := getConfigFilePath()
	if err != nil {
		return nil, fmt.Errorf("failed to get config file path: %w", err)
	}
	
	// If config file doesn't exist, return default settings
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		settings := DefaultSettings()
		// Save default settings
		if saveErr := settings.Save(); saveErr != nil {
			// Log error but don't fail
			fmt.Printf("Warning: failed to save default settings: %v\n", saveErr)
		}
		return settings, nil
	}
	
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	
	var settings Settings
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}
	
	// Apply defaults for missing fields
	defaultSettings := DefaultSettings()
	applyDefaultsIfZero(&settings, defaultSettings)
	
	return &settings, nil
}

// Save saves the settings to the config file
func (s *Settings) Save() error {
	configPath, err := getConfigFilePath()
	if err != nil {
		return fmt.Errorf("failed to get config file path: %w", err)
	}
	
	// Create config directory if it doesn't exist
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}
	
	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	
	return nil
}

// GetConfigDir returns the configuration directory path
func GetConfigDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}
	
	configDir := filepath.Join(homeDir, ".config", DefaultConfigDir)
	return configDir, nil
}

// GetConfigFilePath returns the full path to the config file
func getConfigFilePath() (string, error) {
	configDir, err := GetConfigDir()
	if err != nil {
		return "", err
	}
	
	return filepath.Join(configDir, DefaultConfigFile), nil
}

// applyDefaultsIfZero applies default values for zero-value fields
func applyDefaultsIfZero(settings *Settings, defaults *Settings) {
	if settings.WindowWidth == 0 {
		settings.WindowWidth = defaults.WindowWidth
	}
	if settings.WindowHeight == 0 {
		settings.WindowHeight = defaults.WindowHeight
	}
	if settings.LowBatteryThreshold == 0 {
		settings.LowBatteryThreshold = defaults.LowBatteryThreshold
	}
	if settings.UpdateInterval == 0 {
		settings.UpdateInterval = defaults.UpdateInterval
	}
	if settings.MagicPodsCoreePath == "" {
		settings.MagicPodsCoreePath = defaults.MagicPodsCoreePath
	}
}

// SetWindowPosition updates the window position in settings
func (s *Settings) SetWindowPosition(x, y int) {
	s.WindowX = x
	s.WindowY = y
}

// SetWindowSize updates the window size in settings
func (s *Settings) SetWindowSize(width, height int) {
	s.WindowWidth = width
	s.WindowHeight = height
}

// IsAutoStartEnabled returns whether auto-start is enabled
func (s *Settings) IsAutoStartEnabled() bool {
	return s.AutoStart
}

// EnableAutoStart enables or disables auto-start
func (s *Settings) EnableAutoStart(enable bool) error {
	s.AutoStart = enable
	
	// TODO: Implement actual auto-start functionality
	// This would involve creating/removing desktop entries or registry entries
	// depending on the platform
	
	return s.Save()
}

// Validate validates the settings and fixes invalid values
func (s *Settings) Validate() {
	// Validate window dimensions
	if s.WindowWidth < 300 {
		s.WindowWidth = DefaultWindowWidth
	}
	if s.WindowHeight < 400 {
		s.WindowHeight = DefaultWindowHeight
	}
	
	// Validate battery threshold
	if s.LowBatteryThreshold < 1 || s.LowBatteryThreshold > 100 {
		s.LowBatteryThreshold = DefaultLowBatteryThreshold
	}
	
	// Validate update interval
	if s.UpdateInterval < 1 {
		s.UpdateInterval = DefaultUpdateInterval
	}
	
	// Validate MagicPodsCore path
	if s.MagicPodsCoreePath == "" {
		s.MagicPodsCoreePath = DefaultMagicPodsCoreePath
	}
}

// Clone creates a deep copy of the settings
func (s *Settings) Clone() *Settings {
	data, _ := json.Marshal(s)
	var clone Settings
	json.Unmarshal(data, &clone)
	return &clone
}