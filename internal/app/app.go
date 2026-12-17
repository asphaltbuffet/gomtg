package app

import (
	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/config"
	"github.com/asphaltbuffet/gomtg/internal/scryfall"
)

// App is the business logic layer. It owns all domain operations.
type App struct {
	cfg      *config.Config
	scryfall *scryfall.Client
}

// New creates an App backed by the given config. Card data is downloaded through
// client.
func New(cfg *config.Config, client *scryfall.Client) (*App, error) {
	return &App{cfg: cfg, scryfall: client}, nil
}

// Config returns the config the App was created with.
func (a *App) Config() *config.Config { return a.cfg }

// Odds reports draw chances from plain numbers. It needs no card data.
func (a *App) Odds(opts analysis.OddsOptions) (*analysis.OddsResult, error) {
	return analysis.Odds(opts)
}
