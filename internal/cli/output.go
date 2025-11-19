// internal/cli/output.go
package cli

import (
	"github.com/spf13/cobra"
	"mcp-server-template/internal/formatter"
)

// PrintOutput is a convenience wrapper around formatter.PrintOutput
// This maintains backward compatibility for any existing CLI code
func PrintOutput(cmd *cobra.Command, data interface{}) error {
	return formatter.PrintOutput(cmd, data)
}
