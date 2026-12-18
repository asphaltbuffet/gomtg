package cmd

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/cli"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

// deckRun is what a command that analyzes a decklist has once its input is read and
// its card data is open.
type deckRun struct {
	app   *app.App
	out   *cli.OutputWriter
	cards *app.Cards
	list  *deck.Decklist
	opts  app.DeckOptions
}

// openDeckRun checks the format, reads the decklist from the file in args or from
// stdin, and opens the card data, downloading it if there is none. The caller must call
// [deckRun.Close].
func openDeckRun(cmd *cobra.Command, args []string, open openApp, flags *cli.DeckFlags) (*deckRun, error) {
	a, err := open(cmd.Context())
	if err != nil {
		return nil, err
	}

	opts := app.DeckOptions{Format: flags.Format, Commanders: flags.Commanders}

	// A misspelled format fails before any card data is downloaded.
	if _, err = a.Format(opts); err != nil {
		return nil, err
	}

	var path string
	if len(args) == 1 {
		path = args[0]
	}

	in, err := cli.OpenInput(path, cmd.InOrStdin())
	if err != nil {
		return nil, err
	}
	defer in.Close()

	list, err := deck.Parse(in)
	if err != nil {
		return nil, fmt.Errorf("reading decklist: %w", err)
	}

	out := cli.NewOutputWriterFromConfig(cmd.OutOrStdout(), cmd.ErrOrStderr(), a.Config())

	warnAboutDecklist(out, list)

	cards, err := a.OpenCards(cmd.Context(), out.DownloadProgress("card data"))
	if err != nil {
		return nil, err
	}

	if cards.Stale {
		out.Warn(fmt.Sprintf("card data is more than %d days old (limit %d); run gomtg sync to update it",
			cards.AgeDays, a.Config().MaxDataAge))
	}

	return &deckRun{app: a, out: out, cards: cards, list: list, opts: opts}, nil
}

// Close closes the card data.
func (r *deckRun) Close() { _ = r.cards.Close() }

// report prints what the app has to say about the deck, and the names that no Card has.
func (r *deckRun) report(msgs app.Messages, unrecognized []analysis.Unrecognized) {
	reportMessages(r.out, msgs)

	if len(unrecognized) > 0 {
		r.out.Warn(unrecognizedWarning(unrecognized))
	}
}

// deckCommand describes a command that analyzes a decklist: how to run the analysis,
// and how to show its result.
type deckCommand[R any] struct {
	use, short, long, example string

	// analyze runs the analysis on the decklist that run has read.
	analyze func(cmd *cobra.Command, run *deckRun) (R, app.Messages, error)

	// unrecognized returns the names in the result that no Card has.
	unrecognized func(R) []analysis.Unrecognized

	// render writes the result as a table.
	render func(io.Writer, R) error
}

// newDeckCommand returns the command that spec describes. It has the flags that every
// command for decklists has.
func newDeckCommand[R any](open openApp, spec deckCommand[R]) *cobra.Command {
	var flags *cli.DeckFlags

	cmd := &cobra.Command{
		Use:     spec.use,
		Short:   spec.short,
		Long:    spec.long,
		Example: spec.example,
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			run, err := openDeckRun(cmd, args, open, flags)
			if err != nil {
				return err
			}
			defer run.Close()

			res, msgs, err := spec.analyze(cmd, run)
			if err != nil {
				return err
			}

			run.report(msgs, spec.unrecognized(res))

			return run.out.Result(res, func(w io.Writer) error { return spec.render(w, res) })
		},
	}

	flags = cli.AddDeckFlags(cmd)

	return cmd
}
