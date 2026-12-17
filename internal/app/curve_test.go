package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/card"
)

func TestCurve(t *testing.T) {
	a, _, _ := setup(t)
	fake := apptesting.NewFakeLookup(
		&card.Card{Name: "Lightning Bolt", ManaValue: 1, Faces: []card.Face{{TypeLine: "Instant"}}},
		&card.Card{Name: "Island", Faces: []card.Face{{TypeLine: "Basic Land — Island"}}},
	)

	res, msgs, err := a.Curve(
		t.Context(),
		fake,
		parsed(t, "4 Lightning Bolt\n10 Island\n1 Lightnig Bolt\n"),
		app.DeckOptions{},
	)

	require.NoError(t, err)
	assert.Equal(t, 4, res.Spells)
	assert.Equal(t, 10, res.Lands)
	assert.Equal(t, 4, res.Curve[1].Count)
	assert.Equal(t, 14, res.Resolved)
	assert.Equal(t, 15, res.Total)
	assert.Empty(t, msgs.Notes)
	assert.Empty(t, msgs.Warnings)
}

func TestCurve_CountsAnAssumedCommander(t *testing.T) {
	a, _, _ := setup(t)
	legendary := &card.Card{Name: "Atraxa", ManaValue: 4, Faces: []card.Face{{TypeLine: "Legendary Creature — Angel"}}}

	res, msgs, err := a.Curve(t.Context(), apptesting.NewFakeLookup(legendary),
		parsed(t, "1 Atraxa\n"), app.DeckOptions{Format: "commander"})

	require.NoError(t, err)
	assert.Equal(t, []string{"Atraxa"}, res.Commanders)
	assert.Equal(t, 1, res.Spells)
	assert.Len(t, msgs.Notes, 1)
}
