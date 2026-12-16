# gomtg

> A command-line tool for building and analyzing Magic: The Gathering decks.

## Installation

```bash
go install github.com/asphaltbuffet/gomtg@latest
```

Or with Nix:

```nix
# flake.nix input
gomtg.url = "github:asphaltbuffet/gomtg";
```

## Usage

### Draw odds

```bash
gomtg odds --size 60 --hits 4 --turn 3
```

Shows the chance of drawing exactly, and at least, one hit by turn 3 from a 60-card library with 4 hits. A hit is any card you want to draw, such as a copy of one card or any land. No deck or card data is needed.

| Flag | Meaning |
|---|---|
| `--at-least N` | number of hits wanted (default 1) |
| `--play` | going first in a two-player game, which skips the turn 1 draw |
| `--mulligans N` | also show the chance that one of the first N + 1 opening hands works; needs `--turn 0` |
| `--json` | print the result as JSON |

Every opening hand counts as 7 cards, before any are put back for a mulligan. The `--mulligans` chance is therefore too high if you want more hits than you would keep, such as 5 hits after 3 mulligans.

### Configuration

Settings are read from the first of: `--config`, `GOMTG_CONFIG`, and `$XDG_CONFIG_HOME/gomtg/gomtg.toml` (by default `~/.config/gomtg/gomtg.toml`). `--no-config` skips the file.

```toml
format = "commander" # default deck format; "standard" if not set
```

`GOMTG_FORMAT` overrides the file.

The output mode is not a file setting. Use `--json` or `GOMTG_JSON=true`, and `--quiet` or `GOMTG_QUIET=true`. A flag wins over its variable.

## Development

```bash
nix develop       # enter dev shell
mise run build    # build
mise run test     # test
mise run lint     # lint
```

## License

MIT — see [LICENSE](LICENSE)
