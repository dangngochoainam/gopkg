# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Purpose

`github.com/dangngochoainam/gopkg` is a self-contained shared utility library for Go microservices. Each package is independent and designed to be imported by other projects. Consuming projects import helpers like `github.com/dangngochoainam/gopkg/gormhelper`, `github.com/dangngochoainam/gopkg/loghelper`, etc.

## Consuming this module

The module can be imported directly once published to GitHub. For local development, add a `replace` directive in `go.mod`:

```go
require github.com/dangngochoainam/gopkg v0.0.0

replace github.com/dangngochoainam/gopkg => ../gopkg
```

## Commands

```bash
# Check (lint config in .golangci.yml; pre-existing lint issues listed in NOTES.md)
make fmt                     # fix formatting: gofmt + goimports
make lint                    # golangci-lint v2.14.0, fails only on issues new vs origin/master
make build                   # go build ./... (verifies compilation of all packages)
make verify                  # lint + build, no tests

# Tests
make test                    # go test ./...
make test-pkg PKG=httpclienthelper
go test ./httpclienthelper/... -run TestHttpClientHelper_Get   # a single test

# Tidy dependencies
make mod                     # go mod tidy && go mod vendor
```

## Architecture

### Package Conventions

Every helper follows one of two patterns:

1. **Constructor + functional options** — configuration is passed through `With*()` option functions:
   ```go
   client := httpclienthelper.NewHttpClientHelper(
       httpclienthelper.WithBaseURL("https://api.example.com"),
       httpclienthelper.WithRetryConfig(...),
   )
   ```

2. **Interface + concrete implementation** — each helper exposes an interface for testability; the constructor returns the interface, not the concrete type.

