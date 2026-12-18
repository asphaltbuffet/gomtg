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
	"github.com/asphaltbuffet/gomtg/internal/scryfall"
	"github.com/asphaltbuffet/gomtg/internal/version"
)

// openApp creates the App for a command from the config in its context.
type openApp func(ctx context.Context) (*app.App, error)

// NewRootCmd builds the gomtg command tree.
func NewRootCmd() *cobra.Command {
	return newRootCmd(scryfall.NewClient(version.ShortVersion()))
}

// newRootCmd builds the command tree with the given source of card data.
func newRootCmd(source app.CardSource) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "gomtg",
		Short: "A command-line tool for building and analyzing Magic: The Gathering decks.",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// The flags parsed, so a later error needs no usage text. A missing required
			// flag is also reported later, and its message names the flag.
			cmd.SilenceUsage = true

			if !usesConfig(cmd) {
				return nil
			}

			configPath, _ := cmd.Flags().GetString("config")
			noConfig, _ := cmd.Flags().GetBool("no-config")

			var cfg *config.Config
			var err error

			if noConfig {
				cfg, err = config.NewWithoutFile()
			} else {
				cfg, err = config.New(configPath)
			}
			if err != nil {
				return fmt.Errorf("loading config: %w", err)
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

	open := func(ctx context.Context) (*app.App, error) { return newApp(ctx, source) }

	rootCmd.AddCommand(newCurveCmd(open), newOddsCmd(open), newRolesCmd(open), newSyncCmd(open))

	return rootCmd
}

// Execute runs the root command.
func Execute(ctx context.Context) error {
	return NewRootCmd().ExecuteContext(ctx)
}

// newApp creates an App from the config that PersistentPreRunE stored in ctx.
func newApp(ctx context.Context, source app.CardSource) (*app.App, error) {
	cfg, ok := cli.GetConfig(ctx)
	if !ok {
		return nil, errors.New("config not loaded")
	}

	return app.New(cfg, source)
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

// usesConfig reports whether cmd is one of gomtg's own commands. The helpers that
// cobra adds must keep working when the config file is broken.
func usesConfig(cmd *cobra.Command) bool {
	for c := cmd; c != nil; c = c.Parent() {
		switch c.Name() {
		case "help", "completion", cobra.ShellCompRequestCmd:
			return false
		}
	}

	return true
}
