# CLI Specification for MCP Server Template

## Overview

This specification defines how to add CLI (Command-Line Interface) functionality to the MCP server template, enabling all MCP tools to be executed directly from the command line in addition to via the MCP protocol.

## Goals

1. **Dual Interface**: Every MCP tool should be accessible both via MCP protocol and CLI
2. **DRY Principle**: Share validation, business logic, and error handling between MCP and CLI
3. **Standard UX**: Follow Go CLI best practices (cobra/pflag style)
4. **Clean Architecture**: Separate domain logic from interface adapters
5. **Type Safety**: Maintain strong typing and compile-time safety
6. **Testing**: Domain logic should be testable without framework dependencies
7. **Simplicity**: No code generation or complex reflection - explicit adapters only

## CLI Interface Design

### Command Structure

```bash
# Single binary with multiple commands

# Start MCP server (stdio transport)
myserver serve

# Execute tools via CLI
myserver <tool-name> [flags]

# Global flags
myserver --help
myserver --version
myserver --config /path/to/config.yaml

# Tool execution examples
myserver search --query "golang testing" --limit 5
myserver calculate --operation add --a 10 --b 20
myserver analyze --text "sample text" --depth 2

# Resource access examples
myserver read-file /path/to/config.json

# Prompt examples
myserver greet --name "Alice"
```

### Help System

```bash
# Global help
$ myserver --help
MyServer - MCP server with CLI interface

Usage:
  myserver [command]

Available Commands:
  serve         Start MCP server (stdio transport)

  Tools:
    search      Search for information using a query string
    calculate   Perform basic arithmetic operations
    analyze     Analyze text and extract insights

  Resources:
    read-file   Read a local file

  Prompts:
    greet       Generate a greeting message

  Other:
    help        Help about any command
    completion  Generate shell completion scripts

Flags:
  -h, --help             help for myserver
  -v, --version          version for myserver
  -c, --config string    config file (default "configs/config.yaml")

Use "myserver [command] --help" for more information about a command.

# Tool-specific help
$ myserver search --help
Search for information using a query string

Usage:
  myserver search [flags]

Flags:
  -q, --query string    Search query to execute (required)
  -l, --limit int       Maximum number of results to return (default: 10)
  -o, --output string   Output format (text|json|yaml) (default "text")
      --quiet           Quiet mode (exit code only)
  -h, --help            help for search

Global Flags:
  -c, --config string   config file (default "configs/config.yaml")
```

### Output Formats

All commands support consistent output formatting through **shared formatters**:

- **Text** (default): Human-readable, custom per command
- **JSON**: Automatic structured output
- **YAML**: Automatic structured output
- **Quiet**: No output, exit code only

```bash
# Default: Human-readable output (custom formatted)
$ myserver search --query "golang"
Found 5 results:

  1. Result 1 matching golang
  2. Result 2 matching golang
  3. Result 3 matching golang
  4. Result 4 matching golang
  5. Result 5 matching golang

# JSON output (automatic from struct)
$ myserver search --query "golang" --output json
{
  "results": [
    "Result 1 matching golang",
    "Result 2 matching golang",
    "Result 3 matching golang"
  ],
  "count": 5
}

# YAML output (automatic from struct)
$ myserver search --query "golang" --output yaml
results:
  - Result 1 matching golang
  - Result 2 matching golang
  - Result 3 matching golang
count: 5

# Quiet mode (exit code only)
$ myserver search --query "golang" --quiet
$ echo $?
0
```

**How It Works:**
- **JSON/YAML**: Shared formatters automatically serialize any output struct
- **Text**: Each output type implements `FormatText()` method for custom display
- **Consistent**: All commands use the same `cli.PrintOutput()` function

## Architecture

### Core Principles

This design follows **Clean Architecture** and **Adapter Pattern**:

1. **Domain Logic (Core)**: Pure business logic with no framework dependencies
2. **Adapters (Presentation)**: Thin wrappers that adapt domain logic to specific interfaces (MCP, CLI)
3. **Single Binary**: One executable with multiple commands (`serve` for MCP, tool commands for CLI)
4. **Testability**: Domain logic is testable without any MCP or CLI dependencies

### Directory Structure

```
mcp-server-template/
├── cmd/
│   └── server/
│       └── main.go              # Single entrypoint (MCP serve + CLI commands)
├── internal/
│   ├── tools/
│   │   ├── search.go            # Domain logic + MCP/CLI adapters
│   │   ├── search_test.go       # Domain logic tests
│   │   ├── calculate.go         # Domain logic + MCP/CLI adapters
│   │   ├── calculate_test.go
│   │   ├── register_mcp.go      # MCP tool registration
│   │   └── register_cli.go      # NEW: CLI command registration
│   ├── cli/
│   │   ├── root.go              # NEW: Root cobra command
│   │   ├── serve.go             # NEW: Serve command (runs MCP server)
│   │   └── output.go            # NEW: Output formatting (json/yaml/text)
│   ├── resources/
│   │   └── ...                  # Unchanged
│   └── prompts/
│       └── ...                  # Unchanged
└── go.mod
```

### Component Responsibilities

#### 1. Domain Types (Pure)

```go
// internal/tools/search.go
package tools

// SearchInput defines the input schema (pure data structure)
type SearchInput struct {
    Query string `json:"query" jsonschema:"Search query to execute"`
    Limit int    `json:"limit,omitempty" jsonschema:"Maximum number of results to return (default: 10)"`
}

// SearchOutput defines the output schema (pure data structure)
type SearchOutput struct {
    Results []string `json:"results" jsonschema:"List of search results"`
    Count   int      `json:"count" jsonschema:"Number of results returned"`
}
```

#### 2. Domain Logic (Pure Business Logic)

```go
// internal/tools/search.go (continued)

import (
    "context"
    "fmt"
    "strings"
)

// Search implements the core business logic
// Pure function with no dependencies on MCP or CLI frameworks
func Search(ctx context.Context, input SearchInput) (SearchOutput, error) {
    // Validate inputs
    if input.Query == "" {
        return SearchOutput{}, fmt.Errorf("query is required")
    }

    // Set defaults
    if input.Limit == 0 {
        input.Limit = 10
    }

    // Validate constraints
    if input.Limit < 1 || input.Limit > 100 {
        return SearchOutput{}, fmt.Errorf("limit must be between 1 and 100: %d", input.Limit)
    }

    // Check context cancellation
    select {
    case <-ctx.Done():
        return SearchOutput{}, ctx.Err()
    default:
    }

    // Perform search (domain logic)
    results := performSearch(input.Query, input.Limit)

    return SearchOutput{
        Results: results,
        Count:   len(results),
    }, nil
}

// performSearch is a helper function (unexported domain logic)
func performSearch(query string, limit int) []string {
    // Example implementation - replace with actual search logic
    query = strings.ToLower(query)

    allResults := []string{
        "Result 1 matching " + query,
        "Result 2 matching " + query,
        "Result 3 matching " + query,
        "Result 4 matching " + query,
        "Result 5 matching " + query,
    }

    if limit > len(allResults) {
        limit = len(allResults)
    }

    return allResults[:limit]
}
```

#### 3. MCP Adapter (Thin Wrapper)

```go
// internal/tools/search.go (continued)

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterSearchMCP registers the search tool with MCP server
// This is a thin adapter that wraps the domain logic
func RegisterSearchMCP(server *mcp.Server) {
    mcp.AddTool(server, &mcp.Tool{
        Name:        "search",
        Description: "Search for information using a query string",
    }, searchMCPHandler)
}

// searchMCPHandler adapts the MCP protocol to our domain function
func searchMCPHandler(ctx context.Context, req *mcp.CallToolRequest, input SearchInput) (
    *mcp.CallToolResult, SearchOutput, error,
) {
    // Just call domain logic - no business logic here
    output, err := Search(ctx, input)
    return nil, output, err
}
```

#### 4. CLI Adapter (Thin Wrapper)

```go
// internal/tools/search.go (continued)

import (
    "github.com/spf13/cobra"
    "mcp-server-template/internal/cli"
)

// RegisterSearchCLI registers the search command with CLI
// This is a thin adapter that wraps the domain logic
func RegisterSearchCLI(rootCmd *cobra.Command) {
    cmd := &cobra.Command{
        Use:   "search",
        Short: "Search for information using a query string",
        Long:  "Search for information using a query string. Returns a list of matching results.",
        RunE:  searchCLIHandler,
    }

    // Define flags (CLI-specific)
    cmd.Flags().StringP("query", "q", "", "Search query to execute (required)")
    cmd.Flags().IntP("limit", "l", 10, "Maximum number of results to return (default: 10)")
    cmd.MarkFlagRequired("query")

    rootCmd.AddCommand(cmd)
}

// searchCLIHandler adapts CLI input to our domain function
func searchCLIHandler(cmd *cobra.Command, args []string) error {
    // Parse flags
    query, _ := cmd.Flags().GetString("query")
    limit, _ := cmd.Flags().GetInt("limit")

    // Build domain input
    input := SearchInput{
        Query: query,
        Limit: limit,
    }

    // Call domain logic - no business logic here
    output, err := Search(cmd.Context(), input)
    if err != nil {
        return err
    }

    // Format and print output (CLI-specific)
    return cli.PrintOutput(cmd, output)
}
```

#### 5. MCP Tool Registration

```go
// internal/tools/register_mcp.go
package tools

import (
    "github.com/modelcontextprotocol/go-sdk/mcp"
    "mcp-server-template/internal/config"
)

// RegisterMCP registers all tools with the MCP server
func RegisterMCP(server *mcp.Server, cfg *config.Config) {
    if cfg.Tools.SearchEnabled {
        RegisterSearchMCP(server)
    }
    if cfg.Tools.CalculateEnabled {
        RegisterCalculateMCP(server)
    }
    if cfg.Tools.AnalyzeEnabled {
        RegisterAnalyzeMCP(server)
    }
}
```

#### 6. CLI Command Registration

```go
// internal/tools/register_cli.go
package tools

import (
    "github.com/spf13/cobra"
    "mcp-server-template/internal/config"
)

// RegisterCLI registers all tool commands with the CLI
func RegisterCLI(rootCmd *cobra.Command, cfg *config.Config) {
    if cfg.Tools.SearchEnabled {
        RegisterSearchCLI(rootCmd)
    }
    if cfg.Tools.CalculateEnabled {
        RegisterCalculateCLI(rootCmd)
    }
    if cfg.Tools.AnalyzeEnabled {
        RegisterAnalyzeCLI(rootCmd)
    }
}
```

#### 7. CLI Output Formatters (Shared)

The CLI uses **shared formatters** for consistent output across all commands.

**Approach:**
- **JSON/YAML**: Automatic shared formatters (work for any struct)
- **Text**: Each output type implements custom human-readable formatting

```go
// internal/cli/output.go
package cli

import (
    "encoding/json"
    "fmt"
    "os"

    "github.com/spf13/cobra"
    "gopkg.in/yaml.v3"
)

// TextFormatter is an optional interface for custom text formatting
// Output types can implement this for human-readable output
type TextFormatter interface {
    FormatText() string
}

// PrintOutput formats and prints output based on --output flag
// This is a SHARED utility used by all CLI handlers
func PrintOutput(cmd *cobra.Command, data interface{}) error {
    format, _ := cmd.Flags().GetString("output")
    quiet, _ := cmd.Flags().GetBool("quiet")

    if quiet {
        return nil // Silent mode
    }

    switch format {
    case "json":
        return printJSON(data)
    case "yaml":
        return printYAML(data)
    case "text", "":
        return printText(data)
    default:
        return fmt.Errorf("unsupported output format: %s", format)
    }
}

// printJSON uses standard JSON encoder (works for any struct)
func printJSON(data interface{}) error {
    encoder := json.NewEncoder(os.Stdout)
    encoder.SetIndent("", "  ")
    return encoder.Encode(data)
}

// printYAML uses standard YAML encoder (works for any struct)
func printYAML(data interface{}) error {
    encoder := yaml.NewEncoder(os.Stdout)
    defer encoder.Close()
    return encoder.Encode(data)
}

// printText uses custom formatter if available, otherwise falls back to default
func printText(data interface{}) error {
    // Check if data implements TextFormatter interface
    if formatter, ok := data.(TextFormatter); ok {
        fmt.Println(formatter.FormatText())
        return nil
    }

    // Fall back to default formatting
    return printDefault(data)
}

// printDefault provides a reasonable default for types without custom formatting
func printDefault(data interface{}) error {
    fmt.Printf("%+v\n", data)
    return nil
}
```

#### Custom Text Formatting Per Output Type

Each output struct can optionally implement `FormatText()` for custom human-readable output:

```go
// internal/tools/search.go

// SearchOutput with custom text formatter
type SearchOutput struct {
    Results []string `json:"results" jsonschema:"List of search results"`
    Count   int      `json:"count" jsonschema:"Number of results returned"`
}

// FormatText implements cli.TextFormatter interface
func (o SearchOutput) FormatText() string {
    var sb strings.Builder

    sb.WriteString(fmt.Sprintf("Found %d results:\n\n", o.Count))

    for i, result := range o.Results {
        sb.WriteString(fmt.Sprintf("  %d. %s\n", i+1, result))
    }

    return sb.String()
}
```

```go
// internal/tools/calculate.go

// CalculateOutput with custom text formatter
type CalculateOutput struct {
    Result float64 `json:"result" jsonschema:"The calculation result"`
}

// FormatText implements cli.TextFormatter interface
func (o CalculateOutput) FormatText() string {
    return fmt.Sprintf("Result: %.2f", o.Result)
}
```

**Usage in CLI handlers:**

```go
func searchCLIHandler(cmd *cobra.Command, args []string) error {
    // ... parse inputs ...

    output, err := Search(cmd.Context(), input)
    if err != nil {
        return err
    }

    // Shared formatter handles JSON/YAML/Text automatically
    return cli.PrintOutput(cmd, output)
}
```

**Benefits:**
- **Shared logic**: JSON/YAML formatting is automatic and consistent
- **Custom when needed**: Text output can be customized per type
- **Optional**: If no `FormatText()`, falls back to default
- **DRY**: Formatting code is not duplicated across handlers
- **Extensible**: Easy to add new formats (e.g., CSV, table) in one place

#### 8. Main Entrypoint (Single Binary)

```go
// cmd/server/main.go
package main

import (
    "os"

    "mcp-server-template/internal/cli"
)

func main() {
    if err := cli.Execute(); err != nil {
        os.Exit(1)
    }
}
```

#### 9. CLI Root Command

```go
// internal/cli/root.go
package cli

import (
    "github.com/spf13/cobra"
    "mcp-server-template/internal/config"
    "mcp-server-template/internal/tools"
)

var (
    cfgFile string
    cfg     *config.Config
)

var rootCmd = &cobra.Command{
    Use:   "myserver",
    Short: "MCP server with CLI interface",
    Long:  "A Model Context Protocol server that can run as daemon (serve) or execute tools via CLI",
    PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
        // Load config for all commands
        var err error
        cfg, err = config.Load(cfgFile)
        return err
    },
}

func Execute() error {
    return rootCmd.Execute()
}

func init() {
    // Global flags
    rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "configs/config.yaml", "config file path")
    rootCmd.Version = "1.0.0" // From build info

    // Add serve command (MCP server mode)
    rootCmd.AddCommand(newServeCommand())

    // Add tool commands (CLI mode)
    // Note: RegisterCLI is called after config is loaded in PersistentPreRunE
    // So we do it manually here with a default config for help text
    tempCfg, _ := config.Load("configs/config.yaml")
    if tempCfg != nil {
        tools.RegisterCLI(rootCmd, tempCfg)
    }

    // Add common flags to all tool commands
    for _, cmd := range rootCmd.Commands() {
        if cmd.Name() != "serve" && cmd.Name() != "help" && cmd.Name() != "completion" {
            cmd.Flags().StringP("output", "o", "text", "Output format (text|json|yaml)")
            cmd.Flags().BoolP("quiet", "q", false, "Quiet mode (exit code only)")
        }
    }
}
```

#### 10. Serve Command (MCP Server Mode)

```go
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
```

## Tool Structure Summary

Each tool file (`internal/tools/search.go`) contains:

1. **Domain Types** - Pure data structures (Input/Output structs)
2. **Domain Logic** - Pure business logic function (e.g., `Search()`)
3. **MCP Adapter** - `RegisterSearchMCP()` and `searchMCPHandler()`
4. **CLI Adapter** - `RegisterSearchCLI()` and `searchCLIHandler()`

This keeps everything related to one tool in a single file, making it easy to maintain and understand.

## Output Formatting

### Text Format (Default)

Human-readable output:

```bash
$ myserver search --query "golang"
Search Results for "golang"

Results: 3
  1. Result 1 matching golang
  2. Result 2 matching golang
  3. Result 3 matching golang

Completed in 0.05s
```

### JSON Format

```bash
$ myserver search --query "golang" --output json
{
  "results": [
    "Result 1 matching golang",
    "Result 2 matching golang",
    "Result 3 matching golang"
  ],
  "count": 3
}
```

### YAML Format

```bash
$ myserver search --query "golang" --output yaml
results:
  - Result 1 matching golang
  - Result 2 matching golang
  - Result 3 matching golang
count: 3
```

## Error Handling

### Exit Codes

- `0`: Success
- `1`: General error
- `2`: Invalid input/validation error
- `3`: Tool execution error
- `4`: Configuration error

### Error Output

Errors go to stderr:

```bash
$ myserver search --limit 200
Error: limit must be between 1 and 100: 200
$ echo $?
2
```

## Configuration

CLI uses the same configuration as MCP server:

```yaml
# configs/config.yaml
server:
  name: myserver
  version: 1.0.0

features:
  enable_tools: true
  enable_resources: true
  enable_prompts: true

tools:
  search_enabled: true
  calculate_enabled: true
  analyze_enabled: false  # Disabled tool won't appear in CLI
```

## Testing Strategy

### Unit Tests

Test core tool logic independently:

```go
// internal/tools/search_test.go
func TestSearchTool(t *testing.T) {
    tests := []struct {
        name    string
        input   SearchInput
        want    SearchOutput
        wantErr bool
    }{
        {
            name: "valid search",
            input: SearchInput{Query: "golang", Limit: 5},
            want: SearchOutput{Count: 5},
            wantErr: false,
        },
        // More cases...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := SearchTool(context.Background(), tt.input)
            // Assertions...
        })
    }
}
```

### CLI Integration Tests

Test CLI command execution by building the binary once using `TestMain`:

```go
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

var binaryPath string

// TestMain builds the CLI binary once before running all tests
func TestMain(m *testing.M) {
    // Build the binary
    binaryPath = filepath.Join(os.TempDir(), "myserver-test")

    buildCmd := exec.Command("go", "build", "-o", binaryPath, "../../cmd/server")
    if err := buildCmd.Run(); err != nil {
        os.Exit(1)
    }

    // Run tests
    exitCode := m.Run()

    // Cleanup
    os.Remove(binaryPath)

    os.Exit(exitCode)
}

func TestSearchCommand(t *testing.T) {
    cmd := exec.Command(binaryPath, "search", "--query", "golang", "--limit", "5")
    output, err := cmd.CombinedOutput()

    require.NoError(t, err)
    assert.Contains(t, string(output), "golang")
}

func TestSearchCommand_JSON(t *testing.T) {
    cmd := exec.Command(binaryPath, "search", "--query", "golang", "--output", "json")
    output, err := cmd.CombinedOutput()

    require.NoError(t, err)
    assert.Contains(t, string(output), `"results"`)
    assert.Contains(t, string(output), `"count"`)
}

func TestCalculateCommand(t *testing.T) {
    cmd := exec.Command(binaryPath, "calculate",
        "--operation", "add",
        "--a", "10",
        "--b", "20")
    output, err := cmd.CombinedOutput()

    require.NoError(t, err)
    assert.Contains(t, string(output), "30")
}

func TestCommand_InvalidFlag(t *testing.T) {
    cmd := exec.Command(binaryPath, "search", "--invalid-flag")
    output, err := cmd.CombinedOutput()

    // Should fail with non-zero exit code
    require.Error(t, err)
    assert.Contains(t, string(output), "unknown flag")
}

func TestCommand_MissingRequired(t *testing.T) {
    cmd := exec.Command(binaryPath, "search") // Missing required --query
    output, err := cmd.CombinedOutput()

    require.Error(t, err)
    assert.Contains(t, string(output), "required flag")
}
```

**Benefits of TestMain approach:**
- ✅ **Build once** - Binary built once, not for every test
- ✅ **Fast** - Tests run quickly after initial build
- ✅ **Clean** - Automatic cleanup after tests
- ✅ **Isolated** - Tests use temp binary, don't affect system
- ✅ **CI-friendly** - Works in CI environments without pre-installed binary

### MCP Integration Tests

Test MCP protocol (existing tests remain):

```go
// tests/integration/server_test.go
// Existing MCP tests unchanged
```

## Migration Path

### Phase 1: Refactor Tools to Extract Domain Logic

For each existing tool:

1. **Extract domain logic** into pure function (e.g., `searchHandler()` → `Search()`)
2. **Update MCP handler** to call domain function (thin wrapper)
3. **Run tests** to ensure nothing broke

**Example:**
```diff
// Before
func searchHandler(ctx context.Context, req *mcp.CallToolRequest, input SearchInput) {
    // All logic here...
}

// After
func Search(ctx context.Context, input SearchInput) (SearchOutput, error) {
    // Pure domain logic (no MCP dependencies)
}

func searchHandler(ctx context.Context, req *mcp.CallToolRequest, input SearchInput) {
    output, err := Search(ctx, input)
    return nil, output, err
}
```

### Phase 2: Add CLI Framework

1. Add cobra dependency: `go get github.com/spf13/cobra`
2. Add yaml dependency: `go get gopkg.in/yaml.v3`
3. Create `internal/cli/` package
4. Create `internal/cli/root.go` (root command)
5. Create `internal/cli/serve.go` (serve command)
6. Create `internal/cli/output.go` (output formatters)

### Phase 3: Add CLI Adapters to Tools

For each tool, add CLI adapter:

1. **Create** `RegisterSearchCLI()` function
2. **Create** `searchCLIHandler()` function
3. **Add** to `internal/tools/register_cli.go`

### Phase 4: Update Main Entrypoint

1. Update `cmd/server/main.go` to call `cli.Execute()`
2. Update `internal/tools/register.go` → `register_mcp.go`
3. Create `internal/tools/register_cli.go`

### Phase 5: Update Build & Documentation

1. Update Makefile for single binary
2. Update README with CLI usage examples
3. Update CLAUDE.md with CLI adapter patterns
4. Add integration tests for CLI commands

## Alternative Approaches Considered

### Approach 1: Code Generation

Generate CLI code from tool definitions using `go generate`.

**Pros:**
- No reflection or complexity at runtime
- Type-safe at compile time
- Easier to debug generated code

**Cons:**
- Requires code generation step
- More files to maintain
- Generated code can be verbose
- Adds build complexity

### Approach 2: Separate Implementations

Maintain completely separate MCP and CLI implementations.

**Pros:**
- Simple, no shared abstractions
- Each interface can be optimized independently
- No framework coupling

**Cons:**
- Significant code duplication
- Validation/logic must be maintained in two places
- Easy to introduce bugs/inconsistencies
- More testing required

### Approach 3: Adapter Pattern with Shared Core (Chosen)

Share pure domain logic, write explicit adapters for MCP and CLI.

**Pros:**
- **DRY** - single source of truth for business logic
- **Testable** - domain logic has no framework dependencies
- **Simple** - no code generation or complex reflection
- **Clear** - explicit adapters are easy to understand
- **Flexible** - adapters can handle interface-specific needs
- **Maintainable** - all tool code in one file

**Cons:**
- Slight duplication in adapter registration code
- Each tool file is longer (has 4 sections instead of 2)
- Need to remember to implement both adapters

**Why This Approach:**
This follows Clean Architecture principles and the Adapter Pattern. The domain logic is pure and testable, while thin adapters handle interface-specific concerns (MCP protocol vs CLI flags). It's straightforward to understand and maintain, with no "magic" or code generation.

## Dependencies

New dependencies required:

```go
// go.mod additions
require (
    github.com/spf13/cobra v1.8.0
    github.com/spf13/pflag v1.0.5
    gopkg.in/yaml.v3 v3.0.1  // For YAML output
)
```

## Build Configuration

Update Makefile:

```makefile
# Build single binary with both MCP server and CLI
.PHONY: build
build:
	go build -o bin/myserver ./cmd/server

# Install to $GOPATH/bin
.PHONY: install
install:
	go install ./cmd/server

# Run as MCP server
.PHONY: serve
serve: build
	./bin/myserver serve

# Run all tests
.PHONY: test
test: test-unit test-integration test-cli

# Run unit tests (domain logic)
.PHONY: test-unit
test-unit:
	go test -v ./internal/...

# Run MCP integration tests
.PHONY: test-integration
test-integration:
	go test -v ./tests/integration/...

# Run CLI integration tests (builds binary via TestMain)
.PHONY: test-cli-integration
test-cli-integration:
	go test -v ./tests/cli/...

# Manual CLI smoke tests
.PHONY: test-cli-manual
test-cli-manual: build
	@echo "Testing search command..."
	./bin/myserver search --query "test" --limit 5
	@echo "\nTesting calculate command..."
	./bin/myserver calculate --operation add --a 10 --b 20
	@echo "\nTesting JSON output..."
	./bin/myserver search --query "test" --output json
```

## Documentation Requirements

### README Updates

Add section showing both usage modes:

```markdown
## Usage

### As MCP Server

Run as MCP server for integration with MCP clients:

\`\`\`bash
myserver serve
\`\`\`

### As CLI Tool

Execute tools directly from command line:

\`\`\`bash
# Search
myserver search --query "golang" --limit 10

# Calculate
myserver calculate --operation add --a 10 --b 20

# Get help
myserver --help
myserver search --help
\`\`\`
```

### CLAUDE.md Updates

Add CLI patterns section:

```markdown
## Adding Tools with Dual Interface (MCP + CLI)

Every tool must support both MCP protocol and CLI. Follow this structure:

### Tool File Structure

Each tool file (e.g., `internal/tools/mytool.go`) contains 4 sections:

**1. Domain Types (Pure Data Structures)**
\`\`\`go
type MyToolInput struct {
    Field string `json:"field" jsonschema:"Description of field"`
}

type MyToolOutput struct {
    Result string `json:"result" jsonschema:"Description of result"`
}
\`\`\`

**2. Domain Logic (Pure Business Logic)**
\`\`\`go
// MyTool implements the core business logic
// This function has NO dependencies on MCP or CLI frameworks
func MyTool(ctx context.Context, input MyToolInput) (MyToolOutput, error) {
    // Validation
    if input.Field == "" {
        return MyToolOutput{}, fmt.Errorf("field is required")
    }

    // Business logic
    result := processField(input.Field)

    return MyToolOutput{Result: result}, nil
}
\`\`\`

**3. MCP Adapter (Thin Wrapper)**
\`\`\`go
func RegisterMyToolMCP(server *mcp.Server) {
    mcp.AddTool(server, &mcp.Tool{
        Name:        "mytool",
        Description: "What this tool does",
    }, myToolMCPHandler)
}

func myToolMCPHandler(ctx context.Context, req *mcp.CallToolRequest, input MyToolInput) (
    *mcp.CallToolResult, MyToolOutput, error,
) {
    output, err := MyTool(ctx, input)
    return nil, output, err
}
\`\`\`

**4. CLI Adapter (Thin Wrapper)**
\`\`\`go
func RegisterMyToolCLI(rootCmd *cobra.Command) {
    cmd := &cobra.Command{
        Use:   "mytool",
        Short: "What this tool does",
        RunE:  myToolCLIHandler,
    }

    cmd.Flags().StringP("field", "f", "", "Description of field (required)")
    cmd.MarkFlagRequired("field")

    rootCmd.AddCommand(cmd)
}

func myToolCLIHandler(cmd *cobra.Command, args []string) error {
    field, _ := cmd.Flags().GetString("field")

    output, err := MyTool(cmd.Context(), MyToolInput{
        Field: field,
    })
    if err != nil {
        return err
    }

    return cli.PrintOutput(cmd, output)
}
\`\`\`

### Registration

Add your tool to both registration files:

**`internal/tools/register_mcp.go`:**
\`\`\`go
func RegisterMCP(server *mcp.Server, cfg *config.Config) {
    // ... existing tools ...
    if cfg.Tools.MyToolEnabled {
        RegisterMyToolMCP(server)
    }
}
\`\`\`

**`internal/tools/register_cli.go`:**
\`\`\`go
func RegisterCLI(rootCmd *cobra.Command, cfg *config.Config) {
    // ... existing tools ...
    if cfg.Tools.MyToolEnabled {
        RegisterMyToolCLI(rootCmd)
    }
}
\`\`\`

### Testing

Test the domain logic directly (no framework dependencies):

\`\`\`go
func TestMyTool(t *testing.T) {
    tests := []struct {
        name    string
        input   MyToolInput
        want    MyToolOutput
        wantErr bool
    }{
        {
            name:  "valid input",
            input: MyToolInput{Field: "test"},
            want:  MyToolOutput{Result: "processed: test"},
        },
        {
            name:    "empty field",
            input:   MyToolInput{Field: ""},
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := MyTool(context.Background(), tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("MyTool() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if !reflect.DeepEqual(got, tt.want) {
                t.Errorf("MyTool() = %v, want %v", got, tt.want)
            }
        })
    }
}
\`\`\`

### Key Principles

1. **Domain logic is PURE** - No MCP or CLI imports in domain function
2. **Adapters are THIN** - Just parse input, call domain function, format output
3. **All in one file** - Keep related code together
4. **Test domain logic** - Tests should not require MCP or CLI frameworks
```

## Resources CLI Access

Resources are similar to tools but typically don't require parameters (like GET requests). They can be exposed as CLI commands.

### Example: File Resource

```go
// internal/resources/files.go

// Domain Logic
func ReadFile(ctx context.Context, uri string) (string, error) {
    // Validation and reading logic
    content, err := os.ReadFile(filepath.Clean(uri))
    if err != nil {
        return "", fmt.Errorf("failed to read file: %w", err)
    }
    return string(content), nil
}

// MCP Adapter
func RegisterFilesMCP(server *mcp.Server) {
    server.AddResource(&mcp.Resource{
        URI:         "file:///*",
        Name:        "Local file access",
        Description: "Read local files",
        MimeType:    "text/plain",
    }, filesReadHandler)
}

func filesReadHandler(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
    content, err := ReadFile(ctx, req.URI)
    if err != nil {
        return nil, err
    }

    return &mcp.ReadResourceResult{
        Contents: []mcp.ResourceContents{{
            URI:      req.URI,
            Text:     &content,
            MimeType: "text/plain",
        }},
    }, nil
}

// CLI Adapter
func RegisterFilesCLI(rootCmd *cobra.Command) {
    cmd := &cobra.Command{
        Use:   "read-file <path>",
        Short: "Read a local file",
        Args:  cobra.ExactArgs(1),
        RunE:  filesReadCLIHandler,
    }
    rootCmd.AddCommand(cmd)
}

func filesReadCLIHandler(cmd *cobra.Command, args []string) error {
    content, err := ReadFile(cmd.Context(), "file:///"+args[0])
    if err != nil {
        return err
    }

    fmt.Println(content)
    return nil
}
```

### CLI Usage

```bash
# Read a file
myserver read-file /path/to/file.txt

# With output format
myserver read-file config.json --output json
```

## Prompts CLI Access

Prompts return text templates or instructions. They can be exposed as simple CLI commands that output text.

### Example: Greeting Prompt

```go
// internal/prompts/greet.go

// Domain Logic
func GenerateGreeting(ctx context.Context, name string) (string, error) {
    if name == "" {
        return "", fmt.Errorf("name is required")
    }

    prompt := fmt.Sprintf(`Hello %s! I'm here to help you with:
- Searching for information
- Performing calculations
- Analyzing data

How can I assist you today?`, name)

    return prompt, nil
}

// MCP Adapter
func RegisterGreetMCP(server *mcp.Server) {
    server.AddPrompt(&mcp.Prompt{
        Name:        "greet",
        Description: "Generate a greeting message with available features",
        Arguments: []mcp.PromptArgument{
            {
                Name:        "name",
                Description: "Name of the user",
                Required:    true,
            },
        },
    }, greetHandler)
}

func greetHandler(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
    name := req.Arguments["name"].(string)

    prompt, err := GenerateGreeting(ctx, name)
    if err != nil {
        return nil, err
    }

    return &mcp.GetPromptResult{
        Messages: []mcp.PromptMessage{
            {
                Role: "user",
                Content: mcp.TextContent{
                    Type: "text",
                    Text: prompt,
                },
            },
        },
    }, nil
}

// CLI Adapter
func RegisterGreetCLI(rootCmd *cobra.Command) {
    cmd := &cobra.Command{
        Use:   "greet",
        Short: "Generate a greeting message",
        RunE:  greetCLIHandler,
    }

    cmd.Flags().StringP("name", "n", "", "Name of the user (required)")
    cmd.MarkFlagRequired("name")

    rootCmd.AddCommand(cmd)
}

func greetCLIHandler(cmd *cobra.Command, args []string) error {
    name, _ := cmd.Flags().GetString("name")

    prompt, err := GenerateGreeting(cmd.Context(), name)
    if err != nil {
        return err
    }

    fmt.Println(prompt)
    return nil
}
```

### CLI Usage

```bash
# Get greeting prompt
myserver greet --name "Alice"

# Output:
# Hello Alice! I'm here to help you with:
# - Searching for information
# - Performing calculations
# - Analyzing data
#
# How can I assist you today?
```

## Scope and Limitations

### In Scope (v1)

- ✅ Tools accessible via CLI
- ✅ Resources accessible via CLI
- ✅ Prompts accessible via CLI
- ✅ Multiple output formats (text/json/yaml)
- ✅ Standard error handling and exit codes
- ✅ Configuration via flags and config file
- ✅ Help system for all commands

### Out of Scope (Future Enhancements)

- ❌ **Streaming output** - Not needed for v1, tools return complete results
- ❌ **Interactive REPL mode** - Not needed, direct command execution is sufficient
- ❌ **Piping between tools** - Interesting idea, deferred to future phase
- ❌ **Batch execution** - Can use shell scripts for now
- ❌ **Watch mode** - Not needed for v1
- ❌ **Auto-completion** - Nice to have, deferred

### Future Considerations

**Tool Piping** could be added in a future phase:
```bash
# Potential future enhancement
myserver search --query "golang" --output json | myserver analyze --input-json
```

This would require:
- Standardized JSON input/output for all tools
- `--input-json` flag for reading from stdin
- Careful error handling across pipe boundaries

## Success Criteria

1. ✅ Every MCP tool, resource, and prompt is accessible via CLI
2. ✅ Zero duplication of business logic between MCP and CLI
3. ✅ Domain logic is pure and framework-independent
4. ✅ Comprehensive help system for all commands
5. ✅ Multiple output formats (text/json/yaml)
6. ✅ All validation/errors consistent between interfaces
7. ✅ Both interfaces fully testable independently
8. ✅ Clear documentation and examples
9. ✅ Single binary with multiple commands
10. ✅ Simple, explicit code - no code generation or complex reflection

## Next Steps

1. Review this specification with stakeholders
2. Validate technical approach with Go community/experts
3. Create implementation plan with tasks
4. Build prototype with one tool (search)
5. Iterate based on feedback
6. Implement for all tools
7. Update documentation
8. Release as template enhancement
