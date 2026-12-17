package app

import (
	"context"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

// Curve looks up the Cards of list and counts its spells by mana value.
func (a *App) Curve(ctx context.Context, lookup CardLookup, list *deck.Decklist) (*analysis.CurveResult, error) {
	resolved, err := Resolve(ctx, lookup, list)
	if err != nil {
		return nil, err
	}

	return analysis.Curve(resolved), nil
}
