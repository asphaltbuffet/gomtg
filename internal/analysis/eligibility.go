package analysis

import (
	"regexp"
	"slices"
	"strings"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

// Scryfall's spelling of the keywords that let two Cards lead a Deck as a Pair. They are
// compared without regard to case: Scryfall writes "Choose a background".
const (
	keywordPartner     = "Partner"
	keywordPartnerWith = "Partner with"
	keywordFriends     = "Friends forever"
	keywordBackground  = "Choose a Background"
	keywordDoctor      = "Doctor's companion"
)

// Words of type lines.
const (
	typeLegendary     = "Legendary"
	typeCreature      = "Creature"
	typePlaneswalker  = "Planeswalker"
	subtypeBackground = "Background"
	subtypeVehicle    = "Vehicle"
	subtypeSpacecraft = "Spacecraft"
	subtypeTime       = "Time"
	subtypeLord       = "Lord"
	subtypeDoctor     = "Doctor"

	typeSeparator = "—"
	canBeCommand  = "can be your commander"
)

var (
	// partnerWithRE reads the name a "Partner with" Card names.
	partnerWithRE = regexp.MustCompile(`(?mi)^Partner with ([^\n(]+?)\s*(?:\(|$)`)

	// partnerKindRE reads the kind of a restricted partner, as in "Partner—Survivors".
	partnerKindRE = regexp.MustCompile(`(?mi)^Partner\s*—\s*([^\n(]+?)\s*(?:\(|$)`)
)

// CanCommand reports whether c may be a Commander in f. That is a legendary creature,
// a legendary Vehicle or Spacecraft that has power and toughness, or a Card whose text
// says it can be your commander. The brawl formats also allow a legendary planeswalker.
// The type is read from the front face. A Format without a Commander allows nothing.
func CanCommand(c *card.Card, f format.Format) bool {
	if c == nil || len(c.Faces) == 0 || !f.HasCommander() {
		return false
	}

	if saysCommander(c) {
		return true
	}

	types, subtypes := typeWords(c.Faces[0])
	if !slices.Contains(types, typeLegendary) {
		return false
	}

	switch {
	case slices.Contains(types, typeCreature):
		return true
	case slices.Contains(subtypes, subtypeVehicle) || slices.Contains(subtypes, subtypeSpacecraft):
		return c.Faces[0].Power != "" && c.Faces[0].Toughness != ""
	case slices.Contains(types, typePlaneswalker):
		return f == format.Brawl || f == format.StandardBrawl
	}

	return false
}

// CanPair reports whether a and b may lead a Deck together in f, by Partner, Partner
// with, Friends forever, Choose a Background, or Doctor's companion. The order of a and
// b does not matter.
func CanPair(a, b *card.Card, f format.Format) bool {
	if a == nil || b == nil || len(a.Faces) == 0 || len(b.Faces) == 0 || !f.HasCommander() ||
		card.NameKey(a.Name) == card.NameKey(b.Name) {
		return false
	}

	switch {
	case isPartnerPair(a, b), isPartnerWithPair(a, b), hasKeyword(a, keywordFriends) && hasKeyword(b, keywordFriends):
		return CanCommand(a, f) && CanCommand(b, f)
	case isBackgroundPair(a, b, f), isBackgroundPair(b, a, f):
		return true
	case isDoctorPair(a, b, f), isDoctorPair(b, a, f):
		return true
	}

	return false
}

// isPartnerPair reports whether a and b are generic partners, or restricted partners
// of the same kind. A "Partner with" Card pairs only with the Card it names, and Scryfall
// lists it under "Partner" too, so it is left out here.
func isPartnerPair(a, b *card.Card) bool {
	if !hasKeyword(a, keywordPartner) || !hasKeyword(b, keywordPartner) ||
		hasKeyword(a, keywordPartnerWith) || hasKeyword(b, keywordPartnerWith) {
		return false
	}

	return partnerKind(a) == partnerKind(b)
}

// partnerKind returns the kind of a restricted partner, or "" for a generic one.
func partnerKind(c *card.Card) string {
	for _, face := range c.Faces {
		if m := partnerKindRE.FindStringSubmatch(face.RulesText); m != nil {
			return strings.ToLower(m[1])
		}
	}

	return ""
}

// isPartnerWithPair reports whether a and b each name the other.
func isPartnerWithPair(a, b *card.Card) bool {
	return hasKeyword(a, keywordPartnerWith) && hasKeyword(b, keywordPartnerWith) &&
		namesPartner(a, b) && namesPartner(b, a)
}

// namesPartner reports whether c says "Partner with" followed by the name of other.
func namesPartner(c, other *card.Card) bool {
	for _, face := range c.Faces {
		m := partnerWithRE.FindStringSubmatch(face.RulesText)
		if m == nil {
			continue
		}

		named := card.NameKey(m[1])
		if named == card.NameKey(other.Name) || named == card.NameKey(other.Faces[0].Name) {
			return true
		}
	}

	return false
}

// isBackgroundPair reports whether chooser can choose a Background and bg is one.
func isBackgroundPair(chooser, bg *card.Card, f format.Format) bool {
	if !hasKeyword(chooser, keywordBackground) || !CanCommand(chooser, f) {
		return false
	}

	_, subtypes := typeWords(bg.Faces[0])

	return slices.Contains(subtypes, subtypeBackground)
}

// isDoctorPair reports whether companion is a Doctor's companion and doctor is a
// legendary Time Lord Doctor creature.
func isDoctorPair(companion, doctor *card.Card, f format.Format) bool {
	if !hasKeyword(companion, keywordDoctor) || !CanCommand(companion, f) || !CanCommand(doctor, f) {
		return false
	}

	_, subtypes := typeWords(doctor.Faces[0])

	return slices.Contains(subtypes, subtypeTime) && slices.Contains(subtypes, subtypeLord) &&
		slices.Contains(subtypes, subtypeDoctor)
}

// hasKeyword reports whether c has the keyword, ignoring case.
func hasKeyword(c *card.Card, keyword string) bool {
	return slices.ContainsFunc(c.Keywords, func(k string) bool { return strings.EqualFold(k, keyword) })
}

// saysCommander reports whether any face says the Card can be your commander.
func saysCommander(c *card.Card) bool {
	return slices.ContainsFunc(c.Faces, func(f card.Face) bool {
		return strings.Contains(strings.ToLower(f.RulesText), canBeCommand)
	})
}

// typeWords splits a face's type line into the words before and after the dash.
func typeWords(f card.Face) ([]string, []string) {
	types, subtypes, _ := strings.Cut(f.TypeLine, typeSeparator)

	return strings.Fields(types), strings.Fields(subtypes)
}
