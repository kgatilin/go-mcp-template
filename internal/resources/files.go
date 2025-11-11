package resources

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerFileResources registers file system resources with the server
func registerFileResources(server *mcp.Server) {
	// Register template for file system access
	server.AddResourceTemplate(
		&mcp.ResourceTemplate{
			URITemplate: "file:///{path}",
			Name:        "File System",
			Description: "Access local files (example - customize with proper security)",
		},
		fileResourceHandler,
	)
}

// fileResourceHandler handles file resource requests
func fileResourceHandler(ctx context.Context, req *mcp.ReadResourceRequest) (
	*mcp.ReadResourceResult, error,
) {
	uri := req.Params.URI

	// Validate URI format
	if !strings.HasPrefix(uri, "file:///") {
		return nil, fmt.Errorf("invalid file URI: %s", uri)
	}

	// Extract path from URI
	path := uri[7:] // strip "file://"

	// SECURITY: Sanitize and validate file path
	cleanPath := filepath.Clean(path)

	// SECURITY: Implement path restrictions for production
	// Example: Only allow access to specific directories
	// allowedBasePath := "/path/to/allowed/directory"
	// if !strings.HasPrefix(cleanPath, allowedBasePath) {
	//     return nil, fmt.Errorf("access denied: path outside allowed directory")
	// }

	// Check context cancellation
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Check if file exists
	info, err := os.Stat(cleanPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, mcp.ResourceNotFoundError(uri)
		}
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	// Don't allow directory access
	if info.IsDir() {
		return nil, fmt.Errorf("cannot read directory as resource: %s", uri)
	}

	// Read file content
	content, err := os.ReadFile(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{{
			URI:      uri,
			Text:     string(content),
			MIMEType: detectMIMEType(cleanPath),
		}},
	}, nil
}

// detectMIMEType detects MIME type based on file extension
func detectMIMEType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))

	mimeTypes := map[string]string{
		".json": "application/json",
		".xml":  "application/xml",
		".html": "text/html",
		".htm":  "text/html",
		".css":  "text/css",
		".js":   "application/javascript",
		".yaml": "application/yaml",
		".yml":  "application/yaml",
		".md":   "text/markdown",
		".txt":  "text/plain",
		".csv":  "text/csv",
		".go":   "text/plain",
		".py":   "text/plain",
		".java": "text/plain",
		".c":    "text/plain",
		".cpp":  "text/plain",
		".h":    "text/plain",
	}

	if mimeType, ok := mimeTypes[ext]; ok {
		return mimeType
	}

	return "text/plain"
}
