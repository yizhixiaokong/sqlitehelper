package tui

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config represents the TUI configuration
type Config struct {
	ServerURL      string `json:"server_url"`
	DatabasePath   string `json:"database_path"`
	ExportFormat   string `json:"export_format"`
	LastQuery      string `json:"last_query"`
	WindowWidth    int    `json:"window_width"`
	WindowHeight   int    `json:"window_height"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() Config {
	return Config{
		ServerURL:    "http://localhost:8080",
		DatabasePath: "",
		ExportFormat: "csv",
		LastQuery:    "",
		WindowWidth:  120,
		WindowHeight: 30,
	}
}

// getConfigPath returns the path to the configuration file
func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	
	configDir := filepath.Join(homeDir, ".config", "sqlitehelper")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", err
	}
	
	return filepath.Join(configDir, "tui-config.json"), nil
}

// LoadConfig loads the configuration from disk
func LoadConfig() (Config, error) {
	config := DefaultConfig()
	
	configPath, err := getConfigPath()
	if err != nil {
		return config, err
	}
	
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Config file doesn't exist, return default config
			return config, nil
		}
		return config, err
	}
	
	if err := json.Unmarshal(data, &config); err != nil {
		return config, err
	}
	
	return config, nil
}

// SaveConfig saves the configuration to disk
func (c Config) Save() error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}
	
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(configPath, data, 0644)
}

// UpdateFromModel updates the config from the current model state
func (c *Config) UpdateFromModel(m *Model) {
	c.ServerURL = m.serverURL
	c.DatabasePath = m.dbPath
	c.ExportFormat = m.exportFormat
	c.LastQuery = m.sqlInput.Value()
	c.WindowWidth = m.width
	c.WindowHeight = m.height
}

// ApplyToModel applies the config to the model
func (c Config) ApplyToModel(m *Model) {
	m.serverURL = c.ServerURL
	m.dbPath = c.DatabasePath
	m.exportFormat = c.ExportFormat
	
	m.serverInput.SetValue(c.ServerURL)
	m.dbInput.SetValue(c.DatabasePath)
	m.sqlInput.SetValue(c.LastQuery)
	
	if c.WindowWidth > 0 && c.WindowHeight > 0 {
		m.SetSize(c.WindowWidth, c.WindowHeight)
	}
}
