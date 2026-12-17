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

	var (
		total   float64
		missing = make(map[string]int) // by name key, to a position in res.Unrecognized
	)

	count := func(slots []deck.Slot, commander bool) {
		for _, s := range slots {
			q := s.Entry.Quantity
			res.Total += q

			if s.Card == nil {
				key := card.NameKey(s.Entry.Name)
				if i, ok := missing[key]; ok {
					res.Unrecognized[i].Count += q
				} else {
					missing[key] = len(res.Unrecognized)
					res.Unrecognized = append(res.Unrecognized, Unrecognized{Name: s.Entry.Name, Count: q})
				}

				continue
			}

			res.Resolved += q

			if commander {
				res.Commanders = append(res.Commanders, s.Card.Name)
			}

			if isLand(s.Card) {
				res.Lands += q
				continue
			}

			res.Spells += q
			total += s.Card.ManaValue * float64(q)
			res.Curve[bucket(s.Card.ManaValue)].Count += q
		}
	}

	count(d.Commanders, true)
	count(d.Main, false)

	if res.Spells > 0 {
		avg := total / float64(res.Spells)
		res.AverageManaValue = &avg

		for i := range res.Curve {
			res.Curve[i].Percent = float64(res.Curve[i].Count) / float64(res.Spells) * percentOf
		}
	}

	return res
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
