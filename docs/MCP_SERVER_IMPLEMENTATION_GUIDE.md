# MCP Server Implementation Guide - Go SDK

## Table of Contents
1. [Introduction](#introduction)
2. [Quick Start](#quick-start)
3. [Core Concepts](#core-concepts)
4. [Server Features](#server-features)
5. [Transport Options](#transport-options)
6. [Testing MCP Servers](#testing-mcp-servers)
7. [Repository Structure](#repository-structure)
8. [Best Practices](#best-practices)
9. [Advanced Features](#advanced-features)
10. [Troubleshooting](#troubleshooting)

---

## Introduction

The Model Context Protocol (MCP) Go SDK provides a complete implementation for building MCP servers and clients. This guide focuses on implementing robust, production-ready MCP servers.

**This guide is prescriptive.** It defines mandatory patterns and practices that you MUST follow for production MCP servers. Optional features are clearly marked.

### Installation

```bash
go get github.com/modelcontextprotocol/go-sdk
```

### Mandatory Requirements Summary

Before you start, understand these NON-NEGOTIABLE requirements:

**Code Organization:**
- ✓ ONE tool per file in `internal/tools/`
- ✓ Register pattern with `register.go` in each feature directory
- ✓ Unexported handlers (lowercase function names)
- ✓ No `pkg/` directory - everything in `internal/`

**Error Handling:**
- ✓ ALWAYS wrap errors with `%w`
- ✓ NEVER swallow errors
- ✓ Include context in error messages

**Security:**
- ✓ ALWAYS validate and sanitize inputs
- ✓ NEVER use string concatenation for SQL
- ✓ ALWAYS use parameterized queries
- ✓ ALWAYS sanitize file paths

**Context Management:**
- ✓ ALWAYS pass context to downstream calls
- ✓ ALWAYS respect context cancellation
- ✓ Check ctx.Done() in long-running operations

**Testing:**
- ✓ MUST write tests for ALL tools
- ✓ MUST use table-driven tests
- ✓ MUST test error cases
- ✓ MUST test edge cases
- ✓ Unit tests in SAME package as code
- ✓ Integration tests in separate `tests/integration/` directory

**Schema Design:**
- ✓ ALWAYS include jsonschema tags with descriptions
- ✓ ALWAYS document defaults
- ✓ ALWAYS specify required fields
- ✓ ALWAYS use validation constraints

**Production:**
- ✓ MUST implement graceful shutdown
- ✓ MUST handle SIGINT/SIGTERM
- ✓ MUST use TLS for HTTP transports
- ✓ MUST implement authentication/authorization

### Key Packages

- `github.com/modelcontextprotocol/go-sdk/mcp` - Core server/client APIs
- `github.com/modelcontextprotocol/go-sdk/auth` - OAuth and authorization primitives
- `github.com/modelcontextprotocol/go-sdk/jsonrpc` - Custom transport implementation
- `github.com/modelcontextprotocol/go-sdk/oauthex` - OAuth extensions

---

## Quick Start

### Minimal Server (Stdio)

```go
package main

import (
    "context"
    "log"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

type GreetInput struct {
    Name string `json:"name" jsonschema:"the name of the person to greet"`
}

func GreetTool(ctx context.Context, req *mcp.CallToolRequest, input GreetInput) (
    *mcp.CallToolResult, any, error,
) {
    return &mcp.CallToolResult{
        Content: []mcp.Content{
            &mcp.TextContent{Text: "Hello, " + input.Name},
        },
    }, nil, nil
}

func main() {
    server := mcp.NewServer(
        &mcp.Implementation{Name: "greeter", Version: "1.0.0"},
        nil,
    )

    mcp.AddTool(server, &mcp.Tool{
        Name:        "greet",
        Description: "Greet a person by name",
    }, GreetTool)

    if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
        log.Fatal(err)
    }
}
```

### Minimal HTTP Server (Streamable)

```go
package main

import (
    "log"
    "net/http"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
    server := mcp.NewServer(
        &mcp.Implementation{Name: "http-server", Version: "1.0.0"},
        nil,
    )

    // Add your tools, resources, prompts here

    handler := mcp.NewStreamableHTTPHandler(
        func(r *http.Request) *mcp.Server { return server },
        nil,
    )

    log.Fatal(http.ListenAndServe(":8080", handler))
}
```

---

## Core Concepts

### Lifecycle: Client, Server, Session

```
┌────────┐           ┌────────┐
│ Client │◄─────────►│ Server │
└────────┘           └────────┘
    │                    │
    │    Connect()       │
    ├───────────────────►│
    │                    │
    │ Initialize Message │
    ├───────────────────►│
    │                    │
    ▼                    ▼
┌──────────────┐  ┌──────────────┐
│ClientSession │  │ServerSession │
└──────────────┘  └──────────────┘
```

**Key Objects:**

- **`mcp.Server`** - Logical MCP server instance (can handle multiple clients)
- **`mcp.Client`** - Logical MCP client instance (can connect to multiple servers)
- **`mcp.ServerSession`** - Single client-server connection (server-side)
- **`mcp.ClientSession`** - Single client-server connection (client-side)
- **`mcp.Transport`** - Communication channel (stdio, HTTP, custom)

### Session Lifecycle

```go
// Server waits for connections
server := mcp.NewServer(&mcp.Implementation{Name: "myserver"}, nil)

// Connect creates a session
session, err := server.Connect(ctx, transport, nil)

// Session is initialized when client sends "notifications/initialized"
// Access session in handlers (tool handlers, resource handlers, etc.)

// Close terminates the session
session.Close()
```

---

## Server Features

### 1. Tools (Remote Functions)

Tools are the most common MCP feature. They allow clients to invoke server-side functionality.

#### Basic Tool Pattern

```go
// Define input schema with struct tags
type CalculateInput struct {
    Operation string  `json:"operation" jsonschema:"Operation: add, subtract, multiply, divide"`
    A         float64 `json:"a" jsonschema:"First number"`
    B         float64 `json:"b" jsonschema:"Second number"`
}

// Define output schema
type CalculateOutput struct {
    Result float64 `json:"result" jsonschema:"The calculated result"`
}

// Implement tool handler
func Calculate(
    ctx context.Context,
    req *mcp.CallToolRequest,
    input CalculateInput,
) (*mcp.CallToolResult, CalculateOutput, error) {
    var result float64

    switch input.Operation {
    case "add":
        result = input.A + input.B
    case "subtract":
        result = input.A - input.B
    case "multiply":
        result = input.A * input.B
    case "divide":
        if input.B == 0 {
            return nil, CalculateOutput{}, fmt.Errorf("division by zero")
        }
        result = input.A / input.B
    default:
        return nil, CalculateOutput{}, fmt.Errorf("unknown operation: %s", input.Operation)
    }

    return nil, CalculateOutput{Result: result}, nil
}

// Register tool
mcp.AddTool(server, &mcp.Tool{
    Name:        "calculate",
    Description: "Perform basic arithmetic operations",
}, Calculate)
```

#### Custom Schema Inference

For complex types, customize JSON schema generation:

```go
import "github.com/invopop/jsonschema"

// Custom types
type Probability float64
type WeatherType string

const (
    Sunny        WeatherType = "sunny"
    PartlyCloudy WeatherType = "partly_cloudy"
    Rainy        WeatherType = "rainy"
)

// Define custom schemas
customSchemas := map[reflect.Type]*jsonschema.Schema{
    reflect.TypeFor[Probability](): {
        Type:    "number",
        Minimum: jsonschema.Ptr(0.0),
        Maximum: jsonschema.Ptr(1.0),
    },
    reflect.TypeFor[WeatherType](): {
        Type: "string",
        Enum: []any{Sunny, PartlyCloudy, Rainy},
    },
}

// Generate schema with custom types
inputSchema, err := jsonschema.For[WeatherInput](&jsonschema.ForOptions{
    TypeSchemas: customSchemas,
})

// Add tool with custom schema
mcp.AddTool(server, &mcp.Tool{
    Name:         "get_weather",
    InputSchema:  inputSchema,
    OutputSchema: outputSchema,
}, GetWeather)
```

### 2. Resources (Data Access)

Resources expose data via URIs. Use resources for files, API endpoints, or structured data.

#### Resource Pattern

```go
// Resource handler
func FileResourceHandler(ctx context.Context, req *mcp.ReadResourceRequest) (
    *mcp.ReadResourceResult, error,
) {
    uri := req.Params.URI

    // Read file content
    content, err := os.ReadFile(uri[7:]) // strip "file://"
    if err != nil {
        return nil, mcp.ResourceNotFoundError(uri)
    }

    return &mcp.ReadResourceResult{
        Contents: []*mcp.ResourceContents{{
            URI:      uri,
            Text:     string(content),
            MIMEType: "text/plain",
        }},
    }, nil
}

// Register individual resource
server.AddResource(&mcp.Resource{
    URI:         "file:///config.json",
    Name:        "Configuration",
    Description: "Server configuration file",
}, FileResourceHandler)

// Register resource template (pattern matching)
server.AddResourceTemplate(&mcp.ResourceTemplate{
    URITemplate: "file:///{path}",
    Name:        "File System",
    Description: "Access local files",
}, FileResourceHandler)
```

#### Resource Subscriptions

Notify clients when resources change:

```go
// Client subscribes
session.Subscribe(ctx, &mcp.SubscribeParams{URI: "file:///data.json"})

// Server notifies of changes (in your resource handler or separate goroutine)
session.NotifyResourceUpdated(ctx, &mcp.ResourceUpdatedParams{
    URI: "file:///data.json",
})
```

### 3. Prompts (Template System)

Prompts provide reusable LLM prompt templates with parameters.

```go
func GreetPromptHandler(ctx context.Context, req *mcp.GetPromptRequest) (
    *mcp.GetPromptResult, error,
) {
    name := req.Params.Arguments["name"]
    style := req.Params.Arguments["style"]

    var greeting string
    switch style {
    case "formal":
        greeting = "Good day, " + name
    case "casual":
        greeting = "Hey " + name
    default:
        greeting = "Hello " + name
    }

    return &mcp.GetPromptResult{
        Description: "Personalized greeting",
        Messages: []*mcp.PromptMessage{
            {
                Role:    "user",
                Content: &mcp.TextContent{Text: greeting},
            },
        },
    }, nil
}

server.AddPrompt(&mcp.Prompt{
    Name:        "greet",
    Description: "Generate a personalized greeting",
    Arguments: []*mcp.PromptArgument{
        {
            Name:        "name",
            Description: "Person's name",
            Required:    true,
        },
        {
            Name:        "style",
            Description: "Greeting style: formal, casual, or default",
            Required:    false,
        },
    },
}, GreetPromptHandler)
```

### 4. Server Utilities

#### Logging to Client

```go
import "log/slog"

// Create server with initialization handler
server := mcp.NewServer(
    &mcp.Implementation{Name: "myserver"},
    &mcp.ServerOptions{
        InitializedHandler: func(ctx context.Context, req *mcp.InitializedRequest) {
            // Get slog.Logger that sends to client
            logger := slog.New(mcp.NewLoggingHandler(req.Session, nil))

            logger.Info("server initialized", "version", "1.0.0")
            logger.Warn("experimental feature enabled")
        },
    },
)
```

#### Completion (Autocomplete)

```go
server := mcp.NewServer(
    &mcp.Implementation{Name: "myserver"},
    &mcp.ServerOptions{
        CompletionHandler: func(ctx context.Context, req *mcp.CompleteRequest) (
            *mcp.CompleteResult, error,
        ) {
            switch req.Params.Ref.Type {
            case "ref/prompt":
                return &mcp.CompleteResult{
                    Completion: mcp.CompletionResultDetails{
                        Values: []string{"greet", "farewell", "introduce"},
                    },
                }, nil
            default:
                return nil, fmt.Errorf("unsupported type")
            }
        },
    },
)
```

#### Pagination

Pagination is automatic by default. Configure page size:

```go
server := mcp.NewServer(
    &mcp.Implementation{Name: "myserver"},
    &mcp.ServerOptions{
        PageSize: 50, // default is 100
    },
)
```

---

## Transport Options

**You MUST choose the appropriate transport based on your deployment model:**

- **Stdio** - For CLI tools, local integrations, subprocess communication
- **Streamable HTTP** - For web services, cloud deployments, multiple clients
- **Custom** - Only when stdio and HTTP don't meet your needs

### 1. Stdio Transport (CLI Tools)

**Use stdio when:** Your server runs as a subprocess, CLI tool, or local integration.

**Server Side:**
```go
// Simple: Run server directly
server.Run(context.Background(), &mcp.StdioTransport{})

// Advanced: Handle session manually
transport := &mcp.StdioTransport{}
session, err := server.Connect(ctx, transport, nil)
if err != nil {
    log.Fatal(err)
}
// Server runs until client disconnects
session.Wait()
```

**Client Side:**
```go
transport := &mcp.CommandTransport{
    Command: exec.Command("./my-mcp-server"),
}
session, err := client.Connect(ctx, transport, nil)
```

### 2. Streamable HTTP Transport (Web Services)

**Use HTTP when:** Your server is a web service, handles multiple clients, or runs in the cloud.

**REQUIRED for production HTTP servers:**
- MUST use TLS (HTTPS)
- MUST implement authentication
- MUST implement rate limiting
- MUST set appropriate timeouts

**Server Side:**
```go
server := mcp.NewServer(&mcp.Implementation{Name: "web-server"}, nil)

handler := mcp.NewStreamableHTTPHandler(
    func(r *http.Request) *mcp.Server {
        // Return server instance (can be dynamic based on request)
        return server
    },
    &mcp.StreamableHTTPOptions{
        // Enable resumability with event store
        EventStore: mcp.NewMemoryEventStore(),

        // Enable stateless mode (no session persistence)
        Stateless: false,
    },
)

http.ListenAndServe(":8080", handler)
```

**Client Side:**
```go
transport := &mcp.StreamableClientTransport{
    Endpoint: "http://localhost:8080/mcp",
}
session, err := client.Connect(ctx, transport, nil)
```

### 3. SSE Handler (Legacy)

```go
handler := mcp.NewSSEHandler(
    func(r *http.Request) *mcp.Server {
        // Route based on URL path
        switch r.URL.Path {
        case "/server1":
            return server1
        case "/server2":
            return server2
        default:
            return nil
        }
    },
    nil,
)
http.ListenAndServe(":8080", handler)
```

### 4. Custom Transports

**Only implement custom transports when:**
- You need WebSockets or gRPC
- You're integrating with a custom message bus
- Stdio and HTTP truly don't meet your needs

**DO NOT implement custom transports for:**
- Authentication (use HTTP + auth middleware)
- TLS (use HTTPS)
- Rate limiting (use HTTP middleware)

Implement `mcp.Transport` interface:

```go
type Transport interface {
    // Start creates bidirectional JSON-RPC message stream
    Start(ctx context.Context) (Reader, Writer, error)
}

type Reader interface {
    ReadMessage(ctx context.Context) (*jsonrpc.Message, error)
}

type Writer interface {
    WriteMessage(ctx context.Context, msg *jsonrpc.Message) error
}
```

---

## Testing MCP Servers

**Testing is MANDATORY. You MUST write tests for all tools, resources, and prompts.**

### Unit Testing Tools

**You MUST use `InMemoryTransports` for unit tests:**

```go
func TestGreetTool(t *testing.T) {
    ctx := context.Background()

    // Create server
    server := mcp.NewServer(&mcp.Implementation{Name: "test"}, nil)
    mcp.AddTool(server, &mcp.Tool{Name: "greet"}, GreetTool)

    // Create client
    client := mcp.NewClient(&mcp.Implementation{Name: "test-client"}, nil)

    // Connect with in-memory transports
    t1, t2 := mcp.NewInMemoryTransports()

    _, err := server.Connect(ctx, t1, nil)
    require.NoError(t, err)

    session, err := client.Connect(ctx, t2, nil)
    require.NoError(t, err)
    defer session.Close()

    // Test tool call
    result, err := session.CallTool(ctx, &mcp.CallToolParams{
        Name:      "greet",
        Arguments: map[string]any{"name": "Alice"},
    })
    require.NoError(t, err)

    content := result.Content[0].(*mcp.TextContent)
    assert.Contains(t, content.Text, "Alice")
}
```

### Testing Tool Handlers Directly

**You MUST write table-driven tests for each tool in the SAME package:**

```go
// File: internal/tools/calculate_test.go
package tools  // REQUIRED: Same package as calculate.go, NOT tools_test

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestCalculateHandler(t *testing.T) {
    ctx := context.Background()

    // REQUIRED: Use table-driven tests
    tests := []struct {
        name    string
        input   CalculateInput
        want    float64
        wantErr bool
        errMsg  string  // REQUIRED: Expected error message pattern
    }{
        {
            name:    "add positive numbers",
            input:   CalculateInput{"add", 5, 3},
            want:    8,
            wantErr: false,
        },
        {
            name:    "divide by zero",
            input:   CalculateInput{"divide", 5, 0},
            want:    0,
            wantErr: true,
            errMsg:  "division by zero",
        },
        {
            name:    "invalid operation",
            input:   CalculateInput{"invalid", 5, 3},
            want:    0,
            wantErr: true,
            errMsg:  "unknown operation",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, output, err := Calculate(ctx, nil, tt.input)

            if tt.wantErr {
                // REQUIRED: Verify error is returned
                require.Error(t, err)
                // REQUIRED: Verify error message
                assert.Contains(t, err.Error(), tt.errMsg)
                return
            }

            // REQUIRED: Verify no error
            require.NoError(t, err)
            // REQUIRED: Verify output
            assert.Equal(t, tt.want, output.Result)
            // REQUIRED: Verify result is not nil
            assert.NotNil(t, result)
        })
    }
}
```

**Testing Requirements:**
1. **MUST test happy path** - verify correct output for valid inputs
2. **MUST test error cases** - verify proper error handling
3. **MUST test edge cases** - boundary values, empty inputs, etc.
4. **MUST test invalid inputs** - verify validation logic
5. **MUST verify error messages** - ensure useful error messages are returned
6. **Use table-driven tests** - easier to add test cases

**Why Same Package for Unit Tests:**
- Access to unexported functions and types
- Test internal implementation details
- No need to export everything just for testing
- Cleaner, more maintainable test code

### Integration Testing

**Integration tests MUST be in a separate directory with `_test` package:**

```go
// File: tests/integration/server_test.go
package integration_test  // REQUIRED: Different package from implementation

import (
    "context"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestHTTPServer(t *testing.T) {
    server := mcp.NewServer(&mcp.Implementation{Name: "test"}, nil)
    // Add features...

    handler := mcp.NewStreamableHTTPHandler(
        func(r *http.Request) *mcp.Server { return server },
        &mcp.StreamableHTTPOptions{JSONResponse: true},
    )

    testServer := httptest.NewServer(handler)
    defer testServer.Close()

    // Make HTTP requests to test
    resp, err := http.Post(
        testServer.URL,
        "application/json",
        strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`),
    )
    require.NoError(t, err)
    defer resp.Body.Close()

    // Verify response
    assert.Equal(t, http.StatusOK, resp.StatusCode)
}
```

### Testing Package Organization Summary

**You MUST organize tests as follows:**

```go
// ✓ CORRECT: Unit test in same package
// File: internal/tools/search_test.go
package tools  // Same package as search.go

func TestSearchHandler(t *testing.T) {
    // Can access unexported functions and types
    result := searchHandler(ctx, req, input)
}

// ✓ CORRECT: Integration test in separate directory
// File: tests/integration/server_test.go
package integration_test  // Different package

import "myproject/internal/tools"

func TestFullServerWorkflow(t *testing.T) {
    // Tests end-to-end behavior
}

// ✗ FORBIDDEN: Unit test in different package
// File: internal/tools/search_test.go
package tools_test  // Wrong! Use "package tools"

// ✗ FORBIDDEN: Integration test in same directory
// File: internal/tools/integration_test.go
package tools  // Wrong! Integration tests go in tests/integration/
```

**Test Package Rules:**
1. **Unit tests**: Same package as implementation (`package tools`)
2. **Integration tests**: Separate directory, `_test` package (`package integration_test`)
3. **File location**: Unit tests next to code, integration tests in `tests/integration/`
4. **Reason for same package**: Access unexported functions without making them public

### Using MCP Inspector

For manual testing, use the [MCP Inspector](https://modelcontextprotocol.io/legacy/tools/inspector):

```bash
# Start your server
./my-mcp-server

# Or for HTTP servers
npm install -g @modelcontextprotocol/inspector
mcp-inspector http://localhost:8080
```

### Logging Transport for Debugging

```go
import "github.com/modelcontextprotocol/go-sdk/mcp"

var logBuffer bytes.Buffer
transport := &mcp.LoggingTransport{
    Transport: actualTransport,
    Writer:    &logBuffer,
}

// All JSON-RPC messages will be logged to logBuffer
session, err := client.Connect(ctx, transport, nil)

// Inspect logs
fmt.Println(logBuffer.String())
```

---

## Repository Structure

### Required Project Layout

**You MUST follow this structure for maintainability and scalability:**

```
my-mcp-server/
├── cmd/
│   └── server/
│       └── main.go              # Entry point - ONLY server initialization
├── internal/
│   ├── tools/
│   │   ├── register.go          # Tool registration - REQUIRED
│   │   ├── search.go            # One tool per file - REQUIRED
│   │   ├── search_test.go       # Test file in same package - REQUIRED
│   │   ├── analyze.go           # One tool per file - REQUIRED
│   │   ├── analyze_test.go      # Test file in same package - REQUIRED
│   │   ├── calculate.go         # One tool per file - REQUIRED
│   │   └── calculate_test.go    # Test file in same package - REQUIRED
│   ├── resources/
│   │   ├── register.go          # Resource registration - REQUIRED if using resources
│   │   ├── files.go             # One resource type per file
│   │   ├── files_test.go        # Test file in same package
│   │   ├── database.go          # One resource type per file
│   │   └── database_test.go     # Test file in same package
│   ├── prompts/
│   │   ├── register.go          # Prompt registration - REQUIRED if using prompts
│   │   ├── greet.go             # One prompt per file
│   │   ├── greet_test.go        # Test file in same package
│   │   ├── summarize.go         # One prompt per file
│   │   └── summarize_test.go    # Test file in same package
│   ├── config/
│   │   ├── config.go            # Configuration loading
│   │   └── config_test.go       # Test file in same package
│   └── services/
│       ├── business_logic.go    # Core business logic (external APIs, databases)
│       └── business_logic_test.go
├── tests/
│   ├── integration/
│   │   └── server_test.go       # Integration tests - REQUIRED (different package)
│   └── testdata/
│       └── fixtures.json        # Test fixtures
├── configs/
│   └── config.yaml              # Configuration file
├── go.mod
├── go.sum
├── README.md
└── Dockerfile
```

**Structure Rules:**

1. **ONE tool per file** - No exceptions. Each tool gets its own file named after the tool.
2. **ONE test file per implementation file** - `search.go` → `search_test.go` in the SAME directory.
3. **Register pattern** - Each feature directory MUST have a `register.go` that exports a single `Register()` function.
4. **Unexported handlers** - All tool/resource/prompt handlers MUST be unexported (lowercase).
5. **No pkg/ directory** - Everything is internal to your server.
6. **Separate business logic** - Keep MCP handler code separate from your core business logic in `services/`.

**Test File Rules:**

1. **Unit tests MUST be in the same package** - `package tools`, NOT `package tools_test`
2. **Test files MUST be next to implementation** - Same directory as the code they test
3. **Integration tests MUST be in separate directory** - `tests/integration/` with `package integration_test`
4. **Test file naming MUST match** - `search.go` → `search_test.go`

### Example: Multi-Feature Server Structure

```go
// cmd/server/main.go
package main

import (
    "context"
    "log"
    "github.com/modelcontextprotocol/go-sdk/mcp"
    "myproject/internal/tools"
    "myproject/internal/resources"
    "myproject/internal/prompts"
)

func main() {
    ctx := context.Background()

    server := mcp.NewServer(
        &mcp.Implementation{
            Name:    "myserver",
            Version: "1.0.0",
        },
        nil,
    )

    // Register features from separate packages
    tools.Register(server)
    resources.Register(server)
    prompts.Register(server)

    // Run server
    if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
        log.Fatal(err)
    }
}
```

**One Tool Per File Pattern (with tests in same package):**

```go
// internal/tools/register.go
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// Register all tools with the server
func Register(server *mcp.Server) {
    registerSearchTool(server)
    registerAnalyzeTool(server)
    registerCalculateTool(server)
}
```

**Example: Complete Tool with Test**

```go
// internal/tools/search.go
package tools

import (
    "context"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

type SearchInput struct {
    Query string `json:"query" jsonschema:"required,description=Search query"`
}

type SearchOutput struct {
    Results []string `json:"results" jsonschema:"description=Search results"`
}

// unexported - only accessible within package
func registerSearchTool(server *mcp.Server) {
    mcp.AddTool(server, &mcp.Tool{
        Name:        "search",
        Description: "Search for information",
    }, searchHandler)
}

// unexported - only accessible within package
func searchHandler(ctx context.Context, req *mcp.CallToolRequest, input SearchInput) (
    *mcp.CallToolResult, SearchOutput, error,
) {
    results := performSearch(input.Query)
    return nil, SearchOutput{Results: results}, nil
}

// unexported helper
func performSearch(query string) []string {
    // Implementation
    return []string{"result1", "result2"}
}
```

```go
// internal/tools/search_test.go
package tools  // REQUIRED: Same package as search.go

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
        want    int  // number of results
        wantErr bool
    }{
        {
            name:    "valid search",
            input:   SearchInput{Query: "test"},
            want:    2,
            wantErr: false,
        },
        {
            name:    "empty query",
            input:   SearchInput{Query: ""},
            want:    0,
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Can call unexported searchHandler because we're in same package
            result, output, err := searchHandler(ctx, nil, tt.input)

            if tt.wantErr {
                require.Error(t, err)
                return
            }

            require.NoError(t, err)
            assert.Len(t, output.Results, tt.want)
        })
    }
}

// Can test unexported helper functions too
func TestPerformSearch(t *testing.T) {
    results := performSearch("test")
    assert.NotEmpty(t, results)
}
```

Now continue with the other tools following the same pattern:

```go
// internal/tools/analyze.go
package tools

import (
    "context"
    "fmt"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

type AnalyzeInput struct {
    Data string `json:"data" jsonschema:"required,description=Data to analyze"`
    Type string `json:"type" jsonschema:"enum=sentiment|keywords|summary,description=Analysis type"`
}

type AnalyzeOutput struct {
    Analysis string            `json:"analysis" jsonschema:"description=Analysis result"`
    Metadata map[string]any    `json:"metadata,omitempty" jsonschema:"description=Additional metadata"`
}

func registerAnalyzeTool(server *mcp.Server) {
    mcp.AddTool(server, &mcp.Tool{
        Name:        "analyze",
        Description: "Analyze text data using various methods",
    }, analyzeHandler)
}

func analyzeHandler(ctx context.Context, req *mcp.CallToolRequest, input AnalyzeInput) (
    *mcp.CallToolResult, AnalyzeOutput, error,
) {
    var result string
    var metadata map[string]any

    switch input.Type {
    case "sentiment":
        result, metadata = analyzeSentiment(input.Data)
    case "keywords":
        result, metadata = extractKeywords(input.Data)
    case "summary":
        result, metadata = summarizeText(input.Data)
    default:
        return nil, AnalyzeOutput{}, fmt.Errorf("unknown analysis type: %s", input.Type)
    }

    return nil, AnalyzeOutput{
        Analysis: result,
        Metadata: metadata,
    }, nil
}

func analyzeSentiment(data string) (string, map[string]any) {
    // Your sentiment analysis logic
    return "positive", map[string]any{"confidence": 0.95}
}

func extractKeywords(data string) (string, map[string]any) {
    // Your keyword extraction logic
    return "keyword1, keyword2", map[string]any{"count": 2}
}

func summarizeText(data string) (string, map[string]any) {
    // Your summarization logic
    return "Summary of the text", map[string]any{"length": 100}
}
```

```go
// internal/tools/calculate.go
package tools

import (
    "context"
    "fmt"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

type CalculateInput struct {
    Operation string  `json:"operation" jsonschema:"enum=add|subtract|multiply|divide,description=Mathematical operation"`
    A         float64 `json:"a" jsonschema:"required,description=First operand"`
    B         float64 `json:"b" jsonschema:"required,description=Second operand"`
}

type CalculateOutput struct {
    Result float64 `json:"result" jsonschema:"description=Calculation result"`
}

func registerCalculateTool(server *mcp.Server) {
    mcp.AddTool(server, &mcp.Tool{
        Name:        "calculate",
        Description: "Perform basic arithmetic operations",
    }, calculateHandler)
}

func calculateHandler(ctx context.Context, req *mcp.CallToolRequest, input CalculateInput) (
    *mcp.CallToolResult, CalculateOutput, error,
) {
    var result float64

    switch input.Operation {
    case "add":
        result = input.A + input.B
    case "subtract":
        result = input.A - input.B
    case "multiply":
        result = input.A * input.B
    case "divide":
        if input.B == 0 {
            return nil, CalculateOutput{}, fmt.Errorf("division by zero")
        }
        result = input.A / input.B
    default:
        return nil, CalculateOutput{}, fmt.Errorf("unknown operation: %s", input.Operation)
    }

    return nil, CalculateOutput{Result: result}, nil
}
```

**Same Pattern for Resources:**

```go
// internal/resources/register.go
package resources

import "github.com/modelcontextprotocol/go-sdk/mcp"

func Register(server *mcp.Server) {
    registerFileResources(server)
    registerDatabaseResources(server)
}
```

```go
// internal/resources/files.go
package resources

import (
    "context"
    "os"
    "path/filepath"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerFileResources(server *mcp.Server) {
    // Register template for file system access
    server.AddResourceTemplate(
        &mcp.ResourceTemplate{
            URITemplate: "file:///{path}",
            Name:        "File System",
            Description: "Access local files",
        },
        fileResourceHandler,
    )
}

func fileResourceHandler(ctx context.Context, req *mcp.ReadResourceRequest) (
    *mcp.ReadResourceResult, error,
) {
    uri := req.Params.URI
    path := uri[7:] // strip "file://"

    // Security: validate path
    cleanPath := filepath.Clean(path)
    // Add additional validation as needed

    content, err := os.ReadFile(cleanPath)
    if err != nil {
        return nil, mcp.ResourceNotFoundError(uri)
    }

    return &mcp.ReadResourceResult{
        Contents: []*mcp.ResourceContents{{
            URI:      uri,
            Text:     string(content),
            MIMEType: detectMIMEType(cleanPath),
        }},
    }, nil
}

func detectMIMEType(path string) string {
    // Simple MIME type detection
    ext := filepath.Ext(path)
    switch ext {
    case ".json":
        return "application/json"
    case ".xml":
        return "application/xml"
    case ".html":
        return "text/html"
    default:
        return "text/plain"
    }
}
```

**Same Pattern for Prompts:**

```go
// internal/prompts/register.go
package prompts

import "github.com/modelcontextprotocol/go-sdk/mcp"

func Register(server *mcp.Server) {
    registerGreetPrompt(server)
    registerSummarizePrompt(server)
}
```

```go
// internal/prompts/greet.go
package prompts

import (
    "context"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerGreetPrompt(server *mcp.Server) {
    server.AddPrompt(
        &mcp.Prompt{
            Name:        "greet",
            Description: "Generate a personalized greeting",
            Arguments: []*mcp.PromptArgument{
                {
                    Name:        "name",
                    Description: "Person's name",
                    Required:    true,
                },
                {
                    Name:        "style",
                    Description: "Greeting style: formal, casual, or friendly",
                    Required:    false,
                },
            },
        },
        greetPromptHandler,
    )
}

func greetPromptHandler(ctx context.Context, req *mcp.GetPromptRequest) (
    *mcp.GetPromptResult, error,
) {
    name := req.Params.Arguments["name"]
    style := req.Params.Arguments["style"]
    if style == "" {
        style = "friendly"
    }

    var greeting string
    switch style {
    case "formal":
        greeting = "Good day, " + name + ". How may I assist you?"
    case "casual":
        greeting = "Hey " + name + "! What's up?"
    case "friendly":
        greeting = "Hello " + name + "! Nice to see you."
    default:
        greeting = "Hello " + name
    }

    return &mcp.GetPromptResult{
        Description: "Personalized greeting",
        Messages: []*mcp.PromptMessage{
            {
                Role:    "user",
                Content: &mcp.TextContent{Text: greeting},
            },
        },
    }, nil
}
```

### Configuration Management

**You MUST use configuration files for environment-specific settings:**

```go
// internal/config/config.go
package config

import (
    "fmt"
    "os"
    "gopkg.in/yaml.v3"
)

type Config struct {
    Server struct {
        Name    string `yaml:"name"`
        Version string `yaml:"version"`
        Port    int    `yaml:"port"`
    } `yaml:"server"`

    Features struct {
        EnableTools     bool `yaml:"enable_tools"`
        EnableResources bool `yaml:"enable_resources"`
    } `yaml:"features"`

    // REQUIRED: Environment-specific settings
    Environment string `yaml:"environment"` // dev, staging, production
}

func Load(path string) (*Config, error) {
    // REQUIRED: Check file exists
    if _, err := os.Stat(path); err != nil {
        return nil, fmt.Errorf("config file not found: %w", err)
    }

    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("failed to read config: %w", err)
    }

    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, fmt.Errorf("failed to parse config: %w", err)
    }

    // REQUIRED: Validate config
    if err := cfg.Validate(); err != nil {
        return nil, fmt.Errorf("invalid config: %w", err)
    }

    return &cfg, nil
}

// REQUIRED: Validation method
func (c *Config) Validate() error {
    if c.Server.Name == "" {
        return fmt.Errorf("server.name is required")
    }
    if c.Server.Port < 1 || c.Server.Port > 65535 {
        return fmt.Errorf("server.port must be between 1 and 65535")
    }
    return nil
}
```

**Configuration Rules:**
1. **MUST use config files** - No hardcoded values in code
2. **MUST validate configuration** on load
3. **MUST support multiple environments** (dev, staging, production)
4. **MUST use environment variables** for secrets (API keys, passwords)
5. **NEVER commit secrets** to version control

---

## Best Practices

### 1. Code Organization

**Separate each tool/resource/prompt into its own file:**

This pattern provides several benefits:
- **Maintainability**: Easy to locate and modify specific features
- **Testability**: Test each tool independently
- **Collaboration**: Multiple developers can work on different features without conflicts
- **Discoverability**: Clear structure makes onboarding easier

```go
// ✓ Good: One tool per file with clear naming
internal/tools/
├── register.go          // Central registration
├── search.go           // Search tool
├── analyze.go          // Analyze tool
└── calculate.go        // Calculate tool

// ✗ Bad: All tools in one file
internal/handlers/
└── tools.go            // 1000+ lines of all tools
```

**Use unexported registration functions:**

Keep implementation details private and expose only through the `Register()` function:

```go
// Each tool file has:
func registerToolName(server *mcp.Server) {  // unexported
    mcp.AddTool(server, ...)
}

// Only register.go is the public API:
func Register(server *mcp.Server) {          // exported
    registerToolName1(server)
    registerToolName2(server)
}
```

**Why This Pattern is Mandatory:**
- Makes codebase navigable - any developer can find a tool in seconds
- Enables independent testing - test each tool without loading entire codebase
- Prevents merge conflicts - multiple developers work on different tools
- Enforces modularity - each tool is self-contained with its types and logic

**Naming Conventions (REQUIRED):**

```go
// Tool files: lowercase, match tool name
internal/tools/
├── search.go        // tool name: "search"
├── analyze_data.go  // tool name: "analyze_data" (use underscore in filename)
└── calculate.go     // tool name: "calculate"

// Function names: match tool name with proper casing
func registerSearchTool(server *mcp.Server)           // registration function
func searchHandler(ctx, req, input) (...)            // handler function
type SearchInput struct { ... }                       // input type
type SearchOutput struct { ... }                      // output type

// Resource files: plural, describe resource type
internal/resources/
├── files.go         // file:/// resources
├── databases.go     // db:// resources
└── apis.go          // api:// resources

// Prompt files: describe prompt purpose
internal/prompts/
├── greet.go         // greeting prompts
├── summarize.go     // summarization prompts
└── translate.go     // translation prompts
```

**Naming Rules:**
1. **File names MUST be lowercase** with underscores for multi-word names
2. **Function names MUST be camelCase** and unexported (lowercase first letter)
3. **Type names MUST be PascalCase** (uppercase first letter)
4. **Tool names MUST match** file names (calculate.go → tool "calculate")
5. **Use descriptive names** - searchUser is better than search, analyzeData is better than analyze

**Conditional Registration (Optional):**

If you need feature flags, you MAY pass configuration to Register():

```go
// internal/tools/register.go
package tools

import (
    "github.com/modelcontextprotocol/go-sdk/mcp"
    "myproject/internal/config"
)

func Register(server *mcp.Server, cfg *config.Config) {
    // Always register core tools
    registerSearchTool(server)
    registerCalculateTool(server)

    // Conditionally register based on config
    if cfg.Features.EnableAdvancedAnalysis {
        registerAnalyzeTool(server)
    }
}
```

### 2. Error Handling

**You MUST return descriptive errors that include context:**

```go
func MyTool(ctx context.Context, req *mcp.CallToolRequest, input MyInput) (
    *mcp.CallToolResult, MyOutput, error,
) {
    // ALWAYS validate inputs first
    if input.Value < 0 {
        // REQUIRED: Include the invalid value in error message
        return nil, MyOutput{}, fmt.Errorf("value must be non-negative: %d", input.Value)
    }

    result, err := externalAPI.Call()
    if err != nil {
        // REQUIRED: Wrap errors with %w to preserve error chain
        return nil, MyOutput{}, fmt.Errorf("external API call failed: %w", err)
    }

    return nil, MyOutput{Result: result}, nil
}
```

**Error Handling Rules:**
1. **NEVER swallow errors** - Always return or log them
2. **ALWAYS use %w** when wrapping errors to preserve the error chain
3. **ALWAYS validate inputs** before performing operations
4. **Include context** in error messages (what failed, why, with what values)

### 3. Context Usage

**You MUST respect context cancellation in all handlers:**

```go
func LongRunningTool(ctx context.Context, req *mcp.CallToolRequest, input Input) (
    *mcp.CallToolResult, Output, error,
) {
    // REQUIRED: Check context before expensive operations
    select {
    case <-ctx.Done():
        return nil, Output{}, ctx.Err()
    default:
    }

    // REQUIRED: ALWAYS pass context to downstream calls
    result, err := database.QueryContext(ctx, "SELECT ...")
    if err != nil {
        return nil, Output{}, fmt.Errorf("database query failed: %w", err)
    }

    // For loops, check context periodically
    for i := 0; i < 1000; i++ {
        if i%100 == 0 {
            if ctx.Err() != nil {
                return nil, Output{}, ctx.Err()
            }
        }
        // Process item
    }

    return nil, Output{Data: result}, nil
}
```

**Context Rules:**
1. **ALWAYS pass ctx** as the first argument to all downstream calls
2. **NEVER ignore ctx** - respect cancellation to enable client-side timeouts
3. **Check ctx.Done()** before expensive operations in long-running handlers
4. **In loops**, check context every N iterations (e.g., every 100 iterations)

### 4. Progress Reporting

```go
func ProcessTool(ctx context.Context, req *mcp.CallToolRequest, input ProcessInput) (
    *mcp.CallToolResult, ProcessOutput, error,
) {
    token := req.Params.GetProgressToken()

    for i := 0; i < input.Steps; i++ {
        // Report progress if token provided
        if token != nil {
            req.Session.NotifyProgress(ctx, &mcp.ProgressNotificationParams{
                ProgressToken: token,
                Progress:      float64(i),
                Total:         float64(input.Steps),
                Message:       fmt.Sprintf("Processing step %d/%d", i+1, input.Steps),
            })
        }

        // Do work
        processStep(i)
    }

    return nil, ProcessOutput{}, nil
}
```

### 5. Resource URI Design

**You MUST use consistent, hierarchical URI patterns:**

```
✓ REQUIRED Format:
  scheme://path/to/resource

  Examples:
  file:///path/to/file.txt
  db://users/123
  api://v1/resources/456
  config://server/settings

✗ FORBIDDEN:
  file123                    // Missing scheme
  get_user_123              // Not hierarchical
  resource-456-data         // Not a valid URI
  /path/to/file             // Missing scheme
```

**URI Design Rules:**
1. **ALWAYS use a scheme** (file://, db://, api://, etc.)
2. **Use hierarchical paths** with slashes (/)
3. **Be consistent** - use the same scheme for similar resources
4. **Include resource ID** at the end of the path when appropriate
5. **Use template URIs** for patterns: `file:///{path}`, `db://users/{id}`

### 6. Schema Design

**You MUST provide complete, descriptive schemas with jsonschema tags:**

```go
type WellDocumentedInput struct {
    // REQUIRED: All fields must have json and jsonschema tags
    UserID string `json:"user_id" jsonschema:"required,description=Unique identifier for the user"`

    // REQUIRED: Optional fields must use omitempty and indicate default behavior
    Limit int `json:"limit,omitempty" jsonschema:"description=Maximum results to return (default: 10),minimum=1,maximum=100"`

    // REQUIRED: Enums must list all valid values
    SortOrder string `json:"sort_order,omitempty" jsonschema:"enum=asc|desc,description=Sort order: asc or desc (default: asc)"`

    // REQUIRED: Describe what the field contains, not just its name
    Email string `json:"email" jsonschema:"required,format=email,description=User's email address for notifications"`
}
```

**Schema Rules:**
1. **ALWAYS include jsonschema tags** on every field with descriptions
2. **ALWAYS specify required** for mandatory fields
3. **ALWAYS use omitempty** for optional fields
4. **ALWAYS document defaults** in the description
5. **ALWAYS use validation** (minimum, maximum, format, enum) where applicable
6. **Write descriptions** that explain purpose, not just repeat the field name

### 7. Security

**You MUST validate and sanitize ALL inputs:**

```go
func SecureTool(ctx context.Context, req *mcp.CallToolRequest, input Input) (
    *mcp.CallToolResult, Output, error,
) {
    // REQUIRED: Validate all inputs
    if input.UserID == "" {
        return nil, Output{}, fmt.Errorf("user_id is required")
    }
    if input.Limit < 1 || input.Limit > 100 {
        return nil, Output{}, fmt.Errorf("limit must be between 1 and 100")
    }

    // REQUIRED: Sanitize file paths to prevent path traversal
    cleanPath := filepath.Clean(input.Path)
    if !strings.HasPrefix(cleanPath, allowedBasePath) {
        return nil, Output{}, fmt.Errorf("access denied: path outside allowed directory")
    }

    // REQUIRED: ALWAYS use parameterized queries (NEVER string concatenation)
    result, err := db.QueryContext(ctx,
        "SELECT * FROM users WHERE id = ?",  // Good
        input.UserID,
    )
    // FORBIDDEN: "SELECT * FROM users WHERE id = '" + input.UserID + "'"

    return nil, Output{Result: result}, nil
}
```

**Resource Access Control (REQUIRED for production):**

```go
func ResourceHandler(ctx context.Context, req *mcp.ReadResourceRequest) (
    *mcp.ReadResourceResult, error,
) {
    // REQUIRED: Check authentication
    tokenInfo := req.Extra.TokenInfo
    if tokenInfo == nil {
        return nil, fmt.Errorf("unauthorized: no authentication token")
    }

    // REQUIRED: Verify authorization scopes
    if !hasScope(tokenInfo.Scopes, "read:resources") {
        return nil, fmt.Errorf("forbidden: insufficient permissions")
    }

    // REQUIRED: Validate resource URI
    uri := req.Params.URI
    if !isValidResourceURI(uri) {
        return nil, fmt.Errorf("invalid resource URI")
    }

    // Proceed with resource access
    return &mcp.ReadResourceResult{...}, nil
}
```

**Security Rules (NON-NEGOTIABLE):**
1. **NEVER trust client input** - Always validate and sanitize
2. **NEVER use string concatenation** for SQL queries - Use parameterized queries
3. **ALWAYS sanitize file paths** - Use filepath.Clean() and check for path traversal
4. **ALWAYS implement authentication** for production servers
5. **ALWAYS check authorization** before accessing sensitive resources
6. **NEVER return sensitive data** in error messages (no stack traces, paths, etc.)
7. **ALWAYS use TLS** for HTTP transports in production

### 8. Graceful Shutdown

**You MUST implement graceful shutdown for production servers:**

```go
func main() {
    // REQUIRED: Create cancellable context
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // REQUIRED: Handle SIGINT and SIGTERM
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

    // Create and configure server
    server := mcp.NewServer(&mcp.Implementation{Name: "myserver"}, nil)
    // Register tools, resources, prompts...

    // REQUIRED: Run server in goroutine
    errChan := make(chan error, 1)
    go func() {
        errChan <- server.Run(ctx, &mcp.StdioTransport{})
    }()

    // REQUIRED: Wait for signal or error
    select {
    case sig := <-sigChan:
        log.Printf("Received signal %v, shutting down gracefully...", sig)
        cancel() // Cancel context to stop server

        // REQUIRED: Wait for server to finish with timeout
        select {
        case <-errChan:
            log.Println("Server shut down successfully")
        case <-time.After(30 * time.Second):
            log.Println("Shutdown timeout exceeded, forcing exit")
        }

    case err := <-errChan:
        if err != nil {
            log.Fatalf("Server error: %v", err)
        }
    }
}
```

**Shutdown Rules:**
1. **ALWAYS handle SIGINT and SIGTERM** for container compatibility
2. **ALWAYS use context cancellation** to propagate shutdown
3. **ALWAYS wait for server to finish** before exiting
4. **ALWAYS set a shutdown timeout** (e.g., 30 seconds) to prevent hanging
5. **Log shutdown events** for debugging

---

## Advanced Features

### 1. OAuth and Authorization

**Server-side bearer token verification:**

```go
import "github.com/modelcontextprotocol/go-sdk/auth"

// Create token verifier (JWT example)
verifier := &auth.JWTVerifier{
    KeySet: jwks, // Your JWKS
}

// Create MCP handler
server := mcp.NewServer(&mcp.Implementation{Name: "secure-server"}, nil)
mcpHandler := mcp.NewStreamableHTTPHandler(
    func(r *http.Request) *mcp.Server { return server },
    nil,
)

// Wrap with auth middleware
authHandler := auth.RequireBearerToken(
    mcpHandler,
    verifier,
    &auth.RequireBearerTokenOptions{
        Scopes:              []string{"mcp:read", "mcp:write"},
        ResourceMetadataURL: "https://auth.example.com/.well-known/oauth-protected-resource",
    },
)

http.ListenAndServe(":8080", authHandler)
```

**Access token info in handlers:**
```go
func ProtectedTool(ctx context.Context, req *mcp.CallToolRequest, input Input) (
    *mcp.CallToolResult, Output, error,
) {
    tokenInfo := req.Extra.TokenInfo
    if tokenInfo == nil {
        return nil, Output{}, fmt.Errorf("no token info")
    }

    userID := tokenInfo.Subject
    scopes := tokenInfo.Scopes

    // Use token info for authorization
    log.Printf("User %s with scopes %v", userID, scopes)

    return nil, Output{}, nil
}
```

### 2. Client Features (Sampling, Roots)

**Sampling (asking client's LLM):**
```go
// Server requests LLM capabilities from client
server := mcp.NewServer(&mcp.Implementation{Name: "server"}, nil)

func AnalyzeTool(ctx context.Context, req *mcp.CallToolRequest, input Input) (
    *mcp.CallToolResult, Output, error,
) {
    // Ask client to generate text
    result, err := req.Session.CreateMessage(ctx, &mcp.CreateMessageParams{
        Messages: []*mcp.SamplingMessage{
            {
                Role:    "user",
                Content: &mcp.TextContent{Text: "Analyze this data: " + input.Data},
            },
        },
        MaxTokens: 1000,
    })

    if err != nil {
        return nil, Output{}, err
    }

    return nil, Output{Analysis: result.Content.(*mcp.TextContent).Text}, nil
}
```

**Using roots from client:**
```go
server := mcp.NewServer(
    &mcp.Implementation{Name: "server"},
    &mcp.ServerOptions{
        InitializedHandler: func(ctx context.Context, req *mcp.InitializedRequest) {
            // Query client's root directories
            roots, err := req.Session.ListRoots(ctx, nil)
            if err != nil {
                log.Printf("Failed to get roots: %v", err)
                return
            }

            for _, root := range roots.Roots {
                log.Printf("Client root: %s", root.URI)
            }
        },
    },
)
```

### 3. Multiple Transports

Support both stdio and HTTP:

```go
func main() {
    server := mcp.NewServer(&mcp.Implementation{Name: "hybrid"}, nil)
    // Add features...

    mode := os.Getenv("MCP_MODE")

    switch mode {
    case "http":
        handler := mcp.NewStreamableHTTPHandler(
            func(r *http.Request) *mcp.Server { return server },
            nil,
        )
        log.Fatal(http.ListenAndServe(":8080", handler))

    default: // stdio
        if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
            log.Fatal(err)
        }
    }
}
```

### 4. Dynamic Feature Registration

```go
// Add features after initialization
server := mcp.NewServer(&mcp.Implementation{Name: "dynamic"}, &mcp.ServerOptions{
    InitializedHandler: func(ctx context.Context, req *mcp.InitializedRequest) {
        // Dynamically add tool based on client capabilities
        if req.Session.ClientCapabilities.Experimental != nil {
            mcp.AddTool(server, &mcp.Tool{Name: "experimental"}, ExperimentalTool)

            // Clients are automatically notified via notifications/tools/list_changed
        }
    },
})
```

### 5. Middleware Pattern

```go
// HTTP middleware for logging
func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()

        log.Printf("Request: %s %s", r.Method, r.URL.Path)

        next.ServeHTTP(w, r)

        log.Printf("Completed in %v", time.Since(start))
    })
}

// Apply middleware
mcpHandler := mcp.NewStreamableHTTPHandler(...)
http.Handle("/", LoggingMiddleware(mcpHandler))
```

---

## Troubleshooting

### Enable Debug Logging

**Log all JSON-RPC traffic:**
```go
var logBuffer bytes.Buffer
transport := &mcp.LoggingTransport{
    Transport: &mcp.StdioTransport{},
    Writer:    &logBuffer,
}

server.Run(ctx, transport)

// Inspect traffic
fmt.Println(logBuffer.String())
```

**HTTP traffic inspection:**
```go
handler := mcp.NewStreamableHTTPHandler(...)

loggingHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)
    r.Body = io.NopCloser(bytes.NewBuffer(body))

    log.Printf("Request: %s", string(body))
    handler.ServeHTTP(w, r)
})

http.ListenAndServe(":8080", loggingHandler)
```

### Common Issues

**Session not initialized:**
```
Error: session not initialized
Solution: Ensure client sends "notifications/initialized" after initialize
```

**Tool not found:**
```
Error: tool "mytool" not found
Solution: Register tools before connecting client, or use dynamic registration
```

**Schema validation errors:**
```
Error: validation failed
Solution: Check struct tags match JSON schema requirements
```

**Context deadline exceeded:**
```
Error: context deadline exceeded
Solution: Increase timeout or handle long operations asynchronously
```

### Using MCP Inspector

```bash
# Install inspector
npm install -g @modelcontextprotocol/inspector

# Test stdio server
mcp-inspector ./my-server

# Test HTTP server
mcp-inspector http://localhost:8080
```

### Filing Bug Reports

Include:
1. SDK version (`go list -m github.com/modelcontextprotocol/go-sdk`)
2. Go version (`go version`)
3. JSON-RPC logs (use `LoggingTransport`)
4. Minimal reproduction code
5. Expected vs actual behavior

File at: https://github.com/modelcontextprotocol/go-sdk/issues

---

## Additional Resources

- [MCP Specification](https://modelcontextprotocol.io/specification/2025-06-18)
- [Go SDK Documentation](https://pkg.go.dev/github.com/modelcontextprotocol/go-sdk)
- [Example Servers](https://github.com/modelcontextprotocol/go-sdk/tree/main/examples/server)
- [GitHub Repository](https://github.com/modelcontextprotocol/go-sdk)
- [Contributing Guide](https://github.com/modelcontextprotocol/go-sdk/blob/main/CONTRIBUTING.md)

---

## Quick Reference

### Server Creation
```go
server := mcp.NewServer(&mcp.Implementation{Name: "name", Version: "1.0.0"}, nil)
```

### Tool Registration
```go
mcp.AddTool(server, &mcp.Tool{Name: "tool"}, handler)
```

### Resource Registration
```go
server.AddResource(&mcp.Resource{URI: "uri"}, handler)
server.AddResourceTemplate(&mcp.ResourceTemplate{URITemplate: "pattern"}, handler)
```

### Prompt Registration
```go
server.AddPrompt(&mcp.Prompt{Name: "prompt"}, handler)
```

### Run Server
```go
// Stdio
server.Run(ctx, &mcp.StdioTransport{})

// HTTP
handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server { return server }, nil)
http.ListenAndServe(":8080", handler)
```

### Testing
```go
t1, t2 := mcp.NewInMemoryTransports()
server.Connect(ctx, t1, nil)
client.Connect(ctx, t2, nil)
```
