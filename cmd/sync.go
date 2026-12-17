package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/cli"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func newSyncCmd(open openApp) *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Update the card database",
		Long: `Download card data from Scryfall and build the local card database.

Nothing is downloaded while the data is fresh: at most 7 days old, or the
max_data_age setting. Use --force to get the latest prices, sets, and bans
sooner. If a sync fails, the old database stays as it was.`,
		Example: `  gomtg sync
  gomtg sync --force`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := open(cmd.Context())
			if err != nil {
				return err
			}

			out := cli.NewOutputWriterFromConfig(cmd.OutOrStdout(), cmd.ErrOrStderr(), a.Config())

			res, err := a.Sync(cmd.Context(), app.SyncOptions{
				Force:    force,
				Progress: out.DownloadProgress("card data"),
			})
			if err != nil {
				return err
			}

			if len(res.SkippedDetails) > 0 {
				out.Warn(skippedWarning(res))
			}

			return out.Result(res, func(w io.Writer) error { return render.Sync(w, res) })
		},
	}

	cmd.Flags().BoolVar(&force, "force", false, "update even if the data is fresh")

	return cmd
}

func skippedWarning(res *app.SyncResult) string {
	msg := fmt.Sprintf("skipped %d entries that could not be read: %s",
		res.Skipped, strings.Join(res.SkippedDetails, "; "))

	if more := res.Skipped - len(res.SkippedDetails); more > 0 {
		msg += fmt.Sprintf("; and %d more", more)
	}

	return msg
}
