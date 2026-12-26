# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Purpose

`github.com/dangngochoainam/gopkg` is a self-contained shared utility library for Go microservices. Each package is independent and designed to be imported by other projects. Consuming projects import helpers like `github.com/dangngochoainam/gopkg/gormhelper`, `github.com/dangngochoainam/gopkg/loghelper`, etc.

## Consuming this module

Consumers pin a semver git tag: `go get github.com/dangngochoainam/gopkg@<tag>`. While on `v0.x`, a breaking change bumps the minor version. Never move or recreate a pushed tag; publish a new one.

To work on `gopkg` and a service together without releasing, use the `go.work` that the workspace's `scripts/task-start.sh` generates in `worktrees/<task>/`. Never commit a `go.work`.

## Commands

```bash
# Check (lint config in .golangci.yml)
make fmt                     # fix formatting: gofmt + goimports
make lint                    # golangci-lint v2.14.0, whole repo
make build                   # go build ./... (verifies compilation of all packages)
make verify                  # lint + build, no tests

# Tests
make test                    # go test ./...
make test-pkg PKG=httpclienthelper
go test ./httpclienthelper/... -run TestHttpClientHelper_Get   # a single test

# Tidy dependencies
make mod                     # go mod tidy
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

