package app

import (
	"context"
	"io"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/config"
	"github.com/asphaltbuffet/gomtg/internal/scryfall"
)

// CardSource is where card data is downloaded from. [scryfall.Client] is the real one.
type CardSource interface {
	// DefaultCards looks up the latest bulk file.
	DefaultCards(ctx context.Context) (scryfall.BulkFile, error)

	// Download starts downloading a file that DefaultCards returned.
	Download(ctx context.Context, f scryfall.BulkFile) (io.ReadCloser, error)
}

// App is the business logic layer. It owns all domain operations.
type App struct {
	cfg    *config.Config
	source CardSource
}

// New creates an App backed by the given config. Card data is downloaded from
// source, which may be nil for commands that need none.
func New(cfg *config.Config, source CardSource) (*App, error) {
	return &App{cfg: cfg, source: source}, nil
}

// Config returns the config the App was created with.
func (a *App) Config() *config.Config { return a.cfg }

// Odds reports draw chances from plain numbers. It needs no card data.
func (a *App) Odds(opts analysis.OddsOptions) (*analysis.OddsResult, error) {
	return analysis.Odds(opts)
}
