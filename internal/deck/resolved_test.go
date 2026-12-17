package deck_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

func TestResolved_LibraryLeavesOutCommandersAndSideboard(t *testing.T) {
	cmdr := deck.Slot{Card: &card.Card{Name: "Atraxa"}}
	ring := deck.Slot{Card: &card.Card{Name: "Sol Ring"}}
	needle := deck.Slot{Card: &card.Card{Name: "Pithing Needle"}}

	r := &deck.Resolved{Commanders: []deck.Slot{cmdr}, Main: []deck.Slot{ring}, Sideboard: []deck.Slot{needle}}

	assert.Equal(t, []deck.Slot{ring}, r.Library())
}
