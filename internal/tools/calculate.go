package tools

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"mcp-server-template/internal/formatter"
)

// CalculateInput defines the input schema for the calculate tool
type CalculateInput struct {
	Operation string  `json:"operation" jsonschema:"Mathematical operation to perform (add, subtract, multiply, divide)"`
	A         float64 `json:"a" jsonschema:"First operand"`
	B         float64 `json:"b" jsonschema:"Second operand"`
}

// CalculateOutput defines the output schema for the calculate tool
type CalculateOutput struct {
	Result float64 `json:"result" jsonschema:"The calculation result"`
}

// FormatText implements cli.TextFormatter interface
func (o CalculateOutput) FormatText() string {
	return fmt.Sprintf("Result: %.2f", o.Result)
}

// Calculate implements the core business logic
// Pure function with no dependencies on MCP or CLI frameworks
func Calculate(ctx context.Context, input CalculateInput) (CalculateOutput, error) {
	// Validate operation
	validOps := map[string]bool{
		"add":      true,
		"subtract": true,
		"multiply": true,
		"divide":   true,
	}

	if !validOps[input.Operation] {
		return CalculateOutput{}, fmt.Errorf("invalid operation: %s (must be one of: add, subtract, multiply, divide)", input.Operation)
	}

	// Check context cancellation
	select {
	case <-ctx.Done():
		return CalculateOutput{}, ctx.Err()
	default:
	}

	var result float64

	switch input.Operation {
	case "add":
		result = input.A + input.B
	case "subtract":
		result = input.A - input.B
	case "multiply":
		result = input.A * input.B
	case "divide":
		if input.B == 0 {
			return CalculateOutput{}, fmt.Errorf("division by zero")
		}
		result = input.A / input.B
	default:
		return CalculateOutput{}, fmt.Errorf("unknown operation: %s", input.Operation)
	}

	return CalculateOutput{Result: result}, nil
}

// registerCalculateTool registers the calculate tool with the server
func registerCalculateTool(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "calculate",
		Description: "Perform basic arithmetic operations (add, subtract, multiply, divide)",
	}, calculateHandler)
}

// calculateHandler adapts the MCP protocol to our domain function
func calculateHandler(ctx context.Context, req *mcp.CallToolRequest, input CalculateInput) (
	*mcp.CallToolResult, CalculateOutput, error,
) {
	// Just call domain logic - no business logic here
	output, err := Calculate(ctx, input)
	return nil, output, err
}

// RegisterCalculateCLI registers the calculate command with CLI
// This is a thin adapter that wraps the domain logic
func RegisterCalculateCLI(rootCmd *cobra.Command) {
	cmd := &cobra.Command{
		Use:   "calculate",
		Short: "Perform basic arithmetic operations (add, subtract, multiply, divide)",
		Long:  "Perform basic arithmetic operations on two numbers. Supports addition, subtraction, multiplication, and division.",
		RunE:  calculateCLIHandler,
	}

	// Define flags (CLI-specific)
	cmd.Flags().StringP("operation", "o", "", "Mathematical operation to perform (add, subtract, multiply, divide) (required)")
	cmd.Flags().Float64P("a", "a", 0, "First operand (required)")
	cmd.Flags().Float64P("b", "b", 0, "Second operand (required)")
	cmd.MarkFlagRequired("operation")
	cmd.MarkFlagRequired("a")
	cmd.MarkFlagRequired("b")

	rootCmd.AddCommand(cmd)
}

// calculateCLIHandler adapts CLI input to our domain function
func calculateCLIHandler(cmd *cobra.Command, args []string) error {
	// Parse flags
	operation, _ := cmd.Flags().GetString("operation")
	a, _ := cmd.Flags().GetFloat64("a")
	b, _ := cmd.Flags().GetFloat64("b")

	// Build domain input
	input := CalculateInput{
		Operation: operation,
		A:         a,
		B:         b,
	}

	// Call domain logic - no business logic here
	output, err := Calculate(cmd.Context(), input)
	if err != nil {
		return err
	}

	// Format and print output (CLI-specific)
	return formatter.PrintOutput(cmd, output)
}
