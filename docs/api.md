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
| `XDG_CONFIG_HOME` | base directory of the default config file | |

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

## `gomtg completion` and `gomtg help`

`gomtg completion SHELL` prints a completion script for `bash`, `zsh`, `fish` or `powershell`. `gomtg help COMMAND` shows a command's help. Both work even when the config file is broken.

## Errors and exit codes

| Exit code | Meaning |
|---|---|
| 0 | success |
| 1 | any error |

Errors go to stderr as `Error: …`, also with `--json`. An unknown flag or an extra argument also prints the command's usage.
