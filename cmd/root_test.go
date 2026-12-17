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
// config and data locations at temp directories, so the developer's own settings and
// card database are never touched. It writes content there unless empty.
func setDefaultConfig(t *testing.T, content string) {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	t.Setenv("XDG_DATA_HOME", t.TempDir())

	for _, name := range []string{
		"GOMTG_CONFIG", "GOMTG_FORMAT", "GOMTG_JSON", "GOMTG_MAX_DATA_AGE", "GOMTG_QUIET",
	} {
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
			a, err := newApp(cmd.Context(), nil)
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

func TestNoConfigKeepsEnvironment(t *testing.T) {
	setDefaultConfig(t, "format = \"modern\"\n")
	t.Setenv("GOMTG_FORMAT", "commander")

	cfg, err := appConfig(t, "--no-config")

	require.NoError(t, err)
	assert.Equal(t, "commander", cfg.Format)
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
