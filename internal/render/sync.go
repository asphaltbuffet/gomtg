package render

import (
	"fmt"
	"io"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/asphaltbuffet/gomtg/internal/app"
)

// Sync writes what a sync did and what the card database now holds.
func Sync(w io.Writer, res *app.SyncResult) error {
	_, err := lipgloss.Fprintf(w, "%s\n\nData from: %s\nCards:     %d\nPrintings: %d\nSkipped:   %d\nDatabase:  %s\n",
		syncSummary(res), res.DataDate.Format(time.DateOnly), res.Cards, res.Printings, res.Skipped, res.Path)
	if err != nil {
		return fmt.Errorf("writing sync result: %w", err)
	}

	return nil
}

func syncSummary(res *app.SyncResult) string {
	switch res.Status {
	case app.SyncFresh:
		return fmt.Sprintf("Card data is %s old; use --force to update anyway.", days(res.AgeDays))
	case app.SyncUnchanged:
		return fmt.Sprintf("Card data is %s old, but Scryfall has nothing newer.", days(res.AgeDays))
	case app.SyncUpdated:
		return "Card data updated."
	}

	return res.Status.String()
}

func days(n int) string {
	switch n {
	case 0:
		return "less than a day"
	case 1:
		return "1 day"
	}

	return fmt.Sprintf("%d days", n)
}
