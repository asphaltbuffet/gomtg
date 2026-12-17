package scryfall_test

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/scryfall"
)

func compress(t *testing.T, text string) []byte {
	t.Helper()

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, err := io.WriteString(gz, text)
	require.NoError(t, err)
	require.NoError(t, gz.Close())

	return buf.Bytes()
}

// readAll returns every entry and every skipped line in the given bulk file.
func readAll(t *testing.T, lines ...string) ([]*scryfall.Entry, []*scryfall.EntryError) {
	t.Helper()

	r, err := scryfall.NewReader(bytes.NewReader(compress(t, strings.Join(lines, "\n"))))
	require.NoError(t, err)

	var (
		entries []*scryfall.Entry
		skipped []*scryfall.EntryError
	)
	for {
		var e *scryfall.Entry
		e, err = r.Next()
		if errors.Is(err, io.EOF) {
			return entries, skipped
		}
		if bad, ok := errors.AsType[*scryfall.EntryError](err); ok {
			skipped = append(skipped, bad)
			continue
		}
		require.NoError(t, err)
		entries = append(entries, e)
	}
}

// find returns the fixture's entry for the given Printing.
func find(t *testing.T, set, number string) *scryfall.Entry {
	t.Helper()

	entries, skipped := readAll(t, apptesting.NewScryfall(t).Lines...)
	require.Empty(t, skipped)

	for _, e := range entries {
		if e.Printing.Set == set && e.Printing.CollectorNumber == number {
			return e
		}
	}
	require.Failf(t, "not in the fixture", "%s %s", set, number)

	return nil
}

func TestReader_SingleFacedCard(t *testing.T) {
	e := find(t, "lea", "161")

	assert.Equal(t, "Lightning Bolt", e.Card.Name)
	assert.InDelta(t, 1, e.Card.ManaValue, 0)
	assert.Equal(t, "R", e.Card.ColorIdentity)
	assert.Equal(t, card.Legal, e.Card.Legalities["modern"])
	assert.Equal(t, card.NotLegal, e.Card.Legalities["standard"])
	assert.False(t, e.Partial)
	assert.Equal(t, []card.Face{{
		Name: "Lightning Bolt", ManaCost: "{R}", TypeLine: "Instant",
		RulesText: "Lightning Bolt deals 3 damage to any target.",
	}}, e.Card.Faces)

	assert.Equal(t, e.Card.ID, e.Printing.CardID)
	assert.Equal(t, "1993-08-05", e.Printing.Released)
	assert.Equal(t, "black", e.Printing.BorderColor)
	assert.Equal(t, card.Prices{USD: new(card.Cents(63000)), EUR: new(card.Cents(37546))}, e.Printing.Prices)
}

func TestReader_DoubleFacedCard(t *testing.T) {
	e := find(t, "mh3", "239")

	assert.Equal(t, "Witch Enchanter // Witch-Blessed Meadow", e.Card.Name)
	assert.Equal(t, "modal_dfc", e.Card.Layout)
	assert.Equal(t, "W", e.Card.ProducedMana)
	require.Len(t, e.Card.Faces, 2)
	assert.Equal(t, "Witch Enchanter", e.Card.Faces[0].Name)
	assert.Equal(t, "2", e.Card.Faces[0].Power)
	assert.Equal(t, "Land", e.Card.Faces[1].TypeLine)
}

func TestReader_ReversibleCardIsItsNormalCard(t *testing.T) {
	reversible := find(t, "rex", "26")
	normal := find(t, "cmd", "269")

	assert.True(t, reversible.Partial)
	assert.Equal(t, normal.Card.ID, reversible.Card.ID)
	assert.Equal(t, "Command Tower", reversible.Card.Name)
	assert.Len(t, reversible.Card.Faces, 1)
}

func TestReader_OddPrintings(t *testing.T) {
	assert.True(t, find(t, "prm", "72886").Printing.DigitalOnly)
	assert.Equal(t, card.Prices{USDEtched: new(card.Cents(2975))}, find(t, "p30m", "1F★").Printing.Prices)
	assert.Equal(t, []string{"Benny, Platinum Thief"}, find(t, "sld", "2458").FlavorNames)
}

func TestReader_LeavesOutWhatIsNotACard(t *testing.T) {
	entries, skipped := readAll(t,
		`{"layout":"token","name":"Soldier"}`,
		`{"layout":"art_series","name":"Purple Worm // Purple Worm"}`,
		`{"layout":"front_card","name":"Inferno"}`,
		`{"layout":"normal","name":"Undercity","type_line":"Dungeon — Undercity"}`,
		`{"layout":"normal","name":"Wicked","type_line":"Token Enchantment — Aura Role"}`,
		`{"layout":"reversible_card","name":"Mechtitan // Mechtitan","card_faces":[`+
			`{"layout":"token","name":"Mechtitan","type_line":"Token Legendary Artifact Creature — Construct"},`+
			`{"layout":"token","name":"Mechtitan","type_line":"Token Legendary Artifact Creature — Construct"}]}`,
		``,
	)

	assert.Empty(t, entries)
	assert.Empty(t, skipped)
}

func TestReader_FlavorNamesOfTwoSides(t *testing.T) {
	line := func(layout string) string {
		return `{"id":"p","oracle_id":"c","name":"A // B","layout":"` + layout + `","set":"s","collector_number":"1",
			"legalities":{"brawl":"legal","commander":"legal","legacy":"legal","modern":"legal","pauper":"legal",
			"pioneer":"legal","standard":"legal","standardbrawl":"legal","vintage":"legal"},
			"card_faces":[{"oracle_id":"c","name":"A","flavor_name":"X"},{"oracle_id":"c","name":"B","flavor_name":"Y"}]}`
	}
	oneLine := func(layout string) string { return strings.ReplaceAll(line(layout), "\n", "") }

	entries, skipped := readAll(t, oneLine("transform"), oneLine("reversible_card"))

	require.Empty(t, skipped)
	require.Len(t, entries, 2)
	assert.Equal(t, []string{"X"}, entries[0].FlavorNames, "the back of a double-faced card")
	assert.Equal(t, []string{"X", "Y"}, entries[1].FlavorNames, "both sides are fronts")
}

func TestReader_SkipsBadLines(t *testing.T) {
	good := apptesting.NewScryfall(t).Lines[6] // the first Lightning Bolt

	tests := map[string]struct {
		old, new string
		want     string
	}{
		"not JSON":             {`{`, ``, "line 1: "},
		"no ID":                {`"oracle_id"`, `"renamed"`, "line 1: no ID"},
		"no name":              {`"name"`, `"renamed"`, "line 1: no name"},
		"no set":               {`"set"`, `"renamed"`, "line 1: no set"},
		"no legality":          {`"pauper"`, `"renamed"`, `line 1: unknown legality "" in pauper`},
		"price in other style": {`"usd":"`, `"usd":"$`, "is not a number"},
		"price without cents":  {`"usd":"`, `"usd":"1","x":"`, "does not have two decimals"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			require.Contains(t, good, tt.old)
			bad := strings.ReplaceAll(good, tt.old, tt.new)

			entries, skipped := readAll(t, bad, good)

			require.Len(t, skipped, 1)
			require.ErrorContains(t, skipped[0], tt.want)
			assert.Len(t, entries, 1, "reading goes on after the bad line")
		})
	}
}

func TestReader_DamagedFile(t *testing.T) {
	t.Run("not compressed", func(t *testing.T) {
		_, err := scryfall.NewReader(strings.NewReader("<html>sorry</html>"))

		require.ErrorContains(t, err, "decompressing")
	})

	t.Run("cut off", func(t *testing.T) {
		file := compress(t, strings.Join(apptesting.NewScryfall(t).Lines, "\n"))
		r, err := scryfall.NewReader(bytes.NewReader(file[:len(file)-10]))
		require.NoError(t, err)

		for err == nil {
			_, err = r.Next()
		}

		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	})
}
