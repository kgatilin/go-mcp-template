package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			yaml: `
server:
  name: "test-server"
  version: "1.0.0"
  port: 8080
features:
  enable_tools: true
  enable_resources: true
  enable_prompts: true
environment: "dev"
tools:
  search_enabled: true
  analyze_enabled: true
  calculate_enabled: true
`,
			wantErr: false,
		},
		{
			name: "missing server name",
			yaml: `
server:
  name: ""
  version: "1.0.0"
  port: 8080
environment: "dev"
`,
			wantErr: true,
			errMsg:  "server.name is required",
		},
		{
			name: "invalid port",
			yaml: `
server:
  name: "test-server"
  version: "1.0.0"
  port: 99999
environment: "dev"
`,
			wantErr: true,
			errMsg:  "server.port must be between 1 and 65535",
		},
		{
			name: "invalid environment",
			yaml: `
server:
  name: "test-server"
  version: "1.0.0"
  port: 8080
environment: "invalid"
`,
			wantErr: true,
			errMsg:  "environment must be one of",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temporary config file
			tmpDir := t.TempDir()
			configPath := filepath.Join(tmpDir, "config.yaml")
			err := os.WriteFile(configPath, []byte(tt.yaml), 0644)
			require.NoError(t, err)

			// Load config
			cfg, err := Load(configPath)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, cfg)
			assert.NotEmpty(t, cfg.Server.Name)
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: &Config{
				Environment: "dev",
			},
			wantErr: false,
		},
		{
			name: "missing server name",
			config: &Config{
				Environment: "dev",
			},
			wantErr: true,
			errMsg:  "server.name is required",
		},
		{
			name: "invalid port - too high",
			config: func() *Config {
				c := &Config{
					Environment: "dev",
				}
				c.Server.Name = "test"
				c.Server.Version = "1.0.0"
				c.Server.Port = 99999
				return c
			}(),
			wantErr: true,
			errMsg:  "server.port must be between 1 and 65535",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set valid defaults
			if tt.config.Server.Name == "" && !tt.wantErr {
				tt.config.Server.Name = "test"
			}
			if tt.config.Server.Version == "" && !tt.wantErr {
				tt.config.Server.Version = "1.0.0"
			}
			if tt.config.Server.Port == 0 && !tt.wantErr {
				tt.config.Server.Port = 8080
			}

			err := tt.config.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				return
			}

			require.NoError(t, err)
		})
	}
}
