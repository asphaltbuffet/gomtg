# Config Loading and `odds` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the default config file load and reach commands, make lint run clean, and add `gomtg odds` for draw chances from plain numbers. One PR, closing #5 and #6.

**Architecture:** The config loader picks one path (flag, then env var, then XDG default) and reads it directly, so only a missing default file is tolerated. The root command stores the config in the context and `newApp(ctx)` hands it to the app. `odds` follows `docs/design.md`: `cmd` reads flags, `internal/app` calls a pure function in `internal/analysis`, and the one result struct goes to either JSON or `internal/render`.

**Tech Stack:** Go 1.27.4, cobra, viper, afero, lipgloss v2 (and its `table` package), goccy/go-json, testify 1.11.1 (new direct dependency), golangci-lint 2.16.

**Spec:** `docs/design.md` (sections "Architecture", "Fix first", "Odds", "Flags"), `CONTEXT.md` for terms, and GitHub issues #5 and #6.

## Global Constraints

- Go 1.27.4, no CGo.
- Version control is `jj`. Never run `git`. `jj commit -m` commits everything in the working copy; there is no staging step.
- No `&&` between shell commands; run them as separate calls.
- Never redeclare a persistent flag (`--quiet`, `--json`, `--config`, `--no-config`) as a local flag.
- `testify/assert` for non-fatal assertions, `testify/require` for preconditions.
- Wrap errors: `fmt.Errorf("context: %w", err)`.
- No type assertions or `any` casts. No magic numbers.
- Hand-written fakes only for internal interfaces (this plan needs none).
- Use glossary terms from `CONTEXT.md`: **Library**, not "draw pile" or "deck", when odds are meant.
- Analyses are pure: no file, network, or terminal work in `internal/analysis`.
- All styles come from `internal/styles`; never call `lipgloss.NewStyle()` in rendering code.
- `mise run lint` and `mise run test` must pass before each commit, except that Tasks 1 and 2 leave the named lint warnings for a later task.

## Review Focus

1. `--play` with `--turn 0`: an opening hand is 7 cards whoever goes first, not 6. (Task 5, `TestCardsSeen`)
2. `--json=false` or `--quiet=false` when the environment variable turns that mode on: the flag wins. (Task 3, `TestOutputMode`)
3. Quiet mode: `odds` still prints its result, because the result is essential output. (Task 6, `TestOddsCmd_QuietKeepsTheResult`)
4. Zero copies, or wanting more hits than there are copies: a chance of 0, not an error. (Task 5, `TestOdds_PossibleButHopeless`)
5. A bad value such as `GOMTG_JSON=maybe`: reported by variable name, not silently ignored. (Task 3, `TestOutputMode_BadEnvironment`)

## Decisions to confirm

- **`--play` on turn 0.** Issue #6 says "7 + turn, and one fewer with `--play`", which read literally gives a 6-card opening hand. Going first skips the turn 1 draw, so this plan subtracts the card only from turn 1 on. It matters because `--mulligans` requires turn 0.
- **`--size`, `--copies`, and `--turn` are required flags.** Issue #12 will relax the first two when a Deck can supply them.
- **JSON and quiet mode are not config file settings** (decided in review). They come from `--json` / `GOMTG_JSON` and `--quiet` / `GOMTG_QUIET`; a flag wins over its variable.
- **The first config file setting is `format`.** With JSON and quiet gone the file would hold nothing, and issue #5 needs its settings to reach the app. `docs/design.md` already lists the default deck format as a file setting, with `standard` as the fallback. Nothing reads it yet, and its value is not checked until the table of formats exists.

## File Structure

| File | Change | Job |
|---|---|---|
| `.golangci.yml` | modify | Valid `exhaustive` value |
| `.github/workflows/build.yml` | modify | Lint with a version that supports Go 1.27 |
| `internal/config/config.go` | rewrite | `format` setting; output mode kept out of the file; reorder for lint |
| `internal/config/loader.go` | rewrite | Pick the config path and read it |
| `internal/config/config_test.go` | create | Each way of finding the file |
| `internal/app/app.go` | modify | `Config()` and `Odds()` |
| `cmd/root.go` | modify | Pass the loaded config to the app; flag overrides |
| `cmd/root_test.go` | create | Config reaches the app; shared test helper |
| `internal/analysis/doc.go`, `draw.go`, `draw_test.go` | create | Shared hypergeometric math |
| `internal/analysis/odds.go`, `odds_test.go` | create | Odds options, checks, and result |
| `internal/cli/output.go` | modify | `Result`: one value as JSON or a table |
| `internal/render/doc.go`, `odds.go`, `odds_test.go` | create | The odds table |
| `cmd/odds.go`, `odds_test.go` | create | The command |
| `README.md`, `docs/design.md`, `.changes/unreleased/` | modify | Docs and changelog entries |

---

### Task 1: Make the linter run

**Files:**
- Modify: `.golangci.yml` (the `exhaustive` setting)
- Modify: `.github/workflows/build.yml` (last line)
- Modify: `internal/config/config.go`
- Modify: `cmd/root.go:13`

**Interfaces:**
- Consumes: nothing
- Produces: a working `mise run lint`. No Go signatures change.

Background: golangci-lint 2.16 renamed the `exhaustive` check `map` to `mapliteral`, so `golangci-lint config verify` fails and `mise run lint` stops there. CI separately pins v2.9, which is built with Go 1.26 and refuses a module that targets Go 1.27.4.

- [ ] **Step 1: Commit the plan on its own**

```bash
jj commit docs/superpowers -m "docs: add plan for config loading and odds"
```

- [ ] **Step 2: See the failure**

Run: `golangci-lint config verify`
Expected: FAIL with `value must be one of 'switch', 'mapliteral', 'typeswitch'`

- [ ] **Step 3: Fix the linter config**

In `.golangci.yml`:

```yaml
    exhaustive:
      check:
        - switch
        - mapliteral
```

- [ ] **Step 4: Fix the CI version**

In `.github/workflows/build.yml`, under the `golangci-lint` step:

```yaml
          version: v2.16
```

- [ ] **Step 5: Fix the simple warnings**

In `cmd/root.go`, add a doc comment:

```go
// NewRootCmd builds the gomtg command tree.
func NewRootCmd() *cobra.Command {
```

In `internal/config/config.go`, move the methods `IsJSON` and `IsQuiet` (with their comments, unchanged) from above `New` to just below `GetDefaults`, because `funcorder` wants constructors first. Then make the comment near the end of the file link its type:

```go
// Ensure Config implements the [fmt.Stringer] interface for debugging.
var _ fmt.Stringer = (*Config)(nil)
```

- [ ] **Step 6: Check the result**

Run: `golangci-lint config verify`
Expected: no output, exit code 0

Run: `golangci-lint run`
Expected: exactly 2 issues, both fixed by later tasks: `nestif` in `internal/config/loader.go` (Task 2) and `unused` for `newApp` in `cmd/root.go` (Task 3)

- [ ] **Step 7: Commit**

```bash
jj commit -m "fix: make the lint task run"
```

---

### Task 2: Load the default config file

**Files:**
- Rewrite: `internal/config/config.go`
- Modify: `cmd/root.go` (two assignments)
- Rewrite: `internal/config/loader.go`
- Create: `internal/config/config_test.go`
- Modify: `go.mod`, `go.sum`, `gomod2nix.toml` (generated)

**Interfaces:**
- Consumes: nothing
- Produces, in package `config`:
  - `const DefaultFormat = "standard"`
  - `type Config struct { Format string; Output OutputConfig }`
  - `type OutputConfig struct { JSON, Quiet bool }`, never read from the file
  - `New(fp string) (*Config, error)` and `NewWithFS(fs afero.Fs, fp string) (*Config, error)` keep their signatures, but now load the default file and return an error for an unreadable or invalid one

- [ ] **Step 1: Write the tests**

Create `internal/config/config_test.go`:

```go
package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/config"
)

const (
	commanderConfig = "format = \"commander\"\n"
	modernConfig    = "format = \"modern\"\n"
)

// isolateEnv keeps the developer's own config out of the test and returns the
// default config file path.
func isolateEnv(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("GOMTG_CONFIG", "")
	t.Setenv("GOMTG_FORMAT", "")

	return filepath.Join(dir, "gomtg", "gomtg.toml")
}

func writeFile(t *testing.T, fsys afero.Fs, path, content string) {
	t.Helper()
	require.NoError(t, afero.WriteFile(fsys, path, []byte(content), 0o600))
}

func TestNewWithFS_DefaultXDGFile(t *testing.T) {
	fsys := afero.NewMemMapFs()
	writeFile(t, fsys, isolateEnv(t), commanderConfig)

	cfg, err := config.NewWithFS(fsys, "")

	require.NoError(t, err)
	assert.Equal(t, "commander", cfg.Format)
}

func TestNewWithFS_DefaultHomeFile(t *testing.T) {
	isolateEnv(t)
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", home)

	fsys := afero.NewMemMapFs()
	writeFile(t, fsys, filepath.Join(home, ".config", "gomtg", "gomtg.toml"), commanderConfig)

	cfg, err := config.NewWithFS(fsys, "")

	require.NoError(t, err)
	assert.Equal(t, "commander", cfg.Format)
}

func TestNewWithFS_MissingDefaultFileUsesDefaults(t *testing.T) {
	isolateEnv(t)

	cfg, err := config.NewWithFS(afero.NewMemMapFs(), "")

	require.NoError(t, err)
	assert.Equal(t, "standard", cfg.Format)
	assert.Equal(t, config.GetDefaults(), cfg)
}

func TestNewWithFS_BadDefaultFileIsReported(t *testing.T) {
	tests := map[string]string{
		"not TOML":   "format = \n",
		"wrong type": "format = [\"commander\", \"modern\"]\n",
	}

	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			path := isolateEnv(t)
			fsys := afero.NewMemMapFs()
			writeFile(t, fsys, path, content)

			_, err := config.NewWithFS(fsys, "")

			require.ErrorContains(t, err, path)
		})
	}
}

func TestNew_UnreadableDefaultFileIsReported(t *testing.T) {
	// A directory in place of the file fails to read even when run as root.
	path := isolateEnv(t)
	require.NoError(t, os.MkdirAll(path, 0o700))

	_, err := config.New("")

	require.ErrorContains(t, err, path)
}

func TestNewWithFS_OutputModeIsNotAFileSetting(t *testing.T) {
	fsys := afero.NewMemMapFs()
	writeFile(t, fsys, isolateEnv(t), "json = true\nquiet = true\n[output]\njson = true\nquiet = true\n")

	cfg, err := config.NewWithFS(fsys, "")

	require.NoError(t, err)
	assert.False(t, cfg.IsJSON())
	assert.False(t, cfg.IsQuiet())
}

func TestNewWithFS_Precedence(t *testing.T) {
	t.Run("GOMTG_CONFIG beats default file", func(t *testing.T) {
		fsys := afero.NewMemMapFs()
		writeFile(t, fsys, isolateEnv(t), modernConfig)
		writeFile(t, fsys, "/env.toml", commanderConfig)
		t.Setenv("GOMTG_CONFIG", "/env.toml")

		cfg, err := config.NewWithFS(fsys, "")

		require.NoError(t, err)
		assert.Equal(t, "commander", cfg.Format)
	})

	t.Run("explicit path beats GOMTG_CONFIG", func(t *testing.T) {
		isolateEnv(t)
		fsys := afero.NewMemMapFs()
		writeFile(t, fsys, "/env.toml", modernConfig)
		writeFile(t, fsys, "/flag.toml", commanderConfig)
		t.Setenv("GOMTG_CONFIG", "/env.toml")

		cfg, err := config.NewWithFS(fsys, "/flag.toml")

		require.NoError(t, err)
		assert.Equal(t, "commander", cfg.Format)
	})

	t.Run("GOMTG_FORMAT beats the file", func(t *testing.T) {
		fsys := afero.NewMemMapFs()
		writeFile(t, fsys, isolateEnv(t), modernConfig)
		t.Setenv("GOMTG_FORMAT", "commander")

		cfg, err := config.NewWithFS(fsys, "")

		require.NoError(t, err)
		assert.Equal(t, "commander", cfg.Format)
	})

	t.Run("GOMTG_FORMAT applies without a file", func(t *testing.T) {
		isolateEnv(t)
		t.Setenv("GOMTG_FORMAT", "commander")

		cfg, err := config.NewWithFS(afero.NewMemMapFs(), "")

		require.NoError(t, err)
		assert.Equal(t, "commander", cfg.Format)
	})
}

func TestNewWithFS_MissingNamedFileIsReported(t *testing.T) {
	t.Run("explicit path", func(t *testing.T) {
		isolateEnv(t)

		_, err := config.NewWithFS(afero.NewMemMapFs(), "/nope.toml")

		require.ErrorContains(t, err, "/nope.toml")
	})

	t.Run("GOMTG_CONFIG", func(t *testing.T) {
		isolateEnv(t)
		t.Setenv("GOMTG_CONFIG", "/nope.toml")

		_, err := config.NewWithFS(afero.NewMemMapFs(), "")

		require.ErrorContains(t, err, "/nope.toml")
	})
}
```

- [ ] **Step 2: Add testify**

```bash
go get github.com/stretchr/testify@v1.11.1
```

```bash
go mod tidy
```

Run these after writing the tests: `go mod tidy` drops a module nothing imports, and the tests will not build until it has run.

- [ ] **Step 3: Run the tests to see them fail**

Run: `gotestsum -- -race ./internal/config/...`
Expected: FAIL to build: `cfg.Format undefined`

- [ ] **Step 4: Add the setting, then see the loading tests fail**

Replace `internal/config/config.go`:

```go
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/afero"
)

type configKeyType int

// ConfigKey is the context key for the Config value.
const ConfigKey configKeyType = iota

// DefaultFormat is the deck format used when none is configured.
const DefaultFormat = "standard"

// Config holds the complete application configuration.
type Config struct {
	// Format is the deck format to use when a command is not given one.
	Format string `mapstructure:"format" toml:"format"`

	// Output is set from flags and environment variables, never from the file.
	Output OutputConfig `mapstructure:"-" toml:"-"`
}

// OutputConfig holds the output mode for one run.
type OutputConfig struct {
	JSON  bool
	Quiet bool
}

// New creates a Config from the given optional filepath.
// If filepath is empty, checks GOMTG_CONFIG env var, then default XDG locations.
func New(fp string) (*Config, error) {
	return NewWithFS(afero.NewOsFs(), fp)
}

// NewWithFS creates a Config using the given filesystem (useful for testing).
func NewWithFS(fs afero.Fs, fp string) (*Config, error) {
	return loadConfig(fs, fp)
}

// GetDefaults returns a Config populated with default values.
func GetDefaults() *Config {
	return &Config{Format: DefaultFormat}
}

// IsJSON reports whether JSON output mode is active.
func (c *Config) IsJSON() bool {
	return c.Output.JSON
}

// IsQuiet reports whether quiet mode is active.
func (c *Config) IsQuiet() bool {
	return c.Output.Quiet
}

// DefaultConfigPath returns the XDG-compliant default config file path.
func DefaultConfigPath() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "gomtg", "gomtg.toml")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "gomtg", "gomtg.toml")
}

// Ensure Config implements the [fmt.Stringer] interface for debugging.
var _ fmt.Stringer = (*Config)(nil)

func (c *Config) String() string {
	return fmt.Sprintf("Config{format:%s json:%t quiet:%t}", c.Format, c.Output.JSON, c.Output.Quiet)
}
```

In the old `internal/config/loader.go`, nothing changes yet. In `cmd/root.go`, keep the flag overrides compiling (Task 3 replaces them):

```go
			if quiet, _ := cmd.Flags().GetBool("quiet"); quiet {
				cfg.Output.Quiet = true
			}
			if jsonOut, _ := cmd.Flags().GetBool("json"); jsonOut {
				cfg.Output.JSON = true
			}
```

Run: `gotestsum -- -race ./internal/config/...`
Expected: FAIL in the default-file, defaults, bad-file, unreadable-file, and both `GOMTG_FORMAT` tests, because the default file is never found and no default format is set

- [ ] **Step 5: Rewrite the loader**

Replace `internal/config/loader.go`. `SetConfigFile` makes viper read exactly that path and return the plain file error, so a missing file can be told apart from a broken one.

```go
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/spf13/afero"
	"github.com/spf13/viper"
)

func loadConfig(fsys afero.Fs, fp string) (*Config, error) {
	v := viper.New()
	v.SetFs(fsys)
	v.SetEnvPrefix("GOMTG")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.SetConfigType("toml")
	v.SetDefault("format", DefaultFormat) // also lets GOMTG_FORMAT apply when no file sets it

	path, required := resolvePath(fp)
	v.SetConfigFile(path)

	if err := v.ReadInConfig(); err != nil {
		if required || !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("reading config %q: %w", path, err)
		}
	}

	cfg := GetDefaults()
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("unmarshaling config %q: %w", path, err)
	}

	return cfg, nil
}

// resolvePath picks the config file to read: fp, then GOMTG_CONFIG, then the
// default XDG location. It also reports whether that file must exist, which is
// true only when the user named it.
func resolvePath(fp string) (string, bool) {
	if fp != "" {
		return fp, true
	}

	if envPath := os.Getenv("GOMTG_CONFIG"); envPath != "" {
		return envPath, true
	}

	return DefaultConfigPath(), false
}
```

- [ ] **Step 6: Run the tests to see them pass**

Run: `gotestsum -- -race ./internal/config/...`
Expected: PASS

- [ ] **Step 7: Update the dependency files**

Run: `mise run mod-tidy`
Expected: `go.mod` lists `github.com/stretchr/testify v1.11.1` as a direct dependency, and `gomod2nix.toml` gains testify, go-spew, go-difflib, and yaml.v3.

Run: `golangci-lint run`
Expected: 1 issue, `unused` for `newApp` (fixed in Task 3)

- [ ] **Step 8: Commit**

```bash
jj commit -m "fix: load the default config file"
```

---

### Task 3: Pass the loaded config to the app

**Files:**
- Modify: `cmd/root.go`
- Modify: `internal/app/app.go`
- Create: `cmd/root_test.go`

**Interfaces:**
- Consumes: `config.New`, `config.GetDefaults`, and `cli.GetConfig(ctx context.Context) (*config.Config, bool)` (exists in `internal/cli/flags.go`)
- Produces:
  - `newApp(ctx context.Context) (*app.App, error)` in package `cmd`
  - `(*app.App).Config() *config.Config`
  - test helper `setDefaultConfig(t *testing.T, content string)` in package `cmd`, reused by Task 6

- [ ] **Step 1: Write the tests**

Create `cmd/root_test.go`. It is in package `cmd`, not `cmd_test`, because it calls the unexported `newApp`.

```go
package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/config"
)

// setDefaultConfig clears gomtg's environment variables and points the default
// config location at a temp directory, so the developer's own settings are never
// read. It writes content there unless empty.
func setDefaultConfig(t *testing.T, content string) {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	for _, name := range []string{"GOMTG_CONFIG", "GOMTG_FORMAT", "GOMTG_JSON", "GOMTG_QUIET"} {
		t.Setenv(name, "")
	}

	if content == "" {
		return
	}

	require.NoError(t, os.Mkdir(filepath.Join(dir, "gomtg"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "gomtg", "gomtg.toml"), []byte(content), 0o600))
}

// appConfig runs a throwaway subcommand and returns the config its App received.
func appConfig(t *testing.T, args ...string) (*config.Config, error) {
	t.Helper()

	var got *config.Config

	root := NewRootCmd()
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	root.AddCommand(&cobra.Command{
		Use: "probe",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := newApp(cmd.Context())
			if err != nil {
				return err
			}
			got = a.Config()
			return nil
		},
	})
	root.SetArgs(append([]string{"probe"}, args...))

	err := root.ExecuteContext(t.Context())

	return got, err
}

func TestConfigFileReachesApp(t *testing.T) {
	t.Run("default file", func(t *testing.T) {
		setDefaultConfig(t, "format = \"commander\"\n")

		cfg, err := appConfig(t)

		require.NoError(t, err)
		assert.Equal(t, "commander", cfg.Format)
	})

	t.Run("config flag", func(t *testing.T) {
		setDefaultConfig(t, "format = \"modern\"\n")
		path := filepath.Join(t.TempDir(), "custom.toml")
		require.NoError(t, os.WriteFile(path, []byte("format = \"commander\"\n"), 0o600))

		cfg, err := appConfig(t, "--config", path)

		require.NoError(t, err)
		assert.Equal(t, "commander", cfg.Format)
	})

	t.Run("no-config skips the file", func(t *testing.T) {
		setDefaultConfig(t, "format = \"commander\"\n")

		cfg, err := appConfig(t, "--no-config")

		require.NoError(t, err)
		assert.Equal(t, config.GetDefaults(), cfg)
	})
}

func TestBadConfigFile(t *testing.T) {
	t.Run("is reported", func(t *testing.T) {
		setDefaultConfig(t, "format = \n")

		_, err := appConfig(t)

		require.ErrorContains(t, err, "loading config")
	})

	t.Run("is skipped with no-config", func(t *testing.T) {
		setDefaultConfig(t, "format = \n")

		_, err := appConfig(t, "--no-config")

		require.NoError(t, err)
	})
}

func TestOutputMode(t *testing.T) {
	tests := map[string]struct {
		env  string
		args []string
		want bool
	}{
		"off by default":               {"", nil, false},
		"flags":                        {"", []string{"--json", "--quiet"}, true},
		"environment":                  {"1", nil, true},
		"environment false":            {"false", nil, false},
		"flags beat environment":       {"true", []string{"--json=false", "--quiet=false"}, false},
		"environment with --no-config": {"true", []string{"--no-config"}, true},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			setDefaultConfig(t, "")
			t.Setenv("GOMTG_JSON", tt.env)
			t.Setenv("GOMTG_QUIET", tt.env)

			cfg, err := appConfig(t, tt.args...)

			require.NoError(t, err)
			assert.Equal(t, tt.want, cfg.IsJSON())
			assert.Equal(t, tt.want, cfg.IsQuiet())
		})
	}
}

func TestOutputMode_BadEnvironment(t *testing.T) {
	for _, name := range []string{"GOMTG_JSON", "GOMTG_QUIET"} {
		t.Run(name, func(t *testing.T) {
			setDefaultConfig(t, "")
			t.Setenv(name, "maybe")

			_, err := appConfig(t)

			require.ErrorContains(t, err, name)
		})
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `gotestsum -- -race ./cmd/...`
Expected: FAIL to build: `too many arguments in call to newApp` and `a.Config undefined`

- [ ] **Step 3: Expose the config on the app**

Append to `internal/app/app.go`:

```go
// Config returns the config the App was created with.
func (a *App) Config() *config.Config { return a.cfg }
```

- [ ] **Step 4: Use the loaded config**

Replace `cmd/root.go`. Besides `newApp`, this reads the output mode from flags and environment variables, and stops cobra from printing the whole usage text after errors that are not about flag syntax.

```go
package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/cli"
	"github.com/asphaltbuffet/gomtg/internal/config"
)

// NewRootCmd builds the gomtg command tree.
func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "gomtg",
		Short: "A command-line tool for building and analyzing Magic: The Gathering decks.",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// The flags parsed, so a later error is not about how to call gomtg.
			cmd.SilenceUsage = true

			configPath, _ := cmd.Flags().GetString("config")
			noConfig, _ := cmd.Flags().GetBool("no-config")

			var cfg *config.Config
			var err error

			if noConfig {
				cfg = config.GetDefaults()
			} else {
				cfg, err = config.New(configPath)
				if err != nil {
					return fmt.Errorf("loading config: %w", err)
				}
			}

			cfg.Output, err = outputConfig(cmd)
			if err != nil {
				return err
			}

			cmd.SetContext(context.WithValue(cmd.Context(), config.ConfigKey, cfg))
			return nil
		},
	}

	rootCmd.PersistentFlags().Bool("quiet", false, "suppress non-essential output (or set GOMTG_QUIET)")
	rootCmd.PersistentFlags().BoolP("json", "j", false, "output as JSON (or set GOMTG_JSON)")
	rootCmd.PersistentFlags().String("config", "", "config file path (default: XDG config dirs)")
	rootCmd.PersistentFlags().Bool("no-config", false, "skip config file loading")

	return rootCmd
}

// Execute runs the root command.
func Execute(ctx context.Context) error {
	return NewRootCmd().ExecuteContext(ctx)
}

// newApp creates an App from the config that PersistentPreRunE stored in ctx.
func newApp(ctx context.Context) (*app.App, error) {
	cfg, ok := cli.GetConfig(ctx)
	if !ok {
		return nil, errors.New("config not loaded")
	}

	return app.New(cfg)
}

// outputConfig reads the output mode from flags and environment variables.
func outputConfig(cmd *cobra.Command) (config.OutputConfig, error) {
	jsonOut, err := boolSetting(cmd, "json", "GOMTG_JSON")
	if err != nil {
		return config.OutputConfig{}, err
	}

	quiet, err := boolSetting(cmd, "quiet", "GOMTG_QUIET")
	if err != nil {
		return config.OutputConfig{}, err
	}

	return config.OutputConfig{JSON: jsonOut, Quiet: quiet}, nil
}

// boolSetting returns the flag's value if the user set it, then the environment
// variable's, then the flag's default.
func boolSetting(cmd *cobra.Command, flag, env string) (bool, error) {
	raw := os.Getenv(env)
	if raw == "" || cmd.Flags().Changed(flag) {
		return cmd.Flags().GetBool(flag)
	}

	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false, got %q", env, raw)
	}

	return value, nil
}
```

- [ ] **Step 5: Run the tests and the linter**

Run: `mise run test`
Expected: PASS

Run: `mise run lint`
Expected: `0 issues.`

- [ ] **Step 6: Commit**

```bash
jj commit -m "fix: use the loaded config in the app"
```

---

### Task 4: Shared draw math

**Files:**
- Create: `internal/analysis/doc.go`, `internal/analysis/draw.go`, `internal/analysis/draw_test.go`

**Interfaces:**
- Consumes: nothing
- Produces, in package `analysis`:
  - `type Draw struct { Size, Copies, Seen int }`
  - `func (d Draw) Exactly(n int) float64`
  - `func (d Draw) AtLeast(n int) float64`
  - test constant `tolerance` in package `analysis_test`, reused by Task 5

Background: drawing without replacement follows the hypergeometric distribution. The chance of exactly `n` hits is `C(Copies, n) * C(Size-Copies, Seen-n) / C(Size, Seen)`. `Draw` does not check its fields; callers do (Task 5).

- [ ] **Step 1: Write the tests**

Create `internal/analysis/draw_test.go`:

```go
package analysis_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
)

const tolerance = 1e-9

func TestDraw(t *testing.T) {
	// Expected values are exact fractions of binomial coefficients, worked out
	// separately with math/big and not with this package.
	tests := map[string]struct {
		draw    analysis.Draw
		n       int
		exactly float64
		atLeast float64
	}{
		"4 of 60, opening hand": {analysis.Draw{Size: 60, Copies: 4, Seen: 7}, 1, 0.336280209583, 0.399499625745},
		"4 of 60, 10 seen":      {analysis.Draw{Size: 60, Copies: 4, Seen: 10}, 1, 0.401939975597, 0.527720528674},
		"24 of 60, two or more": {analysis.Draw{Size: 60, Copies: 24, Seen: 7}, 2, 0.269414623643, 0.857344120090},
		"1 of 99, opening hand": {analysis.Draw{Size: 99, Copies: 1, Seen: 7}, 1, 7.0 / 99, 7.0 / 99},
		"no copies":             {analysis.Draw{Size: 60, Copies: 0, Seen: 7}, 1, 0, 0},
		"no copies, none asked": {analysis.Draw{Size: 60, Copies: 0, Seen: 7}, 0, 1, 1},
		"no cards seen":         {analysis.Draw{Size: 60, Copies: 4, Seen: 0}, 1, 0, 0},
		"every card seen":       {analysis.Draw{Size: 60, Copies: 4, Seen: 60}, 4, 1, 1},
		"every card seen, fewer asked": {
			analysis.Draw{Size: 60, Copies: 4, Seen: 60}, 1, 0, 1,
		},
		"every card is a copy": {analysis.Draw{Size: 7, Copies: 7, Seen: 7}, 7, 1, 1},
		"more than the copies": {analysis.Draw{Size: 60, Copies: 4, Seen: 10}, 5, 0, 0},
		"hits are forced":      {analysis.Draw{Size: 10, Copies: 8, Seen: 7}, 5, 56.0 / 120, 1},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.InDelta(t, tt.exactly, tt.draw.Exactly(tt.n), tolerance)
			assert.InDelta(t, tt.atLeast, tt.draw.AtLeast(tt.n), tolerance)
		})
	}
}

func TestDraw_ChancesStayInRange(t *testing.T) {
	for size := range 21 {
		for copies := range size + 1 {
			for seen := range size + 1 {
				d := analysis.Draw{Size: size, Copies: copies, Seen: seen}

				var total float64
				for n := range seen + 1 {
					total += d.Exactly(n)
					assert.LessOrEqual(t, d.AtLeast(n), 1.0, "%+v n=%d", d, n)
				}

				assert.InDelta(t, 1, total, tolerance, "%+v", d)
			}
		}
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `gotestsum -- -race ./internal/analysis/...`
Expected: FAIL to build, because the package has no non-test code yet

- [ ] **Step 3: Write the math**

Create `internal/analysis/doc.go`:

```go
// Package analysis holds the deck analyses and the odds math they share.
// Analyses are pure functions: options in, a result out, with no file, network,
// or terminal work.
package analysis
```

Create `internal/analysis/draw.go`:

```go
package analysis

import "math"

// Draw describes seeing cards from the top of a shuffled Library, where some of
// its cards are copies the player wants. It expects 0 <= Copies <= Size and
// 0 <= Seen <= Size.
type Draw struct {
	Size   int // cards in the Library
	Copies int // cards in the Library that count as a hit
	Seen   int // cards drawn
}

// Exactly returns the chance that exactly n of the cards seen are hits.
func (d Draw) Exactly(n int) float64 {
	if n < d.fewest() || n > d.most() {
		return 0
	}

	// Hypergeometric distribution, in logs so that large libraries do not overflow.
	return math.Exp(logChoose(d.Copies, n) +
		logChoose(d.Size-d.Copies, d.Seen-n) -
		logChoose(d.Size, d.Seen))
}

// AtLeast returns the chance that n or more of the cards seen are hits.
func (d Draw) AtLeast(n int) float64 {
	if n <= d.fewest() {
		return 1
	}

	var sum float64
	for k := n; k <= d.most(); k++ {
		sum += d.Exactly(k)
	}

	return min(sum, 1) // rounding can push the sum just past 1
}

// fewest is the smallest possible number of hits: drawing more cards than there
// are misses forces some.
func (d Draw) fewest() int { return max(0, d.Seen-(d.Size-d.Copies)) }

// most is the largest possible number of hits.
func (d Draw) most() int { return min(d.Copies, d.Seen) }

// logChoose returns the natural log of the number of ways to pick k of n items.
func logChoose(n, k int) float64 {
	return logFactorial(n) - logFactorial(k) - logFactorial(n-k)
}

func logFactorial(n int) float64 {
	lg, _ := math.Lgamma(float64(n) + 1)
	return lg
}
```

- [ ] **Step 4: Run the tests to see them pass**

Run: `gotestsum -- -race ./internal/analysis/...`
Expected: PASS

Run: `mise run lint`
Expected: `0 issues.`

- [ ] **Step 5: Commit**

```bash
jj commit -m "feat: add shared draw math"
```

---

### Task 5: The odds analysis

**Files:**
- Create: `internal/analysis/odds.go`, `internal/analysis/odds_test.go`

**Interfaces:**
- Consumes: `Draw{Size, Copies, Seen}`, `Exactly`, `AtLeast`, and the test constant `tolerance` from Task 4
- Produces, in package `analysis`:
  - `type OddsOptions struct { Size, Copies, Turn, AtLeast int; Play bool; Mulligans int }`
  - `type OddsResult struct { Size, Copies, Turn int; Play bool; CardsSeen, AtLeast int; ExactChance, AtLeastChance float64; Mulligan *MulliganOdds }`
  - `type MulliganOdds struct { Mulligans, Hands int; Chance float64 }`
  - `func Odds(opts OddsOptions) (*OddsResult, error)`
  - `func CardsSeen(turn int, play bool) int`, which later commands reuse
  - `const OpeningHand = 7`

An input is an error when it describes something that cannot exist (61 copies in 60 cards). A wish that cannot come true (5 hits from 4 copies) is a valid question whose answer is 0.

- [ ] **Step 1: Write the tests**

Create `internal/analysis/odds_test.go`:

```go
package analysis_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
)

func TestOdds(t *testing.T) {
	got, err := analysis.Odds(analysis.OddsOptions{Size: 60, Copies: 4, Turn: 3, AtLeast: 1})

	require.NoError(t, err)
	assert.Equal(t, 10, got.CardsSeen)
	assert.InDelta(t, 0.401939975597, got.ExactChance, tolerance)
	assert.InDelta(t, 0.527720528674, got.AtLeastChance, tolerance)
	assert.Nil(t, got.Mulligan)
}

func TestCardsSeen(t *testing.T) {
	assert.Equal(t, 7, analysis.CardsSeen(0, false))
	assert.Equal(t, 7, analysis.CardsSeen(0, true), "going first does not shrink the opening hand")
	assert.Equal(t, 10, analysis.CardsSeen(3, false))
	assert.Equal(t, 9, analysis.CardsSeen(3, true))
}

func TestOdds_Mulligans(t *testing.T) {
	got, err := analysis.Odds(analysis.OddsOptions{Size: 60, Copies: 4, AtLeast: 1, Mulligans: 2})

	require.NoError(t, err)
	require.NotNil(t, got.Mulligan)
	assert.Equal(t, 3, got.Mulligan.Hands)
	assert.InDelta(t, 0.783459145005, got.Mulligan.Chance, tolerance)
}

func TestOdds_PossibleButHopeless(t *testing.T) {
	for name, opts := range map[string]analysis.OddsOptions{
		"no copies":               {Size: 60, Copies: 0, Turn: 3, AtLeast: 1},
		"wants more than copies":  {Size: 60, Copies: 4, Turn: 3, AtLeast: 5},
		"wants more than is seen": {Size: 60, Copies: 20, Turn: 0, AtLeast: 8},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := analysis.Odds(opts)

			require.NoError(t, err)
			assert.Zero(t, got.ExactChance)
			assert.Zero(t, got.AtLeastChance)
		})
	}
}

func TestOdds_WholeLibrarySeen(t *testing.T) {
	got, err := analysis.Odds(analysis.OddsOptions{Size: 40, Copies: 17, Turn: 33, AtLeast: 17})

	require.NoError(t, err)
	assert.InDelta(t, 1, got.ExactChance, tolerance)
}

func TestOdds_ImpossibleInputs(t *testing.T) {
	tests := map[string]struct {
		opts analysis.OddsOptions
		want string
	}{
		"empty library":            {analysis.OddsOptions{}, "library size"},
		"negative copies":          {analysis.OddsOptions{Size: 60, Copies: -1}, "copies"},
		"more copies than cards":   {analysis.OddsOptions{Size: 60, Copies: 61}, "61 copies"},
		"negative turn":            {analysis.OddsOptions{Size: 60, Turn: -1}, "turn"},
		"turn past the library":    {analysis.OddsOptions{Size: 40, Turn: 34}, "41 cards"},
		"turn that would overflow": {analysis.OddsOptions{Size: 60, Turn: math.MaxInt}, "turn"},
		"library below a hand":     {analysis.OddsOptions{Size: 6}, "7 cards"},
		"negative at-least":        {analysis.OddsOptions{Size: 60, AtLeast: -1}, "at-least"},
		"negative mulligans":       {analysis.OddsOptions{Size: 60, Mulligans: -1}, "mulligans"},
		"mulligans after turn 0":   {analysis.OddsOptions{Size: 60, Turn: 1, Mulligans: 1}, "turn must be 0"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := analysis.Odds(tt.opts)

			require.ErrorContains(t, err, tt.want)
		})
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `gotestsum -- -race ./internal/analysis/...`
Expected: FAIL to build: `undefined: analysis.Odds`

- [ ] **Step 3: Write the analysis**

Create `internal/analysis/odds.go`:

```go
package analysis

import (
	"errors"
	"fmt"
	"math"
)

// OpeningHand is the number of cards a player draws before the first turn.
const OpeningHand = 7

// OddsOptions are the plain numbers Odds works from.
type OddsOptions struct {
	Size      int  // cards in the Library
	Copies    int  // cards in the Library that count as a hit
	Turn      int  // turn to count to; 0 is the opening hand
	AtLeast   int  // hits wanted
	Play      bool // going first in a two-player game, which skips the first draw
	Mulligans int  // opening hands that may be thrown back; needs Turn 0
}

// OddsResult is the answer to an odds question. Chances run from 0 to 1.
type OddsResult struct {
	Size          int           `json:"size"`
	Copies        int           `json:"copies"`
	Turn          int           `json:"turn"`
	Play          bool          `json:"play"`
	CardsSeen     int           `json:"cards_seen"`
	AtLeast       int           `json:"at_least"`
	ExactChance   float64       `json:"exact_chance"`
	AtLeastChance float64       `json:"at_least_chance"`
	Mulligan      *MulliganOdds `json:"mulligan,omitempty"`
}

// MulliganOdds is the chance that at least one of several opening hands works.
type MulliganOdds struct {
	Mulligans int     `json:"mulligans"`
	Hands     int     `json:"hands"`
	Chance    float64 `json:"chance"`
}

// Odds works out the chance of drawing the wanted number of copies.
func Odds(opts OddsOptions) (*OddsResult, error) {
	if err := opts.validate(); err != nil {
		return nil, err
	}

	draw := Draw{Size: opts.Size, Copies: opts.Copies, Seen: CardsSeen(opts.Turn, opts.Play)}
	if draw.Seen > draw.Size {
		return nil, fmt.Errorf("turn %d sees %d cards, but the library has only %d", opts.Turn, draw.Seen, draw.Size)
	}

	res := &OddsResult{
		Size:          opts.Size,
		Copies:        opts.Copies,
		Turn:          opts.Turn,
		Play:          opts.Play,
		CardsSeen:     draw.Seen,
		AtLeast:       opts.AtLeast,
		ExactChance:   draw.Exactly(opts.AtLeast),
		AtLeastChance: draw.AtLeast(opts.AtLeast),
	}

	if opts.Mulligans > 0 {
		hands := opts.Mulligans + 1
		res.Mulligan = &MulliganOdds{
			Mulligans: opts.Mulligans,
			Hands:     hands,
			Chance:    1 - math.Pow(1-res.AtLeastChance, float64(hands)),
		}
	}

	return res, nil
}

// CardsSeen is the number of cards a player has seen by the given turn. Going
// first skips the turn 1 draw, so it changes nothing for the opening hand.
func CardsSeen(turn int, play bool) int {
	seen := OpeningHand + turn
	if play && turn > 0 {
		seen--
	}

	return seen
}

func (o OddsOptions) validate() error {
	switch {
	case o.Size < 1:
		return fmt.Errorf("library size must be at least 1, got %d", o.Size)
	case o.Copies < 0:
		return fmt.Errorf("copies cannot be negative, got %d", o.Copies)
	case o.Copies > o.Size:
		return fmt.Errorf("%d copies cannot fit in a library of %d cards", o.Copies, o.Size)
	case o.Turn < 0:
		return fmt.Errorf("turn cannot be negative, got %d", o.Turn)
	case o.Turn > o.Size:
		return fmt.Errorf("turn %d is past the end of a library of %d cards", o.Turn, o.Size)
	case o.AtLeast < 0:
		return fmt.Errorf("at-least cannot be negative, got %d", o.AtLeast)
	case o.Mulligans < 0:
		return fmt.Errorf("mulligans cannot be negative, got %d", o.Mulligans)
	case o.Mulligans > 0 && o.Turn != 0:
		return errors.New("mulligans only apply to opening hands, so turn must be 0")
	default:
		return nil
	}
}
```

- [ ] **Step 4: Run the tests and the linter**

Run: `gotestsum -- -race ./internal/analysis/...`
Expected: PASS

Run: `mise run lint`
Expected: `0 issues.`

- [ ] **Step 5: Commit**

```bash
jj commit -m "feat: add odds analysis"
```

---

### Task 6: The `odds` command

**Files:**
- Create: `internal/render/doc.go`, `internal/render/odds.go`, `internal/render/odds_test.go`
- Create: `cmd/odds.go`, `cmd/odds_test.go`
- Modify: `internal/cli/output.go`, `internal/app/app.go`, `cmd/root.go`
- Modify: `README.md`, `docs/design.md`
- Create: two files in `.changes/unreleased/` (generated)

**Interfaces:**
- Consumes: `analysis.Odds`, `OddsOptions`, `OddsResult`, `MulliganOdds` (Task 5); `newApp(ctx)`, `(*app.App).Config()`, `setDefaultConfig` (Task 3); `cli.NewOutputWriterFromConfig(out, err io.Writer, cfg *config.Config)` (exists)
- Produces, as the pattern for every later command:
  - `func render.Odds(w io.Writer, res *analysis.OddsResult) error`
  - `func (w *cli.OutputWriter) Result(v any, table func(io.Writer) error) error`
  - `func (a *app.App) Odds(opts analysis.OddsOptions) (*analysis.OddsResult, error)`

- [ ] **Step 1: Write the table tests**

Create `internal/render/odds_test.go`:

```go
package render_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func TestOdds(t *testing.T) {
	res := &analysis.OddsResult{
		Size: 60, Copies: 4, Turn: 3, CardsSeen: 10, AtLeast: 1,
		ExactChance: 0.25, AtLeastChance: 0.5,
	}

	var buf bytes.Buffer
	require.NoError(t, render.Odds(&buf, res))

	out := buf.String()
	assert.Contains(t, out, "Library: 60 cards, 4 copies")
	assert.Contains(t, out, "Turn 3: 10 cards seen")
	assert.Regexp(t, `Exactly 1\s+│\s+25\.00%`, out)
	assert.Regexp(t, `At least 1\s+│\s+50\.00%`, out)
	assert.NotContains(t, out, "hands")
	assert.NotContains(t, out, "\x1b", "no color codes when the output is not a terminal")
}

func TestOdds_Mulligan(t *testing.T) {
	res := &analysis.OddsResult{
		Size: 60, Copies: 4, CardsSeen: 7, AtLeast: 2,
		Mulligan: &analysis.MulliganOdds{Mulligans: 2, Hands: 3, Chance: 0.75},
	}

	var buf bytes.Buffer
	require.NoError(t, render.Odds(&buf, res))

	assert.Regexp(t, `At least 2 in one of 3 hands\s+│\s+75\.00%`, buf.String())
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `gotestsum -- -race ./internal/render/...`
Expected: FAIL to build, because the package has no non-test code yet

- [ ] **Step 3: Write the table**

Create `internal/render/doc.go`:

```go
// Package render draws analysis results as terminal tables.
package render
```

Create `internal/render/odds.go`. It prints with `lipgloss.Fprintf`, which removes color codes when the output is not a terminal.

```go
package render

import (
	"fmt"
	"io"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/styles"
)

// percent converts a chance from 0-1 to 0-100.
const percent = 100

// Odds writes res as a heading and a table of chances.
func Odds(w io.Writer, res *analysis.OddsResult) error {
	st := styles.DefaultStyles()

	rows := table.New().
		Border(lipgloss.NormalBorder()).
		StyleFunc(func(row, _ int) lipgloss.Style {
			if row == table.HeaderRow {
				return st.Key.Padding(0, 1)
			}
			return st.Value.Padding(0, 1)
		}).
		Headers("Draw", "Chance").
		Row(fmt.Sprintf("Exactly %d", res.AtLeast), chance(res.ExactChance)).
		Row(fmt.Sprintf("At least %d", res.AtLeast), chance(res.AtLeastChance))

	if m := res.Mulligan; m != nil {
		rows.Row(fmt.Sprintf("At least %d in one of %d hands", res.AtLeast, m.Hands), chance(m.Chance))
	}

	_, err := lipgloss.Fprintf(w, "Library: %d cards, %d copies\nTurn %d: %d cards seen\n%s\n",
		res.Size, res.Copies, res.Turn, res.CardsSeen, rows)
	if err != nil {
		return fmt.Errorf("writing odds: %w", err)
	}

	return nil
}

func chance(p float64) string { return fmt.Sprintf("%.2f%%", p*percent) }
```

- [ ] **Step 4: Run them to see them pass**

Run: `gotestsum -- -race ./internal/render/...`
Expected: PASS

- [ ] **Step 5: Write the command tests**

Create `cmd/odds_test.go`:

```go
package cmd

import (
	"bytes"
	"testing"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
)

// run executes gomtg with args and returns what it wrote to stdout and stderr.
func run(t *testing.T, args ...string) (string, string, error) {
	t.Helper()

	var stdout, stderr bytes.Buffer

	root := NewRootCmd()
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(args)

	err := root.ExecuteContext(t.Context())

	return stdout.String(), stderr.String(), err
}

func TestOddsCmd_Table(t *testing.T) {
	setDefaultConfig(t, "")

	out, _, err := run(t, "odds", "--size", "60", "--copies", "4", "--turn", "3")

	require.NoError(t, err)
	assert.Contains(t, out, "10 cards seen")
	assert.Regexp(t, `Exactly 1\s+│\s+40\.19%`, out)
	assert.Regexp(t, `At least 1\s+│\s+52\.77%`, out)
}

func TestOddsCmd_JSON(t *testing.T) {
	setDefaultConfig(t, "")

	out, _, err := run(t, "odds", "--size", "60", "--copies", "4", "--turn", "0",
		"--play", "--at-least", "2", "--mulligans", "1", "--json")
	require.NoError(t, err)

	var got analysis.OddsResult
	require.NoError(t, json.Unmarshal([]byte(out), &got))

	want, err := analysis.Odds(analysis.OddsOptions{
		Size: 60, Copies: 4, AtLeast: 2, Play: true, Mulligans: 1,
	})
	require.NoError(t, err)
	assert.Equal(t, want, &got)
}

func TestOddsCmd_QuietKeepsTheResult(t *testing.T) {
	setDefaultConfig(t, "")

	out, _, err := run(t, "odds", "--size", "60", "--copies", "4", "--turn", "3", "--quiet")

	require.NoError(t, err)
	assert.Contains(t, out, "At least 1")
}

func TestOddsCmd_Errors(t *testing.T) {
	tests := map[string]struct {
		args []string
		want string
	}{
		"missing numbers":        {[]string{"--size", "60"}, `"copies", "turn" not set`},
		"more copies than cards": {[]string{"--size", "40", "--copies", "41", "--turn", "1"}, "41 copies"},
		"mulligans after turn 0": {
			[]string{"--size", "60", "--copies", "4", "--turn", "2", "--mulligans", "1"}, "turn must be 0",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			setDefaultConfig(t, "")

			out, stderr, err := run(t, append([]string{"odds"}, tt.args...)...)

			require.ErrorContains(t, err, tt.want)
			assert.Contains(t, stderr, tt.want)
			assert.NotContains(t, out+stderr, "Usage:")
		})
	}
}
```

- [ ] **Step 6: Run them to see them fail**

Run: `gotestsum -- -race ./cmd/...`
Expected: FAIL with `unknown command "odds" for "gomtg"`

- [ ] **Step 7: Add the output helper**

Append to `internal/cli/output.go`:

```go
// Result writes a command's result: as JSON in JSON mode, otherwise by calling
// table. Both must show the same value. Quiet mode does not hide results.
func (w *OutputWriter) Result(v any, table func(io.Writer) error) error {
	if w.jsonMode {
		return w.JSON(v)
	}

	return table(w.out)
}
```

- [ ] **Step 8: Add the app method**

Replace `internal/app/app.go`:

```go
package app

import (
	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/config"
)

// App is the business logic layer. It owns all domain operations.
type App struct {
	cfg *config.Config
}

// New creates an App backed by the given config.
func New(cfg *config.Config) (*App, error) {
	return &App{cfg: cfg}, nil
}

// Config returns the config the App was created with.
func (a *App) Config() *config.Config { return a.cfg }

// Odds reports draw chances from plain numbers. It needs no card data.
func (a *App) Odds(opts analysis.OddsOptions) (*analysis.OddsResult, error) {
	return analysis.Odds(opts)
}
```

- [ ] **Step 9: Add the command**

Create `cmd/odds.go`:

```go
package cmd

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/cli"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func newOddsCmd() *cobra.Command {
	var opts analysis.OddsOptions

	cmd := &cobra.Command{
		Use:   "odds",
		Short: "Show the chance of drawing a number of copies by a turn",
		Long: `Show the chance of drawing exactly, and at least, a number of copies by a turn.

Cards seen is 7 plus the turn number. With --play it is one fewer from turn 1
on, because the player who goes first skips the first draw. Turn 0 is the
opening hand.`,
		Example: `  gomtg odds --size 60 --copies 4 --turn 3
  gomtg odds --size 99 --copies 37 --turn 0 --at-least 3 --mulligans 1`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := newApp(cmd.Context())
			if err != nil {
				return err
			}

			res, err := a.Odds(opts)
			if err != nil {
				return err
			}

			out := cli.NewOutputWriterFromConfig(cmd.OutOrStdout(), cmd.ErrOrStderr(), a.Config())

			return out.Result(res, func(w io.Writer) error { return render.Odds(w, res) })
		},
	}

	cmd.Flags().IntVar(&opts.Size, "size", 0, "cards in the library")
	cmd.Flags().IntVar(&opts.Copies, "copies", 0, "cards in the library that count as a hit")
	cmd.Flags().IntVar(&opts.Turn, "turn", 0, "turn to count to (0 is the opening hand)")
	cmd.Flags().IntVar(&opts.AtLeast, "at-least", 1, "number of hits wanted")
	cmd.Flags().BoolVar(&opts.Play, "play", false, "going first in a two-player game (no draw on turn 1)")
	cmd.Flags().IntVar(&opts.Mulligans, "mulligans", 0, "opening hands that may be thrown back (needs --turn 0)")

	for _, name := range []string{"size", "copies", "turn"} {
		cobra.CheckErr(cmd.MarkFlagRequired(name))
	}

	return cmd
}
```

In `cmd/root.go`, register it just before `return rootCmd`:

```go
	rootCmd.AddCommand(newOddsCmd())

	return rootCmd
```

- [ ] **Step 10: Run the tests to see them pass**

Run: `gotestsum -- -race ./cmd/...`
Expected: PASS

- [ ] **Step 11: Try the real program**

Run: `go run . --no-config odds --size 60 --copies 4 --turn 3`
Expected:

```
Library: 60 cards, 4 copies
Turn 3: 10 cards seen
┌────────────┬────────┐
│ Draw       │ Chance │
├────────────┼────────┤
│ Exactly 1  │ 40.19% │
│ At least 1 │ 52.77% │
└────────────┴────────┘
```

Run: `go run . --no-config odds --size 60 --copies 61 --turn 3`
Expected: `Error: 61 copies cannot fit in a library of 60 cards`, no usage text, non-zero exit code

- [ ] **Step 12: Update the docs**

In `README.md`, replace the `TODO` under `## Usage` with:

````markdown
### Draw odds

```bash
gomtg odds --size 60 --copies 4 --turn 3
```

Shows the chance of drawing exactly, and at least, one of 4 copies by turn 3 from a 60-card library. No deck or card data is needed.

| Flag | Meaning |
|---|---|
| `--at-least N` | number of copies wanted (default 1) |
| `--play` | going first in a two-player game, which skips the turn 1 draw |
| `--mulligans N` | also show the chance that one of the first N + 1 opening hands works; needs `--turn 0` |
| `--json` | print the result as JSON |

### Configuration

Settings are read from the first of: `--config`, `GOMTG_CONFIG`, and `$XDG_CONFIG_HOME/gomtg/gomtg.toml` (by default `~/.config/gomtg/gomtg.toml`). `--no-config` skips the file.

```toml
format = "commander" # default deck format; "standard" if not set
```

`GOMTG_FORMAT` overrides the file.

The output mode is not a file setting. Use `--json` or `GOMTG_JSON=true`, and `--quiet` or `GOMTG_QUIET=true`. A flag wins over its variable.
````

In `docs/design.md`, delete the whole `### Fix first` section (both problems are now fixed), and replace the first bullet under `## Odds` with:

```markdown
- Cards seen by turn T is 7 + T. `--play` (going first in a two-player game) makes it one fewer from turn 1 on; the opening hand (turn 0) is always 7. Every command counts this way.
```

In the same file, under `## Architecture`, shorten point 2 so it no longer promises a lint rule:

```markdown
2. Analyses are pure functions: a deck and options in, a result out. They do no file, network, or terminal work.
```

and add after the last line of `## Flags` ("Config file settings: ..."):

```markdown
JSON and quiet output are not file settings. They come from `--json` or `GOMTG_JSON`, and `--quiet` or `GOMTG_QUIET`; a flag wins over its variable.
```

- [ ] **Step 13: Add changelog entries**

```bash
changie new --interactive=false --kind Fixed --custom Issue="#5" --body "Load the default config file and apply its settings"
```

```bash
changie new --interactive=false --kind Added --custom Issue="#6" --body "Add the odds command for draw chances from plain numbers"
```

- [ ] **Step 14: Run every check**

Run: `mise run mod-tidy`
Expected: success. The CI diff check fails if changes this makes are left out of the commit.

Run: `mise run lint`
Expected: `0 issues.`

Run: `mise run test`
Expected: PASS

Then run `/audit-docs`, as `CLAUDE.md` asks. If that skill is not installed, say so in the final report.

- [ ] **Step 15: Commit**

```bash
jj commit -m "feat: add odds command"
```

## Finishing

Open one PR for all the commits, with `Closes #5` and `Closes #6` in the body. Pushing and opening the PR are visible to others, so ask the user first (superpowers:finishing-a-development-branch).
