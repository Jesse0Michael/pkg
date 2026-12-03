# AGENTS.md

This file provides guidance to AI coding agents working with code in this repository.

## Project Overview

Go monorepo of reusable packages using Go workspaces (`go.work`). Each package has its own `go.mod` and is independently versioned via release-please.

Packages: `auth`, `boot`, `cache`, `config`, `data`, `grpc`, `http`, `logger`, `test`

## Commands

```bash
make test       # Run tests with coverage across all modules
make lint       # Run golangci-lint across all modules
make tidy       # Run go mod tidy across all modules
make generate   # Run go generate across all modules
make vuln       # Run govulncheck across all modules
```

## Architecture

**Go workspace monorepo** — each subdirectory is an independent module (`github.com/jesse0michael/pkg/<package>`, or `.../<package>/vN` once a module reaches v2). The root `go.mod` only holds linting tool dependencies.

## Before Pushing

CI (`.github/workflows/test.yaml`) runs `make tidy` and `make generate` once, fails on any diff, then runs `make lint`, `make vuln` and `make test`. Reproduce it before pushing:

1. Run `make tidy` until `git diff` is clean. One run is not enough: `go work sync` runs after `go mod tidy` and changes `go.mod` again, so the next run changes `go.sum`.
2. Run `make generate`. It can rewrite `go.work.sum`, so repeat steps 1 and 2 until neither leaves a diff.
3. Run `make lint`, `make vuln` and `make test`. CI lints as linux/amd64, which analyzes Linux-only code a macOS run skips, so on macOS also run `GOOS=linux GOARCH=amd64 $(go tool -n golangci-lint) run ./...` in each module.

## Releases

- release-please versions each module from the conventional commits that touch its path. Commit each module separately as `feat(<module>):` or `fix(<module>):`.
- Mark a breaking change with `!` and a `BREAKING CHANGE:` footer. For a module at v1 or later this bumps the major version, and Go only accepts a v2+ tag when the module path ends in `/vN`, so change `go.mod` and the README import paths in the same commit.
- Merge PRs with "Rebase and merge". Squashing gives release-please a single commit that touches every module.
- A module that uses unreleased changes from another module only builds through `go.work`. Bump its `go.mod` requirement after the dependency is released.

## Code Style

- Wrap errors with context: `fmt.Errorf("failed to do x: %w", err)`
- Structured logging with `slog`: `slog.InfoContext(ctx, "msg", "key", val)` — use `"err"` attribute for errors
- Comments explain "why", not "what"
- Dependency injection with interfaces for all services

## Testing Conventions

- **Table-driven tests**
- Use `t.Context()` for context in tests
- Use `gomock` with a `mockSetup` test case function for mocking
- Test identifiers: `test-{type}` or `test-{type}-{index}` (e.g., `test-user`, `test-user-1`)
- Test fixtures in `testdata/` directories, loaded via `test.LoadFile` / `test.LoadJSONFile`
