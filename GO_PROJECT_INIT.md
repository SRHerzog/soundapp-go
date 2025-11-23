# Go Project Initialization - Best Practices Guide

## Overview

This guide explains the best practices for initializing a Go project using modern conventions and tooling.

## Steps to Initialize a Go Project

### 1. Initialize Go Module

```bash
go mod init github.com/username/project-name
```

**Best Practices:**
- Use a full import path (e.g., `github.com/username/project-name`)
- This enables proper dependency management and makes your code importable
- The module path should reflect where the code will be hosted
- Even for private projects, use a domain-based path for consistency

### 2. Create Standard Project Structure

Go projects typically follow the [Standard Go Project Layout](https://github.com/golang-standards/project-layout):

```
soundapp-go/
├── cmd/                    # Main applications
│   └── soundapp/
│       └── main.go        # Application entry point
├── internal/              # Private application code
├── pkg/                   # Public library code
├── go.mod                 # Module definition
├── go.sum                 # Dependency checksums (auto-generated)
├── .gitignore            # Git ignore rules
└── README.md             # Project documentation
```

**Directory Purposes:**

- **`cmd/`**: Contains main packages for each executable. Each subdirectory has a `main.go` with a `main()` function
- **`internal/`**: Private code that cannot be imported by other projects. Go enforces this at compile time
- **`pkg/`**: Library code that's safe for external use. Optional - use only if you have reusable libraries
- **`api/`**: API definitions (OpenAPI/Swagger, Protocol Buffers, etc.) - add when needed
- **`configs/`**: Configuration file templates - add when needed
- **`scripts/`**: Build, install, and analysis scripts - add when needed
- **`test/`**: Additional external test apps and test data - add when needed

### 3. Create Essential Files

#### `.gitignore`

Exclude build artifacts, IDE files, and sensitive data:
```gitignore
*.exe
*.dll
*.so
*.dylib
*.test
*.out
vendor/
bin/
.env
.vscode/
.idea/
```

#### `README.md`

Include:
- Project description
- Installation instructions
- Build and run commands
- Testing instructions
- Contribution guidelines (for open source)

### 4. Best Practices for Go Projects

#### Module Management

- **Use Go Modules**: Always use `go mod` for dependency management (default since Go 1.13)
- **Vendor Dependencies (Optional)**: Run `go mod vendor` to create a local copy of dependencies
- **Keep Dependencies Updated**: Regularly run `go get -u ./...` and test
- **Commit `go.sum`**: This file ensures reproducible builds

#### Code Organization

- **Keep `main` packages small**: Move logic into internal or pkg packages
- **Use `internal` for private code**: Prevents external imports and keeps APIs clean
- **Group by feature, not type**: Organize code by domain concepts, not by "models", "controllers", etc.
- **Avoid deep nesting**: Flat is better than nested - use packages wisely

#### Naming Conventions

- **Package names**: Short, lowercase, no underscores (e.g., `httputil`, not `http_util`)
- **File names**: Lowercase with underscores for separation (e.g., `user_handler.go`)
- **Avoid stuttering**: If package is `user`, don't name types `UserUser`

#### Configuration

- **Environment Variables**: Use for deployment-specific config
- **Config Files**: Use for application defaults (JSON, YAML, TOML)
- **Flags**: Use `flag` package for CLI arguments

#### Testing

- **Test files**: Name them `*_test.go` in the same package
- **Table-driven tests**: Use test tables for multiple test cases
- **Coverage**: Run `go test -cover ./...` regularly
- **Benchmarks**: Use `*_test.go` with `Benchmark*` functions

#### Build and Release

```bash
# Local build
go build -o bin/appname ./cmd/appname

# Cross-compilation
GOOS=linux GOARCH=amd64 go build -o bin/appname-linux ./cmd/appname
GOOS=windows GOARCH=amd64 go build -o bin/appname.exe ./cmd/appname
GOOS=darwin GOARCH=amd64 go build -o bin/appname-mac ./cmd/appname

# Optimized build (smaller binary)
go build -ldflags="-s -w" -o bin/appname ./cmd/appname
```

#### Code Quality Tools

Install and use these tools:

```bash
# Linting
go install golang.org/x/lint/golint@latest
golint ./...

# Static analysis
go vet ./...

# Formatting (always run before commit)
go fmt ./...

# More comprehensive linting
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
golangci-lint run
```

### 5. Version Control

```bash
git init
git add .
git commit -m "Initial commit: Go project structure"
```

### 6. Additional Considerations

#### Documentation

- Use godoc comments on exported functions, types, and packages
- Format: Start with the item name: `// FunctionName does something`
- Run `godoc -http=:6060` to view local documentation

#### CI/CD

Set up continuous integration:
- GitHub Actions, GitLab CI, or CircleCI
- Run tests, linting, and builds on every commit
- Automate releases with version tags

#### Makefile (Optional)

Create a `Makefile` for common tasks:
```makefile
.PHONY: build test clean

build:
	go build -o bin/appname ./cmd/appname

test:
	go test -v ./...

clean:
	rm -rf bin/
```

## Summary

A well-structured Go project:
1. Uses Go modules for dependency management
2. Follows standard project layout conventions
3. Separates concerns with `cmd`, `internal`, and `pkg`
4. Includes proper documentation and testing
5. Uses standard Go tooling (`go fmt`, `go vet`, etc.)
6. Has clear build and deployment processes

This foundation makes your project maintainable, testable, and ready for collaboration.
