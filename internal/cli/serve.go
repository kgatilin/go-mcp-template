// internal/cli/serve.go
package cli

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"mcp-server-template/internal/prompts"
	"mcp-server-template/internal/resources"
	"mcp-server-template/internal/tools"
)

func newServeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start MCP server (stdio transport)",
		Long:  "Start the MCP server using stdio transport for integration with MCP clients",
		RunE:  runServe,
	}
}

func runServe(cmd *cobra.Command, args []string) error {
	// Create cancellable context for graceful shutdown
	ctx, cancel := context.WithCancel(cmd.Context())
	defer cancel()

	// Handle SIGINT and SIGTERM for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Create MCP server
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    cfg.Server.Name,
			Version: cfg.Server.Version,
		},
		&mcp.ServerOptions{
			InitializedHandler: func(ctx context.Context, req *mcp.InitializedRequest) {
				log.Printf("Server initialized: %s v%s", cfg.Server.Name, cfg.Server.Version)
			},
		},
	)

	// Register features
	if cfg.Features.EnableTools {
		tools.RegisterMCP(server, cfg)
	}
	if cfg.Features.EnableResources {
		resources.Register(server, cfg)
	}
	if cfg.Features.EnablePrompts {
		prompts.Register(server, cfg)
	}

	// Run server in goroutine
	errChan := make(chan error, 1)
	go func() {
		log.Printf("Starting MCP server: %s v%s", cfg.Server.Name, cfg.Server.Version)
		errChan <- server.Run(ctx, &mcp.StdioTransport{})
	}()

	// Wait for signal or error
	select {
	case sig := <-sigChan:
		log.Printf("Received signal %v, shutting down gracefully...", sig)
		cancel()

		select {
		case <-errChan:
			log.Println("Server shut down successfully")
		case <-time.After(30 * time.Second):
			log.Println("Shutdown timeout exceeded, forcing exit")
		}

	case err := <-errChan:
		if err != nil {
			return err
		}
	}

	return nil
}
