# AGENTS.md - Agent Coding Guidelines for OCI Backend

This file provides guidelines and instructions for autonomous coding agents working on this OCI Registry Viewer backend.

---

## 1. Build, Lint, and Test Commands

### Running Tests

```bash
# Run all unit tests (short mode - skips integration tests)
go test ./... -v -short

# Run all tests including integration tests
go test ./... -v

# Run tests for a specific package
go test ./internal/oci/registry -v

# Run a single test
go test -v -run TestGetTree ./api/handlers/

# Run integration tests only
go test ./integration/... -v

# Run with coverage
go test -cover ./...
```

### Building

```bash
# Build the application
go build -o oci-backend ./cmd/

# Build for different platforms
GOOS=linux GOARCH=amd64 go build -o oci-backend-linux ./cmd/
```

### Code Quality

```bash
# Format code (gofmt)
go fmt ./...

# Run go vet
go vet ./...

# Full check
go vet ./... && go build ./...
```

---

## 2. Project Structure

```
backend/
├── cmd/                    # Application entry point
├── api/handlers/          # HTTP handlers
├── internal/
│   ├── config/            # Configuration
│   └── oci/
│       ├── auth/          # Authentication (SSO support)
│       └── registry/      # OCI Registry client
└── integration/           # Integration tests
```

---

## 3. Code Style Guidelines

### Imports

- Use `go fmt` or configure IDE to organize imports automatically
- Group imports: standard library, external packages, internal packages
- Example:
  ```go
  import (
      "context"
      "fmt"
      "net/http"

      "github.com/gorilla/mux"
      
      "oci-backend/internal/oci/auth"
      "oci-backend/internal/oci/registry"
  )
  ```

### Formatting

- Use `gofmt` for all code
- Indent with tabs, not spaces
- Maximum line length: 120 characters
- Leave one blank line between functions

### Naming Conventions

- **Packages**: lowercase, short, descriptive (e.g., `registry`, `auth`)
- **Types**: PascalCase (e.g., `RepositoryNode`, `LayersResponse`)
- **Variables**: camelCase (e.g., `repoPath`, `pageSize`)
- **Constants**: PascalCase for exported, camelCase for private
- **Interfaces**: end with `er` (e.g., `RegistryInterface`, `Authenticator`)
- **Files**: lowercase with underscores for tests: `handlers_test.go`

### Error Handling

- Return errors with context using `fmt.Errorf("failed to ...: %w", err)`
- Never silently ignore errors with `_`
- Handle errors at the appropriate level
- Example:
  ```go
  if err != nil {
      return nil, fmt.Errorf("failed to list repositories: %w", err)
  }
  ```

### Context Usage

- Always pass `context.Context` as first parameter for operations that may timeout
- Use `r.Context()` in HTTP handlers
- Example:
  ```go
  func (h *Handler) GetTree(w http.ResponseWriter, r *http.Request) {
      tree, err := h.registry.ListRepositories(r.Context(), page, pageSize)
      // ...
  }
  ```

### JSON Serialization

- Use explicit JSON tags for all exported fields
- Use `omitempty` for optional fields
- Example:
  ```go
  type RepositoryNode struct {
      Name      string   `json:"name"`
      Type      string   `json:"type"`
      RepoCount int      `json:"repo_count,omitempty"`
  }
  ```

### Testing

- Write tests in `*_test.go` files alongside source code
- Use table-driven tests for multiple test cases
- Test both success and error paths
- Example:
  ```go
  func TestFormatBytes(t *testing.T) {
      tests := []struct {
          name     string
          bytes    int64
          expected string
      }{
          {"bytes", 500, "500 B"},
          {"kilobytes", 1024, "1.0 KB"},
      }
      for _, tt := range tests {
          t.Run(tt.name, func(t *testing.T) {
              result := formatBytes(tt.bytes)
              if result != tt.expected {
                  t.Errorf("expected %s, got %s", tt.expected, result)
              }
          })
      }
  }
  ```

### HTTP Handlers

- Return proper HTTP status codes (200, 400, 404, 500)
- Set `Content-Type: application/json` for JSON responses
- Validate required query/path parameters
- Example:
  ```go
  func (h *Handler) GetLayers(w http.ResponseWriter, r *http.Request) {
      tag := r.URL.Query().Get("tag")
      if tag == "" {
          http.Error(w, "tag is required", http.StatusBadRequest)
          return
      }
      // ...
  }
  ```

### Configuration

- Use environment variables with sensible defaults
- Use the `config` package for centralized configuration
- Never hardcode credentials or secrets

### Logging

- Use standard `log` package for simple logging
- Include context in error messages
- Avoid unnecessary logging in hot paths

---

## 4. Working with OCI Registry

### Authentication

The project supports multiple auth types via the `auth` package:
- `auth.NewBasicAuth(username, password)` - Basic Auth
- `auth.NewBearerAuth(token)` - Bearer Token
- `auth.NewSSOAuth2(config)` - OAuth2/SSO (for Authelia, Keycloak)

### Registry Client

Always use the `RegistryInterface` for dependency injection:
```go
type RegistryInterface interface {
    ListRepositories(ctx context.Context, page, pageSize int) (*TreeResponse, error)
    GetChildren(ctx context.Context, parentPath string, page, pageSize int) (*TreeResponse, error)
    ListTags(ctx context.Context, repoPath string) ([]string, error)
    GetLayers(ctx context.Context, repoPath, tag, architecture string) (*LayersResponse, error)
    GetRepositorySize(ctx context.Context, repoPath string) (int64, error)
}
```

This allows for easy testing with mocks.

---

## 5. Adding New Features

1. **Create a TODO** - List tasks in a structured way
2. **Write tests first** - Define expected behavior
3. **Implement functionality** - Keep it simple and idiomatic
4. **Run tests** - Ensure all tests pass before committing
5. **Update documentation** - Add API specs to AGENT.md if needed

---

## 6. Common Patterns

### Pagination

All list endpoints support pagination with `page` and `page_size` parameters:
- `page`: page number (default: 1)
- `page_size`: items per page (default: 20, max: 100)

Response includes: `total_count`, `page`, `page_size`, `has_next`

### Response Envelope

```go
type TreeResponse struct {
    Nodes      []RepositoryNode `json:"nodes"`
    TotalCount int             `json:"total_count"`
    Page       int             `json:"page"`
    PageSize   int             `json:"page_size"`
    HasNext    bool            `json:"has_next"`
}
```
