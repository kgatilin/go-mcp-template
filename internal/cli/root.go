// internal/cli/root.go
package cli

import (
	"github.com/spf13/cobra"
	"mcp-server-template/internal/config"
	"mcp-server-template/internal/tools"
)

var (
	cfgFile string
	cfg     *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "myserver",
	Short: "MCP server with CLI interface",
	Long:  "A Model Context Protocol server that can run as daemon (serve) or execute tools via CLI",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Load config for all commands
		var err error
		cfg, err = config.Load(cfgFile)
		return err
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "configs/config.yaml", "config file path")
	rootCmd.Version = "1.0.0" // From build info

	// Add serve command (MCP server mode)
	rootCmd.AddCommand(newServeCommand())

	// Add tool commands (CLI mode)
	// Note: RegisterCLI is called after config is loaded in PersistentPreRunE
	// So we do it manually here with a default config for help text
	tempCfg, _ := config.Load("configs/config.yaml")
	if tempCfg != nil {
		tools.RegisterCLI(rootCmd, tempCfg)
	}

	// Add common flags to all tool commands
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() != "serve" && cmd.Name() != "help" && cmd.Name() != "completion" {
			cmd.Flags().String("output", "text", "Output format (text|json|yaml)")
			cmd.Flags().Bool("quiet", false, "Quiet mode (exit code only)")
		}
	}
}
