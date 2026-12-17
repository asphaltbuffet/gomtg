package app_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

func parsed(t *testing.T, text string) *deck.Decklist {
	t.Helper()

	dl, err := deck.Parse(strings.NewReader(text))
	require.NoError(t, err)

	return dl
}

func TestResolve_SplitsSections(t *testing.T) {
	atraxa := &card.Card{Name: "Atraxa"}
	ring := &card.Card{Name: "Sol Ring"}
	needle := &card.Card{Name: "Pithing Needle"}
	fake := apptesting.NewFakeLookup(atraxa, ring, needle)

	res, err := app.Resolve(t.Context(), fake,
		parsed(t, "Commander\n1 Atraxa\n\nDeck\n1 Sol Ring\n\nSideboard\n1 Pithing Needle\n"))

	require.NoError(t, err)
	require.Len(t, res.Commanders, 1)
	require.Len(t, res.Main, 1)
	require.Len(t, res.Sideboard, 1)
	assert.Same(t, atraxa, res.Commanders[0].Card)
	assert.Same(t, ring, res.Main[0].Card)
	assert.Same(t, needle, res.Sideboard[0].Card)
}

func TestResolve_LooksUpEachNameOnce(t *testing.T) {
	island := &card.Card{Name: "Island"}
	fake := apptesting.NewFakeLookup(island)

	res, err := app.Resolve(t.Context(), fake,
		parsed(t, "10 Island (UNF) 235\n8 island (SNC) 262\n1 Storm Cro\n1 Storm Cro\n"))

	require.NoError(t, err)
	assert.Equal(t, []string{"Island", "Storm Cro"}, fake.Calls)
	require.Len(t, res.Main, 4)
	assert.Same(t, island, res.Main[0].Card)
	assert.Same(t, island, res.Main[1].Card)
	assert.Nil(t, res.Main[2].Card)
	assert.Nil(t, res.Main[3].Card)
	assert.Equal(t, 10, res.Main[0].Entry.Quantity)
}

func TestResolve_OtherErrorsStop(t *testing.T) {
	fake := apptesting.NewFakeLookup()
	fake.Err = errors.New("disk on fire")

	_, err := app.Resolve(t.Context(), fake, parsed(t, "1 Island\n"))

	require.ErrorContains(t, err, "disk on fire")
}
