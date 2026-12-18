# Command reference

gomtg's public interface is its command line and its JSON output. For worked examples, see the [usage guide](usage.md).

## Global flags

| Flag | Default | Meaning |
|---|---|---|
| `-j`, `--json` | `false` | print the result as JSON |
| `--quiet` | `false` | hide non-essential messages |
| `--config PATH` | see [Configuration](usage.md#configuration) | config file to read |
| `--no-config` | `false` | skip the config file |
| `-h`, `--help` | | show help for a command |

## Environment variables

| Variable | Meaning | Overridden by |
|---|---|---|
| `GOMTG_JSON` | `true` or `false`: JSON output | `--json` |
| `GOMTG_QUIET` | `true` or `false`: quiet output | `--quiet` |
| `GOMTG_CONFIG` | config file path | `--config` |
| `GOMTG_FORMAT` | default deck format | |
| `GOMTG_MAX_DATA_AGE` | days before card data counts as old, at least 1 | |
| `XDG_CONFIG_HOME` | base directory of the default config file | |
| `XDG_DATA_HOME` | base directory of the card database | |

An empty variable counts as unset.

## `gomtg odds`

Shows the chance of drawing exactly, and at least, a number of hits by a turn.

```
gomtg odds --size N --hits N --turn N [--at-least N] [--play] [--mulligans N]
```

| Flag | Required | Default | Meaning | Allowed |
|---|---|---|---|---|
| `--size` | yes | | cards in the library | 1 to 1,000,000 |
| `--hits` | yes | | cards in the library that count as a hit | 0 to `--size` |
| `--turn` | yes | | turn to count to; 0 is the opening hand | 0 or more, while the library lasts |
| `--at-least` | no | 1 | number of hits wanted | 0 or more |
| `--play` | no | `false` | going first in a two-player game | |
| `--mulligans` | no | 0 | opening hands that may be thrown back | 0 or more; above 0 needs `--turn 0` |

Cards seen is 7 plus the turn number. With `--play` it is one fewer from turn 1 on, because the player who goes first skips the first draw. The opening hand is always 7.

Asking for more hits than could be drawn is allowed, and the chance is 0.

### JSON result

```console
$ gomtg odds --size 99 --hits 37 --turn 0 --at-least 3 --mulligans 1 --json
{
  "size": 99,
  "hits": 37,
  "turn": 0,
  "play": false,
  "cards_seen": 7,
  "at_least": 3,
  "exact_chance": 0.2911564765070183,
  "at_least_chance": 0.5246842417115682,
  "mulligan": {
    "mulligans": 1,
    "hands": 2,
    "chance": 0.7740749299226931
  }
}
```

| Field | Type | Meaning |
|---|---|---|
| `size`, `hits`, `turn`, `play`, `at_least` | number or boolean | the inputs, after defaults |
| `cards_seen` | number | cards drawn by that turn |
| `exact_chance` | number, 0 to 1 | chance of exactly `at_least` hits |
| `at_least_chance` | number, 0 to 1 | chance of `at_least` hits or more |
| `mulligan` | object | present only when `--mulligans` is above 0 |
| `mulligan.mulligans` | number | the `--mulligans` value |
| `mulligan.hands` | number | opening hands looked at: `mulligans` + 1 |
| `mulligan.chance` | number, 0 to 1 | chance that at least one of those hands has `at_least` hits or more |

## `gomtg curve`

Shows how many spells a deck has at each mana value.

```
gomtg curve [file]
```

| Argument | Meaning |
|---|---|
| `file` | A plain-text decklist from Moxfield, Archidekt, Arena, or MTGO. Use `-`, or leave it out when a decklist is piped in, to read stdin. With no file and a terminal on stdin, the command fails instead of waiting. |

`curve` has no flags of its own. Besides the [global flags](#global-flags):

- Main-deck cards and Commanders are counted. A Commander comes from a `Commander` header in the decklist. Lands (a front face with the Land type), the Sideboard, and Maybeboard cards are not. A Land MDFC counts as a spell.
- A card's mana value is the one Scryfall gives the whole card, rounded down. Everything from 7 up is in the last bucket.
- Card data is downloaded first if there is none. Data more than `max_data_age` days old only causes a warning on stderr; run `gomtg sync` to update it. `--quiet` hides warnings and progress.
- Names that no Card has are left out of every count, listed in a warning, and returned in `unrecognized`. Lines that cannot be read are skipped with a warning. Cards under a header the parser does not know (such as `Lands:`), and cards that a blank line moved to the sideboard in a file without headers, are not counted and are named in a warning. Neither changes the exit code.

### JSON result

| Field | Type | Meaning |
|---|---|---|
| `curve` | array | Eight entries for mana values 0 to 7, the last meaning 7 or more |
| `curve[].mana_value` | number | The mana value of the bucket |
| `curve[].count` | number | Copies of spells in the bucket |
| `curve[].percent` | number | Share of all spells, 0 to 100, unrounded |
| `spells` | number | Copies of spells counted |
| `average_mana_value` | number or `null` | Average over the spells, `null` when there are none |
| `lands` | number | Copies of Lands |
| `commanders` | array of strings | Names of the Commanders found |
| `resolved` | number | Copies whose Card was found |
| `total` | number | Copies in the main deck and Commanders |
| `unrecognized` | array | `{name, count}` for each name no Card has |

## `gomtg roles`

Shows how many cards fill each Role.

```
gomtg roles [file]
```

The argument, the decklist rules, the Commander rules, the card data download, and the warnings are the same as for [`curve`](#gomtg-curve). Besides the [global flags](#global-flags):

- Main-deck cards and Commanders are counted, by copies. The Sideboard and Maybeboard are not.
- A card's Roles come from its rules text, type line, and the mana it makes; [Roles](roles.md) says what each one means. If the decklist names a category for a card, as Archidekt exports do (`1x Sol Ring (c21) 263 [Ramp]`), and the category is the name of a Role, the card has that Role too. A category never removes a Role.
- A card that fits no Role has none. Lands with no Role are counted in `roleless_lands` and not listed.

### JSON result

| Field | Type | Meaning |
|---|---|---|
| `roles` | array | Seven entries, always in this order: Ramp, Card Draw, Spot Removal, Counterspell, Board Wipe, Tutor, Protection |
| `roles[].role` | string | The Role's name, such as `Card Draw` |
| `roles[].count` | number | Copies of cards that fill the Role. A card with several Roles is in several counts |
| `roles[].cards` | array | `{name, quantity}` for each card, by name |
| `no_role` | array | `{name, quantity}` for each spell with no Role, by name |
| `roleless_lands` | number | Copies of Lands with no Role |
| `commanders` | array of strings | Names of the Commanders found |
| `resolved` | number | Copies whose Card was found |
| `total` | number | Copies in the main deck and Commanders |
| `unrecognized` | array | `{name, count}` for each name no Card has |

## `gomtg sync`

Downloads card data from Scryfall and builds the local card database.

```
gomtg sync [--force]
```

| Flag | Default | Meaning |
|---|---|---|
| `--force` | `false` | update even if the data is fresh |

Data is fresh while it is at most `max_data_age` days old, 7 by default. Age counts from the day Scryfall made the file. A missing or damaged database, or one from a gomtg version with a different layout, is always rebuilt.

The database is `$XDG_DATA_HOME/gomtg/cards.db`, or `~/.local/share/gomtg/cards.db`. A sync that fails or is interrupted leaves the old one as it was.

### JSON result

```json
{
  "status": "updated",
  "data_date": "2026-12-16T22:06:39Z",
  "age_days": 0,
  "cards": 35067,
  "printings": 113032,
  "skipped": 0,
  "path": "/home/you/.local/share/gomtg/cards.db"
}
```

| Field | Type | Meaning |
|---|---|---|
| `status` | string | `updated`: a new database was built. `fresh`: the data is within the age limit, so nothing was checked. `unchanged`: the data is past the limit, but Scryfall has nothing newer. |
| `data_date` | string | when Scryfall made the file |
| `age_days` | number | full days since then |
| `cards`, `printings` | number | what the database holds |
| `skipped` | number | entries that could not be read when the database was built |
| `path` | string | the database file |

Progress and warnings go to stderr, and `--quiet` hides them. If more than 1% of the entries cannot be read, the sync fails.

## `gomtg completion` and `gomtg help`

`gomtg completion SHELL` prints a completion script for `bash`, `zsh`, `fish` or `powershell`. `gomtg help COMMAND` shows a command's help. Both work even when the config file is broken.

## Errors and exit codes

| Exit code | Meaning |
|---|---|
| 0 | success |
| 1 | any error |

Errors go to stderr as `Error: …`, also with `--json`. An unknown flag or an extra argument also prints the command's usage.
