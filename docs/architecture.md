# Architecture

This page describes the code as it is now. [design.md](design.md#architecture) describes where it is going, including the packages for decklists.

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

Card data takes a separate path:

```
internal/app ──► internal/scryfall     download and read Scryfall's file
     │                  │
     │             Card, Printing      (internal/card)
     │                  ▼
     └─────────► internal/cardstore    SQLite database
```

| Package | Responsibility |
|---|---|
| `cmd` | One file per command. Reads flags, calls `app`, hands the result to the output writer. |
| `internal/app` | The layer between commands and the rest. `App` holds the config and the source of card data, and runs the sync. It also looks Cards up and counts the curve for deck commands. |
| `internal/analysis` | Pure functions: options in, a result struct or an error out. `FindCommanders` decides who the Commanders are and returns data only; `app` words the notes. |
| `internal/deck` | Parses a decklist, and holds the deck after its Cards are looked up. `Resolved.Library` is the one definition of the Library. |
| `internal/format` | The table of Formats and their rules, and `Parse` for `--format` and the config file. Pure data. |
| `internal/card` | The Card and Printing types, and the form of a name used for lookups. |
| `internal/scryfall` | Downloads Scryfall's bulk file and turns each line into a Card and a Printing. The only package that knows the file format. |
| `internal/cardstore` | Writes the SQLite card database, and looks Cards up in it. |
| `internal/render` | Draws a result struct as text or a terminal table. |
| `internal/cli` | Gets the config from the context, writes results as a table or JSON, and shows download progress. |
| `internal/config` | Finds, reads and decodes the settings. |
| `internal/styles` | The only place where terminal styles are defined. |

## What happens when `odds` runs

1. `main` calls `cmd.Execute`, which builds the command tree.
2. The root command's `PersistentPreRunE` loads the config, sets the output mode from flags and environment variables, and stores the result in the command's context.
3. `odds` creates an `App` from that config and calls `App.Odds` with the flag values.
4. `analysis.Odds` checks the numbers, works out how many cards have been seen, and returns an `OddsResult`.
5. `OutputWriter.Result` encodes that struct as JSON, or calls `render.Odds` to draw it.
6. An error from any step goes back to `main`, which exits with code 1. Cobra prints the message to stderr.

## What happens when `curve` runs

1. The root command loads the config, as for `odds`.
2. `cli.OpenInput` opens the file or stdin. With no path and a terminal on stdin it fails instead of waiting.
3. `deck.Parse` splits the text into entries and sections. Lines it cannot read are returned, and `curve` warns about them.
4. `App.Format` checks `--format` (or the config setting) first, so a misspelled name fails before any download. `App.OpenCards` then opens the card database. If none can be used, it runs a forced `Sync` first, with progress on stderr. Data past `max_data_age` is flagged, not updated.
5. `app.Resolve` looks up each distinct name once and returns a `deck.Resolved`, with commanders, main deck, and sideboard apart. A name no Card has leaves a nil Card. `analysis.FindCommanders` then applies `--commander`, a `Commander` header, or line 1 and 2, and returns a new `Resolved` with the Commanders moved out of the main deck. `app` turns what it found into notes and warnings on stderr.
6. `analysis.Curve` counts the spells and returns a `CurveResult`.
7. `OutputWriter.Result` encodes the struct, or calls `render.Curve`.

## What happens when `roles` runs

It follows the steps of `curve`, because both are built by `newDeckCommand` in `cmd/deckrun.go`: the same input, format, card data, warnings, and output. Only step 6 differs. `analysis.Roles` groups the resolved deck by the Roles of each Card, which `card.ClassifyRoles` works out from its rules text, type line, and produced mana plus the Roles named by the entry's categories, and returns a `RolesResult`. `render.Roles` writes it as text.

## What happens when `sync` runs

1. `App.Sync` opens the database and checks all of it for damage. One that is missing, damaged, or has another schema version counts as no database. With `--force` this step is skipped.
2. If the data is at most `max_data_age` days old, it returns the status `fresh` without using the network.
3. `scryfall.Client` asks for the date of the latest file. If the database already has it, the status is `unchanged`.
4. `cardstore.Create` starts a new database in a temporary file next to the old one.
5. The file is downloaded, unpacked, read and stored one line at a time, so it is never in memory as a whole. A line that cannot be read is counted and skipped.
6. If more than 1% of the lines were skipped, the sync fails. Otherwise `Builder.Finish` settles shared names, flushes the file to disk, and renames it over the old database.

Every failure, and Ctrl-C, deletes the temporary file and leaves the old database alone.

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
