package render_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func TestOdds(t *testing.T) {
	res := &analysis.OddsResult{
		Size: 60, Copies: 4, Turn: 3, CardsSeen: 10, AtLeast: 1,
		ExactChance: 0.25, AtLeastChance: 0.5,
	}

	var buf bytes.Buffer
	require.NoError(t, render.Odds(&buf, res))

	out := buf.String()
	assert.Contains(t, out, "Library: 60 cards, 4 copies")
	assert.Contains(t, out, "Turn 3: 10 cards seen")
	assert.Regexp(t, `Exactly 1\s+│\s+25\.00%`, out)
	assert.Regexp(t, `At least 1\s+│\s+50\.00%`, out)
	assert.NotContains(t, out, "hands")
	assert.NotContains(t, out, "\x1b", "no color codes when the output is not a terminal")
}

func TestOdds_Mulligan(t *testing.T) {
	res := &analysis.OddsResult{
		Size: 60, Copies: 4, CardsSeen: 7, AtLeast: 2,
		Mulligan: &analysis.MulliganOdds{Mulligans: 2, Hands: 3, Chance: 0.75},
	}

	var buf bytes.Buffer
	require.NoError(t, render.Odds(&buf, res))

	assert.Regexp(t, `At least 2 in one of 3 hands\s+│\s+75\.00%`, buf.String())
}
