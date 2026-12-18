package cmd

import (
	"github.com/spf13/cobra"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func newRolesCmd(open openApp) *cobra.Command {
	return newDeckCommand(open, deckCommand[*analysis.RolesResult]{
		use:   "roles [file]",
		short: "Show how many cards fill each role in a deck",
		long: `Show how many cards fill each Role in a deck (Ramp, Card Draw, Spot Removal,
Counterspell, Board Wipe, Tutor, and Protection), and which cards they are.

Roles come from each card's rules text, type line, and the mana it makes. A category
in an Archidekt export, such as [Removal], adds a Role to its card and never takes
one away. A card can fill several Roles, so the counts can add up to more than the
deck. A card that fits no Role is listed as such. Lands that fill no Role are only
counted.

The decklist is a plain-text export from Moxfield, Archidekt, Arena, or MTGO. It is
read from a file, or from stdin when the path is - or is left out and a decklist is
piped in. Commanders and the main deck are counted, and the sideboard is not. Names
that no card has are left out and listed in a warning.

In a format with a Commander, the Commander is the first of: the cards named with
--commander (give it twice for a Pair), the cards under a Commander header, or line 1
of the decklist if that card can be a Commander, with line 2 if the two can be
paired. The format comes from --format, then the config file, then standard.

Card data is downloaded the first time it is needed. If it is older than the
max_data_age setting, a warning says so; use "gomtg sync" to update it.`,
		example: `  gomtg roles deck.txt
  pbpaste | gomtg roles --json
  gomtg roles --format commander deck.txt`,
		analyze: func(cmd *cobra.Command, run *deckRun) (*analysis.RolesResult, app.Messages, error) {
			return run.app.Roles(cmd.Context(), run.cards, run.list, run.opts)
		},
		unrecognized: func(r *analysis.RolesResult) []analysis.Unrecognized { return r.Unrecognized },
		render:       render.Roles,
	})
}
