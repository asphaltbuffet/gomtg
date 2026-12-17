package cmd

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/cli"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func newOddsCmd(open openApp) *cobra.Command {
	var opts analysis.OddsOptions

	cmd := &cobra.Command{
		Use:   "odds",
		Short: "Show the chance of drawing a number of hits by a turn",
		Long: `Show the chance of drawing exactly, and at least, a number of hits by a turn.
A hit is any card you want to draw, such as a copy of one card or any land.

Cards seen is 7 plus the turn number. With --play it is one fewer from turn 1
on, because the player who goes first skips the first draw. Turn 0 is the
opening hand.

Every opening hand counts as 7 cards, before any are put back for a mulligan. The
--mulligans chance is therefore too high if you want more hits than you would
keep, such as 5 hits after 3 mulligans.`,
		Example: `  gomtg odds --size 60 --hits 4 --turn 3
  gomtg odds --size 99 --hits 37 --turn 0 --at-least 3 --mulligans 1`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := open(cmd.Context())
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
	cmd.Flags().IntVar(&opts.Hits, "hits", 0, "cards in the library that count as a hit")
	cmd.Flags().IntVar(&opts.Turn, "turn", 0, "turn to count to (0 is the opening hand)")
	cmd.Flags().IntVar(&opts.AtLeast, "at-least", 1, "number of hits wanted")
	cmd.Flags().BoolVar(&opts.Play, "play", false, "going first in a two-player game (no draw on turn 1)")
	cmd.Flags().IntVar(&opts.Mulligans, "mulligans", 0, "opening hands that may be thrown back (needs --turn 0)")

	for _, name := range []string{"size", "hits", "turn"} {
		cobra.CheckErr(cmd.MarkFlagRequired(name))
	}

	return cmd
}
