# Usage guide

This guide assumes `gomtg` is [installed](installation.md). For every flag and JSON field, see the [command reference](api.md).

## The numbers `odds` needs

| Flag | What to give it |
|---|---|
| `--size` | Cards in the library. Leave out commanders: a Commander deck with one commander has 99. |
| `--hits` | How many of those cards you would be happy to draw. |
| `--turn` | The turn to count to. `0` is the opening hand. |

A hit can be anything: 4 copies of one card, all 37 lands, or every removal spell in the deck. Count them yourself and pass the total.

## Common questions

### Will I find one of my 4 copies by turn 3?

```console
$ gomtg odds --size 60 --hits 4 --turn 3
Library: 60 cards, 4 hits
Turn 3: 10 cards seen
┌────────────┬────────┐
│ Draw       │ Chance │
├────────────┼────────┤
│ Exactly 1  │ 40.19% │
│ At least 1 │ 52.77% │
└────────────┴────────┘
```

"At least 1" is usually the number you want. "Exactly 1" leaves out the hands where you draw two or more.

If you go first in a two-player game, add `--play`. You skip the turn 1 draw, so by turn 3 you have seen 9 cards and the chance falls to 48.75%.

### Will I have enough lands?

Use `--at-least` to ask for more than one hit. This is the chance of having 4 lands by turn 4 with 37 lands in 99 cards:

```console
$ gomtg odds --size 99 --hits 37 --turn 4 --at-least 4
Library: 99 cards, 37 hits
Turn 4: 11 cards seen
┌────────────┬────────┐
│ Draw       │ Chance │
├────────────┼────────┤
│ Exactly 4  │ 25.77% │
│ At least 4 │ 64.88% │
└────────────┴────────┘
```

### How much does a mulligan help?

With `--turn 0`, `--mulligans N` adds the chance that at least one of the first N + 1 opening hands works:

```console
$ gomtg odds --size 99 --hits 37 --turn 0 --at-least 3 --mulligans 1
Library: 99 cards, 37 hits
Turn 0: 7 cards seen
┌──────────────────────────────┬────────┐
│ Draw                         │ Chance │
├──────────────────────────────┼────────┤
│ Exactly 3                    │ 29.12% │
│ At least 3                   │ 52.47% │
│ At least 3 in one of 2 hands │ 77.41% │
└──────────────────────────────┴────────┘
```

Every opening hand counts as 7 cards, before any are put back for a mulligan. The chance is therefore too high if you want more hits than you would keep, such as 5 hits after 3 mulligans.

### What changes if I run one more land?

`--json` makes comparisons easy to script. This uses [`jq`](https://jqlang.org/):

```console
$ for lands in 35 36 37 38; do
>   gomtg odds --size 99 --hits $lands --turn 4 --at-least 4 --json |
>     jq -r '"\(.hits) lands: \(.at_least_chance * 100 | round)%"'
> done
35 lands: 59%
36 lands: 62%
37 lands: 65%
38 lands: 68%
```

Chances in JSON run from 0 to 1 and are not rounded.

### Is my mana curve right?

```console
$ gomtg curve deck.txt
┌────┬────────┬───────┬───────────┐
│ MV │ Spells │ Share │           │
├────┼────────┼───────┼───────────┤
│ 0  │ 0      │ 0.0%  │           │
│ 1  │ 1      │ 14.3% │ ███       │
│ 2  │ 3      │ 42.9% │ █████████ │
│ 3  │ 0      │ 0.0%  │           │
│ 4  │ 2      │ 28.6% │ ██████    │
│ 5  │ 1      │ 14.3% │ ███       │
│ 6  │ 0      │ 0.0%  │           │
│ 7+ │ 0      │ 0.0%  │           │
└────┴────────┴───────┴───────────┘
Spells: 7, average mana value 2.86
Lands: 4
Cards found: 11 of 12
```

Export the deck as text from Moxfield, Archidekt, Arena, or MTGO, and give `curve` the file, or pipe it in (`pbpaste | gomtg curve`). The first run downloads card data, about 600 MiB, with progress on stderr.

- Commanders are counted, because you cast them every game. Lands and the sideboard are not.
- In a format with a Commander (`commander`, `brawl`, `standardbrawl`), `--format commander` makes `curve` look for it. The Commander is the first of: the cards named with `--commander` (give it twice for a Pair, and quote names with commas), the cards under a `Commander` header, or line 1 of the decklist if that card can be a Commander, plus line 2 if the two can be paired. An assumed Commander is named in a note on stderr. If none is found, a warning says every card is counted as part of the Library.
- `--commander` fails when the name is not in the decklist, is not a card, or cannot lead the deck, and it is ignored with a warning in a format without a Commander.
- A note on stderr suggests `--format` when the deck clearly does not fit the format. It never appears when `--format` is given, and `--quiet` hides it.
- "Cards found: 11 of 12" appears when a name is not recognized. A warning on stderr names it, for example a misspelling. `gomtg` never guesses at names, so fix the name in the decklist.
- Split cards use Scryfall's mana value for the whole card, so Fire // Ice counts as 4, not 2.

### Do I have enough ramp, draw, and removal?

```console
$ gomtg roles deck.txt
Role          Cards
Ramp              2  Cultivate ×1, Sol Ring ×1
Card Draw         1  Rhystic Study ×1
Spot Removal      2  Path to Exile ×1, Swords to Plowshares ×1
Counterspell      1  Counterspell ×1
Board Wipe        1  Wrath of God ×1
Tutor             1  Demonic Tutor ×1
Protection        1  Heroic Intervention ×1

A Card can fill several Roles, so these counts can add up to more than the Deck.
10 Lands with no Role
Cards found: 19 of 20
```

`roles` reads decklists and picks the Commander the same way `curve` does.

- Roles come from each card's rules text, so the same card has the same Roles in every deck. If your export names categories, as Archidekt's does, a category such as `[Removal]` or `[Ramp]` adds that Role to the card, and never removes one. [Roles](roles.md) says what each Role means.
- A card can have several Roles, so the counts can add up to more than the deck. Cultivate is Ramp and not a Tutor, because a search for a land does not count as tutoring. A sweeper is a Board Wipe and not Spot Removal.
- Commanders and the main deck are counted, by number of copies. The sideboard is not. A Land that a category puts in a Role, such as Wasteland filed under `[Removal]`, is counted; Lands with no Role are only counted in one line, not listed.

## Card data

`gomtg sync` downloads card data from Scryfall and builds a local database. The download is about 53 MiB, and the database takes about 55 MiB. `odds` does not need it.

```console
$ gomtg sync
Card data updated.

Data from: 2026-12-16
Cards:     35067
Printings: 113032
Skipped:   0
Database:  /home/you/.local/share/gomtg/cards.db
```

Running it again does nothing while the data is fresh, which means at most 7 days old:

```console
$ gomtg sync
Card data is 3 days old; use --force to update anyway.
```

Use `gomtg sync --force` when you need the latest data at once: after a new set or a ban announcement, or for current prices. To change the limit, set [`max_data_age`](#configuration).

You can stop a sync with Ctrl-C at any time. The old database stays in place until the new one is complete.

"Skipped" counts entries in Scryfall's file that gomtg could not read. A few are harmless: those cards or printings are missing, and a warning names the first ones. If more than 1% cannot be read, the sync fails and the old database stays.

## Configuration

gomtg reads one TOML file, the first of:

1. the path given to `--config`
2. the path in `GOMTG_CONFIG`
3. `$XDG_CONFIG_HOME/gomtg/gomtg.toml`, or `~/.config/gomtg/gomtg.toml` if `XDG_CONFIG_HOME` is not set

The file is optional, but a file you name with `--config` or `GOMTG_CONFIG` must exist. `--no-config` skips the file; environment variables still apply.

```toml
format = "commander" # default deck format; "standard" if not set
max_data_age = 14    # days before card data counts as old; 7 if not set, at least 1
```

`GOMTG_FORMAT` and `GOMTG_MAX_DATA_AGE` override the file. `--format` overrides both. An unknown format name in the file or the variable is an error, listing the valid names, only when `curve` reads it. `curve` and `roles` are the commands that read the format so far.

### Output mode

JSON and quiet output are chosen for each run, so they are not file settings:

| Flag | Variable | Effect |
|---|---|---|
| `--json`, `-j` | `GOMTG_JSON=true` | print the result as JSON |
| `--quiet` | `GOMTG_QUIET=true` | hide non-essential messages; results are always printed |

A flag wins over its variable, so `--json=false` gives a table even when `GOMTG_JSON=true`.

## Shell completion

`gomtg completion` supports bash, zsh, fish and PowerShell. To load it in the current bash session:

```bash
source <(gomtg completion bash)
```

`gomtg completion zsh --help`, and the same for the other shells, explains how to load it permanently.

## Common errors

| Message | What to do |
|---|---|
| `required flag(s) "turn" not set` | Give `--size`, `--hits` and `--turn` every time. |
| `61 hits cannot fit in a library of 60 cards` | Check whether `--size` and `--hits` are swapped. |
| `turn 54 sees 61 cards, but the library has only 60` | The library runs out before that turn. Use an earlier one. |
| `mulligans only apply to opening hands, so turn must be 0` | Use `--turn 0` with `--mulligans`. |
| `loading config: reading config "…": … no such file or directory` | The file named by `--config` or `GOMTG_CONFIG` does not exist. |
| `GOMTG_JSON must be true or false, got "maybe"` | Set the variable to `true`, `false`, `1` or `0`, or unset it. |
| `max_data_age must be at least 1 day, got 0` | Use 1 or more, in the config file or `GOMTG_MAX_DATA_AGE`. To update regardless of age, use `gomtg sync --force`. |
| `… contacting Scryfall: …` | Check your network connection, then run `gomtg sync` again. |
| `… no data received for 30s` | The download stalled. Run `gomtg sync` again. |
| `… entries could not be read, so Scryfall may have changed its format …` | Check for a newer version of gomtg. Your old database still works. |
| `… replacing card database (if another gomtg is using it, try again): …` | On Windows, a database that is in use cannot be replaced. Run `gomtg sync` again. |
