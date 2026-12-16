package render

import (
	"fmt"
	"io"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/styles"
)

// percent converts a chance from 0-1 to 0-100.
const percent = 100

// Odds writes res as a heading and a table of chances.
func Odds(w io.Writer, res *analysis.OddsResult) error {
	st := styles.DefaultStyles()

	rows := table.New().
		Border(lipgloss.NormalBorder()).
		StyleFunc(func(row, _ int) lipgloss.Style {
			if row == table.HeaderRow {
				return st.Key.Padding(0, 1)
			}
			return st.Value.Padding(0, 1)
		}).
		Headers("Draw", "Chance").
		Row(fmt.Sprintf("Exactly %d", res.AtLeast), chance(res.ExactChance)).
		Row(fmt.Sprintf("At least %d", res.AtLeast), chance(res.AtLeastChance))

	if m := res.Mulligan; m != nil {
		rows.Row(fmt.Sprintf("At least %d in one of %d hands", res.AtLeast, m.Hands), chance(m.Chance))
	}

	_, err := lipgloss.Fprintf(w, "Library: %d cards, %d copies\nTurn %d: %d cards seen\n%s\n",
		res.Size, res.Copies, res.Turn, res.CardsSeen, rows)
	if err != nil {
		return fmt.Errorf("writing odds: %w", err)
	}

	return nil
}

func chance(p float64) string { return fmt.Sprintf("%.2f%%", p*percent) }
