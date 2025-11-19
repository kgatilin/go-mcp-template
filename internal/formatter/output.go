// internal/formatter/output.go
package formatter

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// TextFormatter is an optional interface for custom text formatting
// Output types can implement this for human-readable output
type TextFormatter interface {
	FormatText() string
}

// PrintOutput formats and prints output based on --output flag
// This is a SHARED utility used by all CLI handlers
func PrintOutput(cmd *cobra.Command, data interface{}) error {
	format, _ := cmd.Flags().GetString("output")
	quiet, _ := cmd.Flags().GetBool("quiet")

	if quiet {
		return nil // Silent mode
	}

	switch format {
	case "json":
		return printJSON(data)
	case "yaml":
		return printYAML(data)
	case "text", "":
		return printText(data)
	default:
		return fmt.Errorf("unsupported output format: %s", format)
	}
}

// printJSON uses standard JSON encoder (works for any struct)
func printJSON(data interface{}) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// printYAML uses standard YAML encoder (works for any struct)
func printYAML(data interface{}) error {
	encoder := yaml.NewEncoder(os.Stdout)
	defer encoder.Close()
	return encoder.Encode(data)
}

// printText uses custom formatter if available, otherwise falls back to default
func printText(data interface{}) error {
	// Check if data implements TextFormatter interface
	if formatter, ok := data.(TextFormatter); ok {
		fmt.Println(formatter.FormatText())
		return nil
	}

	// Fall back to default formatting
	return printDefault(data)
}

// printDefault provides a reasonable default for types without custom formatting
func printDefault(data interface{}) error {
	fmt.Printf("%+v\n", data)
	return nil
}
