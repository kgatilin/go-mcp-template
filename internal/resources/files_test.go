package resources

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileResourceHandler(t *testing.T) {
	ctx := context.Background()

	// Create temporary directory and file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	testContent := "Hello, World!"
	err := os.WriteFile(testFile, []byte(testContent), 0644)
	require.NoError(t, err)

	tests := []struct {
		name        string
		uri         string
		setupFile   func() string
		wantErr     bool
		errContains string
		wantContent string
	}{
		{
			name: "valid file",
			uri:  "file://" + testFile,
			setupFile: func() string {
				return testFile
			},
			wantErr:     false,
			wantContent: testContent,
		},
		{
			name:        "invalid URI format",
			uri:         "invalid://path",
			wantErr:     true,
			errContains: "invalid file URI",
		},
		{
			name:        "file not found",
			uri:         "file:///nonexistent/file.txt",
			wantErr:     true,
			errContains: "not found",
		},
		{
			name: "directory access",
			uri:  "file://" + tmpDir,
			setupFile: func() string {
				return tmpDir
			},
			wantErr:     true,
			errContains: "cannot read directory",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &mcp.ReadResourceRequest{
				Params: &mcp.ReadResourceParams{
					URI: tt.uri,
				},
			}

			result, err := fileResourceHandler(ctx, req)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, result)
			assert.Len(t, result.Contents, 1)
			assert.Equal(t, tt.wantContent, result.Contents[0].Text)
			assert.Equal(t, tt.uri, result.Contents[0].URI)
		})
	}
}

func TestDetectMIMEType(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		wantMIME string
	}{
		{
			name:     "json file",
			path:     "/path/to/file.json",
			wantMIME: "application/json",
		},
		{
			name:     "xml file",
			path:     "/path/to/file.xml",
			wantMIME: "application/xml",
		},
		{
			name:     "html file",
			path:     "/path/to/file.html",
			wantMIME: "text/html",
		},
		{
			name:     "yaml file",
			path:     "/path/to/file.yaml",
			wantMIME: "application/yaml",
		},
		{
			name:     "yml file",
			path:     "/path/to/file.yml",
			wantMIME: "application/yaml",
		},
		{
			name:     "markdown file",
			path:     "/path/to/file.md",
			wantMIME: "text/markdown",
		},
		{
			name:     "text file",
			path:     "/path/to/file.txt",
			wantMIME: "text/plain",
		},
		{
			name:     "go file",
			path:     "/path/to/file.go",
			wantMIME: "text/plain",
		},
		{
			name:     "unknown extension",
			path:     "/path/to/file.unknown",
			wantMIME: "text/plain",
		},
		{
			name:     "no extension",
			path:     "/path/to/file",
			wantMIME: "text/plain",
		},
		{
			name:     "uppercase extension",
			path:     "/path/to/file.JSON",
			wantMIME: "application/json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mimeType := detectMIMEType(tt.path)
			assert.Equal(t, tt.wantMIME, mimeType)
		})
	}
}

func TestFileResourceHandlerContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	req := &mcp.ReadResourceRequest{
		Params: &mcp.ReadResourceParams{
			URI: "file:///test.txt",
		},
	}

	_, err := fileResourceHandler(ctx, req)
	require.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}
