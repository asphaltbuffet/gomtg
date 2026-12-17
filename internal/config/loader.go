package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/spf13/afero"
	"github.com/spf13/viper"

	"github.com/asphaltbuffet/gomtg/internal/format"
)

func loadConfig(fsys afero.Fs, fp string) (*Config, error) {
	v := newViper()
	v.SetFs(fsys)

	path, required := resolvePath(fp)
	v.SetConfigFile(path)

	if err := v.ReadInConfig(); err != nil {
		if required || !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("reading config %q: %w", path, err)
		}
	}

	cfg, err := decode(v)
	if err != nil {
		return nil, fmt.Errorf("config %q: %w", path, err)
	}

	return cfg, nil
}

// newViper returns a viper that knows the defaults and the GOMTG_ environment
// variables, but has read no file.
func newViper() *viper.Viper {
	v := viper.New()
	v.SetEnvPrefix("GOMTG")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.SetConfigType("toml")
	v.SetDefault("format", DefaultFormat) // also lets GOMTG_FORMAT apply when no file sets it
	v.SetDefault("max_data_age", DefaultMaxDataAge)

	return v
}

func decode(v *viper.Viper) (*Config, error) {
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshaling: %w", err)
	}

	if cfg.Format == "" { // an empty setting in the file means unset
		cfg.Format = DefaultFormat
	}

	f, err := format.Parse(cfg.Format)
	if err != nil {
		return nil, fmt.Errorf("format setting: %w", err)
	}

	cfg.Format = f.String()

	if cfg.MaxDataAge < 1 {
		return nil, fmt.Errorf("max_data_age must be at least 1 day, got %d", cfg.MaxDataAge)
	}

	return &cfg, nil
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
