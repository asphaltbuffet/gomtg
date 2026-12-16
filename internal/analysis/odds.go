package analysis

import (
	"errors"
	"fmt"
	"math"
)

// OpeningHand is the number of cards a player draws before the first turn.
const OpeningHand = 7

// MaxLibrarySize is far above any real Library. Beyond it, rounding in the draw
// math grows until the chances are wrong.
const MaxLibrarySize = 1_000_000

// OddsOptions are the plain numbers Odds works from.
type OddsOptions struct {
	Size      int  // cards in the Library
	Copies    int  // cards in the Library that count as a hit
	Turn      int  // turn to count to; 0 is the opening hand
	AtLeast   int  // hits wanted
	Play      bool // going first in a two-player game, which skips the first draw
	Mulligans int  // opening hands that may be thrown back; needs Turn 0
}

// OddsResult is the answer to an odds question. Chances run from 0 to 1.
type OddsResult struct {
	Size          int           `json:"size"`
	Copies        int           `json:"copies"`
	Turn          int           `json:"turn"`
	Play          bool          `json:"play"`
	CardsSeen     int           `json:"cards_seen"`
	AtLeast       int           `json:"at_least"`
	ExactChance   float64       `json:"exact_chance"`
	AtLeastChance float64       `json:"at_least_chance"`
	Mulligan      *MulliganOdds `json:"mulligan,omitempty"`
}

// MulliganOdds is the chance that at least one of several opening hands works.
type MulliganOdds struct {
	Mulligans int     `json:"mulligans"`
	Hands     int     `json:"hands"`
	Chance    float64 `json:"chance"`
}

// Odds works out the chance of drawing the wanted number of copies.
func Odds(opts OddsOptions) (*OddsResult, error) {
	if err := opts.validate(); err != nil {
		return nil, err
	}

	draw := Draw{Size: opts.Size, Copies: opts.Copies, Seen: CardsSeen(opts.Turn, opts.Play)}
	if draw.Seen > draw.Size {
		return nil, fmt.Errorf("turn %d sees %d cards, but the library has only %d", opts.Turn, draw.Seen, draw.Size)
	}

	res := &OddsResult{
		Size:          opts.Size,
		Copies:        opts.Copies,
		Turn:          opts.Turn,
		Play:          opts.Play,
		CardsSeen:     draw.Seen,
		AtLeast:       opts.AtLeast,
		ExactChance:   draw.Exactly(opts.AtLeast),
		AtLeastChance: draw.AtLeast(opts.AtLeast),
	}

	if opts.Mulligans > 0 {
		hands := opts.Mulligans + 1
		res.Mulligan = &MulliganOdds{
			Mulligans: opts.Mulligans,
			Hands:     hands,
			Chance:    1 - math.Pow(1-res.AtLeastChance, float64(hands)),
		}
	}

	return res, nil
}

// CardsSeen is the number of cards a player has seen by the given turn. Going
// first skips the turn 1 draw, so it changes nothing for the opening hand.
func CardsSeen(turn int, play bool) int {
	seen := OpeningHand + turn
	if play && turn > 0 {
		seen--
	}

	return seen
}

func (o OddsOptions) validate() error {
	switch {
	case o.Size < 1:
		return fmt.Errorf("library size must be at least 1, got %d", o.Size)
	case o.Size > MaxLibrarySize:
		return fmt.Errorf("library size must be at most %d, got %d", MaxLibrarySize, o.Size)
	case o.Copies < 0:
		return fmt.Errorf("copies cannot be negative, got %d", o.Copies)
	case o.Copies > o.Size:
		return fmt.Errorf("%d copies cannot fit in a library of %d cards", o.Copies, o.Size)
	case o.Turn < 0:
		return fmt.Errorf("turn cannot be negative, got %d", o.Turn)
	case o.Turn > o.Size:
		return fmt.Errorf("turn %d is past the end of a library of %d cards", o.Turn, o.Size)
	case o.AtLeast < 0:
		return fmt.Errorf("at-least cannot be negative, got %d", o.AtLeast)
	case o.Mulligans < 0:
		return fmt.Errorf("mulligans cannot be negative, got %d", o.Mulligans)
	case o.Mulligans > 0 && o.Turn != 0:
		return errors.New("mulligans only apply to opening hands, so turn must be 0")
	default:
		return nil
	}
}
