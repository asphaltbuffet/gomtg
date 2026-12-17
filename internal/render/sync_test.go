package render_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func TestSync(t *testing.T) {
	tests := map[string]struct {
		status app.SyncStatus
		age    int
		want   string
	}{
		"updated":     {app.SyncUpdated, 0, "Card data updated.\n"},
		"fresh":       {app.SyncFresh, 3, "Card data is 3 days old; use --force to update anyway.\n"},
		"fresh today": {app.SyncFresh, 0, "Card data is less than a day old; use --force to update anyway.\n"},
		"unchanged":   {app.SyncUnchanged, 1, "Card data is 1 day old, but Scryfall has nothing newer.\n"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer

			require.NoError(t, render.Sync(&buf, &app.SyncResult{
				Status:    tt.status,
				AgeDays:   tt.age,
				DataDate:  time.Date(2026, time.December, 16, 22, 6, 39, 0, time.UTC),
				Cards:     35068,
				Printings: 113033,
				Skipped:   2,
				Path:      "/data/cards.db",
			}))

			assert.Equal(t, tt.want+`
Data from: 2026-12-16
Cards:     35068
Printings: 113033
Skipped:   2
Database:  /data/cards.db
`, buf.String())
		})
	}
}
