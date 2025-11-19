package integration_test

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mcp-server-template/internal/config"
	"mcp-server-template/internal/prompts"
	"mcp-server-template/internal/resources"
	"mcp-server-template/internal/tools"
)

// TestServerIntegration tests the full server setup with all features
func TestServerIntegration(t *testing.T) {
	ctx := context.Background()

	// Create test configuration
	cfg := &config.Config{
		Environment: "dev",
	}
	cfg.Server.Name = "test-server"
	cfg.Server.Version = "1.0.0"
	cfg.Server.Port = 8080
	cfg.Features.EnableTools = true
	cfg.Features.EnableResources = true
	cfg.Features.EnablePrompts = true
	cfg.Tools.SearchEnabled = true
	cfg.Tools.AnalyzeEnabled = true
	cfg.Tools.CalculateEnabled = true

	// Create server
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    cfg.Server.Name,
			Version: cfg.Server.Version,
		},
		nil,
	)

	// Register features
	tools.RegisterMCP(server, cfg)
	resources.Register(server, cfg)
	prompts.Register(server, cfg)

	// Create client
	client := mcp.NewClient(
		&mcp.Implementation{
			Name: "test-client",
		},
		nil,
	)

	// Connect using in-memory transports
	t1, t2 := mcp.NewInMemoryTransports()

	_, err := server.Connect(ctx, t1, nil)
	require.NoError(t, err)

	session, err := client.Connect(ctx, t2, nil)
	require.NoError(t, err)
	defer session.Close()

	t.Run("list tools", func(t *testing.T) {
		result, err := session.ListTools(ctx, nil)
		require.NoError(t, err)
		assert.NotEmpty(t, result.Tools)

		// Verify expected tools are present
		toolNames := make(map[string]bool)
		for _, tool := range result.Tools {
			toolNames[tool.Name] = true
		}

		assert.True(t, toolNames["search"])
		assert.True(t, toolNames["analyze"])
		assert.True(t, toolNames["calculate"])
	})

	t.Run("call calculate tool", func(t *testing.T) {
		result, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name: "calculate",
			Arguments: map[string]any{
				"operation": "add",
				"a":         float64(5),
				"b":         float64(3),
			},
		})
		require.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("call search tool", func(t *testing.T) {
		result, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name: "search",
			Arguments: map[string]any{
				"query": "test",
				"limit": float64(5),
			},
		})
		require.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("call analyze tool", func(t *testing.T) {
		result, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name: "analyze",
			Arguments: map[string]any{
				"data": "This is great and excellent",
				"type": "sentiment",
			},
		})
		require.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("list prompts", func(t *testing.T) {
		result, err := session.ListPrompts(ctx, nil)
		require.NoError(t, err)
		assert.NotEmpty(t, result.Prompts)

		// Verify expected prompts are present
		promptNames := make(map[string]bool)
		for _, prompt := range result.Prompts {
			promptNames[prompt.Name] = true
		}

		assert.True(t, promptNames["greet"])
	})

	t.Run("get prompt", func(t *testing.T) {
		result, err := session.GetPrompt(ctx, &mcp.GetPromptParams{
			Name: "greet",
			Arguments: map[string]string{
				"name":  "Alice",
				"style": "friendly",
			},
		})
		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.NotEmpty(t, result.Messages)
	})

	t.Run("list resources", func(t *testing.T) {
		result, err := session.ListResources(ctx, nil)
		require.NoError(t, err)
		// Resources might be empty for templates only
		assert.NotNil(t, result)
	})

	t.Run("list resource templates", func(t *testing.T) {
		result, err := session.ListResourceTemplates(ctx, nil)
		require.NoError(t, err)
		assert.NotEmpty(t, result.ResourceTemplates)

		// Verify file resource template exists
		found := false
		for _, template := range result.ResourceTemplates {
			if template.Name == "File System" {
				found = true
				break
			}
		}
		assert.True(t, found, "File System resource template should be present")
	})
}

// TestServerWithDisabledFeatures tests server with some features disabled
func TestServerWithDisabledFeatures(t *testing.T) {
	ctx := context.Background()

	// Create configuration with some features disabled
	cfg := &config.Config{
		Environment: "dev",
	}
	cfg.Server.Name = "test-server"
	cfg.Server.Version = "1.0.0"
	cfg.Server.Port = 8080
	cfg.Features.EnableTools = true
	cfg.Features.EnableResources = false
	cfg.Features.EnablePrompts = false
	cfg.Tools.SearchEnabled = true
	cfg.Tools.AnalyzeEnabled = false
	cfg.Tools.CalculateEnabled = false

	// Create server
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    cfg.Server.Name,
			Version: cfg.Server.Version,
		},
		nil,
	)

	// Register only enabled features
	if cfg.Features.EnableTools {
		tools.RegisterMCP(server, cfg)
	}

	// Create client
	client := mcp.NewClient(
		&mcp.Implementation{
			Name: "test-client",
		},
		nil,
	)

	// Connect
	t1, t2 := mcp.NewInMemoryTransports()

	_, err := server.Connect(ctx, t1, nil)
	require.NoError(t, err)

	session, err := client.Connect(ctx, t2, nil)
	require.NoError(t, err)
	defer session.Close()

	t.Run("only search tool available", func(t *testing.T) {
		result, err := session.ListTools(ctx, nil)
		require.NoError(t, err)

		// Only search should be available
		assert.Len(t, result.Tools, 1)
		assert.Equal(t, "search", result.Tools[0].Name)
	})

	t.Run("no prompts available", func(t *testing.T) {
		result, err := session.ListPrompts(ctx, nil)
		require.NoError(t, err)
		assert.Empty(t, result.Prompts)
	})
}
