package render_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func rolesResult() *analysis.RolesResult {
	res := &analysis.RolesResult{
		Commanders:   []string{},
		NoRole:       []analysis.RoleCard{},
		Unrecognized: []analysis.Unrecognized{},
		Resolved:     9, Total: 9,
	}

	for _, r := range card.AllRoles() {
		res.Roles = append(res.Roles, analysis.RoleCount{Role: r, Cards: []analysis.RoleCard{}})
	}

	return res
}

func renderRoles(t *testing.T, res *analysis.RolesResult) string {
	t.Helper()

	var buf bytes.Buffer
	require.NoError(t, render.Roles(&buf, res))

	return buf.String()
}

func TestRoles_ListsEveryRoleInOrder(t *testing.T) {
	out := renderRoles(t, rolesResult())

	last := -1
	for _, name := range []string{
		"Ramp", "Card Draw", "Spot Removal", "Counterspell", "Board Wipe", "Tutor", "Protection",
	} {
		i := strings.Index(out, name)
		require.GreaterOrEqual(t, i, 0, name)
		assert.Greater(t, i, last, name)
		last = i
	}

	assert.Contains(t, out, "A Card can fill several Roles, so these counts can add up to more than the Deck.")
	assert.NotContains(t, out, "No Role")
	assert.NotContains(t, out, "Lands with no Role")
	assert.NotContains(t, out, "Cards found")
}

func TestRoles_CardsAndQuantities(t *testing.T) {
	res := rolesResult()
	res.Roles[0].Count = 5
	res.Roles[0].Cards = []analysis.RoleCard{{Name: "Arcane Signet", Quantity: 1}, {Name: "Sol Ring", Quantity: 4}}

	out := renderRoles(t, res)

	assert.Contains(t, out, "Arcane Signet ×1, Sol Ring ×4")
	assert.Regexp(t, `Ramp\s+5\s+Arcane Signet`, out)
	assert.Regexp(t, `Tutor\s+0\n`, out, "a Role with no Cards has no list")
}

func TestRoles_NoRoleAndLands(t *testing.T) {
	res := rolesResult()
	res.NoRole = []analysis.RoleCard{{Name: "Storm Crow", Quantity: 2}, {Name: "Zebra", Quantity: 1}}
	res.RolelessLands = 34
	res.Commanders = []string{"Atraxa, Praetors' Voice"}
	res.Total = 12
	res.Unrecognized = []analysis.Unrecognized{{Name: "Lightnig Bolt", Count: 3}}

	out := renderRoles(t, res)

	assert.Contains(t, out, "No Role (3): Storm Crow ×2, Zebra ×1")
	assert.Contains(t, out, "34 Lands with no Role")
	assert.Contains(t, out, "Commanders: Atraxa, Praetors' Voice")
	assert.Contains(t, out, "Cards found: 9 of 12")
}

func TestRoles_NoEscapeCodesInPipedOutput(t *testing.T) {
	assert.NotContains(t, renderRoles(t, rolesResult()), "\x1b")
}
