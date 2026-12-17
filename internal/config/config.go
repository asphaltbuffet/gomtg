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

// DefaultMaxDataAge is how many days card data stays fresh when nothing is configured.
const DefaultMaxDataAge = 7

// Config holds the complete application configuration.
type Config struct {
	// Format is the deck format to use when a command is not given one.
	Format string `mapstructure:"format" toml:"format"`

	// MaxDataAge is how many days old card data may be before it needs a sync.
	MaxDataAge int `mapstructure:"max_data_age" toml:"max_data_age"`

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
	return &Config{Format: DefaultFormat, MaxDataAge: DefaultMaxDataAge}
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

// DatabasePath returns the XDG-compliant path of the card database.
func DatabasePath() (string, error) {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "gomtg", "cards.db"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("finding the data folder: %w", err)
	}

	return filepath.Join(home, ".local", "share", "gomtg", "cards.db"), nil
}

// Ensure Config implements the [fmt.Stringer] interface for debugging.
var _ fmt.Stringer = (*Config)(nil)

func (c *Config) String() string {
	return fmt.Sprintf("Config{format:%s max_data_age:%d json:%t quiet:%t}",
		c.Format, c.MaxDataAge, c.Output.JSON, c.Output.Quiet)
}
