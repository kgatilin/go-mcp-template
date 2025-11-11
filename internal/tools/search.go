package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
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

// registerSearchTool registers the search tool with the server
func registerSearchTool(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "search",
		Description: "Search for information using a query string",
	}, searchHandler)
}

// searchHandler implements the search tool logic
func searchHandler(ctx context.Context, req *mcp.CallToolRequest, input SearchInput) (
	*mcp.CallToolResult, SearchOutput, error,
) {
	// Validate inputs
	if input.Query == "" {
		return nil, SearchOutput{}, fmt.Errorf("query is required")
	}

	// Set default limit
	if input.Limit == 0 {
		input.Limit = 10
	}

	// Validate limit
	if input.Limit < 1 || input.Limit > 100 {
		return nil, SearchOutput{}, fmt.Errorf("limit must be between 1 and 100: %d", input.Limit)
	}

	// Check context cancellation
	select {
	case <-ctx.Done():
		return nil, SearchOutput{}, ctx.Err()
	default:
	}

	// Perform search (example implementation)
	results := performSearch(input.Query, input.Limit)

	return nil, SearchOutput{
		Results: results,
		Count:   len(results),
	}, nil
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
