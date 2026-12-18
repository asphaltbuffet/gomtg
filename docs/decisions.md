# Technical decisions

Decisions that shape the current code. Larger ones about planned features have their own records:

- [ADR 0001](adr/0001-local-card-database.md): a local card database instead of live lookups
- [ADR 0002](adr/0002-roles-from-community-tags.md): card roles from community tags, not rules text
- [ADR 0003](adr/0003-roles-from-rules-text.md): card roles from rules text and the deck's categories, replacing 0002

The [design](design.md) covers the remaining product decisions.

## Odds

### The math uses logarithms

The hypergeometric formula multiplies and divides binomial coefficients, which overflow a `float64` for large libraries. `logChoose` adds and subtracts their logarithms, from `math.Lgamma`, and converts back once at the end.

**Trade-off:** results carry a small rounding error. The tests hold it to 1e-9 against exact fractions, far below the two decimals shown. Exact arithmetic with `math/big` would avoid the error, but that precision is not needed here.

### Libraries are limited to 1,000,000 cards

Rounding in the logarithms grows with the size of the library, until the chances are wrong. Rejecting an absurd size is better than printing a believable wrong answer. The limit is far above any real library.

### An opening hand is the seven cards drawn

After a mulligan a player draws seven cards and then puts some back. `odds` counts all seven. This keeps one definition for every hand, and avoids asking whether the first mulligan is free, as it is in multiplayer Commander.

**Trade-off:** the `--mulligans` chance is too high for anyone who wants more hits than they would keep. The help text says so.

### "Hits", not "copies"

`--hits` covers any group of cards, such as 37 lands, which are not copies of each other. [CONTEXT.md](../CONTEXT.md) defines the term.

## Card data

### The database is rebuilt, never migrated

Everything in it can be downloaded again, so there is nothing to preserve. The database records a schema version, and `sync` replaces one with another version.

**Trade-off:** after an upgrade that changes the schema, the data has to be downloaded again.

### Fresh data is not checked for updates

`sync` does nothing for 7 days, or `max_data_age`. Most of what changes from day to day is prices, which rarely matter that much. `--force` covers the rest.

**Trade-off:** new sets and bans can be missing for up to that long.

### One bad entry is skipped, many stop the sync

A single odd entry should not block an update. When more than 1% cannot be read, Scryfall has probably changed its format, and the old database is better than a half-empty new one.

### A slow download is fine, a silent one is not

There is no limit on total time, which would punish slow connections. A request fails after 30 seconds in which nothing arrives. Time spent storing cards does not count.

## Configuration and output

### JSON and quiet output are not file settings

They describe one run, not a preference. If the file could turn JSON on, the same command would print different things on different machines. A flag or an environment variable keeps the choice with the caller.

### Only a missing default file is ignored

Most people have no config file, so its absence is normal. A file that was named but is missing, or one that cannot be read, is reported with its path. Carrying on with the defaults would hide the mistake.

### Terminal colors are fixed

Colors come from the Wong colorblind-safe palette and do not adapt to light or dark backgrounds. Adaptive colors need Lip Gloss's `compat` package, which asks the terminal for its background color as soon as it is imported. Every command then waited for the answer, even with `--json`: about 4 seconds on a terminal that never replied.

## Code and tooling

### Architecture rules are documented, not enforced

Nothing in the linter or the tests checks that `internal/analysis` stays pure. The package comment and [structure.md](structure.md#what-goes-where) state the rule, and review covers the rest. Extra guards were judged not worth their upkeep.

### gomod2nix is defined once, in the flake

The dev shell, `mise run mod-tidy` and CI all use the flake's build. Different versions format `gomod2nix.toml` differently, so having a second definition made CI's check for uncommitted changes fail.

**Trade-off:** `mise run mod-tidy` needs Nix.

### Real code in tests, hand-written fakes when needed

Tests run real commands and real config loading. Where an internal interface needs a stand-in, the project prefers a hand-written fake, and keeps generated mocks for external dependencies.

## Curve

### A card's mana value is the stored one for every layout

Scryfall's mana value is the rules value of the whole card. A split card such as Fire // Ice has 4, though a player pays 2 for either half, and an adventure has the creature's value. `curve` uses it as it is, so a split card reads high. Using the front face's cost fixes that, but needs mana cost parsing in `analysis`, so it waits for a use that needs it.

### Commanders are in the curve and not in the Library

A Commander is cast every game, so leaving it out would make a deck with an expensive Commander look cheaper than it plays. Draw odds are over the Library, so they leave it out.

### Names that no Card has do not fail the command

A curve of the cards that were found is still useful, and the result says how many were found, in `resolved` and `total`. The names are in `unrecognized`, so a script sees them without reading stderr.
