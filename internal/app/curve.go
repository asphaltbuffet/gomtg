package app

import (
	"context"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

// Curve looks up the Cards of list, finds its Commanders, and counts its spells by mana
// value. The messages are for stderr.
func (a *App) Curve(
	ctx context.Context, lookup CardLookup, list *deck.Decklist, opts DeckOptions,
) (*analysis.CurveResult, Messages, error) {
	d, err := a.OpenDeck(ctx, lookup, list, opts)
	if err != nil {
		return nil, Messages{}, err
	}

	return analysis.Curve(d.Resolved), d.Messages, nil
}
