package resources

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"mcp-server-template/internal/config"
)

// Register all resources with the server
func Register(server *mcp.Server, cfg *config.Config) {
	// Register file resources
	registerFileResources(server)
}
