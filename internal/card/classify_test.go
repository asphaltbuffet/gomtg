package card_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/gomtg/internal/card"
)

func TestClassifyRoles(t *testing.T) {
	const (
		ramp    = card.RoleRamp
		draw    = card.RoleCardDraw
		spot    = card.RoleSpotRemoval
		counter = card.RoleCounterspell
		wipe    = card.RoleBoardWipe
		tutor   = card.RoleTutor
		protect = card.RoleProtection
	)

	tests := []struct {
		name     string
		typeLine string
		text     string
		produced string
		want     []card.Role
	}{
		{"Sol Ring", "Artifact", "{T}: Add {C}{C}.", "C", []card.Role{ramp}},
		{"Forest", "Basic Land — Forest", "({T}: Add {G}.)", "G", nil},
		{
			"Cultivate",
			"Sorcery",
			"Search your library for up to two basic land cards, reveal those cards, put one onto the battlefield tapped and the other into your hand, then shuffle.",
			"",
			[]card.Role{ramp},
		},
		{
			"Demonic Tutor", "Sorcery",
			"Search your library for a card, put that card into your hand, then shuffle.",
			"", []card.Role{tutor},
		},
		{
			"Path to Exile",
			"Instant",
			"Exile target creature. Its controller may search their library for a basic land card, put that card onto the battlefield tapped, then shuffle.",
			"",
			[]card.Role{spot},
		},
		{
			"Swords to Plowshares", "Instant",
			"Exile target creature. Its controller gains life equal to its power.", "", []card.Role{spot},
		},
		{"Lightning Bolt", "Instant", "Lightning Bolt deals 3 damage to any target.", "", []card.Role{spot}},
		{"Excommunicate", "Sorcery", "Put target creature on top of its owner's library.", "", []card.Role{spot}},
		{"Diabolic Edict", "Instant", "Target player sacrifices a creature.", "", []card.Role{spot}},
		{"Saltfield Recluse", "Creature — Human Cleric", "{T}: Target creature gets -2/-0 until end of turn.", "", nil},
		{
			"Farseek",
			"Sorcery",
			"Search your library for a Plains, Island, Swamp, or Mountain card, put it onto the battlefield tapped, then shuffle.",
			"",
			[]card.Role{ramp},
		},
		{
			"Wheel of Fortune",
			"Sorcery",
			"Each player discards their hand, then draws seven cards.",
			"",
			[]card.Role{draw},
		},
		{
			"Chaos Warp",
			"Instant",
			"The owner of target permanent shuffles it into their library, then reveals the top card of their library. If it's a permanent card, they put it onto the battlefield.",
			"",
			[]card.Role{spot},
		},
		{
			"Lightning Greaves", "Artifact — Equipment",
			"Equipped creature has haste and shroud.\nWhenever you cast a spell, equip {0}.", "", []card.Role{protect},
		},
		{
			"Fact or Fiction",
			"Instant",
			"Reveal the top five cards of your library. An opponent separates those cards into two piles. Put one pile into your hand and the other into your graveyard.",
			"",
			[]card.Role{draw},
		},
		{
			"Eternal Witness",
			"Creature — Human Shaman",
			"When Eternal Witness enters the battlefield, you may return target card from your graveyard to your hand.",
			"",
			nil,
		},
		{
			"Ephemerate", "Instant",
			"Exile target creature you control, then return it to the battlefield under its owner's control.", "", nil,
		},
		{
			"Restoration Angel",
			"Creature — Angel",
			"Flash\nFlying\nWhen Restoration Angel enters the battlefield, you may exile target non-Angel creature you control, then return that card to the battlefield under your control.",
			"",
			nil,
		},
		{
			"Adanto Vanguard",
			"Creature — Vampire Soldier",
			"As long as Adanto Vanguard is attacking, it gets +2/+0.\nPay 4 life: Adanto Vanguard gains indestructible until end of turn. Tap it.",
			"",
			nil,
		},
		{
			"Fleecemane Lion",
			"Creature — Cat",
			"{3}{G}{W}: Monstrosity 1.\nAs long as Fleecemane Lion is monstrous, it has hexproof and indestructible.",
			"",
			nil,
		},
		{
			"Solitude",
			"Creature — Elemental Incarnation",
			"Flash\nLifelink\nWhen Solitude enters the battlefield, exile up to one other target creature. That creature's controller gains life equal to its power.",
			"",
			[]card.Role{spot},
		},
		{
			"Oblivion Ring",
			"Enchantment",
			"When Oblivion Ring enters the battlefield, exile another target nonland permanent.\nWhen Oblivion Ring leaves the battlefield, return the exiled card to the battlefield under its owner's control.",
			"",
			[]card.Role{spot},
		},
		{
			"Light Up the Stage",
			"Sorcery",
			"Exile the top two cards of your library. Until the end of your next turn, you may play those cards.",
			"",
			[]card.Role{draw},
		},
		{
			"Impulse",
			"Instant",
			"Look at the top four cards of your library. Put one of them into your hand and the rest on the bottom of your library in any order.",
			"",
			[]card.Role{draw},
		},
		{
			"Sheoldred, the Apocalypse",
			"Legendary Creature — Phyrexian Praetor",
			"Deathtouch\nWhenever you draw a card, you gain 2 life.\nWhenever an opponent draws a card, they lose 2 life.",
			"",
			nil,
		},
		{
			"Laboratory Maniac", "Creature — Human Wizard",
			"If you would draw a card while your library has no cards in it, you win the game instead.", "", nil,
		},
		{
			"Evolving Wilds",
			"Land",
			"{T}, Sacrifice Evolving Wilds: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.",
			"",
			nil,
		},
		{
			"Exile",
			"Instant",
			"Exile target nonwhite attacking creature. You gain life equal to that creature's toughness.",
			"",
			[]card.Role{spot},
		},
		{
			"Deathrite Shaman", "Creature — Elf Shaman",
			"{T}: Exile target land card from a graveyard. Add one mana of any color.", "BGW", []card.Role{ramp},
		},
		{"Disfigure", "Instant", "Target creature gets -2/-2 until end of turn.", "", []card.Role{spot}},
		{"Wrath of God", "Sorcery", "Destroy all creatures. They can't be regenerated.", "", []card.Role{wipe}},
		{
			"Anger of the Gods",
			"Sorcery",
			"Anger of the Gods deals 3 damage to each creature. If a creature dealt damage this way would die this turn, exile it instead.",
			"",
			[]card.Role{wipe},
		},
		{"Counterspell", "Instant", "Counter target spell.", "", []card.Role{counter}},
		{"Mana Leak", "Instant", "Counter target spell unless its controller pays {3}.", "", []card.Role{counter}},
		{"Divination", "Sorcery", "Draw two cards.", "", []card.Role{draw}},
		{
			"Pentarch Ward",
			"Enchantment — Aura",
			"Enchant creature\nWhen Pentarch Ward enters the battlefield, draw a card.\nEnchanted creature has protection from the color of your choice. This effect doesn't remove Pentarch Ward.",
			"",
			[]card.Role{draw, protect},
		},
		{
			"Heroic Intervention", "Instant",
			"Permanents you control gain hexproof and indestructible until end of turn.", "", []card.Role{protect},
		},
		{"Palace Guard", "Creature — Human Soldier", "Palace Guard can block any number of creatures.", "", nil},
		{"Silver Knight", "Creature — Human Knight", "First strike, protection from red", "", nil},
		{
			"Rhox Pikemaster",
			"Creature — Rhino Soldier",
			"First strike\nOther Soldier creatures you control have first strike.",
			"",
			nil,
		},
		{
			"Eternal Dragon",
			"Creature — Dragon Spirit",
			"Flying\n{1}{W}{W}: Return this card from your graveyard to your hand. Activate only during your upkeep.\nPlainscycling {2} ({2}, Discard this card: Search your library for a Plains card, reveal it, put it into your hand, then shuffle.)",
			"",
			nil,
		},
		{"Cycling", "Instant", "Cycling {2} ({2}, Discard this card: Draw a card.)", "", nil},
		{"Counters", "Sorcery", "Put a +1/+1 counter on target creature.", "", nil},
		{"Elvish Mystic", "Creature — Elf Druid", "{T}: Add {G}.", "G", []card.Role{ramp}},
		{"Dark Ritual", "Instant", "Add {B}{B}{B}.", "B", []card.Role{ramp}},
		{"Unsummon", "Instant", "Return target creature to its owner's hand.", "", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &card.Card{
				Name:         tt.name,
				ProducedMana: tt.produced,
				Faces:        []card.Face{{Name: tt.name, TypeLine: tt.typeLine, RulesText: tt.text}},
			}

			assert.Equal(t, tt.want, card.ClassifyRoles(c))
		})
	}
}

func TestClassifyRoles_DividedDamageIsSpotRemoval(t *testing.T) {
	c := &card.Card{
		Name: "Fire // Ice",
		Faces: []card.Face{
			{
				Name:      "Fire",
				TypeLine:  "Instant",
				RulesText: "Fire deals 2 damage divided as you choose among one or two targets.",
			},
			{Name: "Ice", TypeLine: "Instant", RulesText: "Tap target permanent.\nDraw a card."},
		},
	}

	assert.Equal(t, []card.Role{card.RoleCardDraw, card.RoleSpotRemoval}, card.ClassifyRoles(c))
}

func TestClassifyRoles_UsesEveryFace(t *testing.T) {
	c := &card.Card{
		Name:   "Spell // Land",
		Layout: "modal_dfc",
		Faces: []card.Face{
			{Name: "Spell", TypeLine: "Instant", RulesText: "Destroy target creature."},
			{Name: "Land", TypeLine: "Land", RulesText: "({T}: Add {G}.)"},
		},
		ProducedMana: "G",
	}

	assert.Equal(t, []card.Role{card.RoleSpotRemoval}, card.ClassifyRoles(c))
}
