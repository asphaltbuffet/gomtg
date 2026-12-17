# Installation

## Install the tool

### With Go

Needs Go 1.27.4 or newer. There is no CGo, so no C compiler is needed.

```bash
go install github.com/asphaltbuffet/gomtg@latest
```

This puts `gomtg` in `$(go env GOPATH)/bin`, or in `GOBIN` if you set it. That directory must be on your `PATH`.

### With Nix

Run it without installing:

```bash
nix run github:asphaltbuffet/gomtg -- odds --size 60 --hits 4 --turn 3
```

Or add it to a flake:

```nix
inputs.gomtg.url = "github:asphaltbuffet/gomtg";
```

The flake provides `packages.<system>.default`, and `overlays.default`, which adds `pkgs.gomtg`.

### Check that it works

```bash
gomtg odds --size 60 --hits 4 --turn 3
```

The table should show 52.77% for "At least 1". No configuration is needed; to change the defaults, see [Configuration](usage.md#configuration).

## Set up for development

### 1. Get the code

The project uses [jujutsu](https://jj-vcs.github.io/jj/):

```bash
jj git clone https://github.com/asphaltbuffet/gomtg
cd gomtg
```

### 2. Get the tools

With [Nix](https://nixos.org/) (flakes enabled), the dev shell provides Go, mise, jj, gopls, GoReleaser Pro, gomod2nix and `gh`:

```bash
nix develop
```

If you use direnv, `direnv allow` does this whenever you enter the directory.

Without Nix, install Go 1.27.4 and [mise](https://mise.jdx.dev/) yourself.

Either way, mise then installs gotestsum, golangci-lint, changie, goimports, stringer and mockery:

```bash
mise install
```

### 3. Build and run

```bash
mise run build
./dist/gomtg odds --size 60 --hits 4 --turn 3
```

### 4. Check your changes

```bash
mise run lint
mise run test
```

## Tasks

| Task | What it does | Also needs |
|---|---|---|
| `mise run build` | builds `dist/gomtg` with version information | |
| `mise run test` | runs the tests with the race detector | a C compiler, for the race detector |
| `mise run lint` | runs golangci-lint | |
| `mise run lint-fix` | the same, fixing what it can | |
| `mise run cover` | writes `bin/coverage.html` | |
| `mise run generate` | runs `go generate` (stringer) and mockery | |
| `mise run mod-tidy` | updates `go.mod`, `go.sum` and `gomod2nix.toml` | Nix |
| `mise run snapshot` | builds a local snapshot with GoReleaser | Nix, GoReleaser Pro |
| `mise run dev` | generate, lint, test and snapshot | Nix, GoReleaser Pro |

Run `mise run mod-tidy` after changing a dependency. The Nix build reads `gomod2nix.toml`, and CI fails if it is out of date.

## Releases

1. Describe each change with `changie new` as you make it.
2. Run `mise run pre-release <major|minor|patch>`, then open a pull request with the result.
3. After merging, run `mise run release` from the tip of `main`. It tags the version, and CI builds and publishes it for Linux, macOS and Windows.
