package analysis_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
)

func TestOdds(t *testing.T) {
	got, err := analysis.Odds(analysis.OddsOptions{Size: 60, Copies: 4, Turn: 3, AtLeast: 1})

	require.NoError(t, err)
	assert.Equal(t, 10, got.CardsSeen)
	assert.InDelta(t, 0.401939975597, got.ExactChance, tolerance)
	assert.InDelta(t, 0.527720528674, got.AtLeastChance, tolerance)
	assert.Nil(t, got.Mulligan)
}

func TestCardsSeen(t *testing.T) {
	assert.Equal(t, 7, analysis.CardsSeen(0, false))
	assert.Equal(t, 7, analysis.CardsSeen(0, true), "going first does not shrink the opening hand")
	assert.Equal(t, 10, analysis.CardsSeen(3, false))
	assert.Equal(t, 9, analysis.CardsSeen(3, true))
}

func TestOdds_Mulligans(t *testing.T) {
	got, err := analysis.Odds(analysis.OddsOptions{Size: 60, Copies: 4, AtLeast: 1, Mulligans: 2})

	require.NoError(t, err)
	require.NotNil(t, got.Mulligan)
	assert.Equal(t, 3, got.Mulligan.Hands)
	assert.InDelta(t, 0.783459145005, got.Mulligan.Chance, tolerance)
}

func TestOdds_PossibleButHopeless(t *testing.T) {
	for name, opts := range map[string]analysis.OddsOptions{
		"no copies":               {Size: 60, Copies: 0, Turn: 3, AtLeast: 1},
		"wants more than copies":  {Size: 60, Copies: 4, Turn: 3, AtLeast: 5},
		"wants more than is seen": {Size: 60, Copies: 20, Turn: 0, AtLeast: 8},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := analysis.Odds(opts)

			require.NoError(t, err)
			assert.Zero(t, got.ExactChance)
			assert.Zero(t, got.AtLeastChance)
		})
	}
}

func TestOdds_WholeLibrarySeen(t *testing.T) {
	got, err := analysis.Odds(analysis.OddsOptions{Size: 40, Copies: 17, Turn: 33, AtLeast: 17})

	require.NoError(t, err)
	assert.InDelta(t, 1, got.ExactChance, tolerance)
}

func TestOdds_LargestLibrary(t *testing.T) {
	got, err := analysis.Odds(analysis.OddsOptions{Size: analysis.MaxLibrarySize, Copies: 1, AtLeast: 1})

	require.NoError(t, err)
	assert.InDelta(t, 7.0/analysis.MaxLibrarySize, got.AtLeastChance, tolerance)
}

func TestOdds_ImpossibleInputs(t *testing.T) {
	tests := map[string]struct {
		opts analysis.OddsOptions
		want string
	}{
		"empty library":            {analysis.OddsOptions{}, "library size"},
		"negative copies":          {analysis.OddsOptions{Size: 60, Copies: -1}, "copies"},
		"absurd library":           {analysis.OddsOptions{Size: math.MaxInt, Copies: 4}, "at most 1000000"},
		"more copies than cards":   {analysis.OddsOptions{Size: 60, Copies: 61}, "61 copies"},
		"negative turn":            {analysis.OddsOptions{Size: 60, Turn: -1}, "turn"},
		"turn past the library":    {analysis.OddsOptions{Size: 40, Turn: 34}, "41 cards"},
		"turn that would overflow": {analysis.OddsOptions{Size: 60, Turn: math.MaxInt}, "turn"},
		"library below a hand":     {analysis.OddsOptions{Size: 6}, "7 cards"},
		"negative at-least":        {analysis.OddsOptions{Size: 60, AtLeast: -1}, "at-least"},
		"negative mulligans":       {analysis.OddsOptions{Size: 60, Mulligans: -1}, "mulligans"},
		"mulligans after turn 0":   {analysis.OddsOptions{Size: 60, Turn: 1, Mulligans: 1}, "turn must be 0"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := analysis.Odds(tt.opts)

			require.ErrorContains(t, err, tt.want)
		})
	}
}
