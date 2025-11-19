package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"mcp-server-template/internal/config"
)

// RegisterMCP registers all tools with the MCP server
func RegisterMCP(server *mcp.Server, cfg *config.Config) {
	// Always register core tools
	if cfg.Tools.SearchEnabled {
		registerSearchTool(server)
	}
	if cfg.Tools.AnalyzeEnabled {
		registerAnalyzeTool(server)
	}
	if cfg.Tools.CalculateEnabled {
		registerCalculateTool(server)
	}
}
