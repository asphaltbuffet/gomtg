package cmd

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/cli"
	"github.com/asphaltbuffet/gomtg/internal/deck"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func newCurveCmd(open openApp) *cobra.Command {
	var flags *cli.DeckFlags

	cmd := &cobra.Command{
		Use:   "curve [file]",
		Short: "Show the mana curve of a deck",
		Long: `Show how many spells a deck has at each mana value, from 0 to 7 or more, with
the average mana value of the spells and the number of Lands.

The decklist is a plain-text export from Moxfield, Archidekt, Arena, or MTGO. It is
read from a file, or from stdin when the path is - or is left out and a decklist is
piped in. Sideboard cards are not counted, and a maybeboard is ignored. Commanders
are counted, because they are cast every game, and so are land-flipping MDFCs, as
spells. Names that no card has are left out and listed in a warning.

In a format with a Commander, the Commander is the first of: the cards named with
--commander (give it twice for a Pair), the cards under a Commander header, or line 1
of the decklist if that card can be a Commander, with line 2 if the two can be
paired. The format comes from --format, then the config file, then standard.

Card data is downloaded the first time it is needed. If it is older than the
max_data_age setting, a warning says so; use "gomtg sync" to update it.`,
		Example: `  gomtg curve deck.txt
  pbpaste | gomtg curve --json
  gomtg curve --format commander deck.txt
  gomtg curve --commander "Tymna the Weaver" --commander "Thrasios, Triton Hero" deck.txt`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := open(cmd.Context())
			if err != nil {
				return err
			}

			opts := app.DeckOptions{Format: flags.Format, Commanders: flags.Commanders}

			// A misspelled format fails before any card data is downloaded.
			if _, err = a.Format(opts); err != nil {
				return err
			}

			var path string
			if len(args) == 1 {
				path = args[0]
			}

			in, err := cli.OpenInput(path, cmd.InOrStdin())
			if err != nil {
				return err
			}
			defer in.Close()

			list, err := deck.Parse(in)
			if err != nil {
				return fmt.Errorf("reading decklist: %w", err)
			}

			out := cli.NewOutputWriterFromConfig(cmd.OutOrStdout(), cmd.ErrOrStderr(), a.Config())

			warnAboutDecklist(out, list)

			cards, err := a.OpenCards(cmd.Context(), out.DownloadProgress("card data"))
			if err != nil {
				return err
			}
			defer cards.Close()

			if cards.Stale {
				out.Warn(fmt.Sprintf("card data is more than %d days old (limit %d); run gomtg sync to update it",
					cards.AgeDays, a.Config().MaxDataAge))
			}

			res, msgs, err := a.Curve(cmd.Context(), cards, list, opts)
			if err != nil {
				return err
			}

			reportMessages(out, msgs)

			if len(res.Unrecognized) > 0 {
				out.Warn(unrecognizedWarning(res.Unrecognized))
			}

			return out.Result(res, func(w io.Writer) error { return render.Curve(w, res) })
		},
	}

	flags = cli.AddDeckFlags(cmd)

	return cmd
}

// reportMessages prints what the app has to say about the deck.
func reportMessages(out *cli.OutputWriter, m app.Messages) {
	for _, w := range m.Warnings {
		out.Warn(w)
	}

	for _, n := range m.Notes {
		out.Note(n)
	}
}

// warnAboutDecklist says what the parser left out or could not read.
func warnAboutDecklist(out *cli.OutputWriter, list *deck.Decklist) {
	if len(list.Skipped) > 0 {
		out.Warn(skippedLinesWarning(list.Skipped))
	}

	for _, d := range list.Dropped {
		out.Warn(fmt.Sprintf("ignored %d cards under the header %q; they are not counted", d.Cards, d.Header+":"))
	}

	if list.BlankSideboard > 0 {
		out.Warn(fmt.Sprintf(
			"a blank line started the sideboard, so %d cards after it are not counted; add a Deck header above the cards to count them",
			list.BlankSideboard,
		))
	}
}

func skippedLinesWarning(lines []int) string {
	parts := make([]string, len(lines))
	for i, n := range lines {
		parts[i] = strconv.Itoa(n)
	}

	return fmt.Sprintf("skipped %d unreadable decklist lines: %s", len(lines), strings.Join(parts, ", "))
}

func unrecognizedWarning(names []analysis.Unrecognized) string {
	parts := make([]string, len(names))
	for i, n := range names {
		parts[i] = fmt.Sprintf("%s (x%d)", n.Name, n.Count)
	}

	return fmt.Sprintf("%d card names not found: %s", len(names), strings.Join(parts, ", "))
}
