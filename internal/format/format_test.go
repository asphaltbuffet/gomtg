package format_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/format"
)

func TestParse(t *testing.T) {
	tests := []struct {
		in   string
		want format.Format
	}{
		{"standard", format.Standard},
		{" Commander ", format.Commander},
		{"STANDARDBRAWL", format.StandardBrawl},
		{"limited", format.Limited},
	}

	for _, tt := range tests {
		got, err := format.Parse(tt.in)

		require.NoError(t, err, tt.in)
		assert.Equal(t, tt.want, got, tt.in)
	}
}

func TestParse_UnknownListsTheChoices(t *testing.T) {
	_, err := format.Parse("modren")

	require.ErrorIs(t, err, format.ErrUnknown)
	require.ErrorContains(t, err, `"modren"`)
	require.ErrorContains(t, err, "standardbrawl")
}

func TestFormat_StringRoundTrips(t *testing.T) {
	for _, f := range format.All() {
		got, err := format.Parse(f.String())

		require.NoError(t, err)
		assert.Equal(t, f, got)
	}
}

func TestRules(t *testing.T) {
	cmdr := format.Commander.Rules()
	assert.Equal(t, 100, cmdr.MinSize)
	assert.Equal(t, 100, cmdr.MaxSize)
	assert.Equal(t, 1, cmdr.Copies)
	assert.True(t, cmdr.Commander)
	assert.Equal(t, 0, cmdr.Sideboard)

	assert.Equal(t, 60, format.StandardBrawl.Rules().MinSize)
	assert.Equal(t, 60, format.StandardBrawl.Rules().MaxSize)

	std := format.Modern.Rules()
	assert.Equal(t, 60, std.MinSize)
	assert.Equal(t, 0, std.MaxSize)
	assert.Equal(t, 4, std.Copies)
	assert.Equal(t, 15, std.Sideboard)
	assert.False(t, std.Commander)

	assert.True(t, format.Vintage.Rules().RestrictedSingle)
	assert.False(t, format.Legacy.Rules().RestrictedSingle)

	lim := format.Limited.Rules()
	assert.Equal(t, 40, lim.MinSize)
	assert.Equal(t, format.Unlimited, lim.Copies)
	assert.Equal(t, format.Unlimited, lim.Sideboard)
}

func TestHasCommander(t *testing.T) {
	for _, f := range []format.Format{format.Commander, format.Brawl, format.StandardBrawl} {
		assert.True(t, f.HasCommander(), f.String())
	}

	for _, f := range []format.Format{format.Standard, format.Vintage, format.Limited, format.Pauper} {
		assert.False(t, f.HasCommander(), f.String())
	}
}

func TestScryfall_LeavesOutLimited(t *testing.T) {
	got := format.Scryfall()

	assert.Len(t, got, 9)
	assert.NotContains(t, got, format.Limited)
	assert.Contains(t, got, format.StandardBrawl)
}

func TestDefault(t *testing.T) {
	assert.Equal(t, format.Standard, format.Default)
}
