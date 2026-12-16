package analysis_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
)

const tolerance = 1e-9

func TestDraw(t *testing.T) {
	// Expected values are exact fractions of binomial coefficients, worked out
	// separately with math/big and not with this package.
	tests := map[string]struct {
		draw    analysis.Draw
		n       int
		exactly float64
		atLeast float64
	}{
		"4 of 60, opening hand": {analysis.Draw{Size: 60, Copies: 4, Seen: 7}, 1, 0.336280209583, 0.399499625745},
		"4 of 60, 10 seen":      {analysis.Draw{Size: 60, Copies: 4, Seen: 10}, 1, 0.401939975597, 0.527720528674},
		"24 of 60, two or more": {analysis.Draw{Size: 60, Copies: 24, Seen: 7}, 2, 0.269414623643, 0.857344120090},
		"1 of 99, opening hand": {analysis.Draw{Size: 99, Copies: 1, Seen: 7}, 1, 7.0 / 99, 7.0 / 99},
		"no copies":             {analysis.Draw{Size: 60, Copies: 0, Seen: 7}, 1, 0, 0},
		"no copies, none asked": {analysis.Draw{Size: 60, Copies: 0, Seen: 7}, 0, 1, 1},
		"no cards seen":         {analysis.Draw{Size: 60, Copies: 4, Seen: 0}, 1, 0, 0},
		"every card seen":       {analysis.Draw{Size: 60, Copies: 4, Seen: 60}, 4, 1, 1},
		"every card seen, fewer asked": {
			analysis.Draw{Size: 60, Copies: 4, Seen: 60}, 1, 0, 1,
		},
		"every card is a copy": {analysis.Draw{Size: 7, Copies: 7, Seen: 7}, 7, 1, 1},
		"more than the copies": {analysis.Draw{Size: 60, Copies: 4, Seen: 10}, 5, 0, 0},
		"hits are forced":      {analysis.Draw{Size: 10, Copies: 8, Seen: 7}, 5, 56.0 / 120, 1},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.InDelta(t, tt.exactly, tt.draw.Exactly(tt.n), tolerance)
			assert.InDelta(t, tt.atLeast, tt.draw.AtLeast(tt.n), tolerance)
		})
	}
}

func TestDraw_ChancesStayInRange(t *testing.T) {
	for size := range 21 {
		for copies := range size + 1 {
			for seen := range size + 1 {
				d := analysis.Draw{Size: size, Copies: copies, Seen: seen}

				var total float64
				for n := range seen + 1 {
					total += d.Exactly(n)
					assert.LessOrEqual(t, d.AtLeast(n), 1.0, "%+v n=%d", d, n)
				}

				assert.InDelta(t, 1, total, tolerance, "%+v", d)
			}
		}
	}
}
