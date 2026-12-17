package apptesting

import (
	"context"
	"fmt"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/cardstore"
)

// FakeLookup finds Cards by their full name, ignoring the spelling differences of
// [card.NameKey]. It records every name it was asked for.
type FakeLookup struct {
	Calls []string
	Err   error // returned by every call when set

	cards map[string]*card.Card
}

// NewFakeLookup returns a lookup that knows cards.
func NewFakeLookup(cards ...*card.Card) *FakeLookup {
	f := &FakeLookup{cards: make(map[string]*card.Card, len(cards))}
	for _, c := range cards {
		f.cards[card.NameKey(c.Name)] = c
	}

	return f
}

// Find returns the Card named name, or an error wrapping [cardstore.ErrNotFound].
func (f *FakeLookup) Find(_ context.Context, name string) (*card.Card, error) {
	f.Calls = append(f.Calls, name)

	if f.Err != nil {
		return nil, f.Err
	}

	c, ok := f.cards[card.NameKey(name)]
	if !ok {
		return nil, fmt.Errorf("%w: %q", cardstore.ErrNotFound, name)
	}

	return c, nil
}
