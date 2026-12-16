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
