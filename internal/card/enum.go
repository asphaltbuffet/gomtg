package card

import "fmt"

//go:generate stringer -type=Legality -linecomment
//go:generate stringer -type=BorderColor -linecomment

// Legality is a Card's status in one Format. Its text is the one Scryfall uses.
type Legality int

// The statuses a Card can have. NotLegal is the zero value, because
// [Card.Legalities] has no entry for a Format in which the Card is not legal.
const (
	NotLegal   Legality = iota // not_legal
	Legal                      // legal
	Banned                     // banned
	Restricted                 // restricted
)

// ParseLegality returns the Legality with the given text.
func ParseLegality(text string) (Legality, error) {
	for l := NotLegal; l <= Restricted; l++ {
		if l.String() == text {
			return l, nil
		}
	}

	return NotLegal, fmt.Errorf("unknown legality %q", text)
}

// BorderColor is the color of a Printing's border. Its text is the one Scryfall uses.
type BorderColor int

// The known border colors.
const (
	BorderUnknown BorderColor = iota // unknown
	BorderBlack                      // black
	Borderless                       // borderless
	BorderGold                       // gold
	BorderSilver                     // silver
	BorderWhite                      // white
	BorderYellow                     // yellow
)

// ParseBorderColor returns the BorderColor with the given text. A new color gives
// BorderUnknown and no error, because it is no reason to do without the Printing.
func ParseBorderColor(text string) BorderColor {
	for b := BorderBlack; b <= BorderYellow; b++ {
		if b.String() == text {
			return b
		}
	}

	return BorderUnknown
}
