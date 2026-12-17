package analysis_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

// mk builds a one-faced Card.
func mk(name, typeLine, text string, keywords ...string) *card.Card {
	return &card.Card{
		ID:       name,
		Name:     name,
		Keywords: keywords,
		Faces:    []card.Face{{Name: name, TypeLine: typeLine, RulesText: text}},
	}
}

func TestCanCommand(t *testing.T) {
	vehicle := mk("Legendary Ride", "Legendary Artifact — Vehicle", "")
	vehicle.Faces[0].Power, vehicle.Faces[0].Toughness = "4", "4"

	tests := []struct {
		name string
		c    *card.Card
		f    format.Format
		want bool
	}{
		{"legendary creature", mk("Atraxa", "Legendary Creature — Phyrexian Angel", ""), format.Commander, true},
		{"creature that is not legendary", mk("Bear", "Creature — Bear", ""), format.Commander, false},
		{"legendary artifact with no power", mk("Relic", "Legendary Artifact", ""), format.Commander, false},
		{"legendary vehicle with power and toughness", vehicle, format.Commander, true},
		{
			"text says it can be the commander",
			mk("Teferi", "Legendary Planeswalker — Teferi", "Teferi can be your commander."), format.Commander, true,
		},
		{"planeswalker in commander", mk("Jace", "Legendary Planeswalker — Jace", ""), format.Commander, false},
		{"planeswalker in brawl", mk("Jace", "Legendary Planeswalker — Jace", ""), format.Brawl, true},
		{"planeswalker in standardbrawl", mk("Jace", "Legendary Planeswalker — Jace", ""), format.StandardBrawl, true},
		{
			"format without a commander",
			mk("Atraxa", "Legendary Creature — Phyrexian Angel", ""),
			format.Standard,
			false,
		},
		{"nil card", nil, format.Commander, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, analysis.CanCommand(tt.c, tt.f))
		})
	}
}

func TestCanCommand_UsesTheFrontFaceType(t *testing.T) {
	// A Card that is legendary only on its back face cannot be a Commander.
	c := &card.Card{Name: "Flip", Faces: []card.Face{
		{Name: "Flip", TypeLine: "Creature — Human"},
		{Name: "Flop", TypeLine: "Legendary Creature — Werewolf"},
	}}

	assert.False(t, analysis.CanCommand(c, format.Commander))
}

func TestCanPair(t *testing.T) {
	partnerA := mk("Tymna", "Legendary Creature — Human", "Partner", "Partner")
	partnerB := mk("Thrasios", "Legendary Creature — Merfolk", "Partner", "Partner")
	plain := mk("Atraxa", "Legendary Creature — Angel", "Flying")

	pirate := mk(
		"Pir",
		"Legendary Creature — Human",
		"Partner with Toothy, Imaginary Friend (reminder)",
		"Partner with",
	)
	toothy := mk(
		"Toothy, Imaginary Friend", "Legendary Creature — Illusion",
		"Partner with Pir, Imaginative Rascal", "Partner with",
	)
	pirNamed := mk(
		"Pir, Imaginative Rascal", "Legendary Creature — Human",
		"Partner with Toothy, Imaginary Friend", "Partner with", "Partner",
	)

	survivorA := mk("Ellie", "Legendary Creature — Human", "Partner—Survivors", "Partner")
	survivorB := mk("Joel", "Legendary Creature — Human", "Partner—Survivors (reminder)", "Partner")
	fatherSon := mk("Father", "Legendary Creature — Human", "Partner—Father & Son", "Partner")

	friendA := mk("Clara", "Legendary Creature — Human", "Friends forever", "Friends forever")
	friendB := mk("Rose", "Legendary Creature — Human", "Friends forever", "Friends forever")

	chooser := mk("Wilson", "Legendary Creature — Bear", "Choose a Background", "Choose a background")
	background := mk(
		"Raised by Giants", "Legendary Enchantment — Background",
		"Commander creatures you own have base power and toughness 10/10.",
	)

	companion := mk("Clara Oswald", "Legendary Creature — Human", "Doctor's companion", "Doctor's companion")
	doctor := mk("The Tenth Doctor", "Legendary Creature — Time Lord Doctor", "")

	tests := []struct {
		name string
		a, b *card.Card
		f    format.Format
		want bool
	}{
		{"two partners", partnerA, partnerB, format.Commander, true},
		{"a partner and a plain commander", partnerA, plain, format.Commander, false},
		{"partner with, naming each other", pirNamed, toothy, format.Commander, true},
		{"partner with, not naming each other", pirate, toothy, format.Commander, false},
		{"partner with and a generic partner", pirNamed, partnerA, format.Commander, false},
		{"same partner variant", survivorA, survivorB, format.Commander, true},
		{"different partner variants", survivorA, fatherSon, format.Commander, false},
		{"partner variant and generic partner", survivorA, partnerA, format.Commander, false},
		{"friends forever", friendA, friendB, format.Commander, true},
		{"friends forever and a partner", friendA, partnerA, format.Commander, false},
		{"choose a background", chooser, background, format.Commander, true},
		{"two backgrounds", background, background, format.Commander, false},
		{"background with a plain commander", plain, background, format.Commander, false},
		{"doctor's companion", companion, doctor, format.Commander, true},
		{"doctor's companion with a plain commander", companion, plain, format.Commander, false},
		{"a card with itself", partnerA, partnerA, format.Commander, false},
		{"format without a commander", partnerA, partnerB, format.Modern, false},
		{"partners in brawl", partnerA, partnerB, format.Brawl, true},
		{"nil card", partnerA, nil, format.Commander, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, analysis.CanPair(tt.a, tt.b, tt.f))
			assert.Equal(t, tt.want, analysis.CanPair(tt.b, tt.a, tt.f), "pairing is symmetric")
		})
	}
}
