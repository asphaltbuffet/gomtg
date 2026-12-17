package render_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func curveResult() *analysis.CurveResult {
	avg := 2.94

	res := &analysis.CurveResult{
		Curve:            make([]analysis.CurveBucket, 8),
		Spells:           62,
		AverageManaValue: &avg,
		Lands:            37,
		Commanders:       []string{},
		Resolved:         99,
		Total:            99,
		Unrecognized:     []analysis.Unrecognized{},
	}

	for i := range res.Curve {
		res.Curve[i].ManaValue = i
	}

	res.Curve[2].Count, res.Curve[2].Percent = 31, 50
	res.Curve[7].Count, res.Curve[7].Percent = 1, 1.6

	return res
}

func TestCurve(t *testing.T) {
	var buf bytes.Buffer

	require.NoError(t, render.Curve(&buf, curveResult()))

	out := buf.String()
	assert.Contains(t, out, "7+")
	assert.Contains(t, out, "50.0%")
	assert.Contains(t, out, "1.6%")
	assert.Contains(t, out, "Spells: 62, average mana value 2.94")
	assert.Contains(t, out, "Lands: 37")
	assert.NotContains(t, out, "Cards found")
	assert.NotContains(t, out, "Commanders")
}

func TestCurve_CommandersAndMissingCards(t *testing.T) {
	res := curveResult()
	res.Commanders = []string{"Atraxa, Praetors' Voice"}
	res.Total = 100
	res.Unrecognized = []analysis.Unrecognized{{Name: "Lightnig Bolt", Count: 1}}

	var buf bytes.Buffer

	require.NoError(t, render.Curve(&buf, res))

	out := buf.String()
	assert.Contains(t, out, "Commanders: Atraxa, Praetors' Voice")
	assert.Contains(t, out, "Cards found: 99 of 100")
}

func TestCurve_NoSpells(t *testing.T) {
	res := curveResult()
	res.Spells, res.AverageManaValue = 0, nil

	var buf bytes.Buffer

	require.NoError(t, render.Curve(&buf, res))

	assert.Contains(t, buf.String(), "Spells: 0")
	assert.NotContains(t, buf.String(), "average")
}
