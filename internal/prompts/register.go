package prompts

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"mcp-server-template/internal/config"
)

// Register all prompts with the server
func Register(server *mcp.Server, cfg *config.Config) {
	// Register greeting prompt
	registerGreetPrompt(server)
}
