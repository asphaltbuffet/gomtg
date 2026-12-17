# CLAUDE.md

This file provides guidance to Claude Code when working with code in this repository.

## VCS

Use **jujutsu** (`jj`), not `git`. Never run `git` commands directly.

## Build & Test Commands

```bash
mise run build       # go build → dist/gomtg
mise run test        # gotestsum, race detector, coverage → bin/coverage.out
mise run lint        # golangci-lint → bin/golangci-lint.html
mise run lint-fix    # same, with --fix
mise run generate    # go generate ./... (stringer for iota enums), then mockery
mise run dev         # generate + lint + test + snapshot
mise run snapshot    # goreleaser build (single target, no release)
mise run cover       # coverage HTML → bin/coverage.html
mise run mod-tidy    # go mod tidy + gomod2nix generate (needs Nix)

# Run a single test package
gotestsum -- -race ./internal/...

# Run one test by name
gotestsum -- -run TestFoo ./...
```

Always run `mise run lint` and `mise run test` before committing.

## Task Completion Checklist

1. Fix all warnings (`mise run lint`, `mise run test`, compiler)

## Architecture

Layered: `cmd` → `internal/app` → `internal/analysis` → one result struct → table (`internal/render`) or JSON. `internal/analysis` holds pure functions only: no file, network, or terminal work.

See `docs/architecture.md` for the current code and `docs/design.md` for planned features.

## Repository Layout

See `docs/structure.md` for the tree, what belongs in each folder, and how to add a command.

## Key Patterns

- **Output:** commands finish with `OutputWriter.Result`, so the table and the JSON come from the same struct. Its JSON tags are public field names.
- **Config:** the root command loads it into the context; commands get it from the App that `open(cmd.Context())` returns. JSON and quiet output come from flags or environment variables, never from the config file.
- **Styles:** define them only in `internal/styles`. Never import `lipgloss/v2/compat`: it queries the terminal at startup.
- **Tests:** isolate the developer's own config first, with `setDefaultConfig` (`cmd`) or `isolateEnv` (`internal/config`). See `docs/testing.md`.
- **Docs:** when a command, flag, or setting changes, run `/makeDoc:makeDoc --update` so the documentation stays consistent with the tool.

## Code Conventions

- Go 1.27.4, no CGo
- **Never redeclare a persistent flag as a local flag.** Persistent flags (`--quiet`, `--json`/`-j`, `--config`, `--no-config`) are defined on the root command and flow into the config via context.
- `testify/assert` for non-fatal assertions, `testify/require` for preconditions
- Wrap errors: `fmt.Errorf("context: %w", err)`
- Timestamps: RFC3339 with UTC `Z` suffix
- No type assertions / `any` casts — prefer typed interfaces
- No magic numbers — use stdlib constants

### Fakes vs. mocks

**Prefer hand-rolled fakes for internal interfaces.** Reserve `mockery`-generated mocks for external dependencies only.

## Shell Tooling Preferences

- `jq` for JSON
- No `&&` between shell commands — run as separate tool calls
- No `git` commands — use `jj` equivalents

## Agent skills

### Issue tracker

Issues and PRDs live in GitHub Issues on `asphaltbuffet/gomtg`, via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Five triage roles mapped to this repo's labels: `to_triage`, `needs_info`, `ready_afk`, `ready_human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `CONTEXT.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
