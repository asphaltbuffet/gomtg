package analysis

import (
	"math"
	"slices"
	"strings"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

const (
	// curveMax is the last mana value of the curve. It also holds every higher one.
	curveMax = 7

	// landType is the type that makes a Card a Land.
	landType = "Land"

	percentOf = 100
)

// CurveBucket counts the spells with one mana value. The last bucket also counts
// every higher mana value.
type CurveBucket struct {
	ManaValue int     `json:"mana_value"`
	Count     int     `json:"count"`
	Percent   float64 `json:"percent"` // share of all spells, 0 to 100
}

// Unrecognized is a name that no Card has.
type Unrecognized struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// CurveResult is the Curve of a Deck. Counts are of copies, not of distinct Cards.
type CurveResult struct {
	Curve            []CurveBucket  `json:"curve"`
	Spells           int            `json:"spells"`
	AverageManaValue *float64       `json:"average_mana_value"` // nil if there are no spells
	Lands            int            `json:"lands"`
	Commanders       []string       `json:"commanders"`
	Resolved         int            `json:"resolved"` // copies whose Card was found
	Total            int            `json:"total"`    // copies in the main deck and Commanders
	Unrecognized     []Unrecognized `json:"unrecognized"`
}

// Curve counts the spells of d by mana value. It counts the Commanders and the main
// deck, leaves out Lands and the Sideboard, and leaves out names that no Card has.
func Curve(d *deck.Resolved) *CurveResult {
	res := &CurveResult{
		Curve:        make([]CurveBucket, curveMax+1),
		Commanders:   []string{},
		Unrecognized: []Unrecognized{},
	}

	for i := range res.Curve {
		res.Curve[i].ManaValue = i
	}

	t := &tally{res: res, missing: make(map[string]int)}
	t.slots(d.Commanders, true)
	t.slots(d.Main, false)

	if res.Spells > 0 {
		avg := t.manaValue / float64(res.Spells)
		res.AverageManaValue = &avg

		for i := range res.Curve {
			res.Curve[i].Percent = float64(res.Curve[i].Count) / float64(res.Spells) * percentOf
		}
	}

	return res
}

// tally adds slots to a CurveResult and keeps the sum of their mana values.
type tally struct {
	res       *CurveResult
	manaValue float64        // sum over every spell copy
	missing   map[string]int // name key to a position in res.Unrecognized
}

// slots adds every slot in ss to the result.
func (t *tally) slots(ss []deck.Slot, commander bool) {
	for _, s := range ss {
		t.res.Total += s.Entry.Quantity

		if s.Card == nil {
			t.unrecognized(s.Entry)
			continue
		}

		t.res.Resolved += s.Entry.Quantity

		if commander {
			t.res.Commanders = append(t.res.Commanders, s.Card.Name)
		}

		t.card(s.Card, s.Entry.Quantity)
	}
}

// unrecognized records e, adding to the count if the same name was already seen.
func (t *tally) unrecognized(e deck.Entry) {
	t.res.Unrecognized = addUnrecognized(t.res.Unrecognized, t.missing, e)
}

// addUnrecognized adds e to list, merging it with an entry of the same name. seen maps
// a name key to a position in list, and is kept up to date.
func addUnrecognized(list []Unrecognized, seen map[string]int, e deck.Entry) []Unrecognized {
	key := card.NameKey(e.Name)
	if i, ok := seen[key]; ok {
		list[i].Count += e.Quantity
		return list
	}

	seen[key] = len(list)

	return append(list, Unrecognized{Name: e.Name, Count: e.Quantity})
}

// card counts q copies of c as Lands or as spells in the curve.
func (t *tally) card(c *card.Card, q int) {
	if isLand(c) {
		t.res.Lands += q
		return
	}

	t.res.Spells += q
	t.manaValue += c.ManaValue * float64(q)
	t.res.Curve[bucket(c.ManaValue)].Count += q
}

// bucket returns the position of mana value mv in the curve.
func bucket(mv float64) int {
	return int(math.Max(0, math.Min(math.Floor(mv), curveMax)))
}

// isLand reports whether the front face of c has the Land type. A Land MDFC has a
// spell in front, so it is not a Land.
func isLand(c *card.Card) bool {
	types, _, _ := strings.Cut(c.Faces[0].TypeLine, "—") // the part before the subtypes

	return slices.Contains(strings.Fields(types), landType)
}
