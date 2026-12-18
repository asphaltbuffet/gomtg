package app

import (
	"context"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

// Roles looks up the Cards of list, finds its Commanders, and counts the Cards by
// Role. The messages are for stderr.
func (a *App) Roles(
	ctx context.Context, lookup CardLookup, list *deck.Decklist, opts DeckOptions,
) (*analysis.RolesResult, Messages, error) {
	d, err := a.OpenDeck(ctx, lookup, list, opts)
	if err != nil {
		return nil, Messages{}, err
	}

	return analysis.Roles(d.Resolved), d.Messages, nil
}
