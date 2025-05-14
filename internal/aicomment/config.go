package aicomment

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the configuration for AI comment feature
type Config struct {
	BaseURL        string      `yaml:"baseUrl"`
	EnableAIComment bool       `yaml:"enableAiComment"`
	AppConfigs     []AppConfig `yaml:"appConfigs"`
}

// AppConfig represents the configuration for a specific AI application
type AppConfig struct {
	Name           string `yaml:"name"`
	APIKey         string `yaml:"apiKey"`
	CreatorUsername string `yaml:"CreatorUsername"`
}

// LoadConfig loads the configuration from the specified file path
func LoadConfig(configDir string) (*Config, error) {
	// First try to load from project root directory
	rootConfigPath := filepath.Join(filepath.Dir(configDir), "config", "dify.yaml")
	
	// Check if file exists in root directory
	if _, err := os.Stat(rootConfigPath); err == nil {
		// File exists in root directory
		configPath := rootConfigPath
		
		// Add debug logging
		fmt.Printf("Loading AI comment config from: %s\n", configPath)
		
		// Read the file
		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		
		// Parse YAML
		var config Config
		if err := yaml.Unmarshal(data, &config); err != nil {
			return nil, fmt.Errorf("failed to parse config file: %w", err)
		}
		
		// Add debug logging
		fmt.Printf("Loaded AI comment config: enableAIComment=%v, baseURL=%s\n", 
			config.EnableAIComment, config.BaseURL)
		
		return &config, nil
	}
	
	// Try the original path as fallback
	configPath := filepath.Join(configDir, "config", "dify.yaml")
	
	// Check if file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return &Config{EnableAIComment: false}, nil
	}
	
	// Read the file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	
	// Parse YAML
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}
	
	return &config, nil
}

// GetAppConfigByName returns the app config for the specified name
func (c *Config) GetAppConfigByName(name string) *AppConfig {
	for _, appConfig := range c.AppConfigs {
		if appConfig.Name == name {
			return &appConfig
		}
	}
	return nil
}
