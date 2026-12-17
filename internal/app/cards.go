package app

import (
	"context"
	"fmt"
	"time"

	"github.com/asphaltbuffet/gomtg/internal/cardstore"
	"github.com/asphaltbuffet/gomtg/internal/config"
)

// Cards is the card database, open for looking Cards up. Close it when done.
type Cards struct {
	CardLookup

	AgeDays int  // how old the data is
	Stale   bool // older than the max_data_age setting

	store *cardstore.Store
}

// Close closes the database.
func (c *Cards) Close() error { return c.store.Close() }

// OpenCards opens the card database for a deck command. If there is none that can be
// used, because it is missing, damaged, or from another schema version, it is
// downloaded first and progress is told about it. Data that is older than
// max_data_age is not updated: the result says it is stale, and `sync` updates it.
func (a *App) OpenCards(ctx context.Context, progress Progress) (*Cards, error) {
	path, err := config.DatabasePath()
	if err != nil {
		return nil, err
	}

	info, err := currentInfo(ctx, path)
	if err != nil {
		return nil, err
	}

	if info == nil {
		// Nothing to compare with, so the check for fresh data is not needed.
		if _, err = a.Sync(ctx, SyncOptions{Force: true, Progress: progress}); err != nil {
			return nil, fmt.Errorf("downloading card data: %w", err)
		}
	}

	store, err := cardstore.Open(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("opening card data: %w", err)
	}

	date := store.Info().DataDate

	return &Cards{
		CardLookup: store,
		AgeDays:    max(0, int(time.Since(date)/day)),
		Stale:      a.isStale(date),
		store:      store,
	}, nil
}
