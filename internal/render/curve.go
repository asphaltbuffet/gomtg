package render

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/styles"
)

// curveBarWidth is the width of the bar of a bucket that holds every spell.
const curveBarWidth = 20

// Curve writes res as a table with one row per mana value, and the totals under it.
func Curve(w io.Writer, res *analysis.CurveResult) error {
	st := styles.DefaultStyles()

	rows := table.New().
		Border(lipgloss.NormalBorder()).
		StyleFunc(func(row, _ int) lipgloss.Style {
			if row == table.HeaderRow {
				return st.Key.Padding(0, 1)
			}
			return st.Value.Padding(0, 1)
		}).
		Headers("MV", "Spells", "Share", "")

	last := len(res.Curve) - 1
	for _, b := range res.Curve {
		label := strconv.Itoa(b.ManaValue)
		if b.ManaValue == last {
			label += "+"
		}

		rows.Row(label, strconv.Itoa(b.Count), fmt.Sprintf("%.1f%%", b.Percent), bar(b.Percent))
	}

	var summary strings.Builder

	fmt.Fprintf(&summary, "Spells: %d", res.Spells)
	if res.AverageManaValue != nil {
		fmt.Fprintf(&summary, ", average mana value %.2f", *res.AverageManaValue)
	}

	fmt.Fprintf(&summary, "\nLands: %d", res.Lands)

	if len(res.Commanders) > 0 {
		fmt.Fprintf(&summary, "\nCommanders: %s", strings.Join(res.Commanders, ", "))
	}

	if len(res.Unrecognized) > 0 {
		fmt.Fprintf(&summary, "\nCards found: %d of %d", res.Resolved, res.Total)
	}

	if _, err := lipgloss.Fprintf(w, "%s\n%s\n", rows, summary.String()); err != nil {
		return fmt.Errorf("writing curve: %w", err)
	}

	return nil
}

// bar draws a share of 0 to 100 as a row of blocks.
func bar(share float64) string {
	return strings.Repeat("█", int(math.Round(share/percent*curveBarWidth)))
}
