package analysis

import (
	"cmp"
	"slices"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

// RoleCard is a Card, with the number of its copies in the Deck.
type RoleCard struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

// RoleCount is how many Cards fill one Role.
type RoleCount struct {
	Role  card.Role  `json:"role"`
	Count int        `json:"count"` // copies, not distinct Cards
	Cards []RoleCard `json:"cards"` // by name
}

// RolesResult is the Roles of a Deck. A Card with several Roles is in several of the
// counts, so they can add up to more than the Deck. Counts are of copies.
type RolesResult struct {
	Roles         []RoleCount    `json:"roles"`          // every Role, in the order of card.AllRoles
	NoRole        []RoleCard     `json:"no_role"`        // spells with no Role, by name
	RolelessLands int            `json:"roleless_lands"` // copies of Lands with no Role, which are not listed
	Commanders    []string       `json:"commanders"`
	Resolved      int            `json:"resolved"` // copies whose Card was found
	Total         int            `json:"total"`    // copies in the main deck and Commanders
	Unrecognized  []Unrecognized `json:"unrecognized"`
}

// Roles counts the Cards of d by Role. It counts the Commanders and the main deck,
// leaves out the Sideboard, and leaves out names that no Card has.
func Roles(d *deck.Resolved) *RolesResult {
	res := &RolesResult{
		Commanders:   []string{},
		NoRole:       []RoleCard{},
		Unrecognized: []Unrecognized{},
	}

	for _, r := range card.AllRoles() {
		res.Roles = append(res.Roles, RoleCount{Role: r, Cards: []RoleCard{}})
	}

	missing := make(map[string]int)

	for _, group := range []struct {
		slots     []deck.Slot
		commander bool
	}{{d.Commanders, true}, {d.Main, false}} {
		for _, s := range group.slots {
			res.Total += s.Entry.Quantity

			if s.Card == nil {
				res.Unrecognized = addUnrecognized(res.Unrecognized, missing, s.Entry)
				continue
			}

			res.Resolved += s.Entry.Quantity
			if group.commander {
				res.Commanders = append(res.Commanders, s.Card.Name)
			}

			res.add(s.Card, rolesOf(s), s.Entry.Quantity)
		}
	}

	sortCards := func(a, b RoleCard) int { return cmp.Compare(a.Name, b.Name) }
	slices.SortFunc(res.NoRole, sortCards)

	for i := range res.Roles {
		slices.SortFunc(res.Roles[i].Cards, sortCards)
	}

	return res
}

// rolesOf returns the Roles of a slot's Card: the ones its rules text gives it, and the
// ones that the deck's own categories name. A category only adds a Role.
func rolesOf(s deck.Slot) []card.Role {
	got := card.ClassifyRoles(s.Card)

	for _, c := range s.Entry.Categories {
		if r, ok := card.RoleOfCategory(c); ok && !slices.Contains(got, r) {
			got = append(got, r)
		}
	}

	slices.Sort(got)

	return got
}

// add counts q copies of c under each of the given Roles, or as having none.
func (res *RolesResult) add(c *card.Card, roles []card.Role, q int) {
	if len(roles) == 0 {
		if isLand(c) {
			res.RolelessLands += q
			return
		}

		res.NoRole = mergeCard(res.NoRole, c.Name, q)

		return
	}

	for _, r := range roles {
		i := slices.IndexFunc(res.Roles, func(rc RoleCount) bool { return rc.Role == r })
		if i < 0 {
			continue
		}

		res.Roles[i].Count += q
		res.Roles[i].Cards = mergeCard(res.Roles[i].Cards, c.Name, q)
	}
}

// mergeCard adds q copies of the Card called name to cards, as one entry.
func mergeCard(cards []RoleCard, name string, q int) []RoleCard {
	if i := slices.IndexFunc(cards, func(rc RoleCard) bool { return rc.Name == name }); i >= 0 {
		cards[i].Quantity += q
		return cards
	}

	return append(cards, RoleCard{Name: name, Quantity: q})
}
