# Project structure

```
.
├── main.go                  entry point: runs the root command, sets the exit code
├── cmd/
│   ├── root.go              global flags, config loading, output mode
│   └── odds.go              the odds command
├── internal/
│   ├── analysis/
│   │   ├── draw.go          chance of drawing n hits
│   │   └── odds.go          odds options, checks and result
│   ├── app/                 App: connects commands to analyses
│   ├── apptesting/          OpenApp, a test helper that builds a real App
│   ├── cli/
│   │   ├── flags.go         gets the config from the context
│   │   └── output.go        OutputWriter: table or JSON
│   ├── config/
│   │   ├── config.go        Config type, defaults, default path
│   │   └── loader.go        finds, reads and decodes the file
│   ├── render/              result tables
│   ├── styles/              terminal styles
│   └── version/             build information, set when building
├── docs/
│   ├── adr/                 architecture decision records
│   ├── agents/              conventions for coding agents
│   ├── superpowers/plans/   implementation plans
│   ├── design.md            the planned tool
│   └── *.md                 this documentation
├── .changes/                changie fragments for the changelog
├── .github/workflows/       CI, CodeQL, snapshot and release
├── .mise/tasks/             pre-release and release scripts
├── CONTEXT.md               glossary
├── CLAUDE.md                instructions for Claude Code
├── mise.toml                developer tools and tasks
├── flake.nix                Nix package and dev shell
├── gomod2nix.toml           Go dependencies for the Nix build (generated)
├── .golangci.yml            linter settings
└── .goreleaser.yml          release builds
```

Tests sit next to the code they cover, in `*_test.go`. `bin/` (coverage and lint reports) and `dist/` (builds) are generated and ignored.

## What goes where

| Folder | Belongs here | Does not belong here |
|---|---|---|
| `cmd/` | flags, help text, wiring | calculations, table layout |
| `internal/app/` | steps that combine packages, such as loading data and running an analysis | flags, printing |
| `internal/analysis/` | rules and math, with typed options and results | file, network or terminal access |
| `internal/render/` | tables for a result | calculations: add a field to the result instead |
| `internal/styles/` | every `lipgloss.NewStyle()` call | anything else |
| `internal/config/` | settings that belong in the config file or environment | reading command-line flags |

## Adding a command

1. Put the rules in `internal/analysis/`, as a function that returns a result struct with JSON tags.
2. Add a method to `App` that calls it.
3. Add a table for the struct in `internal/render/`.
4. Add `cmd/<name>.go`, finishing with `OutputWriter.Result`, and register it in `NewRootCmd`.

`odds` is the example to follow. Use the terms in [CONTEXT.md](../CONTEXT.md) for names and help text.
