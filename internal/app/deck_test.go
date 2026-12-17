package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/config"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

func legend(name string) *card.Card {
	return &card.Card{ID: name, Name: name, Faces: []card.Face{{Name: name, TypeLine: "Legendary Creature — Human"}}}
}

func spell(name string) *card.Card {
	return &card.Card{ID: name, Name: name, Faces: []card.Face{{Name: name, TypeLine: "Instant"}}}
}

func forestCard() *card.Card {
	return &card.Card{ID: "f", Name: "Forest", Faces: []card.Face{{Name: "Forest", TypeLine: "Basic Land — Forest"}}}
}

func appWithFormat(t *testing.T, name string) *app.App {
	t.Helper()

	cfg := config.GetDefaults()
	cfg.Format = name

	a, err := app.New(cfg, nil)
	require.NoError(t, err)

	return a
}

func TestApp_Format_FlagThenConfigThenDefault(t *testing.T) {
	a := appWithFormat(t, "modern")

	got, err := a.Format(app.DeckOptions{Format: "commander"})
	require.NoError(t, err)
	assert.Equal(t, format.Commander, got, "the flag wins")

	got, err = a.Format(app.DeckOptions{})
	require.NoError(t, err)
	assert.Equal(t, format.Modern, got, "then the config file")

	got, err = appWithFormat(t, "").Format(app.DeckOptions{})
	require.NoError(t, err)
	assert.Equal(t, format.Standard, got, "then standard")
}

func TestApp_Format_UnknownFlagIsAnError(t *testing.T) {
	_, err := appWithFormat(t, "modern").Format(app.DeckOptions{Format: "modren"})

	require.ErrorIs(t, err, format.ErrUnknown)
}

func TestApp_OpenDeck_NamesAnAssumedCommander(t *testing.T) {
	a := appWithFormat(t, "commander")
	lookup := apptesting.NewFakeLookup(legend("Atraxa"), spell("Sol Ring"))

	d, err := a.OpenDeck(t.Context(), lookup, parsed(t, "1 Atraxa\n1 Sol Ring\n"), app.DeckOptions{})

	require.NoError(t, err)
	require.Len(t, d.Resolved.Commanders, 1)
	assert.Equal(t, []string{"assumed the Commander is Atraxa; use --commander to name it"}, d.Messages.Notes)
	assert.Empty(t, d.Messages.Warnings)
}

func TestApp_OpenDeck_NamesAssumedPair(t *testing.T) {
	a := appWithFormat(t, "commander")
	tymna := legend("Tymna")
	tymna.Keywords = []string{"Partner"}
	thrasios := legend("Thrasios")
	thrasios.Keywords = []string{"Partner"}

	d, err := a.OpenDeck(t.Context(), apptesting.NewFakeLookup(tymna, thrasios),
		parsed(t, "1 Tymna\n1 Thrasios\n"), app.DeckOptions{})

	require.NoError(t, err)
	assert.Equal(
		t,
		[]string{"assumed the Commander is Tymna and Thrasios; use --commander to name it"},
		d.Messages.Notes,
	)
}

func TestApp_OpenDeck_NoCommanderIsAWarning(t *testing.T) {
	a := appWithFormat(t, "commander")
	lookup := apptesting.NewFakeLookup(spell("Sol Ring"))

	d, err := a.OpenDeck(t.Context(), lookup, parsed(t, "1 Sol Ring\n"), app.DeckOptions{})

	require.NoError(t, err)
	require.Len(t, d.Messages.Warnings, 1)
	assert.Contains(t, d.Messages.Warnings[0], "no Commander found")
	assert.Contains(t, d.Messages.Warnings[0], "--commander")
	assert.Len(t, d.Resolved.Library(), 1)
}

func TestApp_OpenDeck_NoCommanderFormatSaysNothing(t *testing.T) {
	a := appWithFormat(t, "standard")
	lookup := apptesting.NewFakeLookup(spell("Sol Ring"))

	d, err := a.OpenDeck(t.Context(), lookup, parsed(t, "1 Sol Ring\n"), app.DeckOptions{})

	require.NoError(t, err)
	assert.Empty(t, d.Messages.Notes)
	assert.Empty(t, d.Messages.Warnings)
}

func TestApp_OpenDeck_FlagIsIgnoredWithoutACommanderFormat(t *testing.T) {
	a := appWithFormat(t, "standard")
	lookup := apptesting.NewFakeLookup(legend("Atraxa"))

	d, err := a.OpenDeck(t.Context(), lookup, parsed(t, "1 Atraxa\n"), app.DeckOptions{Commanders: []string{"Atraxa"}})

	require.NoError(t, err)
	require.Len(t, d.Messages.Warnings, 1)
	assert.Contains(t, d.Messages.Warnings[0], "--commander is ignored")
	assert.Contains(t, d.Messages.Warnings[0], "standard")
}

func TestApp_OpenDeck_BadFlagNameFails(t *testing.T) {
	a := appWithFormat(t, "commander")
	lookup := apptesting.NewFakeLookup(legend("Atraxa"))

	_, err := a.OpenDeck(
		t.Context(),
		lookup,
		parsed(t, "1 Atraxa\n"),
		app.DeckOptions{Commanders: []string{"Black Lotus"}},
	)

	require.ErrorIs(t, err, analysis.ErrCommanderNotInDeck)
}

// ninetyNine is a Commander-shaped deck that is run without a Commander format.
const ninetyNine = "1 Atraxa\n98 Forest\n"

func TestApp_OpenDeck_HintsAtTheFormat(t *testing.T) {
	lookup := apptesting.NewFakeLookup(legend("Atraxa"), forestCard())

	d, err := appWithFormat(t, "standard").OpenDeck(t.Context(), lookup, parsed(t, ninetyNine), app.DeckOptions{})

	require.NoError(t, err)
	require.Len(t, d.Messages.Notes, 1)
	assert.Contains(t, d.Messages.Notes[0], "--format commander")
}

func TestApp_OpenDeck_ExplicitFormatSilencesTheHint(t *testing.T) {
	lookup := apptesting.NewFakeLookup(legend("Atraxa"), forestCard())

	d, err := appWithFormat(
		t,
		"standard",
	).OpenDeck(t.Context(), lookup, parsed(t, ninetyNine), app.DeckOptions{Format: "standard"})

	require.NoError(t, err)
	assert.Empty(t, d.Messages.Notes)
}

func TestApp_Format_UnknownConfigValueIsAnError(t *testing.T) {
	_, err := appWithFormat(t, "modren").Format(app.DeckOptions{})

	require.ErrorIs(t, err, format.ErrUnknown)
	require.ErrorContains(t, err, "modren")
}
