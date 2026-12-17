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
