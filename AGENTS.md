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
make check      # Run CI's lint job: tidy, generate, fail on diff, lint, vuln
```

## Architecture

**Go workspace monorepo** — each subdirectory is an independent module (`github.com/jesse0michael/pkg/<package>`, or `.../<package>/vN` once a module reaches v2). The root `go.mod` only holds linting tool dependencies.

## Before Pushing

Stage your changes, then run `make check test`. CI (`.github/workflows/test.yaml`) runs the same two targets, so a clean local run means a clean CI run.

- `check` runs `make tidy` and `make generate`, fails if either changed a file, then runs `make lint` and `make vuln`. If it fails on a diff, stage the changes it made and run it again.
- `lint` and `vuln` analyze linux/amd64, the platform CI runs on, so a macOS run reports the same results.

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
