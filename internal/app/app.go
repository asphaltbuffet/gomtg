package app

import (
	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/config"
)

// App is the business logic layer. It owns all domain operations.
type App struct {
	cfg *config.Config
}

// New creates an App backed by the given config.
func New(cfg *config.Config) (*App, error) {
	return &App{cfg: cfg}, nil
}

// Config returns the config the App was created with.
func (a *App) Config() *config.Config { return a.cfg }

// Odds reports draw chances from plain numbers. It needs no card data.
func (a *App) Odds(opts analysis.OddsOptions) (*analysis.OddsResult, error) {
	return analysis.Odds(opts)
}
