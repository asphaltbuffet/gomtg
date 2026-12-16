# Testing

## Running the tests

```bash
mise run test     # everything, with the race detector; writes bin/coverage.out
mise run cover    # the same, plus bin/coverage.html
```

mise skips `test` when no Go file has changed since the last run. To run it anyway, use `mise run --force test`.

One package, or one test:

```bash
gotestsum -- -race ./internal/analysis/
gotestsum -- -run TestOddsCmd ./cmd/
```

Plain `go test ./...` works too.

## What is covered

| Package | Kind | What the tests check |
|---|---|---|
| `internal/analysis` | unit | draw chances against known values, edge cases, rejected inputs |
| `internal/config` | unit | which file is read, precedence, broken and missing files |
| `internal/render` | unit | the text of the tables |
| `cmd` | end to end | whole commands: flags, environment, config file, table, JSON and errors |

`internal/app`, `internal/cli` and `internal/styles` have no tests of their own. The `cmd` tests run through them.

## How the tests are written

- **Expected odds are calculated separately.** The values in `draw_test.go` are exact fractions worked out with `math/big`, not output copied from the code being tested.
- **Properties are checked as well as examples.** `TestDraw_ChancesStayInRange` tries every draw from libraries of up to 20 cards.
- **JSON field names are pinned.** `TestOddsCmd_JSONFieldNames` compares the raw JSON text. A test that decoded the output into the same struct would not notice a renamed field.
- **Your own settings are never read.** `setDefaultConfig` in `cmd` and `isolateEnv` in `internal/config` clear the `GOMTG_` variables and point `XDG_CONFIG_HOME` at a temporary directory. Call one of them first in any test that loads the config.
- **Config tests use an in-memory filesystem** through `config.NewWithFS`.

Use `require` for a condition the rest of the test depends on, and `assert` for everything else.

## Coverage and CI

Codecov's target for the project is 80%, and it allows a drop of up to 5% (`codecov.yml`).

For each pull request, the main workflow builds the project, runs these tests and the linter, and checks for known vulnerabilities with govulncheck. It also fails if building or tidying changes any committed file. CodeQL runs separately.
