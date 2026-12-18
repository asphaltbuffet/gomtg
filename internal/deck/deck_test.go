package deck_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/deck"
)

func parse(t *testing.T, text string) *deck.Decklist {
	t.Helper()

	dl, err := deck.Parse(strings.NewReader(text))
	require.NoError(t, err)

	return dl
}

// placed lists each entry as "Name/Section".
func placed(dl *deck.Decklist) []string {
	out := make([]string, len(dl.Entries))
	for i, e := range dl.Entries {
		out[i] = e.Name + "/" + e.Section.String()
	}

	return out
}

func TestParse_CardLines(t *testing.T) {
	tests := []struct {
		name string
		text string
		want deck.Entry
	}{
		{
			"plain", "4 Lightning Bolt",
			deck.Entry{Quantity: 4, Name: "Lightning Bolt", Finish: deck.FinishNone},
		},
		{
			"x after the quantity", "4x Lightning Bolt",
			deck.Entry{Quantity: 4, Name: "Lightning Bolt", Finish: deck.FinishNone},
		},
		{
			"no quantity", "Sol Ring",
			deck.Entry{Quantity: 1, Name: "Sol Ring", Finish: deck.FinishNone},
		},
		{
			"moxfield printing and foil", "1 Sol Ring (C21) 263 *F*",
			deck.Entry{Quantity: 1, Name: "Sol Ring", Set: "c21", Collector: "263", Finish: deck.FinishFoil},
		},
		{
			"archidekt etched", "1x Sol Ring (c21) 263 *E*",
			deck.Entry{Quantity: 1, Name: "Sol Ring", Set: "c21", Collector: "263", Finish: deck.FinishEtched},
		},
		{
			"foil word", "1 Sol Ring #foil",
			deck.Entry{Quantity: 1, Name: "Sol Ring", Finish: deck.FinishFoil},
		},
		{
			"arena split card", "1 Fire // Ice (MH2) 290",
			deck.Entry{Quantity: 1, Name: "Fire // Ice", Set: "mh2", Collector: "290", Finish: deck.FinishNone},
		},
		{
			"set without collector number", "2 Island (UNF)",
			deck.Entry{Quantity: 2, Name: "Island", Set: "unf", Finish: deck.FinishNone},
		},
		{
			"archidekt category",
			"1x Serra Angel (m10) 29 [Evasion]",
			deck.Entry{
				Quantity:   1,
				Name:       "Serra Angel",
				Set:        "m10",
				Collector:  "29",
				Finish:     deck.FinishNone,
				Categories: []string{"Evasion"},
			},
		},
		{
			"archidekt category after finish",
			"1x White Knight (plst) M10-41 *F* [Protection]",
			deck.Entry{
				Quantity:   1,
				Name:       "White Knight",
				Set:        "plst",
				Collector:  "M10-41",
				Finish:     deck.FinishFoil,
				Categories: []string{"Protection"},
			},
		},
		{
			"archidekt several categories",
			"1x Sol Ring (c21) 263 [Ramp,Artifact]",
			deck.Entry{
				Quantity:   1,
				Name:       "Sol Ring",
				Set:        "c21",
				Collector:  "263",
				Finish:     deck.FinishNone,
				Categories: []string{"Ramp", "Artifact"},
			},
		},
		{
			"archidekt category and tag",
			"1x Sol Ring (c21) 263 [Ramp] ^Have,#37d67a^",
			deck.Entry{
				Quantity:   1,
				Name:       "Sol Ring",
				Set:        "c21",
				Collector:  "263",
				Finish:     deck.FinishNone,
				Categories: []string{"Ramp"},
			},
		},
		{
			"name that starts with x", "1 Xenagos, God of Revels",
			deck.Entry{Quantity: 1, Name: "Xenagos, God of Revels", Finish: deck.FinishNone},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dl := parse(t, tt.text)

			tt.want.Section = deck.SectionMain
			tt.want.Line = 1
			assert.Equal(t, []deck.Entry{tt.want}, dl.Entries)
		})
	}
}

func TestParse_Sections(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{
			"arena headers with blank lines",
			"Commander\n1 Atraxa\n\nDeck\n1 Sol Ring\n\nSideboard\n1 Pithing Needle\n",
			[]string{"Atraxa/SectionCommander", "Sol Ring/SectionMain", "Pithing Needle/SectionSideboard"},
		},
		{
			"moxfield upper case with colon",
			"1 Sol Ring\n\nSIDEBOARD:\n1 Pithing Needle\n",
			[]string{"Sol Ring/SectionMain", "Pithing Needle/SectionSideboard"},
		},
		{
			"mtgo blank line",
			"4 Lightning Bolt\n20 Mountain\n\n2 Pithing Needle\n",
			[]string{"Lightning Bolt/SectionMain", "Mountain/SectionMain", "Pithing Needle/SectionSideboard"},
		},
		{
			"blank lines first mean nothing",
			"\n\n4 Lightning Bolt\n",
			[]string{"Lightning Bolt/SectionMain"},
		},
		{
			"sb prefix",
			"4 Lightning Bolt\nSB: 2 Pithing Needle\n1 Mountain\n",
			[]string{"Lightning Bolt/SectionMain", "Pithing Needle/SectionSideboard", "Mountain/SectionMain"},
		},
		{
			"maybeboard is dropped",
			"1 Island\n\nMaybeboard\n1 Sol Ring\n",
			[]string{"Island/SectionMain"},
		},
		{
			"unknown header is dropped",
			"1 Island\nNotes:\n1 Sol Ring\n",
			[]string{"Island/SectionMain"},
		},
		{
			"comments are ignored",
			"// my deck\n# another\n1 Island\n",
			[]string{"Island/SectionMain"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, placed(parse(t, tt.text)))
		})
	}
}

func TestParse_LineNumbers(t *testing.T) {
	dl := parse(t, "// title\n\n1 Island\n2 Swamp\n")

	require.Len(t, dl.Entries, 2)
	assert.Equal(t, 3, dl.Entries[0].Line)
	assert.Equal(t, 4, dl.Entries[1].Line)
}

func TestParse_SkipsUnreadableLines(t *testing.T) {
	dl := parse(t, "1 Island\n0 Sol Ring\n2 Swamp\n99999999999999999999 Forest\n")

	assert.Equal(t, []string{"Island/SectionMain", "Swamp/SectionMain"}, placed(dl))
	assert.Equal(t, []int{2, 4}, dl.Skipped)
}

func TestParse_NoCards(t *testing.T) {
	for _, text := range []string{"", "\n\n", "// nothing here\n", "Maybeboard\n1 Sol Ring\n", "0 Sol Ring\n"} {
		_, err := deck.Parse(strings.NewReader(text))

		require.ErrorIs(t, err, deck.ErrNoCards, "text %q", text)
	}
}

func TestParse_WindowsExport(t *testing.T) {
	dl := parse(t, "\ufeffCommander\r\n1 Atraxa\r\n\r\nDeck\r\n1 Sol Ring (C21) 263 *F*\r\n")

	assert.Equal(t, []string{"Atraxa/SectionCommander", "Sol Ring/SectionMain"}, placed(dl))
	assert.Equal(t, deck.FinishFoil, dl.Entries[1].Finish)
}

func TestParse_NameThatStartsWithX(t *testing.T) {
	dl := parse(t, "1 X Marks the Spot\n4x Lightning Bolt\n")

	require.Len(t, dl.Entries, 2)
	assert.Equal(t, "X Marks the Spot", dl.Entries[0].Name)
	assert.Equal(t, 1, dl.Entries[0].Quantity)
	assert.Equal(t, "Lightning Bolt", dl.Entries[1].Name)
	assert.Equal(t, 4, dl.Entries[1].Quantity)
}

func TestParse_ReportsCardsDroppedUnderUnknownHeaders(t *testing.T) {
	dl := parse(t, "1 Island\nLands:\n10 Swamp\n2 Forest\nNotes:\nMaybeboard\n1 Sol Ring\n")

	assert.Equal(t, []string{"Island/SectionMain"}, placed(dl))
	assert.Equal(t, []deck.Dropped{{Header: "Lands", Cards: 12}}, dl.Dropped)
}

func TestParse_ReportsCardsMovedToTheSideboardByABlankLine(t *testing.T) {
	dl := parse(t, "4 Lightning Bolt\n\n24 Mountain\n1 Island\n")

	assert.Equal(t, 25, dl.BlankSideboard)

	headed := parse(t, "Deck\n4 Lightning Bolt\n\nSideboard\n2 Pithing Needle\n")
	assert.Zero(t, headed.BlankSideboard)
	assert.Empty(t, headed.Dropped)
}
