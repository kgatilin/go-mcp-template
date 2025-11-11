package prompts

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGreetPromptHandler(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name        string
		args        map[string]string
		wantErr     bool
		errContains string
		wantContain string
	}{
		{
			name: "formal greeting",
			args: map[string]string{
				"name":  "Alice",
				"style": "formal",
			},
			wantErr:     false,
			wantContain: "Good day, Alice",
		},
		{
			name: "casual greeting",
			args: map[string]string{
				"name":  "Bob",
				"style": "casual",
			},
			wantErr:     false,
			wantContain: "Hey Bob",
		},
		{
			name: "friendly greeting",
			args: map[string]string{
				"name":  "Charlie",
				"style": "friendly",
			},
			wantErr:     false,
			wantContain: "Hello Charlie",
		},
		{
			name: "default style",
			args: map[string]string{
				"name": "David",
			},
			wantErr:     false,
			wantContain: "Hello David",
		},
		{
			name:        "missing name",
			args:        map[string]string{},
			wantErr:     true,
			errContains: "name argument is required",
		},
		{
			name: "empty name",
			args: map[string]string{
				"name": "",
			},
			wantErr:     true,
			errContains: "name argument is required",
		},
		{
			name: "invalid style",
			args: map[string]string{
				"name":  "Eve",
				"style": "invalid",
			},
			wantErr:     true,
			errContains: "invalid style",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &mcp.GetPromptRequest{
				Params: &mcp.GetPromptParams{
					Arguments: tt.args,
				},
			}

			result, err := greetPromptHandler(ctx, req)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, result)
			assert.Len(t, result.Messages, 1)
			assert.Equal(t, mcp.Role("user"), result.Messages[0].Role)

			textContent, ok := result.Messages[0].Content.(*mcp.TextContent)
			require.True(t, ok)
			assert.Contains(t, textContent.Text, tt.wantContain)
		})
	}
}

func TestGreetPromptHandlerContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	req := &mcp.GetPromptRequest{
		Params: &mcp.GetPromptParams{
			Arguments: map[string]string{
				"name": "Test",
			},
		},
	}

	_, err := greetPromptHandler(ctx, req)
	require.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}
