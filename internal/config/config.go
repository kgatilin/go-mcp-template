package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the server configuration
type Config struct {
	Server struct {
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
		Port    int    `yaml:"port"`
	} `yaml:"server"`

	Features struct {
		EnableTools     bool `yaml:"enable_tools"`
		EnableResources bool `yaml:"enable_resources"`
		EnablePrompts   bool `yaml:"enable_prompts"`
	} `yaml:"features"`

	// Environment-specific settings
	Environment string `yaml:"environment"` // dev, staging, production

	// Optional tool-specific configuration
	Tools struct {
		SearchEnabled   bool `yaml:"search_enabled"`
		AnalyzeEnabled  bool `yaml:"analyze_enabled"`
		CalculateEnabled bool `yaml:"calculate_enabled"`
	} `yaml:"tools"`
}

// Load reads and validates configuration from file
func Load(path string) (*Config, error) {
	// Check file exists
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("config file not found: %w", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.Server.Name == "" {
		return fmt.Errorf("server.name is required")
	}
	if c.Server.Version == "" {
		return fmt.Errorf("server.version is required")
	}
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server.port must be between 1 and 65535")
	}
	if c.Environment == "" {
		return fmt.Errorf("environment is required")
	}
	if c.Environment != "dev" && c.Environment != "staging" && c.Environment != "production" {
		return fmt.Errorf("environment must be one of: dev, staging, production")
	}
	return nil
}
