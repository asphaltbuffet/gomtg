package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/cardstore"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

// CardLookup finds Cards by name. [cardstore.Store] is the real one.
type CardLookup interface {
	// Find returns the Card with the given name. The error wraps [cardstore.ErrNotFound]
	// if there is none.
	Find(ctx context.Context, name string) (*card.Card, error)
}

// Resolve looks up the Card of every entry in list. A name is looked up once, however
// many lines it is on. A name that no Card has leaves the Card of its slots nil.
func Resolve(ctx context.Context, lookup CardLookup, list *deck.Decklist) (*deck.Resolved, error) {
	found := make(map[string]*card.Card) // a nil value means there is no such Card
	res := &deck.Resolved{}

	for _, e := range list.Entries {
		key := card.NameKey(e.Name)

		c, seen := found[key]
		if !seen {
			var err error

			c, err = lookup.Find(ctx, e.Name)
			switch {
			case errors.Is(err, cardstore.ErrNotFound):
				c = nil
			case err != nil:
				return nil, fmt.Errorf("resolving the decklist: %w", err)
			}

			found[key] = c
		}

		s := deck.Slot{Entry: e, Card: c}

		switch e.Section {
		case deck.SectionCommander:
			res.Commanders = append(res.Commanders, s)
		case deck.SectionSideboard:
			res.Sideboard = append(res.Sideboard, s)
		case deck.SectionMain:
			res.Main = append(res.Main, s)
		default: // the parser keeps no other section
			res.Main = append(res.Main, s)
		}
	}

	return res, nil
}
