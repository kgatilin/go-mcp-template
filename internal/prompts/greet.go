package prompts

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerGreetPrompt registers the greet prompt with the server
func registerGreetPrompt(server *mcp.Server) {
	server.AddPrompt(
		&mcp.Prompt{
			Name:        "greet",
			Description: "Generate a personalized greeting with different styles",
			Arguments: []*mcp.PromptArgument{
				{
					Name:        "name",
					Description: "Person's name to greet",
					Required:    true,
				},
				{
					Name:        "style",
					Description: "Greeting style: formal, casual, or friendly (default: friendly)",
					Required:    false,
				},
			},
		},
		greetPromptHandler,
	)
}

// greetPromptHandler handles the greet prompt
func greetPromptHandler(ctx context.Context, req *mcp.GetPromptRequest) (
	*mcp.GetPromptResult, error,
) {
	// Get arguments
	name, ok := req.Params.Arguments["name"]
	if !ok || name == "" {
		return nil, fmt.Errorf("name argument is required")
	}

	style, ok := req.Params.Arguments["style"]
	if !ok || style == "" {
		style = "friendly"
	}

	// Check context cancellation
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Generate greeting based on style
	var greeting string
	switch style {
	case "formal":
		greeting = fmt.Sprintf("Good day, %s. How may I assist you today?", name)
	case "casual":
		greeting = fmt.Sprintf("Hey %s! What's up?", name)
	case "friendly":
		greeting = fmt.Sprintf("Hello %s! Nice to see you. How can I help?", name)
	default:
		return nil, fmt.Errorf("invalid style: %s (must be one of: formal, casual, friendly)", style)
	}

	return &mcp.GetPromptResult{
		Description: fmt.Sprintf("Personalized %s greeting for %s", style, name),
		Messages: []*mcp.PromptMessage{
			{
				Role:    "user",
				Content: &mcp.TextContent{Text: greeting},
			},
		},
	}, nil
}
