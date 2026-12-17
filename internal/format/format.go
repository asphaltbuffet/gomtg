package format

import (
	"errors"
	"fmt"
	"strings"
)

//go:generate stringer -type=Format -linecomment

// Format is a named set of rules for building a Deck. Its text is the name used by
// the --format flag, the config file, and Scryfall's legality data.
type Format int

// The Formats.
const (
	Standard      Format = iota + 1 // standard
	Pioneer                         // pioneer
	Modern                          // modern
	Legacy                          // legacy
	Vintage                         // vintage
	Pauper                          // pauper
	Limited                         // limited
	Commander                       // commander
	Brawl                           // brawl
	StandardBrawl                   // standardbrawl
)

// Default is the Format used when neither a flag nor the config file names one.
const Default = Standard

// Unlimited marks a rule with no limit.
const Unlimited = -1

// Sizes and limits that the table below uses.
const (
	constructedMin  = 60
	limitedMin      = 40
	commanderSize   = 100
	standardBrawlSz = 60
	copyLimit       = 4
	sideboardMax    = 15
)

// ErrUnknown reports a name that is not a Format.
var ErrUnknown = errors.New("unknown format")

// Rules says how a Deck is built in one Format.
type Rules struct {
	MinSize          int  // cards in the main deck, with any Commander
	MaxSize          int  // 0 when the size is not capped
	Copies           int  // of one Card, or Unlimited
	RestrictedSingle bool // a restricted Card is limited to one copy
	Commander        bool // the Deck has one or two Commanders
	Sideboard        int  // largest sideboard, 0 for none, or Unlimited
}

var table = map[Format]Rules{
	Standard:      constructed(),
	Pioneer:       constructed(),
	Modern:        constructed(),
	Legacy:        constructed(),
	Pauper:        constructed(),
	Vintage:       {MinSize: constructedMin, Copies: copyLimit, RestrictedSingle: true, Sideboard: sideboardMax},
	Limited:       {MinSize: limitedMin, Copies: Unlimited, Sideboard: Unlimited},
	Commander:     {MinSize: commanderSize, MaxSize: commanderSize, Copies: 1, Commander: true},
	Brawl:         {MinSize: commanderSize, MaxSize: commanderSize, Copies: 1, Commander: true},
	StandardBrawl: {MinSize: standardBrawlSz, MaxSize: standardBrawlSz, Copies: 1, Commander: true},
}

func constructed() Rules {
	return Rules{MinSize: constructedMin, Copies: copyLimit, Sideboard: sideboardMax}
}

// Rules returns the rules of f.
func (f Format) Rules() Rules { return table[f] }

// HasCommander reports whether a Deck in f has a Commander.
func (f Format) HasCommander() bool { return table[f].Commander }

// All returns every Format, in the order of the constants.
func All() []Format {
	all := make([]Format, 0, len(table))
	for f := Standard; f <= StandardBrawl; f++ {
		all = append(all, f)
	}

	return all
}

// Names returns the name of every Format.
func Names() []string {
	all := All()
	names := make([]string, len(all))

	for i, f := range all {
		names[i] = f.String()
	}

	return names
}

// Parse returns the Format called name, ignoring case and surrounding space.
func Parse(name string) (Format, error) {
	key := strings.ToLower(strings.TrimSpace(name))

	for _, f := range All() {
		if f.String() == key {
			return f, nil
		}
	}

	return 0, fmt.Errorf("%w %q; choose one of: %s", ErrUnknown, name, strings.Join(Names(), ", "))
}

// Scryfall returns the Formats that Scryfall gives a legality for. Limited has none:
// only deck size is checked there.
func Scryfall() []Format {
	var out []Format

	for _, f := range All() {
		if f != Limited {
			out = append(out, f)
		}
	}

	return out
}
