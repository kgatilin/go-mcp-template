package tools

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculateHandler(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		input   CalculateInput
		want    float64
		wantErr bool
		errMsg  string
	}{
		{
			name:    "add positive numbers",
			input:   CalculateInput{Operation: "add", A: 5, B: 3},
			want:    8,
			wantErr: false,
		},
		{
			name:    "add negative numbers",
			input:   CalculateInput{Operation: "add", A: -5, B: -3},
			want:    -8,
			wantErr: false,
		},
		{
			name:    "subtract numbers",
			input:   CalculateInput{Operation: "subtract", A: 10, B: 3},
			want:    7,
			wantErr: false,
		},
		{
			name:    "multiply numbers",
			input:   CalculateInput{Operation: "multiply", A: 4, B: 5},
			want:    20,
			wantErr: false,
		},
		{
			name:    "divide numbers",
			input:   CalculateInput{Operation: "divide", A: 10, B: 2},
			want:    5,
			wantErr: false,
		},
		{
			name:    "divide by zero",
			input:   CalculateInput{Operation: "divide", A: 5, B: 0},
			want:    0,
			wantErr: true,
			errMsg:  "division by zero",
		},
		{
			name:    "invalid operation",
			input:   CalculateInput{Operation: "modulo", A: 5, B: 3},
			want:    0,
			wantErr: true,
			errMsg:  "invalid operation",
		},
		{
			name:    "empty operation",
			input:   CalculateInput{Operation: "", A: 5, B: 3},
			want:    0,
			wantErr: true,
			errMsg:  "invalid operation",
		},
		{
			name:    "floating point division",
			input:   CalculateInput{Operation: "divide", A: 7, B: 2},
			want:    3.5,
			wantErr: false,
		},
		{
			name:    "multiply by zero",
			input:   CalculateInput{Operation: "multiply", A: 5, B: 0},
			want:    0,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, output, err := calculateHandler(ctx, nil, tt.input)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, output.Result)
			assert.Nil(t, result) // Result is nil when using structured output
		})
	}
}

func TestCalculateHandlerContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	input := CalculateInput{Operation: "add", A: 5, B: 3}
	_, _, err := calculateHandler(ctx, nil, input)

	require.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}
