package analysis_test

import (
	"testing"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

func slot(name string, mv float64, typeLine string, quantity int) deck.Slot {
	return deck.Slot{
		Entry: deck.Entry{Name: name, Quantity: quantity},
		Card:  &card.Card{Name: name, ManaValue: mv, Faces: []card.Face{{TypeLine: typeLine}}},
	}
}

func missing(name string, quantity int) deck.Slot {
	return deck.Slot{Entry: deck.Entry{Name: name, Quantity: quantity}}
}

func bucketCounts(res *analysis.CurveResult) []int {
	out := make([]int, len(res.Curve))
	for i, b := range res.Curve {
		out[i] = b.Count
	}

	return out
}

func TestCurve_Buckets(t *testing.T) {
	res := analysis.Curve(&deck.Resolved{Main: []deck.Slot{
		slot("Little Girl", 0.5, "Creature", 1),
		slot("Bolt", 1, "Instant", 4),
		slot("Crow", 2, "Creature", 2),
		slot("Eldrazi", 7, "Creature", 1),
		slot("Emrakul", 15, "Creature", 1),
		slot("Gleemax", 1_000_000, "Creature", 1),
	}})

	require.Len(t, res.Curve, 8)
	assert.Equal(t, []int{1, 4, 2, 0, 0, 0, 0, 3}, bucketCounts(res))

	for i, b := range res.Curve {
		assert.Equal(t, i, b.ManaValue)
	}

	assert.Equal(t, 10, res.Spells)
	require.NotNil(t, res.AverageManaValue)
	assert.InDelta(t, (0.5+4+4+7+15+1_000_000)/10.0, *res.AverageManaValue, 1e-9)
	assert.InDelta(t, 30.0, res.Curve[7].Percent, 1e-9)
}

func TestCurve_LandsAreNotSpells(t *testing.T) {
	res := analysis.Curve(&deck.Resolved{Main: []deck.Slot{
		slot("Island", 0, "Basic Land — Island", 20),
		slot("Mox Tantalite", 0, "Artifact Land", 1),
		slot("Dryad Arbor", 0, "Land Creature — Forest Dryad", 1),
		slot("Bolt", 1, "Instant", 1),
		slot("Lander", 0, "Artifact Creature — Lander", 1),
	}})

	assert.Equal(t, 22, res.Lands)
	assert.Equal(t, 2, res.Spells)
	assert.Equal(t, []int{1, 1, 0, 0, 0, 0, 0, 0}, bucketCounts(res))
}

func TestCurve_LandMDFCIsASpell(t *testing.T) {
	mdfc := deck.Slot{
		Entry: deck.Entry{Name: "Witch Enchanter", Quantity: 1},
		Card: &card.Card{
			Name:      "Witch Enchanter // Witch-Blessed Meadow",
			ManaValue: 4,
			Faces:     []card.Face{{TypeLine: "Creature — Human Warlock"}, {TypeLine: "Land"}},
		},
	}

	res := analysis.Curve(&deck.Resolved{Main: []deck.Slot{mdfc}})

	assert.Equal(t, 1, res.Spells)
	assert.Equal(t, 0, res.Lands)
	assert.Equal(t, 1, res.Curve[4].Count)
}

func TestCurve_CommandersCountSideboardDoesNot(t *testing.T) {
	res := analysis.Curve(&deck.Resolved{
		Commanders: []deck.Slot{slot("Atraxa", 4, "Legendary Creature", 1), missing("Typo Commander", 1)},
		Main:       []deck.Slot{slot("Bolt", 1, "Instant", 1)},
		Sideboard:  []deck.Slot{slot("Needle", 1, "Artifact", 3), missing("Sideboard Typo", 2)},
	})

	assert.Equal(t, []string{"Atraxa"}, res.Commanders)
	assert.Equal(t, 2, res.Spells)
	assert.Equal(t, []int{0, 1, 0, 0, 1, 0, 0, 0}, bucketCounts(res))
	assert.Equal(t, 2, res.Resolved)
	assert.Equal(t, 3, res.Total)
	assert.Equal(t, []analysis.Unrecognized{{Name: "Typo Commander", Count: 1}}, res.Unrecognized)
}

func TestCurve_UnrecognizedAreMergedAndLeftOut(t *testing.T) {
	res := analysis.Curve(&deck.Resolved{Main: []deck.Slot{
		slot("Bolt", 1, "Instant", 1),
		missing("Lightnig Bolt", 1),
		missing("lightnig bolt", 2),
		missing("Other", 1),
	}})

	assert.Equal(t, 1, res.Spells)
	assert.Equal(t, 1, res.Resolved)
	assert.Equal(t, 5, res.Total)
	assert.Equal(t, []analysis.Unrecognized{
		{Name: "Lightnig Bolt", Count: 3},
		{Name: "Other", Count: 1},
	}, res.Unrecognized)
}

func TestCurve_NoSpells(t *testing.T) {
	res := analysis.Curve(&deck.Resolved{Main: []deck.Slot{slot("Island", 0, "Basic Land — Island", 5)}})

	assert.Equal(t, 0, res.Spells)
	assert.Nil(t, res.AverageManaValue)

	for _, b := range res.Curve {
		assert.InDelta(t, 0.0, b.Percent, 0)
	}

	out, err := json.Marshal(res)
	require.NoError(t, err)
	assert.Contains(t, string(out), `"average_mana_value":null`)
	assert.Contains(t, string(out), `"commanders":[]`)
	assert.Contains(t, string(out), `"unrecognized":[]`)
}
