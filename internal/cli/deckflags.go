package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/asphaltbuffet/gomtg/internal/format"
)

// DeckFlags holds the flags that every deck command takes.
type DeckFlags struct {
	Format     string   // empty when --format was not given
	Commanders []string // --commander, in the order given
}

// AddDeckFlags adds --format and --commander to cmd and returns where their values go.
// These are local flags, not persistent ones: they mean something only to a command
// that reads a decklist.
func AddDeckFlags(cmd *cobra.Command) *DeckFlags {
	f := &DeckFlags{}

	cmd.Flags().StringVar(&f.Format, "format", "",
		"deck format: "+strings.Join(format.Names(), ", ")+" (default: the config file's setting, then standard)")

	// A string array, not a slice: a slice would split "Thrasios, Triton Hero" at its comma.
	cmd.Flags().StringArrayVar(&f.Commanders, "commander", nil,
		"name the Commander instead of finding it; give it twice for a Pair")

	return f
}
