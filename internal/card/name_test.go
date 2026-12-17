package card_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/gomtg/internal/card"
)

func TestNameKey(t *testing.T) {
	tests := map[string]struct {
		typed string
		name  string
	}{
		"case":             {"lightning BOLT", "Lightning Bolt"},
		"accent":           {"Lim-Dul's Cohort", "Lim-Dûl's Cohort"},
		"split accent":     {"Lim-Dûl's Cohort", "Lim-Dûl's Cohort"},
		"curly apostrophe": {"Urza’s Saga", "Urza's Saga"},
		"one slash":        {"Fire/Ice", "Fire // Ice"},
		"tight slashes":    {"Fire//Ice", "Fire // Ice"},
		"three slashes":    {"Fire /// Ice", "Fire // Ice"},
		"slash in a name":  {"Summon: Choco / Mog", "Summon: Choco/Mog"},
		"spacing":          {"  Sol   Ring ", "Sol Ring"},
		"ligature":         {"aether Vial", "Æther Vial"},
		"letter colon":     {"Ratonhnhake:ton", "Ratonhnhaké꞉ton"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, card.NameKey(tt.name), card.NameKey(tt.typed))
		})
	}
}

func TestNameKey_KeepsDifferentNamesApart(t *testing.T) {
	assert.NotEqual(t, card.NameKey("Fire // Ice"), card.NameKey("Fire Ice"))
	assert.NotEqual(t, card.NameKey("Urza's Saga"), card.NameKey("Urzas Saga"))
	assert.Empty(t, card.NameKey("  "))
}
