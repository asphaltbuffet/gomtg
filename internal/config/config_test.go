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

func TestNewWithFS_EmptyFormatMeansUnset(t *testing.T) {
	fsys := afero.NewMemMapFs()
	writeFile(t, fsys, isolateEnv(t), "format = \"\"\n")

	cfg, err := config.NewWithFS(fsys, "")

	require.NoError(t, err)
	assert.Equal(t, "standard", cfg.Format)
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
