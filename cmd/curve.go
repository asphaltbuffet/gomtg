package cmd

import (
	"fmt"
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
	return newDeckCommand(open, deckCommand[*analysis.CurveResult]{
		use:   "curve [file]",
		short: "Show the mana curve of a deck",
		long: `Show how many spells a deck has at each mana value, from 0 to 7 or more, with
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
		example: `  gomtg curve deck.txt
  pbpaste | gomtg curve --json
  gomtg curve --format commander deck.txt
  gomtg curve --commander "Tymna the Weaver" --commander "Thrasios, Triton Hero" deck.txt`,
		analyze: func(cmd *cobra.Command, run *deckRun) (*analysis.CurveResult, app.Messages, error) {
			return run.app.Curve(cmd.Context(), run.cards, run.list, run.opts)
		},
		unrecognized: func(r *analysis.CurveResult) []analysis.Unrecognized { return r.Unrecognized },
		render:       render.Curve,
	})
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
