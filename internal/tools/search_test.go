package tools

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchHandler(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		input   SearchInput
		want    int // number of results
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid search with default limit",
			input:   SearchInput{Query: "test"},
			want:    5, // performSearch returns 5 results by default
			wantErr: false,
		},
		{
			name:    "valid search with custom limit",
			input:   SearchInput{Query: "test", Limit: 3},
			want:    3,
			wantErr: false,
		},
		{
			name:    "empty query",
			input:   SearchInput{Query: ""},
			want:    0,
			wantErr: true,
			errMsg:  "query is required",
		},
		{
			name:    "limit too low",
			input:   SearchInput{Query: "test", Limit: 0},
			want:    5,
			wantErr: false, // 0 is treated as default
		},
		{
			name:    "limit too high",
			input:   SearchInput{Query: "test", Limit: 101},
			want:    0,
			wantErr: true,
			errMsg:  "limit must be between 1 and 100",
		},
		{
			name:    "limit negative",
			input:   SearchInput{Query: "test", Limit: -1},
			want:    0,
			wantErr: true,
			errMsg:  "limit must be between 1 and 100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, output, err := searchHandler(ctx, nil, tt.input)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				return
			}

			require.NoError(t, err)
			assert.Len(t, output.Results, tt.want)
			assert.Equal(t, tt.want, output.Count)
			assert.Nil(t, result) // Result is nil when using structured output
		})
	}
}

func TestPerformSearch(t *testing.T) {
	tests := []struct {
		name  string
		query string
		limit int
		want  int
	}{
		{
			name:  "normal search",
			query: "test",
			limit: 3,
			want:  3,
		},
		{
			name:  "limit exceeds results",
			query: "test",
			limit: 100,
			want:  5, // performSearch returns 5 results max in example
		},
		{
			name:  "single result",
			query: "test",
			limit: 1,
			want:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := performSearch(tt.query, tt.limit)
			assert.Len(t, results, tt.want)
			assert.NotEmpty(t, results)

			// Verify all results contain the query
			for _, result := range results {
				assert.Contains(t, result, tt.query)
			}
		})
	}
}
