package analysis_test

import (
	"strings"
	"testing"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

// roleText is rules text that gives a Card the Role.
var roleText = map[card.Role]string{
	card.RoleRamp:         "Search your library for a basic land card, put it onto the battlefield.",
	card.RoleCardDraw:     "Draw a card.",
	card.RoleSpotRemoval:  "Destroy target creature.",
	card.RoleCounterspell: "Counter target spell.",
	card.RoleBoardWipe:    "Destroy all creatures.",
	card.RoleTutor:        "Search your library for a card.",
	card.RoleProtection:   "Creatures you control gain hexproof until end of turn.",
}

// withRoles gives the Card of s the rules text of each Role.
func withRoles(s deck.Slot, roles ...card.Role) deck.Slot {
	texts := make([]string, len(roles))
	for i, r := range roles {
		texts[i] = roleText[r]
	}

	s.Card.Faces[0].RulesText = strings.Join(texts, "\n")

	return s
}

func role(res *analysis.RolesResult, r card.Role) analysis.RoleCount {
	for _, rc := range res.Roles {
		if rc.Role == r {
			return rc
		}
	}

	return analysis.RoleCount{}
}

func TestRoles_EmptyDeckListsEveryRole(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{})

	require.Len(t, res.Roles, len(card.AllRoles()))
	for i, r := range card.AllRoles() {
		assert.Equal(t, r, res.Roles[i].Role)
		assert.Zero(t, res.Roles[i].Count)
		assert.NotNil(t, res.Roles[i].Cards)
	}

	assert.NotNil(t, res.NoRole)
	assert.NotNil(t, res.Commanders)
	assert.NotNil(t, res.Unrecognized)
	assert.Zero(t, res.RolelessLands)
}

func TestRoles_ACardWithTwoRolesCountsForBoth(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{Main: []deck.Slot{
		withRoles(slot("Cultivate", 3, "Sorcery", 1), card.RoleRamp, card.RoleTutor),
		withRoles(slot("Rampant Growth", 2, "Sorcery", 1), card.RoleRamp),
	}})

	assert.Equal(t, 2, role(res, card.RoleRamp).Count)
	assert.Equal(t, 1, role(res, card.RoleTutor).Count)
	assert.Empty(t, res.NoRole)
}

func TestRoles_QuantityIsCountedAndSameCardIsMerged(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{Main: []deck.Slot{
		withRoles(slot("Bolt", 1, "Instant", 3), card.RoleSpotRemoval),
		withRoles(slot("Bolt", 1, "Instant", 1), card.RoleSpotRemoval),
		withRoles(slot("Abrade", 2, "Instant", 2), card.RoleSpotRemoval),
	}})

	got := role(res, card.RoleSpotRemoval)
	assert.Equal(t, 6, got.Count)
	assert.Equal(t, []analysis.RoleCard{{Name: "Abrade", Quantity: 2}, {Name: "Bolt", Quantity: 4}}, got.Cards,
		"sorted by name, one entry per Card")
}

func TestRoles_SpellsWithoutARoleAreListed(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{Main: []deck.Slot{
		slot("Zebra", 2, "Creature", 1),
		slot("Aardvark", 2, "Creature", 2),
	}})

	assert.Equal(t, []analysis.RoleCard{{Name: "Aardvark", Quantity: 2}, {Name: "Zebra", Quantity: 1}}, res.NoRole)
}

func TestRoles_LandsAreCountedButOnlyRolelessLandsAreNotListed(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{Main: []deck.Slot{
		slot("Forest", 0, "Basic Land — Forest", 20),
		withRoles(slot("Strip Mine", 0, "Land", 1), card.RoleSpotRemoval),
	}})

	assert.Equal(t, 20, res.RolelessLands)
	assert.Empty(t, res.NoRole)
	assert.Equal(t, 1, role(res, card.RoleSpotRemoval).Count)
}

func TestRoles_LandMDFCIsASpell(t *testing.T) {
	mdfc := slot("Witch Enchanter", 4, "Creature", 1)
	mdfc.Card.Faces = append(mdfc.Card.Faces, card.Face{TypeLine: "Land"})

	res := analysis.Roles(&deck.Resolved{Main: []deck.Slot{mdfc}})

	assert.Zero(t, res.RolelessLands)
	assert.Equal(t, []analysis.RoleCard{{Name: "Witch Enchanter", Quantity: 1}}, res.NoRole)
}

func TestRoles_CommandersCountSideboardDoesNot(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{
		Commanders: []deck.Slot{withRoles(slot("Muldrotha", 4, "Legendary Creature", 1), card.RoleCardDraw)},
		Main:       []deck.Slot{withRoles(slot("Counterspell", 2, "Instant", 1), card.RoleCounterspell)},
		Sideboard:  []deck.Slot{withRoles(slot("Swords", 1, "Instant", 4), card.RoleSpotRemoval)},
	})

	assert.Equal(t, 1, role(res, card.RoleCardDraw).Count)
	assert.Equal(t, 1, role(res, card.RoleCounterspell).Count)
	assert.Zero(t, role(res, card.RoleSpotRemoval).Count)
	assert.Equal(t, []string{"Muldrotha"}, res.Commanders)
	assert.Equal(t, 2, res.Total)
}

func TestRoles_UnrecognizedAreMergedAndLeftOut(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{Main: []deck.Slot{
		missing("Nope", 2), missing("nope", 1), slot("Crow", 2, "Creature", 1),
	}})

	assert.Equal(t, []analysis.Unrecognized{{Name: "Nope", Count: 3}}, res.Unrecognized)
	assert.Equal(t, 1, res.Resolved)
	assert.Equal(t, 4, res.Total)
}

func TestRoles_JSON(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{Main: []deck.Slot{
		withRoles(slot("Sol Ring", 1, "Artifact", 1), card.RoleRamp),
	}})

	b, err := json.Marshal(res)
	require.NoError(t, err)

	var got struct {
		Roles []struct {
			Role  string `json:"role"`
			Count int    `json:"count"`
			Cards []struct {
				Name     string `json:"name"`
				Quantity int    `json:"quantity"`
			} `json:"cards"`
		} `json:"roles"`
		NoRole        []json.RawMessage `json:"no_role"`
		RolelessLands *int              `json:"roleless_lands"`
	}
	require.NoError(t, json.Unmarshal(b, &got))
	require.Len(t, got.Roles, 7)
	assert.Equal(t, "Ramp", got.Roles[0].Role)
	assert.Equal(t, 1, got.Roles[0].Count)
	assert.Equal(t, "Sol Ring", got.Roles[0].Cards[0].Name)
	assert.Equal(t, "Card Draw", got.Roles[1].Role)
	assert.NotNil(t, got.NoRole)
	require.NotNil(t, got.RolelessLands)
}

func withCategories(s deck.Slot, categories ...string) deck.Slot {
	s.Entry.Categories = categories

	return s
}

func TestRoles_CategoryAddsToTheRolesOfTheText(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{Main: []deck.Slot{
		withCategories(withRoles(slot("Pentarch Ward", 2, "Enchantment", 2), card.RoleCardDraw), "Protection"),
	}})

	assert.Equal(t, 2, role(res, card.RoleProtection).Count)
	assert.Equal(t, 2, role(res, card.RoleCardDraw).Count, "a category never removes a Role")
}

func TestRoles_CategoryWithoutARoleLeavesTheTextRoles(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{Main: []deck.Slot{
		withCategories(withRoles(slot("Sol Ring", 1, "Artifact", 1), card.RoleRamp), "Evasion"),
	}})

	assert.Equal(t, 1, role(res, card.RoleRamp).Count)
}

func TestRoles_CategoryGivesARoleToACardWithNoTextRole(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{Main: []deck.Slot{
		withCategories(slot("Palace Guard", 2, "Creature", 1), "Protection", "Creature"),
	}})

	assert.Equal(t, 1, role(res, card.RoleProtection).Count)
	assert.Empty(t, res.NoRole)
}

func TestRoles_SeveralCategoriesGiveSeveralRoles(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{Main: []deck.Slot{
		withCategories(slot("Cultivate", 3, "Sorcery", 1), "Ramp", "Draw"),
	}})

	assert.Equal(t, 1, role(res, card.RoleRamp).Count)
	assert.Equal(t, 1, role(res, card.RoleCardDraw).Count)
}

func TestRoles_LandWithARoleCategoryIsListed(t *testing.T) {
	res := analysis.Roles(&deck.Resolved{Main: []deck.Slot{
		withCategories(slot("Wasteland", 1, "Land", 1), "Removal"),
	}})

	assert.Equal(t, 1, role(res, card.RoleSpotRemoval).Count)
	assert.Zero(t, res.RolelessLands)
}
