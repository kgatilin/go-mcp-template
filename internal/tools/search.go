package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"mcp-server-template/internal/formatter"
)

// SearchInput defines the input schema for the search tool
type SearchInput struct {
	Query string `json:"query" jsonschema:"Search query to execute"`
	Limit int    `json:"limit,omitempty" jsonschema:"Maximum number of results to return (default: 10)"`
}

// SearchOutput defines the output schema for the search tool
type SearchOutput struct {
	Results []string `json:"results" jsonschema:"List of search results"`
	Count   int      `json:"count" jsonschema:"Number of results returned"`
}

// FormatText implements cli.TextFormatter interface
func (o SearchOutput) FormatText() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Found %d results:\n\n", o.Count))

	for i, result := range o.Results {
		sb.WriteString(fmt.Sprintf("  %d. %s\n", i+1, result))
	}

	return sb.String()
}

// Search implements the core business logic
// Pure function with no dependencies on MCP or CLI frameworks
func Search(ctx context.Context, input SearchInput) (SearchOutput, error) {
	// Validate inputs
	if input.Query == "" {
		return SearchOutput{}, fmt.Errorf("query is required")
	}

	// Set default limit
	if input.Limit == 0 {
		input.Limit = 10
	}

	// Validate limit
	if input.Limit < 1 || input.Limit > 100 {
		return SearchOutput{}, fmt.Errorf("limit must be between 1 and 100: %d", input.Limit)
	}

	// Check context cancellation
	select {
	case <-ctx.Done():
		return SearchOutput{}, ctx.Err()
	default:
	}

	// Perform search (example implementation)
	results := performSearch(input.Query, input.Limit)

	return SearchOutput{
		Results: results,
		Count:   len(results),
	}, nil
}

// registerSearchTool registers the search tool with the server
func registerSearchTool(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "search",
		Description: "Search for information using a query string",
	}, searchHandler)
}

// searchHandler adapts the MCP protocol to our domain function
func searchHandler(ctx context.Context, req *mcp.CallToolRequest, input SearchInput) (
	*mcp.CallToolResult, SearchOutput, error,
) {
	// Just call domain logic - no business logic here
	output, err := Search(ctx, input)
	return nil, output, err
}

// performSearch is a helper function that performs the actual search
// This is where you would implement your actual search logic
func performSearch(query string, limit int) []string {
	// Example implementation - replace with actual search logic
	query = strings.ToLower(query)

	// Simulate search results
	allResults := []string{
		"Result 1 matching " + query,
		"Result 2 matching " + query,
		"Result 3 matching " + query,
		"Result 4 matching " + query,
		"Result 5 matching " + query,
	}

	if limit > len(allResults) {
		limit = len(allResults)
	}

	return allResults[:limit]
}

// RegisterSearchCLI registers the search command with CLI
// This is a thin adapter that wraps the domain logic
func RegisterSearchCLI(rootCmd *cobra.Command) {
	cmd := &cobra.Command{
		Use:   "search",
		Short: "Search for information using a query string",
		Long:  "Search for information using a query string. Returns a list of matching results.",
		RunE:  searchCLIHandler,
	}

	// Define flags (CLI-specific)
	cmd.Flags().StringP("query", "q", "", "Search query to execute (required)")
	cmd.Flags().IntP("limit", "l", 10, "Maximum number of results to return (default: 10)")
	cmd.MarkFlagRequired("query")

	rootCmd.AddCommand(cmd)
}

// searchCLIHandler adapts CLI input to our domain function
func searchCLIHandler(cmd *cobra.Command, args []string) error {
	// Parse flags
	query, _ := cmd.Flags().GetString("query")
	limit, _ := cmd.Flags().GetInt("limit")

	// Build domain input
	input := SearchInput{
		Query: query,
		Limit: limit,
	}

	// Call domain logic - no business logic here
	output, err := Search(cmd.Context(), input)
	if err != nil {
		return err
	}

	// Format and print output (CLI-specific)
	return formatter.PrintOutput(cmd, output)
}
