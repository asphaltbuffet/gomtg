# gomtg

> A command-line tool for building and analyzing Magic: The Gathering decks.

## 📚 Documentation

| | |
|---|---|
| [📖 Usage guide](docs/usage.md) | Answering real questions with `gomtg`, configuration, common errors |
| [🔌 Command reference](docs/api.md) | Every command, flag, JSON field and exit code |
| [🚀 Installation](docs/installation.md) | Installing it, and setting up for development |
| [⚙️ Architecture](docs/architecture.md) | Layers, data flow and patterns |
| [📁 Structure](docs/structure.md) | What lives where |
| [🧠 Technical decisions](docs/decisions.md) | Trade-offs and the reasons behind them |
| [🧪 Testing](docs/testing.md) | Running the tests and how they are written |
| [🗺️ Design](docs/design.md) | The full planned feature set |
| [📘 Glossary](CONTEXT.md) | What terms such as Library, Hit and Opening Hand mean here |

## Description

gomtg answers questions about a Magic deck from the terminal. One command exists today: `odds`, which works out the chance of drawing the cards you want by a given turn. It needs only numbers, so it works without a decklist, card data or a network connection.

It is useful for questions such as "do I see one of my 4 copies by turn 3?" or "how often do 37 lands give me at least 3 in my opening hand?"

The commands that read a decklist (legality, mana curve, land count, price and more) are planned in [docs/design.md](docs/design.md).

## Quick start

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

A *hit* is any card you want to draw, such as a copy of one card or any land. Add `--json` to use the result in a script.

## Quick installation

With Go 1.27.4 or newer:

```bash
go install github.com/asphaltbuffet/gomtg@latest
```

Or as a Nix flake input:

```nix
gomtg.url = "github:asphaltbuffet/gomtg";
```

See [docs/installation.md](docs/installation.md) for running it without installing and for the development setup.

## Technologies used

- **Language:** Go 1.27.4, without CGo
- **Command line:** [Cobra](https://github.com/spf13/cobra) for commands, [Viper](https://github.com/spf13/viper) for configuration, [Lip Gloss](https://github.com/charmbracelet/lipgloss) for tables
- **Testing:** [Testify](https://github.com/stretchr/testify), gotestsum, and Afero for in-memory files
- **Tooling:** Nix flake, mise tasks, golangci-lint, changie, GoReleaser, GitHub Actions

## Architecture

Each command reads its flags and calls the `app` layer, which runs a pure analysis function. The result is one struct, shown as a table or encoded as JSON, so the two outputs cannot disagree. See [docs/architecture.md](docs/architecture.md).

## Project structure

```
cmd/                 commands and flags
internal/
  app/               connects commands to analyses
  analysis/          odds math: pure functions
  render/            result tables
  cli/               table or JSON output
  config/            config file and environment
docs/                documentation, design and ADRs
CONTEXT.md           glossary
```

See [docs/structure.md](docs/structure.md) for the full tree.

## License

MIT — see [LICENSE](LICENSE)
