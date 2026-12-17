package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/deck"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

// DeckOptions are the flags every deck command shares.
type DeckOptions struct {
	Format     string   // from --format; empty when not given
	Commanders []string // from --commander, in the order given
}

// Messages is what to tell the user about a Deck, as lines for stderr. Notes are
// information; warnings say that something may be wrong.
type Messages struct {
	Notes    []string
	Warnings []string
}

// Deck is a Decklist after its Cards were looked up and its Commanders found.
type Deck struct {
	Resolved *deck.Resolved
	Format   format.Format
	Messages Messages
}

// Format returns the Format to use: --format, then the config file, then standard.
func (a *App) Format(opts DeckOptions) (format.Format, error) {
	name := opts.Format
	if name == "" {
		name = a.cfg.Format
	}

	if name == "" {
		return format.Default, nil
	}

	f, err := format.Parse(name)
	if err != nil {
		return 0, fmt.Errorf("choosing the format: %w", err)
	}

	return f, nil
}

// OpenDeck looks up the Cards of list and finds its Commanders.
func (a *App) OpenDeck(ctx context.Context, lookup CardLookup, list *deck.Decklist, opts DeckOptions) (*Deck, error) {
	f, err := a.Format(opts)
	if err != nil {
		return nil, err
	}

	resolved, err := Resolve(ctx, lookup, list)
	if err != nil {
		return nil, err
	}

	found, err := analysis.FindCommanders(resolved, analysis.CommanderOptions{Format: f, Names: opts.Commanders})
	if err != nil {
		return nil, fmt.Errorf("finding the Commander: %w", err)
	}

	return &Deck{Resolved: found.Deck, Format: f, Messages: messagesFor(found, f, opts.Format != "")}, nil
}

// messagesFor words what FindCommanders found. The format hint is left out when the
// user chose the Format with --format.
func messagesFor(r *analysis.CommanderResult, f format.Format, explicit bool) Messages {
	var m Messages

	if r.FlagIgnored {
		m.Warnings = append(m.Warnings, fmt.Sprintf("--commander is ignored: the %s format has no Commander", f))
	}

	switch {
	case r.Source == analysis.SourceAssumed:
		m.Notes = append(m.Notes,
			fmt.Sprintf("assumed the Commander is %s; use --commander to name it", commanderNames(r.Deck)))
	case r.Source == analysis.SourceNone && f.HasCommander():
		m.Warnings = append(m.Warnings, "no Commander found, so every card is counted as part of the Library; "+
			"add a Commander header, put the Commander on the first line, or use --commander")
	}

	if !explicit {
		if hint := hintText(r.Hint); hint != "" {
			m.Notes = append(m.Notes, hint)
		}
	}

	return m
}

func commanderNames(d *deck.Resolved) string {
	names := make([]string, len(d.Commanders))
	for i, s := range d.Commanders {
		names[i] = s.Card.Name
	}

	return strings.Join(names, " and ")
}

func hintText(h analysis.Hint) string {
	switch h {
	case analysis.HintCommanderDeck:
		return "this deck looks like a Commander deck; use --format commander to analyze it as one"
	case analysis.HintConstructedDeck:
		return "this deck has more than one copy of some cards and no Commander; " +
			"use --format standard or another 60-card format"
	case analysis.HintStandardBrawlDeck:
		return "this 60-card deck has a Commander; use --format standardbrawl to analyze it as one"
	case analysis.HintNone:
		return ""
	}

	return ""
}
