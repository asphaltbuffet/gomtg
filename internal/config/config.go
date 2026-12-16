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

// NewWithoutFile creates a Config from defaults and environment variables only.
func NewWithoutFile() (*Config, error) {
	return decode(newViper())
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
