package analysis

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

//go:generate stringer -type=Source,Hint

// Source is how the Commanders of a Deck were found.
type Source int

// The sources, in the order they are tried.
const (
	SourceNone    Source = iota + 1 // no Commander was found
	SourceFlag                      // named with --commander
	SourceHeader                    // listed under a Commander header
	SourceAssumed                   // line 1, and line 2 if it can be paired
)

// Hint says what a Deck looks like when that does not fit its Format.
type Hint int

// The hints.
const (
	HintNone              Hint = iota + 1
	HintCommanderDeck          // a Commander deck in a Format without a Commander
	HintConstructedDeck        // a 60-card deck in a Format with a Commander
	HintStandardBrawlDeck      // a 60-card deck with a Commander in a larger Commander Format
)

// Errors for a --commander name that cannot be used. Each is wrapped with the name.
var (
	ErrCommanderNotInDeck = errors.New("is not in the decklist")
	ErrCommanderNoCard    = errors.New("is not the name of a card")
	ErrTooManyCommanders  = errors.New("a deck has at most two Commanders")
	ErrNotCommander       = errors.New("cannot be a Commander in this format")
	ErrNotPair            = errors.New("cannot be paired")
)

// Sizes used to judge whether a Deck fits its Format, and how many Commanders there are.
const (
	maxCommanders = 2
	hintBelow     = 2 // a Deck this many cards short of 100 may still be a Commander deck
	hintAbove     = 1 // and one card over
	anyNumber     = "any number of cards named"
	basicType     = "Basic"
)

// CommanderOptions is what FindCommanders needs besides the Deck.
type CommanderOptions struct {
	Format format.Format
	Names  []string // from --commander, in the order given
}

// CommanderResult is a Deck with its Commanders found.
type CommanderResult struct {
	Deck        *deck.Resolved // never modified in place, but may share its slots with the one passed in
	Source      Source
	Hint        Hint
	FlagIgnored bool // --commander was given for a Format without a Commander
}

// FindCommanders finds the Commanders of d. The first match wins: the names in opts,
// then a Commander header, then line 1 if that Card can be a Commander, with line 2 if
// the two can be paired. Nothing further down is searched. If none is found, every Card
// stays in the Library. A named Commander that cannot be used is an error.
func FindCommanders(d *deck.Resolved, opts CommanderOptions) (*CommanderResult, error) {
	res := &CommanderResult{Deck: d, Source: SourceNone}

	if !opts.Format.HasCommander() {
		res.FlagIgnored = len(opts.Names) > 0
		if len(d.Commanders) > 0 {
			res.Source = SourceHeader
		}

		res.Hint = hintFor(res, opts.Format)

		return res, nil
	}

	switch {
	case len(opts.Names) > 0:
		named, err := fromFlag(d, opts)
		if err != nil {
			return nil, err
		}

		res.Deck, res.Source = named, SourceFlag
	case len(d.Commanders) > 0:
		res.Source = SourceHeader
	default:
		if assumed := assume(d, opts.Format); assumed != nil {
			res.Deck, res.Source = assumed, SourceAssumed
		}
	}

	res.Hint = hintFor(res, opts.Format)

	return res, nil
}

// fromFlag returns a copy of d whose Commanders are the cards named in opts.
func fromFlag(d *deck.Resolved, opts CommanderOptions) (*deck.Resolved, error) {
	if len(opts.Names) > maxCommanders {
		return nil, fmt.Errorf("%w (got %d --commander names)", ErrTooManyCommanders, len(opts.Names))
	}

	out := &deck.Resolved{
		// Cards under a Commander header go back to the main deck: the flag wins.
		Main:      slices.Concat(d.Commanders, d.Main),
		Sideboard: slices.Clone(d.Sideboard),
	}

	for _, name := range opts.Names {
		s, ok := take(&out.Main, name)
		if !ok {
			s, ok = take(&out.Sideboard, name)
		}

		if !ok {
			return nil, fmt.Errorf("--commander %q %w", name, ErrCommanderNotInDeck)
		}

		if s.Card == nil {
			return nil, fmt.Errorf("--commander %q %w", name, ErrCommanderNoCard)
		}

		out.Commanders = append(out.Commanders, s)
	}

	return out, validate(out.Commanders, opts.Format)
}

// validate checks that cs may lead a Deck in f.
func validate(cs []deck.Slot, f format.Format) error {
	switch len(cs) {
	case 1:
		if !CanCommand(cs[0].Card, f) {
			return fmt.Errorf("--commander %q %w", cs[0].Card.Name, ErrNotCommander)
		}
	case maxCommanders:
		if !CanPair(cs[0].Card, cs[1].Card, f) {
			return fmt.Errorf("--commander %q and %q %w", cs[0].Card.Name, cs[1].Card.Name, ErrNotPair)
		}
	}

	return nil
}

// take removes one copy of the card named name from *list and returns it as a slot of
// one copy. It reports false if the list has no such card.
func take(list *[]deck.Slot, name string) (deck.Slot, bool) {
	key := card.NameKey(name)

	i := slices.IndexFunc(*list, func(s deck.Slot) bool {
		return card.NameKey(s.Entry.Name) == key || namesCard(s.Card, key)
	})
	if i < 0 {
		return deck.Slot{}, false
	}

	one := (*list)[i]
	one.Entry.Quantity = 1

	if (*list)[i].Entry.Quantity > 1 {
		(*list)[i].Entry.Quantity--
	} else {
		*list = slices.Delete(*list, i, i+1)
	}

	return one, true
}

// assume returns a copy of d led by line 1, and line 2 if it can be paired with it. It
// returns nil if line 1 cannot be a Commander.
func assume(d *deck.Resolved, f format.Format) *deck.Resolved {
	first := firstSlots(d)
	if len(first) == 0 || !plainMain(first[0]) || !CanCommand(first[0].Card, f) {
		return nil
	}

	chosen := []deck.Slot{first[0]}
	if len(first) == maxCommanders && plainMain(first[1]) && CanPair(first[0].Card, first[1].Card, f) {
		chosen = append(chosen, first[1])
	}

	main := slices.DeleteFunc(slices.Clone(d.Main), func(s deck.Slot) bool {
		return slices.ContainsFunc(chosen, func(c deck.Slot) bool { return c.Entry.Line == s.Entry.Line })
	})

	return &deck.Resolved{Commanders: chosen, Main: main, Sideboard: d.Sideboard}
}

// firstSlots returns the first two slots of the Decklist in file order.
func firstSlots(d *deck.Resolved) []deck.Slot {
	all := slices.Concat(d.Main, d.Sideboard)
	slices.SortStableFunc(all, func(a, b deck.Slot) int { return cmp.Compare(a.Entry.Line, b.Entry.Line) })

	return all[:min(maxCommanders, len(all))]
}

// plainMain reports whether s is one copy of a known Card in the main deck.
func plainMain(s deck.Slot) bool {
	return s.Entry.Section == deck.SectionMain && s.Entry.Quantity == 1 && s.Card != nil
}

// hintFor says whether the Deck of res looks wrong for f.
func hintFor(res *CommanderResult, f format.Format) Hint {
	d := res.Deck
	total := copies(d.Commanders) + copies(d.Main)

	switch {
	case !f.HasCommander():
		size := format.Commander.Rules().MinSize
		if total >= size-hintBelow && total <= size+hintAbove && looksLikeCommander(d) {
			return HintCommanderDeck
		}
	case res.Source == SourceNone:
		if repeatsNonBasic(d.Main) {
			return HintConstructedDeck
		}
	case total == format.StandardBrawl.Rules().MinSize && f != format.StandardBrawl:
		return HintStandardBrawlDeck
	}

	return HintNone
}

// looksLikeCommander reports whether d has a Commander header, or would have an assumed
// Commander in the commander format.
func looksLikeCommander(d *deck.Resolved) bool {
	return len(d.Commanders) > 0 || assume(d, format.Commander) != nil
}

// repeatsNonBasic reports whether any Card other than a basic land, or one that allows
// any number of copies, has more than one copy.
func repeatsNonBasic(main []deck.Slot) bool {
	counts := make(map[string]int)

	for _, s := range main {
		if s.Card == nil || len(s.Card.Faces) == 0 || allowsAnyNumber(s.Card) {
			continue
		}

		types, _ := typeWords(s.Card.Faces[0])
		if slices.Contains(types, basicType) {
			continue
		}

		key := card.NameKey(s.Card.Name)

		counts[key] += s.Entry.Quantity
		if counts[key] > 1 {
			return true
		}
	}

	return false
}

func allowsAnyNumber(c *card.Card) bool {
	return slices.ContainsFunc(c.Faces, func(f card.Face) bool {
		return strings.Contains(strings.ToLower(f.RulesText), anyNumber)
	})
}

func copies(ss []deck.Slot) int {
	n := 0
	for _, s := range ss {
		n += s.Entry.Quantity
	}

	return n
}

// namesCard reports whether key is the name key of c or of its front face, so that
// "Front" finds the double-faced card "Front // Back".
func namesCard(c *card.Card, key string) bool {
	if c == nil {
		return false
	}

	if card.NameKey(c.Name) == key {
		return true
	}

	return len(c.Faces) > 0 && card.NameKey(c.Faces[0].Name) == key
}
