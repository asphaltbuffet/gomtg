# Architecture

This page describes the code as it is now. [design.md](design.md#architecture) describes where it is going, including the packages for decklists and card data.

## Layers

```
main.go
   │
   ▼
  cmd ──────────► internal/config     settings from file and environment
   │
   ├────────────► internal/app ─────► internal/analysis     the math
   │                                        │
   │                                   result struct
   ▼                                        │
internal/cli ◄──────────────────────────────┘
   ├── JSON mode: encodes the struct
   └── otherwise: internal/render ──► internal/styles
```

| Package | Responsibility |
|---|---|
| `cmd` | One file per command. Reads flags, calls `app`, hands the result to the output writer. |
| `internal/app` | The layer between commands and analyses. `App` holds the config, and will own the card lookups. |
| `internal/analysis` | Pure functions: options in, a result struct or an error out. |
| `internal/render` | Draws a result struct as a terminal table. |
| `internal/cli` | Gets the config from the context, and writes results as a table or JSON. |
| `internal/config` | Finds, reads and decodes the settings. |
| `internal/styles` | The only place where terminal styles are defined. |

## What happens when `odds` runs

1. `main` calls `cmd.Execute`, which builds the command tree.
2. The root command's `PersistentPreRunE` loads the config, sets the output mode from flags and environment variables, and stores the result in the command's context.
3. `odds` creates an `App` from that config and calls `App.Odds` with the flag values.
4. `analysis.Odds` checks the numbers, works out how many cards have been seen, and returns an `OddsResult`.
5. `OutputWriter.Result` encodes that struct as JSON, or calls `render.Odds` to draw it.
6. An error from any step goes back to `main`, which exits with code 1. Cobra prints the message to stderr.

## Patterns

### One result, two outputs

A command passes `OutputWriter.Result` the result struct and a function that draws it. Both outputs come from the same struct, so a table cannot show a number that the JSON lacks. The struct's JSON tags are the public field names.

### Pure analyses

`internal/analysis` does no file, network or terminal work. That lets the math be tested with plain numbers, and lets other commands reuse it: `Draw` and `CardsSeen` are separate from `Odds` so that later commands count cards the same way.

### Config through the context

Global flags are defined once, on the root command, and never again on a subcommand. Commands read the finished config from the context, so each one gets the same precedence rules:

- **Settings:** environment variable, then file, then default.
- **Output mode:** flag, then environment variable, then default. It is never read from the file.

`help`, `completion` and the hidden command behind shell completion skip this step, so they still work when the config file is broken.

## The odds math

Drawing cards without putting them back follows the hypergeometric distribution. `Draw.Exactly` computes it, and `Draw.AtLeast` adds up the possible hit counts. `Draw` also knows the fewest and most hits a draw can contain, so impossible counts give exactly 0 and certain ones exactly 1.

For mulligans, each opening hand comes from a freshly shuffled library, so the hands are independent: the chance that one of `n` hands works is `1 - (1 - p)^n`.

See [decisions.md](decisions.md) for why it uses logarithms and limits the library size.
