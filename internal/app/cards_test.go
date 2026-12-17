package app_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/apptesting"
)

func TestOpenCards_DownloadsWhenThereIsNoDatabase(t *testing.T) {
	a, source, _ := setup(t)
	expectDownload(source, time.Now(), apptesting.BulkFile(t, apptesting.FixtureLines()))
	p := &progress{}

	cards, err := a.OpenCards(t.Context(), p)

	require.NoError(t, err)
	defer cards.Close()

	assert.Positive(t, p.done)
	assert.Equal(t, 1, p.stopped)
	assert.False(t, cards.Stale)

	c, err := cards.Find(t.Context(), "Lightning Bolt")
	require.NoError(t, err)
	assert.InDelta(t, 1.0, c.ManaValue, 0)
}

func TestOpenCards_UsesAFreshDatabase(t *testing.T) {
	a, source, _ := setup(t)
	build(t, a, source, time.Now())

	// The mock has no more expectations, so any call to Scryfall fails the test.
	cards, err := a.OpenCards(t.Context(), &progress{})

	require.NoError(t, err)
	defer cards.Close()

	assert.False(t, cards.Stale)
}

func TestOpenCards_StaleDataIsFlaggedNotUpdated(t *testing.T) {
	a, source, _ := setup(t)
	build(t, a, source, time.Now().Add(-30*day))

	cards, err := a.OpenCards(t.Context(), &progress{})

	require.NoError(t, err)
	defer cards.Close()

	assert.True(t, cards.Stale)
	assert.InDelta(t, 30, cards.AgeDays, 1)
}

func TestOpenCards_RepairsADamagedDatabase(t *testing.T) {
	a, source, path := setup(t)
	build(t, a, source, time.Now())
	apptesting.DamageDatabase(t, path)
	expectDownload(source, time.Now(), apptesting.BulkFile(t, apptesting.FixtureLines()))

	cards, err := a.OpenCards(t.Context(), &progress{})

	require.NoError(t, err)
	defer cards.Close()

	_, err = cards.Find(t.Context(), "Lightning Bolt")
	require.NoError(t, err)
}
