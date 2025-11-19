# MCP Server Template - Claude Instructions

## Project Overview

This is a Go MCP (Model Context Protocol) server template following the official implementation guide. It provides a production-ready foundation for building MCP servers with best practices baked in.

## 🚨 IMPORTANT: Initializing a New Project from This Template

**When starting a new project from this template, you MUST perform these steps:**

### Step 1: Remove Example Code

Delete all example implementations:

```bash
# Remove example tools
rm internal/tools/search.go internal/tools/search_test.go
rm internal/tools/calculate.go internal/tools/calculate_test.go
rm internal/tools/analyze.go internal/tools/analyze_test.go

# Remove example resources (keep if you need file access)
rm internal/resources/files.go internal/resources/files_test.go

# Remove example prompts
rm internal/prompts/greet.go internal/prompts/greet_test.go

# Remove test fixtures
rm tests/testdata/fixtures.json

# Remove example integration tests
rm tests/integration/server_test.go
```

### Step 2: Clean Up Register Functions

Update the register files to remove example registrations:

**`internal/tools/register.go`:**
```go
package tools

import (
    "github.com/modelcontextprotocol/go-sdk/mcp"
    "mcp-server-template/internal/config"
)

// Register all tools with the server
func Register(server *mcp.Server, cfg *config.Config) {
    // Add your tool registrations here
}
```

**`internal/resources/register.go`:**
```go
package resources

import (
    "github.com/modelcontextprotocol/go-sdk/mcp"
    "mcp-server-template/internal/config"
)

// Register all resources with the server
func Register(server *mcp.Server, cfg *config.Config) {
    // Add your resource registrations here
}
```

**`internal/prompts/register.go`:**
```go
package prompts

import (
    "github.com/modelcontextprotocol/go-sdk/mcp"
    "mcp-server-template/internal/config"
)

// Register all prompts with the server
func Register(server *mcp.Server, cfg *config.Config) {
    // Add your prompt registrations here
}
```

### Step 3: Update Configuration

Edit `configs/config.yaml` and `internal/config/config.go`:

1. Change server name and version in `config.yaml`
2. Remove example tool flags from `config.yaml`
3. Add your project-specific configuration fields to `internal/config/config.go`
4. Update validation logic in `config.go` for your requirements

### Step 4: Update Module Name

1. Edit `go.mod` to change `module mcp-server-template` to your project name
2. Update all imports throughout the codebase
3. Run `go mod tidy`

### Step 5: Update THIS FILE (CLAUDE.md)

**🔴 CRITICAL: You MUST update this CLAUDE.md file with your actual project context:**

1. **Change Project Overview section** - Describe what YOUR server does
2. **Update file structure examples** - Show YOUR actual tools/resources/prompts
3. **Add project-specific patterns** - Document YOUR domain logic patterns
4. **Remove template references** - This is no longer a template
5. **Add your business rules** - Document your specific requirements
6. **Update examples** - Replace template examples with YOUR actual code patterns

**Example updated Project Overview:**
```markdown
## Project Overview

This is the [Your Project Name] MCP server. It provides [description of what your server does].

**Current Features:**
- Tool: my_actual_tool - Does X
- Resource: my_resource - Provides access to Y
- Prompt: my_prompt - Helps with Z

**Domain:** [Your domain - e.g., "financial data analysis", "code generation", etc.]
```

### Step 6: Verify Clean State

Run tests to ensure everything still works:
```bash
make test
make build
```

You should see no tests running (since examples are removed). Now you're ready to add YOUR features!

---

## Key Architecture Principles

**YOU MUST follow these architectural rules when working on this codebase:**

### 1. Code Organization (NON-NEGOTIABLE)

- **ONE tool per file** - Each tool must be in its own file in `internal/tools/`
- **ONE resource type per file** - Each resource type must be in its own file in `internal/resources/`
- **ONE prompt per file** - Each prompt must be in its own file in `internal/prompts/`
- **Register pattern** - Each feature directory has a `register.go` with a single `Register()` function
- **Unexported handlers** - All handlers must be unexported (lowercase function names)
- **No pkg/ directory** - Everything stays in `internal/`

### 2. File Structure Rules

```
When adding a new tool named "example":
1. Create internal/tools/example.go
2. Create internal/tools/example_test.go (in SAME package, not example_test)
3. Add registerExampleTool() function in example.go
4. Update internal/tools/register.go to call registerExampleTool()
5. Update configs/config.yaml to add example_enabled flag
```

### 3. Testing Requirements (MANDATORY)

**Unit Tests:**
- **MUST be in same package** as implementation (`package tools`, NOT `package tools_test`)
- **MUST use table-driven tests**
- **MUST test happy path, error cases, and edge cases**
- **MUST verify error messages**
- **File location:** Next to the implementation file

**Integration Tests:**
- **MUST be in separate directory** `tests/integration/`
- **MUST use different package** (`package integration_test`)
- **MUST test end-to-end behavior**

### 4. Error Handling (NON-NEGOTIABLE)

```go
// ✓ CORRECT
if err != nil {
    return nil, Output{}, fmt.Errorf("operation failed: %w", err)
}

// ✗ WRONG
if err != nil {
    return nil, Output{}, err  // Missing context
}

// ✗ FORBIDDEN
if err != nil {
    log.Println(err)  // Swallowing error
    return nil, Output{}, nil
}
```

**Rules:**
- ALWAYS use `%w` to wrap errors
- NEVER swallow errors
- ALWAYS include context in error messages
- ALWAYS validate inputs before operations

### 5. Context Management (MANDATORY)

```go
// ✓ CORRECT
func handler(ctx context.Context, req *mcp.CallToolRequest, input Input) {
    // Check cancellation before expensive operations
    select {
    case <-ctx.Done():
        return nil, Output{}, ctx.Err()
    default:
    }

    // Always pass context downstream
    result, err := service.QueryContext(ctx, "...")
}

// ✗ WRONG
func handler(ctx context.Context, req *mcp.CallToolRequest, input Input) {
    // Ignoring context
    result, err := service.Query("...")  // Missing context
}
```

### 6. Schema Design (REQUIRED)

```go
// ✓ CORRECT
type ExampleInput struct {
    UserID string `json:"user_id" jsonschema:"Unique user identifier"`
    Limit  int    `json:"limit,omitempty" jsonschema:"Max results (default: 10)"`
    Status string `json:"status,omitempty" jsonschema:"Filter by status (active or inactive)"`
}

// ✗ WRONG
type ExampleInput struct {
    UserID string `json:"user_id"`  // Missing jsonschema tags
    Limit  int    // Missing json tag
}
```

**Rules:**
- ALWAYS include `jsonschema` tags with descriptions
- The jsonschema tag value should be a plain description text
- ALWAYS use `omitempty` for optional fields
- ALWAYS document defaults in descriptions
- Document valid values in the description (e.g., "Operation: add, subtract, multiply, divide")

### 7. Security (NON-NEGOTIABLE)

**Input Validation:**
```go
// ALWAYS validate inputs
if input.Query == "" {
    return nil, Output{}, fmt.Errorf("query is required")
}
if input.Limit < 1 || input.Limit > 100 {
    return nil, Output{}, fmt.Errorf("limit must be between 1 and 100")
}
```

**File Path Sanitization:**
```go
// ALWAYS sanitize file paths
cleanPath := filepath.Clean(path)
if !strings.HasPrefix(cleanPath, allowedBasePath) {
    return nil, Output{}, fmt.Errorf("access denied")
}
```

**SQL Queries:**
```go
// ✓ CORRECT - Parameterized query
result, err := db.QueryContext(ctx, "SELECT * FROM users WHERE id = ?", userID)

// ✗ FORBIDDEN - String concatenation
query := "SELECT * FROM users WHERE id = '" + userID + "'"
```

## Adding New Features

### Adding a New Tool

1. **Create the tool file:**
   ```bash
   # Create internal/tools/mytool.go
   ```

2. **Implement the tool following the pattern:**
   ```go
   package tools

   import (
       "context"
       "fmt"
       "github.com/modelcontextprotocol/go-sdk/mcp"
   )

   type MyToolInput struct {
       Field string `json:"field" jsonschema:"Description of the field"`
   }

   type MyToolOutput struct {
       Result string `json:"result" jsonschema:"Result description"`
   }

   func registerMyTool(server *mcp.Server) {
       mcp.AddTool(server, &mcp.Tool{
           Name:        "mytool",
           Description: "What this tool does",
       }, myToolHandler)
   }

   func myToolHandler(ctx context.Context, req *mcp.CallToolRequest, input MyToolInput) (
       *mcp.CallToolResult, MyToolOutput, error,
   ) {
       // Validate inputs
       if input.Field == "" {
           return nil, MyToolOutput{}, fmt.Errorf("field is required")
       }

       // Check context cancellation
       select {
       case <-ctx.Done():
           return nil, MyToolOutput{}, ctx.Err()
       default:
       }

       // Implementation
       result := processInput(input.Field)

       return nil, MyToolOutput{Result: result}, nil
   }
   ```

3. **Create the test file:**
   ```bash
   # Create internal/tools/mytool_test.go in SAME package
   ```

4. **Update register.go:**
   ```go
   func Register(server *mcp.Server, cfg *config.Config) {
       // ...existing registrations...
       if cfg.Tools.MyToolEnabled {
           registerMyTool(server)
       }
   }
   ```

5. **Update config:**
   ```yaml
   # configs/config.yaml
   tools:
     mytool_enabled: true
   ```

### Adding a New Resource

Follow the same pattern in `internal/resources/`.

### Adding a New Prompt

Follow the same pattern in `internal/prompts/`.

## Adding Tools with Dual Interface (MCP + CLI)

**Every tool must support both MCP protocol and CLI.** This provides maximum flexibility: users can interact with your server via MCP clients or execute tools directly from the command line.

### Tool File Structure (4 Sections)

Each tool file (e.g., `internal/tools/mytool.go`) contains **4 sections**:

#### 1. Domain Types (Pure Data Structures)

Define your input and output structures with proper JSON schema tags:

```go
package tools

type MyToolInput struct {
    Field string `json:"field" jsonschema:"Description of the field"`
    Limit int    `json:"limit,omitempty" jsonschema:"Maximum items to return (default: 10)"`
}

type MyToolOutput struct {
    Result string `json:"result" jsonschema:"Description of the result"`
    Count  int    `json:"count" jsonschema:"Number of items processed"`
}
```

#### 2. Domain Logic (Pure Business Logic)

Implement the core business logic as a **pure function** with NO dependencies on MCP or CLI frameworks:

```go
import (
    "context"
    "fmt"
)

// MyTool implements the core business logic
// This function has NO dependencies on MCP or CLI frameworks
func MyTool(ctx context.Context, input MyToolInput) (MyToolOutput, error) {
    // Validate inputs
    if input.Field == "" {
        return MyToolOutput{}, fmt.Errorf("field is required")
    }

    // Set defaults
    if input.Limit == 0 {
        input.Limit = 10
    }

    // Validate constraints
    if input.Limit < 1 || input.Limit > 100 {
        return MyToolOutput{}, fmt.Errorf("limit must be between 1 and 100")
    }

    // Check context cancellation before expensive operations
    select {
    case <-ctx.Done():
        return MyToolOutput{}, ctx.Err()
    default:
    }

    // Business logic (domain-specific implementation)
    result := processField(input.Field, input.Limit)

    return MyToolOutput{
        Result: result,
        Count:  input.Limit,
    }, nil
}

// Helper functions (unexported domain logic)
func processField(field string, limit int) string {
    // Your actual implementation here
    return fmt.Sprintf("processed: %s (limit: %d)", field, limit)
}
```

#### 3. MCP Adapter (Thin Wrapper)

Register the tool with the MCP server using a thin adapter:

```go
import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterMyToolMCP registers the tool with MCP server
func RegisterMyToolMCP(server *mcp.Server) {
    mcp.AddTool(server, &mcp.Tool{
        Name:        "mytool",
        Description: "What this tool does",
    }, myToolMCPHandler)
}

// myToolMCPHandler adapts the MCP protocol to our domain function
// This is a THIN wrapper - no business logic here
func myToolMCPHandler(ctx context.Context, req *mcp.CallToolRequest, input MyToolInput) (
    *mcp.CallToolResult, MyToolOutput, error,
) {
    // Just call domain logic - no business logic in the adapter
    output, err := MyTool(ctx, input)
    return nil, output, err
}
```

#### 4. CLI Adapter (Thin Wrapper)

Register the tool as a CLI command using a thin adapter:

```go
import (
    "github.com/spf13/cobra"
    "mcp-server-template/internal/cli"
)

// RegisterMyToolCLI registers the tool as a CLI command
func RegisterMyToolCLI(rootCmd *cobra.Command) {
    cmd := &cobra.Command{
        Use:   "mytool",
        Short: "What this tool does",
        Long:  "Detailed description of what this tool does and how to use it.",
        RunE:  myToolCLIHandler,
    }

    // Define flags (CLI-specific)
    cmd.Flags().StringP("field", "f", "", "Description of the field (required)")
    cmd.Flags().IntP("limit", "l", 10, "Maximum items to return (default: 10)")
    cmd.MarkFlagRequired("field")

    rootCmd.AddCommand(cmd)
}

// myToolCLIHandler adapts CLI input to our domain function
// This is a THIN wrapper - no business logic here
func myToolCLIHandler(cmd *cobra.Command, args []string) error {
    // Parse flags (CLI-specific)
    field, _ := cmd.Flags().GetString("field")
    limit, _ := cmd.Flags().GetInt("limit")

    // Build domain input
    input := MyToolInput{
        Field: field,
        Limit: limit,
    }

    // Call domain logic - no business logic in the adapter
    output, err := MyTool(cmd.Context(), input)
    if err != nil {
        return err
    }

    // Format and print output (CLI-specific)
    return cli.PrintOutput(cmd, output)
}
```

#### Optional: Custom Text Formatting

For better CLI user experience, implement the `FormatText()` method on your output struct:

```go
import (
    "fmt"
    "strings"
)

// FormatText implements cli.TextFormatter interface for custom human-readable output
func (o MyToolOutput) FormatText() string {
    var sb strings.Builder

    sb.WriteString(fmt.Sprintf("Result: %s\n", o.Result))
    sb.WriteString(fmt.Sprintf("Items processed: %d\n", o.Count))

    return sb.String()
}
```

**If you don't implement `FormatText()`**, the CLI will fall back to default formatting. JSON and YAML output formats work automatically without any custom implementation.

### Registration in Both Systems

Add your tool to both registration files:

#### `internal/tools/register_mcp.go`

```go
package tools

import (
    "github.com/modelcontextprotocol/go-sdk/mcp"
    "mcp-server-template/internal/config"
)

// RegisterMCP registers all tools with the MCP server
func RegisterMCP(server *mcp.Server, cfg *config.Config) {
    // ... existing tool registrations ...

    if cfg.Tools.MyToolEnabled {
        RegisterMyToolMCP(server)
    }
}
```

#### `internal/tools/register_cli.go`

```go
package tools

import (
    "github.com/spf13/cobra"
    "mcp-server-template/internal/config"
)

// RegisterCLI registers all tool commands with the CLI
func RegisterCLI(rootCmd *cobra.Command, cfg *config.Config) {
    // ... existing tool registrations ...

    if cfg.Tools.MyToolEnabled {
        RegisterMyToolCLI(rootCmd)
    }
}
```

### Update Configuration

Add the tool to your configuration file:

```yaml
# configs/config.yaml
tools:
  mytool_enabled: true
```

### Testing Domain Logic

Test the domain logic directly without any framework dependencies:

```go
// internal/tools/mytool_test.go
package tools

import (
    "context"
    "testing"
    "reflect"
)

func TestMyTool(t *testing.T) {
    tests := []struct {
        name    string
        input   MyToolInput
        want    MyToolOutput
        wantErr bool
    }{
        {
            name:  "valid input",
            input: MyToolInput{Field: "test", Limit: 5},
            want:  MyToolOutput{Result: "processed: test (limit: 5)", Count: 5},
            wantErr: false,
        },
        {
            name:  "default limit",
            input: MyToolInput{Field: "test"},
            want:  MyToolOutput{Result: "processed: test (limit: 10)", Count: 10},
            wantErr: false,
        },
        {
            name:    "empty field",
            input:   MyToolInput{Field: ""},
            wantErr: true,
        },
        {
            name:    "limit too high",
            input:   MyToolInput{Field: "test", Limit: 200},
            wantErr: true,
        },
        {
            name:    "limit too low",
            input:   MyToolInput{Field: "test", Limit: 0},
            want:    MyToolOutput{Result: "processed: test (limit: 10)", Count: 10},
            wantErr: false,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := MyTool(context.Background(), tt.input)

            if (err != nil) != tt.wantErr {
                t.Errorf("MyTool() error = %v, wantErr %v", err, tt.wantErr)
                return
            }

            if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
                t.Errorf("MyTool() = %v, want %v", got, tt.want)
            }
        })
    }
}

func TestMyTool_Cancellation(t *testing.T) {
    ctx, cancel := context.WithCancel(context.Background())
    cancel() // Cancel immediately

    input := MyToolInput{Field: "test"}
    _, err := MyTool(ctx, input)

    if err != context.Canceled {
        t.Errorf("MyTool() with cancelled context should return context.Canceled, got %v", err)
    }
}
```

### Key Principles for Dual Interface Tools

1. **Domain logic is PURE** - No MCP or CLI imports in the domain function
2. **Adapters are THIN** - Just parse input, call domain function, format output
3. **All in one file** - Keep all 4 sections together in a single tool file
4. **Test domain logic** - Tests should not require MCP or CLI frameworks
5. **Shared validation** - Validation happens once in domain logic
6. **Shared error handling** - Errors from domain logic work for both interfaces
7. **Configuration controls both** - Single flag enables/disables tool in both interfaces

### Complete Workflow: Adding a New Dual-Interface Tool

1. **Create** `internal/tools/mytool.go` with all 4 sections (types, domain logic, MCP adapter, CLI adapter)
2. **Create** `internal/tools/mytool_test.go` in the same package
3. **Update** `internal/tools/register_mcp.go` to register MCP adapter
4. **Update** `internal/tools/register_cli.go` to register CLI adapter
5. **Update** `configs/config.yaml` to add `mytool_enabled: true`
6. **Run tests**: `make test`
7. **Test CLI**: `./bin/server mytool --help`
8. **Test MCP**: Start server with `make serve` and test via MCP client

### Benefits of This Architecture

- **DRY**: Business logic written once, used by both interfaces
- **Testable**: Domain logic has zero dependencies on frameworks
- **Maintainable**: All tool code lives in one file
- **Flexible**: Adapters can handle interface-specific formatting/validation
- **Type-safe**: Compile-time verification, no reflection or code generation
- **Clear**: Explicit separation between domain logic and adapters

## Configuration Management

**NEVER hardcode values.** Always use configuration:

```go
// ✓ CORRECT
timeout := cfg.API.Timeout

// ✗ WRONG
timeout := 30
```

**For secrets, ALWAYS use environment variables:**

```yaml
# configs/config.yaml
api:
  api_key: ${API_KEY}  # Read from environment
```

## Development Workflow

### Running Tests

```bash
# All tests
make test

# Unit tests only
make test-unit

# Integration tests only
make test-integration

# With coverage
make coverage
```

### Building

```bash
# Build binary
make build

# Run locally
make run

# Build Docker image
make docker-build
```

### Code Quality

```bash
# Format code
make fmt

# Run linters
make lint
```

## Common Tasks

### Task: Add a new tool

1. Create `internal/tools/toolname.go`
2. Create `internal/tools/toolname_test.go` (same package)
3. Implement following the tool pattern
4. Add to `register.go`
5. Update `config.yaml`
6. Run tests: `make test`

### Task: Add external API integration

1. Add service implementation in `internal/services/`
2. Add configuration in `internal/config/config.go`
3. Update `configs/config.yaml`
4. Use service in tool handlers
5. Mock service in tests

### Task: Add authentication

1. Review `docs/MCP_SERVER_IMPLEMENTATION_GUIDE.md` OAuth section
2. Implement in `cmd/server/main.go` using HTTP transport
3. Add auth middleware
4. Access token info in handlers via `req.Extra.TokenInfo`

## Files You Should Modify

**Frequently:**
- `internal/tools/*.go` - Add new tools
- `internal/resources/*.go` - Add new resources
- `internal/prompts/*.go` - Add new prompts
- `configs/config.yaml` - Update configuration

**Occasionally:**
- `internal/config/config.go` - Add new config fields
- `internal/services/*.go` - Add business logic
- `cmd/server/main.go` - Change transport or server setup

**Rarely:**
- `go.mod` - Add dependencies
- `Dockerfile` - Change container setup
- `Makefile` - Add build targets

## Files You Should NOT Modify

- File structure - Follow the mandated layout
- Test organization - Keep same-package unit tests
- Register pattern - Always use the register.go approach

## Getting Help

1. **For MCP SDK questions:** Check `docs/MCP_SERVER_IMPLEMENTATION_GUIDE.md`
2. **For Go questions:** Refer to Go documentation
3. **For architecture questions:** Follow patterns in existing code

## Quick Reference

### Tool Handler Signature
```go
func handler(ctx context.Context, req *mcp.CallToolRequest, input Input) (
    *mcp.CallToolResult, Output, error,
)
```

### Resource Handler Signature
```go
func handler(ctx context.Context, req *mcp.ReadResourceRequest) (
    *mcp.ReadResourceResult, error,
)
```

### Prompt Handler Signature
```go
func handler(ctx context.Context, req *mcp.GetPromptRequest) (
    *mcp.GetPromptResult, error,
)
```

## Maintaining CLAUDE.md as a Living Document

**This file should evolve with your project. Update it whenever:**

1. **You add a new feature** - Document the tool/resource/prompt in the Project Overview
2. **You establish a pattern** - Add it to a new section or update existing patterns
3. **You make architectural decisions** - Document the rationale and rules
4. **You discover gotchas** - Add warnings and examples
5. **You add domain-specific logic** - Document business rules and constraints
6. **You integrate external services** - Document API patterns and error handling
7. **You change the structure** - Update file layout examples

**Keep it useful:**
- Remove template-specific instructions once you've completed initialization
- Add concrete examples from YOUR codebase
- Document YOUR naming conventions and patterns
- Include YOUR team's decisions and conventions
- Keep it focused on what an AI assistant needs to know to help effectively

**Example additions for your project:**
```markdown
## Domain-Specific Patterns

### Financial Data Validation
All monetary amounts must use decimal.Decimal type, never float64.

### Rate Limiting
All external API calls must use the RateLimiter from internal/services/ratelimit.go

### Error Codes
We use standardized error codes. See internal/errors/codes.go for the list.
```

---

## Remember

- **ONE tool per file** - No exceptions
- **Test in same package** - Access unexported functions
- **Always wrap errors with %w** - Preserve error chain
- **Always pass context** - Enable cancellation
- **Always validate inputs** - Security first
- **Never commit secrets** - Use environment variables
- **Update CLAUDE.md** - Keep it current with your project

---

**For detailed implementation guidelines, see:** `docs/MCP_SERVER_IMPLEMENTATION_GUIDE.md`
