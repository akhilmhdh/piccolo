# Piccolo Example

This is an example Go module demonstrating how to use `piccolo` as a go tool.

## Structure

```
example/
├── go.mod                      # Module with piccolo as a tool
├── main.go                     # Example application
├── api/
│   └── interfaces.go           # Interfaces with piccolo directives
└── internal/
    ├── service/
    │   ├── user_service.go     # UserService with methods
    │   ├── order_service.go    # OrderService with methods
    │   └── product_service.go  # ProductService with methods
    └── types/
        └── types.go            # Shared types
```

## Usage

### 1. Generate interfaces

```bash
cd example
go tool piccolo gen
```

### 2. Build the project

```bash
go build ./...
```

### 3. Run the application

```bash
go run .
```

## How it works

The `api/interfaces.go` file contains interfaces with piccolo comment directives:

```go
// piccolo: package internal/service
// piccolo: struct UserService
// piccolo: method GetUser, GetUserByEmail
// piccolo: method CreateUser, DeleteUser
type UserRepository interface {
    // piccolo:start
    // piccolo:end
}
```

Running `go tool piccolo gen` will:
1. Find the `UserService` struct in `internal/service`
2. Extract the specified method signatures
3. Inject them between the `// piccolo:start` and `// piccolo:end` markers

## Directives Reference

| Directive | Description | Example |
|-----------|-------------|---------|
| `piccolo: package <path>` | Package path relative to module | `piccolo: package internal/service` |
| `piccolo: struct <names>` | Comma-separated struct names | `piccolo: struct UserService, OrderService` |
| `piccolo: method <names>` | Comma-separated method names | `piccolo: method GetUser, CreateUser` |
| `piccolo: import-alias <orig> <alias>` | Replace package prefix in types | `piccolo: import-alias types mytypes` |
| `piccolo:start` / `piccolo:end` | Markers for generated code region | (inside interface body) |
