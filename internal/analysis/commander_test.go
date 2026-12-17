package analysis_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

var (
	atraxa  = mk("Atraxa, Praetors' Voice", "Legendary Creature — Phyrexian Angel", "Flying")
	tymna   = mk("Tymna the Weaver", "Legendary Creature — Human", "Partner", "Partner")
	thrasio = mk("Thrasios, Triton Hero", "Legendary Creature — Merfolk", "Partner", "Partner")
	solRing = mk("Sol Ring", "Artifact", "")
	bolt    = mk("Lightning Bolt", "Instant", "")
	forest  = mk("Forest", "Basic Land — Forest", "")
)

// slot builds a slot for line number n.
func slotAt(n, qty int, section deck.Section, c *card.Card) deck.Slot {
	name := "Unknown Card"
	if c != nil {
		name = c.Name
	}

	return deck.Slot{
		Entry: deck.Entry{Quantity: qty, Name: name, Section: section, Line: n},
		Card:  c,
	}
}

func mainSlot(n int, c *card.Card) deck.Slot { return slotAt(n, 1, deck.SectionMain, c) }

func names(ss []deck.Slot) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = s.Entry.Name
	}

	return out
}

func find(t *testing.T, d *deck.Resolved, f format.Format, flagged ...string) *analysis.CommanderResult {
	t.Helper()

	res, err := analysis.FindCommanders(d, analysis.CommanderOptions{Format: f, Names: flagged})
	require.NoError(t, err)

	return res
}

func TestFindCommanders_AssumesLineOne(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, atraxa), mainSlot(2, solRing), mainSlot(3, bolt)}}

	res := find(t, d, format.Commander)

	assert.Equal(t, analysis.SourceAssumed, res.Source)
	assert.Equal(t, []string{atraxa.Name}, names(res.Deck.Commanders))
	assert.Equal(t, []string{"Sol Ring", "Lightning Bolt"}, names(res.Deck.Library()))
	assert.Len(t, d.Main, 3, "the input is not changed")
	assert.Empty(t, d.Commanders, "the input is not changed")
}

func TestFindCommanders_AssumesAPair(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, tymna), mainSlot(2, thrasio), mainSlot(3, solRing)}}

	res := find(t, d, format.Commander)

	assert.Equal(t, analysis.SourceAssumed, res.Source)
	assert.Equal(t, []string{tymna.Name, thrasio.Name}, names(res.Deck.Commanders))
	assert.Equal(t, []string{"Sol Ring"}, names(res.Deck.Library()))
}

func TestFindCommanders_LineTwoThatCannotPairStaysInTheLibrary(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, atraxa), mainSlot(2, tymna), mainSlot(3, solRing)}}

	res := find(t, d, format.Commander)

	assert.Equal(t, []string{atraxa.Name}, names(res.Deck.Commanders))
	assert.Equal(t, []string{tymna.Name, "Sol Ring"}, names(res.Deck.Library()))
}

func TestFindCommanders_UndetectedKeepsEveryCardInTheLibrary(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, solRing), mainSlot(2, atraxa), mainSlot(3, bolt)}}

	res := find(t, d, format.Commander)

	assert.Equal(t, analysis.SourceNone, res.Source)
	assert.Empty(t, res.Deck.Commanders)
	assert.Len(t, res.Deck.Library(), 3, "line 1 is not a Commander, and nothing further down is searched")
}

func TestFindCommanders_NonCommanderFormatFindsNothing(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, atraxa), mainSlot(2, solRing)}}

	res := find(t, d, format.Standard)

	assert.Equal(t, analysis.SourceNone, res.Source)
	assert.Empty(t, res.Deck.Commanders)
	assert.Len(t, res.Deck.Library(), 2)
	assert.False(t, res.FlagIgnored)
}

func TestFindCommanders_HeaderIsTrustedAsWritten(t *testing.T) {
	notEligible := mk("Sol Ring", "Artifact", "")
	d := &deck.Resolved{
		Commanders: []deck.Slot{slotAt(2, 1, deck.SectionCommander, notEligible)},
		Main:       []deck.Slot{mainSlot(4, atraxa)},
	}

	res := find(t, d, format.Commander)

	assert.Equal(t, analysis.SourceHeader, res.Source)
	assert.Equal(t, []string{"Sol Ring"}, names(res.Deck.Commanders))
	assert.Equal(t, []string{atraxa.Name}, names(res.Deck.Library()), "line 1 is not assumed when a header exists")
}

func TestFindCommanders_LineOneThatIsNotInMainIsNotAssumed(t *testing.T) {
	tests := map[string]*deck.Resolved{
		"quantity above one":    {Main: []deck.Slot{slotAt(1, 2, deck.SectionMain, atraxa), mainSlot(2, solRing)}},
		"no card has that name": {Main: []deck.Slot{mainSlot(1, nil), mainSlot(2, solRing)}},
		"first line is in the sideboard": {
			Main:      []deck.Slot{mainSlot(2, atraxa)},
			Sideboard: []deck.Slot{slotAt(1, 1, deck.SectionSideboard, bolt)},
		},
	}

	for name, d := range tests {
		t.Run(name, func(t *testing.T) {
			res := find(t, d, format.Commander)

			assert.Equal(t, analysis.SourceNone, res.Source)
			assert.Empty(t, res.Deck.Commanders)
		})
	}
}

func TestFindCommanders_Flag(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, solRing), mainSlot(2, atraxa), mainSlot(3, bolt)}}

	res := find(t, d, format.Commander, "atraxa, praetors' voice")

	assert.Equal(t, analysis.SourceFlag, res.Source)
	assert.Equal(t, []string{atraxa.Name}, names(res.Deck.Commanders))
	assert.Equal(t, []string{"Sol Ring", "Lightning Bolt"}, names(res.Deck.Library()))
}

func TestFindCommanders_FlagPair(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, solRing), mainSlot(2, tymna), mainSlot(3, thrasio)}}

	res := find(t, d, format.Commander, thrasio.Name, tymna.Name)

	assert.Equal(t, []string{thrasio.Name, tymna.Name}, names(res.Deck.Commanders))
	assert.Equal(t, []string{"Sol Ring"}, names(res.Deck.Library()))
}

func TestFindCommanders_FlagTakesOneCopy(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{slotAt(1, 3, deck.SectionMain, atraxa)}}

	res := find(t, d, format.Commander, atraxa.Name)

	require.Len(t, res.Deck.Commanders, 1)
	assert.Equal(t, 1, res.Deck.Commanders[0].Entry.Quantity)
	require.Len(t, res.Deck.Library(), 1)
	assert.Equal(t, 2, res.Deck.Library()[0].Entry.Quantity)
	assert.Equal(t, 3, d.Main[0].Entry.Quantity, "the input is not changed")
}

func TestFindCommanders_FlagTakesFromTheSideboardWhenNotInMain(t *testing.T) {
	d := &deck.Resolved{
		Main:      []deck.Slot{mainSlot(1, solRing)},
		Sideboard: []deck.Slot{slotAt(2, 1, deck.SectionSideboard, atraxa)},
	}

	res := find(t, d, format.Commander, atraxa.Name)

	assert.Equal(t, []string{atraxa.Name}, names(res.Deck.Commanders))
	assert.Empty(t, res.Deck.Sideboard)
}

func TestFindCommanders_FlagWinsOverTheHeader(t *testing.T) {
	d := &deck.Resolved{
		Commanders: []deck.Slot{slotAt(1, 1, deck.SectionCommander, tymna)},
		Main:       []deck.Slot{mainSlot(3, atraxa)},
	}

	res := find(t, d, format.Commander, atraxa.Name)

	assert.Equal(t, analysis.SourceFlag, res.Source)
	assert.Equal(t, []string{atraxa.Name}, names(res.Deck.Commanders))
	assert.Equal(t, []string{tymna.Name}, names(res.Deck.Library()), "the header's Card goes back to the main deck")
}

func TestFindCommanders_FlagErrors(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{
		mainSlot(1, atraxa), mainSlot(2, tymna), mainSlot(3, solRing), mainSlot(4, nil),
	}}
	d.Main[3].Entry.Name = "Mystery Card"

	tests := []struct {
		name  string
		names []string
		want  error
	}{
		{"not in the decklist", []string{"Black Lotus"}, analysis.ErrCommanderNotInDeck},
		{"no card has the name", []string{"Mystery Card"}, analysis.ErrCommanderNoCard},
		{"three names", []string{atraxa.Name, tymna.Name, solRing.Name}, analysis.ErrTooManyCommanders},
		{"one card that cannot be a commander", []string{solRing.Name}, analysis.ErrNotCommander},
		{"two cards that cannot be a pair", []string{atraxa.Name, tymna.Name}, analysis.ErrNotPair},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := analysis.FindCommanders(d, analysis.CommanderOptions{Format: format.Commander, Names: tt.names})

			require.ErrorIs(t, err, tt.want)
		})
	}
}

func TestFindCommanders_FlagIsIgnoredWithoutACommanderFormat(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, atraxa)}}

	res := find(t, d, format.Modern, atraxa.Name)

	assert.True(t, res.FlagIgnored)
	assert.Empty(t, res.Deck.Commanders)
	assert.Equal(t, analysis.SourceNone, res.Source)
}

// bulk returns the slots followed by one slot of n basic lands.
func bulk(first []deck.Slot, n int) []deck.Slot {
	return append(first, slotAt(len(first)+1, n, deck.SectionMain, forest))
}

func TestFindCommanders_Hints(t *testing.T) {
	commanderDeck := &deck.Resolved{Main: bulk([]deck.Slot{mainSlot(1, atraxa)}, 98)} // 99 cards
	constructedDeck := &deck.Resolved{Main: bulk([]deck.Slot{slotAt(1, 4, deck.SectionMain, bolt)}, 56)}
	sixtyWithCommander := &deck.Resolved{Main: bulk([]deck.Slot{mainSlot(1, atraxa)}, 59)}
	singleton := &deck.Resolved{Main: bulk([]deck.Slot{mainSlot(1, atraxa), mainSlot(2, bolt)}, 97)}

	tests := []struct {
		name string
		d    *deck.Resolved
		f    format.Format
		want analysis.Hint
	}{
		{"a Commander deck in a 60-card format", commanderDeck, format.Standard, analysis.HintCommanderDeck},
		{"a Commander deck in the right format", singleton, format.Commander, analysis.HintNone},
		{"a 60-card deck in a Commander format", constructedDeck, format.Commander, analysis.HintConstructedDeck},
		{
			"a 60-card deck with a Commander in a Commander format",
			sixtyWithCommander, format.Commander, analysis.HintStandardBrawlDeck,
		},
		{
			"a 60-card deck with a Commander in standardbrawl",
			sixtyWithCommander,
			format.StandardBrawl,
			analysis.HintNone,
		},
		{"a constructed deck in a constructed format", constructedDeck, format.Modern, analysis.HintNone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, find(t, tt.d, tt.f).Hint)
		})
	}
}

func TestFindCommanders_FlagNamesTheFrontFaceOfADoubleFacedCard(t *testing.T) {
	esika := mk("Esika, God of the Tree // The Prismatic Bridge", "Legendary Creature — God", "")
	esika.Faces[0].Name = "Esika, God of the Tree"
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, solRing), mainSlot(2, esika)}}

	res := find(t, d, format.Commander, "Esika, God of the Tree")

	assert.Equal(t, []string{esika.Name}, names(res.Deck.Commanders))
}
