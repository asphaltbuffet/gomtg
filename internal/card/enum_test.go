package card_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/card"
)

func TestParseLegality(t *testing.T) {
	for text, want := range map[string]card.Legality{
		"not_legal": card.NotLegal, "legal": card.Legal, "banned": card.Banned, "restricted": card.Restricted,
	} {
		got, err := card.ParseLegality(text)
		require.NoError(t, err)
		assert.Equal(t, want, got)
		assert.Equal(t, text, got.String())
	}

	for _, text := range []string{"", "Legal", "suspended"} {
		_, err := card.ParseLegality(text)
		require.ErrorContains(t, err, "unknown legality", text)
	}
}

func TestParseBorderColor(t *testing.T) {
	for text, want := range map[string]card.BorderColor{
		"black": card.BorderBlack, "borderless": card.Borderless, "gold": card.BorderGold,
		"silver": card.BorderSilver, "white": card.BorderWhite, "yellow": card.BorderYellow,
		"": card.BorderUnknown, "plaid": card.BorderUnknown,
	} {
		got := card.ParseBorderColor(text)
		assert.Equal(t, want, got, text)
		assert.Equal(t, got, card.ParseBorderColor(got.String()), "survives being stored as text")
	}
}
