package deck

import "github.com/asphaltbuffet/gomtg/internal/card"

// Slot is one Entry together with the Card it names.
type Slot struct {
	Entry Entry
	Card  *card.Card // nil if no Card has that name
}

// Resolved is a Decklist after its Cards were looked up. Every analysis takes it.
type Resolved struct {
	Commanders []Slot
	Main       []Slot
	Sideboard  []Slot
}

// Library returns the slots of the cards a player draws from: the main deck. A
// Commander is never in it, because it starts the game outside the Library, and neither
// is the Sideboard. Every draw probability is computed over this.
func (r *Resolved) Library() []Slot { return r.Main }
