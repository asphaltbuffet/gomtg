package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/card"
)

func TestCurve(t *testing.T) {
	a, _, _ := setup(t)
	fake := apptesting.NewFakeLookup(
		&card.Card{Name: "Lightning Bolt", ManaValue: 1, Faces: []card.Face{{TypeLine: "Instant"}}},
		&card.Card{Name: "Island", Faces: []card.Face{{TypeLine: "Basic Land — Island"}}},
	)

	res, err := a.Curve(t.Context(), fake, parsed(t, "4 Lightning Bolt\n10 Island\n1 Lightnig Bolt\n"))

	require.NoError(t, err)
	assert.Equal(t, 4, res.Spells)
	assert.Equal(t, 10, res.Lands)
	assert.Equal(t, 4, res.Curve[1].Count)
	assert.Equal(t, 14, res.Resolved)
	assert.Equal(t, 15, res.Total)
}
