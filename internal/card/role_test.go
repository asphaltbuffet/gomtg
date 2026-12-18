package card_test

import (
	"testing"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/card"
)

func TestRoleString(t *testing.T) {
	want := []string{"Ramp", "Card Draw", "Spot Removal", "Counterspell", "Board Wipe", "Tutor", "Protection"}

	var got []string
	for _, r := range card.AllRoles() {
		got = append(got, r.String())
	}

	assert.Equal(t, want, got)
}

func TestParseRole_roundTrip(t *testing.T) {
	for _, r := range card.AllRoles() {
		got, err := card.ParseRole(r.String())
		require.NoError(t, err)
		assert.Equal(t, r, got)
	}
}

func TestParseRole_unknown(t *testing.T) {
	for _, text := range []string{"", "ramp", "Removal"} {
		_, err := card.ParseRole(text)
		require.ErrorContains(t, err, "unknown role", text)
	}
}

func TestRoleMarshalText(t *testing.T) {
	b, err := json.Marshal(card.RoleCardDraw)
	require.NoError(t, err)
	assert.JSONEq(t, `"Card Draw"`, string(b))
}

func TestRoleOfCategory(t *testing.T) {
	tests := []struct {
		category string
		want     card.Role
		ok       bool
	}{
		{"Ramp", card.RoleRamp, true},
		{"ramp", card.RoleRamp, true},
		{"Card Draw", card.RoleCardDraw, true},
		{"Draw", card.RoleCardDraw, true},
		{"Removal", card.RoleSpotRemoval, true},
		{"Spot Removal", card.RoleSpotRemoval, true},
		{"Counterspell", card.RoleCounterspell, true},
		{"Counterspells", card.RoleCounterspell, true},
		{"Board Wipe", card.RoleBoardWipe, true},
		{"Sweeper", card.RoleBoardWipe, true},
		{"Tutor", card.RoleTutor, true},
		{"Protection", card.RoleProtection, true},
		{"  Protection ", card.RoleProtection, true},
		{"Anthem", 0, false},
		{"Land", 0, false},
		{"", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.category, func(t *testing.T) {
			got, ok := card.RoleOfCategory(tt.category)

			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}
