package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"mcp-server-template/internal/formatter"
)

// AnalyzeInput defines the input schema for the analyze tool
type AnalyzeInput struct {
	Data string `json:"data" jsonschema:"Data to analyze"`
	Type string `json:"type" jsonschema:"Type of analysis to perform (sentiment, keywords, summary)"`
}

// AnalyzeOutput defines the output schema for the analyze tool
type AnalyzeOutput struct {
	Analysis string         `json:"analysis" jsonschema:"Analysis result"`
	Metadata map[string]any `json:"metadata,omitempty" jsonschema:"Additional metadata about the analysis"`
}

// FormatText implements cli.TextFormatter interface
func (o AnalyzeOutput) FormatText() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Analysis: %s\n", o.Analysis))

	if len(o.Metadata) > 0 {
		sb.WriteString("\nMetadata:\n")
		for key, value := range o.Metadata {
			sb.WriteString(fmt.Sprintf("  %s: %v\n", key, value))
		}
	}

	return sb.String()
}

// Analyze implements the core business logic
// Pure function with no dependencies on MCP or CLI frameworks
func Analyze(ctx context.Context, input AnalyzeInput) (AnalyzeOutput, error) {
	// Validate inputs
	if input.Data == "" {
		return AnalyzeOutput{}, fmt.Errorf("data is required")
	}

	validTypes := map[string]bool{
		"sentiment": true,
		"keywords":  true,
		"summary":   true,
	}

	if !validTypes[input.Type] {
		return AnalyzeOutput{}, fmt.Errorf("invalid analysis type: %s (must be one of: sentiment, keywords, summary)", input.Type)
	}

	// Check context cancellation
	select {
	case <-ctx.Done():
		return AnalyzeOutput{}, ctx.Err()
	default:
	}

	var result string
	var metadata map[string]any

	switch input.Type {
	case "sentiment":
		result, metadata = analyzeSentiment(input.Data)
	case "keywords":
		result, metadata = extractKeywords(input.Data)
	case "summary":
		result, metadata = summarizeText(input.Data)
	default:
		return AnalyzeOutput{}, fmt.Errorf("unknown analysis type: %s", input.Type)
	}

	return AnalyzeOutput{
		Analysis: result,
		Metadata: metadata,
	}, nil
}

// registerAnalyzeTool registers the analyze tool with the server
func registerAnalyzeTool(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "analyze",
		Description: "Analyze text data using various methods (sentiment, keywords, summary)",
	}, analyzeHandler)
}

// analyzeHandler adapts the MCP protocol to our domain function
func analyzeHandler(ctx context.Context, req *mcp.CallToolRequest, input AnalyzeInput) (
	*mcp.CallToolResult, AnalyzeOutput, error,
) {
	// Just call domain logic - no business logic here
	output, err := Analyze(ctx, input)
	return nil, output, err
}

// analyzeSentiment performs sentiment analysis on the data
func analyzeSentiment(data string) (string, map[string]any) {
	// Example implementation - replace with actual sentiment analysis
	data = strings.ToLower(data)

	// Simple sentiment detection
	positiveWords := []string{"good", "great", "excellent", "happy", "love"}
	negativeWords := []string{"bad", "terrible", "awful", "sad", "hate"}

	positiveCount := 0
	negativeCount := 0

	for _, word := range positiveWords {
		positiveCount += strings.Count(data, word)
	}
	for _, word := range negativeWords {
		negativeCount += strings.Count(data, word)
	}

	sentiment := "neutral"
	confidence := 0.5

	if positiveCount > negativeCount {
		sentiment = "positive"
		confidence = 0.75
	} else if negativeCount > positiveCount {
		sentiment = "negative"
		confidence = 0.75
	}

	metadata := map[string]any{
		"confidence":     confidence,
		"positive_count": positiveCount,
		"negative_count": negativeCount,
	}

	return sentiment, metadata
}

// extractKeywords extracts keywords from the data
func extractKeywords(data string) (string, map[string]any) {
	// Example implementation - replace with actual keyword extraction
	words := strings.Fields(strings.ToLower(data))

	// Simple keyword extraction (words longer than 4 characters)
	keywords := []string{}
	seen := make(map[string]bool)

	for _, word := range words {
		word = strings.Trim(word, ".,!?;:")
		if len(word) > 4 && !seen[word] {
			keywords = append(keywords, word)
			seen[word] = true
		}
	}

	// Limit to top 5 keywords
	if len(keywords) > 5 {
		keywords = keywords[:5]
	}

	result := strings.Join(keywords, ", ")
	metadata := map[string]any{
		"count":      len(keywords),
		"total_words": len(words),
	}

	return result, metadata
}

// summarizeText creates a summary of the data
func summarizeText(data string) (string, map[string]any) {
	// Example implementation - replace with actual summarization
	sentences := strings.Split(data, ".")

	// Take first sentence as summary
	summary := strings.TrimSpace(sentences[0])
	if summary != "" {
		summary += "."
	}

	metadata := map[string]any{
		"original_length": len(data),
		"summary_length":  len(summary),
		"sentence_count":  len(sentences),
	}

	return summary, metadata
}

// RegisterAnalyzeCLI registers the analyze command with CLI
// This is a thin adapter that wraps the domain logic
func RegisterAnalyzeCLI(rootCmd *cobra.Command) {
	cmd := &cobra.Command{
		Use:   "analyze",
		Short: "Analyze text data using various methods (sentiment, keywords, summary)",
		Long:  "Analyze text data using various methods. Supports sentiment analysis, keyword extraction, and text summarization.",
		RunE:  analyzeCLIHandler,
	}

	// Define flags (CLI-specific)
	cmd.Flags().StringP("text", "t", "", "Text data to analyze (required)")
	cmd.Flags().String("type", "sentiment", "Type of analysis to perform (sentiment, keywords, summary) (default: sentiment)")
	cmd.MarkFlagRequired("text")

	rootCmd.AddCommand(cmd)
}

// analyzeCLIHandler adapts CLI input to our domain function
func analyzeCLIHandler(cmd *cobra.Command, args []string) error {
	// Parse flags
	text, _ := cmd.Flags().GetString("text")
	analysisType, _ := cmd.Flags().GetString("type")

	// Build domain input
	input := AnalyzeInput{
		Data: text,
		Type: analysisType,
	}

	// Call domain logic - no business logic here
	output, err := Analyze(cmd.Context(), input)
	if err != nil {
		return err
	}

	// Format and print output (CLI-specific)
	return formatter.PrintOutput(cmd, output)
}
