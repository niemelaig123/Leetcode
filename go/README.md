# Go Solutions

Algorithm and data structure solutions implemented in Go.

## Requirements

- Go 1.21 or higher

## Running Solutions

### Run all tests
```bash
go test ./...
```

### Run tests with verbose output
```bash
go test -v ./...
```

### Run tests for a specific category
```bash
go test ./arrays/...
```

### Run a specific problem's tests
```bash
cd arrays/mergeSortedArray
go test
```

### Run a specific solution
```bash
cd arrays/mergeSortedArray
go run main.go
```

## Project Structure

```
go/
├── go.work               # Go workspace file
└── [categories]/
    └── [problem]/
        ├── go.mod
        ├── main.go
        └── main_test.go
```

Each problem is a separate Go module with:
- `go.mod` - Module definition
- `main.go` - Solution implementation
- `main_test.go` - Test suite

## Common Commands

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with detailed coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run tests with race detection
go test -race ./...

# Run benchmarks
go test -bench=. ./...

# Run specific test
go test -run TestRemoveElement ./arrays/removeElement

# Format code
go fmt ./...

# Vet code for issues
go vet ./...

# Tidy dependencies
go mod tidy

# Build all solutions
go build ./...
```

## Adding New Solutions

1. Create the problem directory:
```bash
mkdir -p arrays/newproblem
cd arrays/newproblem
```

2. Initialize the module:
```bash
go mod init newproblem
```

3. Create `main.go` and `main_test.go`

4. Run tests:
```bash
go test
```

## Testing Best Practices

- Use table-driven tests for multiple test cases
- Use `t.Run()` for subtests
- Use `testing.Short()` for quick tests
- Use benchmarks for performance testing
- Test edge cases thoroughly
