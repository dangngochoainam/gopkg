# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 1. Think Before Coding

**Don't assume. Don't hide confusion. Surface tradeoffs.**

Before implementing:
- State your assumptions explicitly. If uncertain, ask.
- If multiple interpretations exist, present them - don't pick silently.
- If a simpler approach exists, say so. Push back when warranted.
- If something is unclear, stop. Name what's confusing. Ask.

## 2. Simplicity First

**Minimum code that solves the problem. Nothing speculative.**

- No features beyond what was asked.
- No abstractions for single-use code.
- No "flexibility" or "configurability" that wasn't requested.
- No error handling for impossible scenarios.
- If you write 200 lines and it could be 50, rewrite it.

Ask yourself: "Would a senior engineer say this is overcomplicated?" If yes, simplify.

## 3. Surgical Changes

**Touch only what you must. Clean up only your own mess.**

When editing existing code:
- Don't "improve" adjacent code, comments, or formatting.
- Don't refactor things that aren't broken.
- Match existing style, even if you'd do it differently.
- If you notice unrelated dead code, mention it - don't delete it.

When your changes create orphans:
- Remove imports/variables/functions that YOUR changes made unused.
- Don't remove pre-existing dead code unless asked.

The test: Every changed line should trace directly to the user's request.

## 4. Goal-Driven Execution

**Define success criteria. Loop until verified.**

Transform tasks into verifiable goals:
- "Add validation" → "Write tests for invalid inputs, then make them pass"
- "Fix the bug" → "Write a test that reproduces it, then make it pass"
- "Refactor X" → "Ensure tests pass before and after"

For multi-step tasks, state a brief plan:
```
1. [Step] → verify: [check]
2. [Step] → verify: [check]
3. [Step] → verify: [check]
```

Strong success criteria let you loop independently. Weak criteria ("make it work") require constant clarification.

---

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
# Run all tests
go test ./...

# Run tests for a specific package
go test ./httpclienthelper/...

# Run a single test
go test ./httpclienthelper/... -run TestHttpClientHelper_Get

# Build (verifies compilation of all packages)
go build ./...

# Tidy dependencies
go mod tidy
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

