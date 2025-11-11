package tools

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnalyzeHandler(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		input   AnalyzeInput
		wantErr bool
		errMsg  string
	}{
		{
			name:    "sentiment analysis",
			input:   AnalyzeInput{Data: "This is great and happy", Type: "sentiment"},
			wantErr: false,
		},
		{
			name:    "keyword extraction",
			input:   AnalyzeInput{Data: "This is a test with several keywords", Type: "keywords"},
			wantErr: false,
		},
		{
			name:    "text summary",
			input:   AnalyzeInput{Data: "This is the first sentence. This is the second.", Type: "summary"},
			wantErr: false,
		},
		{
			name:    "empty data",
			input:   AnalyzeInput{Data: "", Type: "sentiment"},
			wantErr: true,
			errMsg:  "data is required",
		},
		{
			name:    "invalid type",
			input:   AnalyzeInput{Data: "test", Type: "invalid"},
			wantErr: true,
			errMsg:  "invalid analysis type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, output, err := analyzeHandler(ctx, nil, tt.input)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, output.Analysis)
			assert.NotNil(t, output.Metadata)
			assert.Nil(t, result)
		})
	}
}

func TestAnalyzeSentiment(t *testing.T) {
	tests := []struct {
		name           string
		data           string
		wantSentiment  string
		wantConfidence float64
	}{
		{
			name:           "positive sentiment",
			data:           "This is great and excellent",
			wantSentiment:  "positive",
			wantConfidence: 0.75,
		},
		{
			name:           "negative sentiment",
			data:           "This is bad and terrible",
			wantSentiment:  "negative",
			wantConfidence: 0.75,
		},
		{
			name:           "neutral sentiment",
			data:           "This is a regular sentence",
			wantSentiment:  "neutral",
			wantConfidence: 0.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sentiment, metadata := analyzeSentiment(tt.data)

			assert.Equal(t, tt.wantSentiment, sentiment)
			assert.Equal(t, tt.wantConfidence, metadata["confidence"])
			assert.NotNil(t, metadata["positive_count"])
			assert.NotNil(t, metadata["negative_count"])
		})
	}
}

func TestExtractKeywords(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		wantMin  int // minimum keywords expected
		wantMax  int // maximum keywords expected
	}{
		{
			name:    "multiple keywords",
			data:    "analysis testing keywords extraction implementation",
			wantMin: 4,
			wantMax: 5,
		},
		{
			name:    "short words filtered",
			data:    "the cat sat on mat", // all words <= 4 chars
			wantMin: 0,
			wantMax: 0,
		},
		{
			name:    "mixed length words",
			data:    "short implementation test data analysis",
			wantMin: 2,
			wantMax: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keywords, metadata := extractKeywords(tt.data)

			count := metadata["count"].(int)
			assert.GreaterOrEqual(t, count, tt.wantMin)
			assert.LessOrEqual(t, count, tt.wantMax)

			if count > 0 {
				assert.NotEmpty(t, keywords)
			}
		})
	}
}

func TestSummarizeText(t *testing.T) {
	tests := []struct {
		name        string
		data        string
		wantContain string
	}{
		{
			name:        "single sentence",
			data:        "This is a test sentence.",
			wantContain: "This is a test sentence",
		},
		{
			name:        "multiple sentences",
			data:        "First sentence. Second sentence. Third sentence.",
			wantContain: "First sentence",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			summary, metadata := summarizeText(tt.data)

			assert.Contains(t, summary, tt.wantContain)
			assert.NotNil(t, metadata["original_length"])
			assert.NotNil(t, metadata["summary_length"])
			assert.NotNil(t, metadata["sentence_count"])
		})
	}
}
