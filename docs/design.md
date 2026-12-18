# gomtg design

Decisions from the design session. Terms are defined in `CONTEXT.md`; trade-offs are explained in `docs/adr/`.

## Principles

- All analyses share one definition of each concept (land, role, pip, library), so two commands never disagree about the same deck.
- Scryfall data is used wherever it exists. Hand-kept card lists are limited to small corrections.

## Commands

| Command | Question it answers |
|---|---|
| `analyze` | How does this deck look overall? Summarizes the other analyses and has no rules of its own. |
| `check` | Is it legal? |
| `curve` | Is the mana curve right? |
| `mana` | Do the lands support the colors? |
| `lands` | How many lands should it run? |
| `roles` | Is there enough ramp, draw, removal, and so on? |
| `odds` | What are the chances of drawing X by turn T? |
| `bracket` | What is its Minimum Bracket? |
| `power` | How strong is it out of 10? |
| `salt` | How annoying is it to play against? |
| `price` | What does it cost, and what could be cut? |
| `sync` | Updates the card database. |

Formats are chosen with `--format`, not with separate commands.

## Card data

- Sources: Scryfall bulk files `default_cards` and `oracle_tags`.
- Store: SQLite through `modernc.org/sqlite` (no CGo), at `$XDG_DATA_HOME/gomtg/cards.db`, or `~/.local/share/gomtg/cards.db` when that is not set, on every platform.
- The first command that needs card data downloads it, with progress on stderr. After that only `sync` uses the network.
- `sync` does nothing while the data is within its age limit, and says so. `--force` updates anyway. Past the limit it asks Scryfall for the date of the latest file, and downloads only if that is newer. It builds a new database and swaps it in when complete, so a failed or interrupted sync leaves the old one working.
- The age limit is the `max_data_age` setting, in whole days: 7 by default, at least 1. Age counts from the date Scryfall gives the file, not from the download. Data past the limit causes a warning on stderr, hidden by `--quiet`.
- The database records its schema version. A version that does not match counts as no database, so `sync` rebuilds it without `--force`. There are no migrations, because everything in it can be downloaded again.
- `odds`, and `lands` with manual numbers, never need card data.
- Tokens, emblems, art cards, and other entries that are not Cards are left out. Joke and playtest cards are kept, so `check` can call them not legal rather than unrecognized.
- A Card is found by its full name, its front-face name, or a flavor name printed on one of its Printings. Case, accents, curly apostrophes, and the spacing and number of slashes are ignored. Back-face names do not match, because some are also the names of other Cards. Misspelled names are never guessed at.
- When Cards share a name, a Card's own name wins over a flavor name. After that, one that is legal, restricted, or banned in some format wins, then the one with the earliest Printing, then the lowest collector number.
- Stored per Card: name, layout, mana value, color identity, keywords, the mana colors it can produce, legality in the supported formats, and the Game Changer flag. Per face: name, mana cost, type line, rules text, power, and toughness. Per Printing: set, collector number, release date, digital-only, oversized, border color, and prices (USD regular, foil, and etched; EUR regular and foil).
- `sync` reports a status on stdout: `updated` (new database built), `fresh` (within the age limit, so nothing was checked), or `unchanged` (past the limit, but Scryfall has nothing newer). It also gives the data date and age, the number of Cards and Printings, the number of skipped entries, and the database path. All three exit 0.
- Progress is a bar when stderr is a terminal, and otherwise one line at the start and one at the end. `--quiet` hides both.
- An entry that cannot be read, or has no ID or name, is skipped with one warning for all of them and counted in the result. If more than 1% of entries are skipped, the sync fails and the old database stays, because Scryfall has probably changed its format. Entries left out on purpose, such as tokens, do not count.
- A sync also fails when the download is cut off or sends nothing for 30 seconds. There is no limit on total time, no automatic retry, and no locking: each sync builds its own temporary file, and the last to finish wins. Temporary files older than a day are deleted by the next sync.
- Requests use the client name `gomtg/<version>` and contain nothing about the user.
- Inherited tags are resolved during `sync`, which stores salt categories per card.

## Deck input

- A file path, or stdin when the path is `-` or omitted with piped input. Deck URLs are not supported.
- Accepts plain-text exports from Moxfield, Archidekt, Arena, and MTGO.
- The commander is the first match of: `--commander` (repeatable for a pair); a `Commander` section header; line 1 if it can be a commander, plus line 2 if the two can be paired, with a note on stderr naming them. Only lines 1 and 2 are tried. `--commander` names a card that is in the decklist, takes one copy out of the main deck (or the sideboard if it is only there), and fails if the name is missing, is not a card, or cannot lead the deck. It is ignored, with a warning, in a format without a commander. If none is found, `check` fails and other commands warn and treat every card as library.

- Sections: a `Commander`, `Deck`, `Sideboard`, or `Maybeboard` header (case ignored, trailing colon optional) sets the section. A `SB:` prefix puts one line in the sideboard. In a file with no headers at all, the first blank line after main-deck cards starts the sideboard. Maybeboard cards, and cards under any other header that ends in a colon, are dropped. A warning on stderr says how many cards each dropped header hid, and how many cards a blank line moved to the sideboard.
- A card line is `[quantity[x]] name [(SET) [collector number]] [*F*|*E*|#foil|(foil)]`. No quantity means 1. Set, collector number, and foil mark are read and kept, but only `price` uses them. Comment lines start with `//` or `#`.
- A line with a quantity of 0 or less, or with no card name, is skipped, with one warning that lists the line numbers. A file with no cards fails.

## Lands and mana

- Fetch lands count as a source of every color they can find in the deck. Color sources are counted from lands only.
- Hybrid pips are split evenly between those of their colors the deck's lands can produce.
- Phyrexian pips are ignored by default; a flag counts them.
- Land MDFCs stay in the curve as spells. Each lowers the recommended land count by 0.5.

## Curve

- Counts spells at mana values 0 to 7, where 7 means 7 or more. A Card's stored mana value, rounded down, picks the bucket, for every layout, so a split card reads as the sum of its halves.
- Counts Commanders, because they are cast every game, and Land MDFCs. Leaves out Lands (front face has the Land type), the Sideboard, and names no Card has.
- Reports each bucket's share of the spells, the average mana value, the Land count, and how many cards were found out of the total.
- Names no Card has are listed in a warning on stderr and in `unrecognized` in the JSON. The exit code stays 0.

## Roles

Ramp, Card Draw, Spot Removal, Counterspell, Board Wipe, Tutor, Protection. A card can have several. Tutor covers only searches for non-land cards. Cards that fit no Role are shown with no role. [What each Role means](roles.md) is written for players.

A Role comes from the card's rules text, type line, and produced mana, matched by `card.ClassifyRoles`. A category in a decklist export, such as Archidekt's `[Removal]`, adds a Role and never removes one. [ADR 0003](adr/0003-roles-from-rules-text.md) records why. `roles` counts Commanders and the main deck by copies, leaves out the Sideboard, lists spells with no Role, and only counts Lands with no Role.

## Bracket

Limits from the official rules dated 2026-12-14. The output shows this date and the cards responsible.

| Bracket | Game Changers | Extra-turn cards | Mass land denial |
|---|---|---|---|
| 1 Exhibition, 2 Battlecruiser | 0 | at most 1 | no |
| 3 Clash | up to 3, no fast mana | at most 1 | no |
| 4 High-Power | up to 6, at most 3 fast mana | any | no |
| 5 Unlimited | any | any | any |

Brackets 1 and 2 have the same card limits, so the result is "1-2". Two-card combos are not checked, and the output says so. Tutors are listed for information only.

## Salt

Each card scores the points of its highest category only. EDHREC's 2026 survey guided the categories and points; no survey data is shipped or fetched.

| Category | Tags | Points |
|---|---|---|
| Mass land denial | `mass-land-denial` | 3.0 |
| Lock | `prevent-cast`, `skip-untap-step`, `freeze-land`, `stasis`, `lockdown-land` | 2.5 |
| Casting tax | `cast-tax` | 2.5 |
| Turn control | `turn-control` | 2.0 |
| Draw denial | `draw-hate` | 2.0 |
| Free counterspell | `counterspell-free` | 2.0 |
| Extra turns | `extra-turn` | 1.5 |
| Other Game Changer | Scryfall `game_changer` flag | 1.5 |

Ratings: Chill below 6, Spicy from 6, Salty from 14, Maximum Salt from 25.

## Power

Our own formula. It scores chances, not counts, so any deck size uses the same scale. Four parts, each 0-10, combined as a weighted average:

| Part | Weight | Formula |
|---|---|---|
| Speed | 0.35 | `(4.0 - (avgMV - A)) / 3.0 * 10`, where A = P(1+ fast mana or ramp of mana value 2 or less in 9 cards) |
| Consistency | 0.25 | `10 * (1 - (1 - S)(1 - R))`, where S = P(1+ draw or tutor in 11 cards) and R = 1 - distinct spells / total spells |
| Interaction | 0.25 | `10 * (0.8 * I + 0.2 * F)`, where I = P(1+ removal, counterspell, or board wipe in 10 cards) and F = P(1+ free interaction in 7 cards) |
| Mana | 0.15 | `10 * P(2 to 4 lands in 7 cards)` |

- Each part is limited to 0-10. Average mana value covers spells only.
- Weights are set in the config file. Output always shows parts and weights, and marks scores that use custom weights.
- Fast mana is Scryfall's `fastmana` Game Changer category plus Sol Ring, Lotus Petal, Dark Ritual, Cabal Ritual, Rite of Flame, Simian Spirit Guide, and Elvish Spirit Guide.
- Before release, check the scores against real decks. Known weak spot: low-land decks with a lot of fast mana lose points in Mana.

## Complexity

Reported next to the Power Score by `power` and `analyze`, and never part of it. Three parts, each 0-10:

| Part | Weight | Measure |
|---|---|---|
| Reading | 0.4 | average words of rules text per spell, without reminder text |
| Tracking | 0.4 | share of spells that are permanents with triggered or activated abilities |
| Variety | 0.2 | distinct spells / total spells |

For scale, the median non-land card has 20 words and the wordiest 10% have 42 or more (December 2026). How each measure maps to 0-10 is to be set against real decks.

## Price

- A card that names a printing uses that printing's price; lines marked foil (`*F*`) use the foil price.
- Otherwise the cheapest playable printing is used, skipping digital-only, oversized, and gold-bordered printings. Its foil price is used only when no regular version exists.
- Cards with no price are listed as unpriced and left out of the total, with a warning. They are never counted as zero.
- Output: total, all-foil total, price tiers ($20+, $5-20, $1-5, under $1), the most expensive cards and the savings from cutting them, and the savings from swapping named printings for the cheapest ones.
- Flags: `--currency usd|eur` (default from config), `--cuts N` (default 5), `--links` (prints TCGplayer and Card Kingdom links with the deck filled in, without affiliate codes).
- It does not suggest replacement cards.

## Formats and legality

Formats are entries in one table. `--format` wins, then the config file, then `standard`. The format is never guessed from deck size; a note on stderr suggests `--format` when the deck clearly does not fit. `bracket` always uses Commander rules.

The note appears at most once, never when `--format` was given, and only in three cases: a deck of 98 to 101 cards with a commander in a format without one; a deck with no commander and repeated non-basic cards in a format with one; a 60-card deck with a commander in `commander` or `brawl`.

| Format | Deck size | Copies | Commander | Sideboard |
|---|---|---|---|---|
| `commander`, `brawl` | exactly 100 | 1 | yes | none |
| `standardbrawl` | exactly 60 | 1 | yes | none |
| `standard`, `pioneer`, `modern`, `legacy`, `pauper` | 60 or more | 4 | no | up to 15 |
| `vintage` | 60 or more | 4, or 1 if restricted | no | up to 15 |
| `limited` | 40 or more | no limit | no | all unused cards |

Legality comes from Scryfall, except `limited`, where only deck size is checked. `check` enforces:

- deck and sideboard size
- banned, restricted, and not-legal cards
- copy limits across main deck and sideboard together, except basic lands, "any number" cards, and cards with their own limit (Nazgûl, Seven Dwarves)
- whether each commander is allowed to be one, and whether two can be paired
- color identity
- unrecognized card names, which count as a failure

Exit codes: 0 success, 1 error, 2 `check` ran and the deck is not legal. Only `check` returns 2; the other commands give advice and return 0.

## Targets

- Built-in target profiles exist only for Commander-style formats: `midrange` (default), `aggro`, and `battlecruiser`. They share the role targets and differ in curve.
- Role targets: lands 35-38, ramp 10-12, card draw 10+, spot removal and counterspells 8-10, board wipes 2-4.
- Curve targets, as ranges for mana values 0 to 7+:
  - midrange: 0-3, 5-9, 12-18, 12-17, 8-12, 5-8, 2-5, 1-4
  - aggro: 1-5, 10-16, 16-22, 10-15, 5-9, 2-4, 0-2, 0-1
  - battlecruiser: 0-2, 3-6, 9-14, 11-16, 10-14, 7-11, 5-8, 4-7
- Players can define named profiles in the config file for any format and select one with `--profile`. A profile may set only some ranges.
- Without a profile, other formats show counts, shares, and draw chances with no verdict.

## Land count

`lands` gives a recommendation in every format. MV is average mana value, R is ramp of mana value 2 or less, M is land MDFCs:

- 90 cards or more: `31.42 + 3.13*MV - 0.28*R - 0.5*M`
- 55 to 89 cards: `19.59 + 1.90*MV - 0.28*R - 0.5*M`
- under 55 cards: `13.0 + 1.35*MV - 0.25*R - 0.5*M`

The result is kept between 25% and 48% of the deck, then rounded. Output includes the odds of hitting land drops with two fewer and two more lands.

`mana` flags a color as short when it is more than 2 sources below its share of pips, and as surplus when more than 3 above.

## Architecture

```
cmd --> internal/app --> deck ------> parse the decklist
              |
              +--------> cardstore -> SQLite lookups <-- scryfall (sync)
              |
              +--------> analysis --> result --> render (tables) or JSON
```

| Package | Job |
|---|---|
| `cmd` | One small file per command: read flags, call `app`, print the result. |
| `internal/app` | Connects the steps: load the deck, look up cards, run the analysis. Defines the card lookup interface. |
| `internal/card` | Shared types: Card, Printing, Role, color. |
| `internal/deck` | Parses decklists and finds the commander. |
| `internal/format` | The table of formats. |
| `internal/analysis` | One file per analysis, plus the odds math. |
| `internal/cardstore` | The SQLite database. |
| `internal/scryfall` | Downloads bulk data and turns tags into roles and salt categories. |
| `internal/render` | Terminal tables. |

Existing packages `cli`, `config`, `styles`, `version`, and `apptesting` keep their jobs.

1. Cards are looked up once. `app` combines the decklist and card data into one resolved deck, which every analysis takes.
2. Analyses are pure functions: a deck and options in, a result out. They do no file, network, or terminal work.
3. Results are plain typed structs. `--json` encodes the struct; `render` shows the same struct as tables. `analyze --json` nests the objects the single commands return.
4. Only `scryfall` knows Scryfall's file format.

Tests use a hand-written fake for card lookup. `cardstore` and `scryfall` are tested against a small bulk-data fixture.

## Odds

- Cards seen by turn T is 7 + T. `--play` (going first in a two-player game) makes it one fewer from turn 1 on; the opening hand (turn 0) is always 7. Every command counts this way.
- Odds are computed over the library, so commanders are excluded.
- Works without a deck (`--size`, `--hits`) or with one (`--card`, `--role`, or `--lands`), plus `--turn` and `--at-least` (default 1).
- Reports the chance of exactly that many and of at least that many.
- `--mulligans N` reports the chance that at least one of the first N + 1 opening hands works. It requires `--turn 0`. Each hand counts as the seven cards drawn, before any are put back, so the chance is too high when more hits are wanted than would be kept.

## Flags

| Command | Flags |
|---|---|
| every deck command | `--format`, `--commander`, and the global `--json`, `--quiet`, `--config`, `--no-config` |
| `analyze` | `--profile`, `--count-phyrexian`, `--currency` |
| `curve`, `roles` | `--profile` |
| `mana` | `--count-phyrexian` |
| `lands` | with a deck: `--play`; without: `--size`, `--avg-mv`, `--ramp`, `--mdfc` |
| `odds` | `--size`, `--hits`, `--card`, `--role`, `--lands`, `--turn`, `--at-least`, `--play`, `--mulligans` |
| `price` | `--currency`, `--cuts`, `--links` |
| `sync` | `--force` |

Config file settings: default format, currency, Phyrexian counting, `max_data_age`, power weights, and target profiles.

JSON and quiet output are not file settings. They come from `--json` or `GOMTG_JSON`, and `--quiet` or `GOMTG_QUIET`; a flag wins over its variable.
