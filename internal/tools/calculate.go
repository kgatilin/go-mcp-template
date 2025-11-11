package tools

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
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

// registerCalculateTool registers the calculate tool with the server
func registerCalculateTool(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "calculate",
		Description: "Perform basic arithmetic operations (add, subtract, multiply, divide)",
	}, calculateHandler)
}

// calculateHandler implements the calculate tool logic
func calculateHandler(ctx context.Context, req *mcp.CallToolRequest, input CalculateInput) (
	*mcp.CallToolResult, CalculateOutput, error,
) {
	// Validate operation
	validOps := map[string]bool{
		"add":      true,
		"subtract": true,
		"multiply": true,
		"divide":   true,
	}

	if !validOps[input.Operation] {
		return nil, CalculateOutput{}, fmt.Errorf("invalid operation: %s (must be one of: add, subtract, multiply, divide)", input.Operation)
	}

	// Check context cancellation
	select {
	case <-ctx.Done():
		return nil, CalculateOutput{}, ctx.Err()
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
			return nil, CalculateOutput{}, fmt.Errorf("division by zero")
		}
		result = input.A / input.B
	default:
		return nil, CalculateOutput{}, fmt.Errorf("unknown operation: %s", input.Operation)
	}

	return nil, CalculateOutput{Result: result}, nil
}
