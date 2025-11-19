package tools

import (
	"github.com/spf13/cobra"
	"mcp-server-template/internal/config"
)

// RegisterCLI registers all tool commands with the CLI
func RegisterCLI(rootCmd *cobra.Command, cfg *config.Config) {
	if cfg.Tools.SearchEnabled {
		RegisterSearchCLI(rootCmd)
	}
	if cfg.Tools.CalculateEnabled {
		RegisterCalculateCLI(rootCmd)
	}
	if cfg.Tools.AnalyzeEnabled {
		RegisterAnalyzeCLI(rootCmd)
	}
}
