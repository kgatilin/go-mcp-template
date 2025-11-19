// tests/cli/cli_test.go
package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	binaryPath string
	workspaceDir string
)

// TestMain builds the CLI binary once before running all tests
func TestMain(m *testing.M) {
	// Build the binary
	binaryPath = filepath.Join(os.TempDir(), "myserver-test")

	buildCmd := exec.Command("go", "build", "-o", binaryPath, "../../cmd/server")
	if err := buildCmd.Run(); err != nil {
		os.Exit(1)
	}

	// Get workspace directory for setting working directory in tests
	workspaceDir, _ = filepath.Abs("../..")

	// Run tests
	exitCode := m.Run()

	// Cleanup
	os.Remove(binaryPath)

	os.Exit(exitCode)
}

// Helper to create command with correct working directory
func newCommand(args ...string) *exec.Cmd {
	cmd := exec.Command(binaryPath, args...)
	cmd.Dir = workspaceDir
	return cmd
}

func TestSearchCommand(t *testing.T) {
	cmd := newCommand("search", "--query", "golang", "--limit", "5")
	output, err := cmd.CombinedOutput()

	require.NoError(t, err)
	assert.Contains(t, string(output), "golang")
}

func TestSearchCommand_JSON(t *testing.T) {
	cmd := newCommand("search", "--query", "golang", "--output", "json")
	output, err := cmd.CombinedOutput()

	require.NoError(t, err)
	assert.Contains(t, string(output), `"results"`)
	assert.Contains(t, string(output), `"count"`)
}

func TestCalculateCommand(t *testing.T) {
	cmd := newCommand("calculate",
		"--operation", "add",
		"--a", "10",
		"--b", "20")
	output, err := cmd.CombinedOutput()

	require.NoError(t, err)
	assert.Contains(t, string(output), "30")
}

func TestAnalyzeCommand(t *testing.T) {
	cmd := newCommand("analyze",
		"--text", "This is a great product! I love it.",
		"--type", "sentiment")
	output, err := cmd.CombinedOutput()

	require.NoError(t, err)
	// The output should contain sentiment analysis result
	assert.NotEmpty(t, string(output))
}

func TestCommand_InvalidFlag(t *testing.T) {
	cmd := newCommand("search", "--invalid-flag")
	output, err := cmd.CombinedOutput()

	// Should fail with non-zero exit code
	require.Error(t, err)
	assert.Contains(t, string(output), "unknown flag")
}

func TestCommand_MissingRequired(t *testing.T) {
	cmd := newCommand("search") // Missing required --query
	output, err := cmd.CombinedOutput()

	require.Error(t, err)
	assert.Contains(t, string(output), "required flag")
}
