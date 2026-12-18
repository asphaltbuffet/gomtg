# Project structure

```
.
├── main.go                  entry point: runs the root command, sets the exit code
├── cmd/
│   ├── root.go              global flags, config loading, output mode
│   ├── curve.go             the curve command
│   ├── deckrun.go           reads a decklist and opens card data; shared by curve and roles
│   ├── odds.go              the odds command
│   ├── roles.go             the roles command
│   └── sync.go              the sync command
├── internal/
│   ├── analysis/
│   │   ├── curve.go         the mana curve and its result
│   │   ├── commander.go     finds the Commanders and the Library of a deck
│   │   ├── draw.go          chance of drawing n hits
│   │   ├── eligibility.go   who can be a Commander, and who can be a Pair
│   │   └── odds.go          odds options, checks and result
│   ├── app/
│   │   ├── app.go           App: connects commands to analyses and card data
│   │   ├── cards.go         opens the card database for deck commands
│   │   ├── curve.go         looks up a decklist and counts its curve
│   │   ├── roles.go         looks up a decklist and counts its Roles
│   │   ├── deck.go          picks the format, opens a deck, words the stderr notes
│   │   ├── resolve.go       CardLookup, and Resolve: one lookup per name
│   │   ├── mocks/           the mock of CardSource (generated, not committed)
│   │   └── sync.go          decides whether to download, and rebuilds the database
│   ├── apptesting/
│   │   ├── apptesting.go    OpenApp, a test helper that builds a real App
│   │   ├── lookup.go        FakeLookup, a hand-written card lookup
│   │   ├── database.go      damages a card database, to test repairs
│   │   ├── fixture.go       a small bulk file, and helpers to change it
│   │   └── testdata/        a small bulk file with real entries
│   ├── card/
│   │   ├── card.go          Card, Printing and price types
│   │   ├── role.go          Role, the jobs a Card does in a Deck
│   │   ├── classify.go      works out the Roles of a Card from its rules text
│   │   ├── enum.go          Legality and BorderColor
│   │   └── name.go          NameKey, the form of a name used for lookups
│   ├── cardstore/
│   │   ├── builder.go       writes a new database and swaps it in
│   │   ├── store.go         opens the database and looks Cards up
│   │   ├── schema.sql       the tables
│   │   └── finish.sql       indexes, and the rule for shared names
│   ├── deck/
│   │   ├── deck.go          parses a decklist into entries and sections
│   │   └── resolved.go      the deck after its Cards are looked up, and its Library
│   ├── cli/
│   │   ├── deckflags.go     --format and --commander, shared by deck commands
│   │   ├── input.go         opens a file or stdin
│   │   ├── flags.go         gets the config from the context
│   │   ├── output.go        OutputWriter: table or JSON
│   │   └── progress.go      download progress: a bar or plain lines
│   ├── config/
│   │   ├── config.go        Config type, defaults, default paths
│   │   └── loader.go        finds, reads and decodes the file
│   ├── format/
│   │   └── format.go        the Format enum, its rules table, and Parse
│   ├── render/              results as text and tables
│   ├── scryfall/
│   │   ├── client.go        finds and downloads the bulk file
│   │   ├── reader.go        reads it line by line
│   │   └── entry.go         turns a line into a Card and a Printing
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
| `internal/card/` | types shared by the packages that handle Cards | Scryfall field names, SQL |
| `internal/scryfall/` | everything about Scryfall's addresses and file format | storing data |
| `internal/cardstore/` | SQL and the database file | downloading, deciding when to update |
| `internal/render/` | tables for a result | calculations: add a field to the result instead |
| `internal/styles/` | every `lipgloss.NewStyle()` call | anything else |
| `internal/config/` | settings that belong in the config file or environment | reading command-line flags |

## Adding a command

1. Put the rules in `internal/analysis/`, as a function that returns a result struct with JSON tags.
2. Add a method to `App` that calls it.
3. Add a table for the struct in `internal/render/`.
4. Add `cmd/<name>.go`, finishing with `OutputWriter.Result`, and register it in `NewRootCmd`.

`odds` is the example to follow. Use the terms in [CONTEXT.md](../CONTEXT.md) for names and help text.
