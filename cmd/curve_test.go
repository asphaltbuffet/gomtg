package cmd

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/app/mocks"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

// curveDeck has 7 spells and 4 Lands that the fixture knows, one name that it does not,
// and a sideboard card that must not count.
const curveDeck = `// my deck
1 Lightning Bolt (2XM) 117 *F*
2 Arcane Signet
1 Everythingamajig
1 Fire // Ice
1 Witch Enchanter
1 Storm Crow
4 Command Tower
1 Lightnig Bolt

Sideboard
1 Tinybones, Trinket Thief
`

func runCurve(t *testing.T, source *mocks.MockCardSource, stdin string, args ...string) (string, string, error) {
	t.Helper()

	var stdout, stderr bytes.Buffer

	root := newRootCmd(source)
	root.SetIn(strings.NewReader(stdin))
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(append([]string{"curve"}, args...))

	err := root.ExecuteContext(t.Context())

	return stdout.String(), stderr.String(), err
}

// syncedSource returns a mock whose database was built from the fixture, as of date.
func syncedSource(t *testing.T, date time.Time) *mocks.MockCardSource {
	t.Helper()

	setDefaultConfig(t, "")

	source := mocks.NewMockCardSource(t)
	expectDownload(source, date, apptesting.BulkFile(t, apptesting.FixtureLines()))
	_, _, err := runSync(t, source)
	require.NoError(t, err)

	return source
}

func TestCurveCmd_DownloadsFirst(t *testing.T) {
	setDefaultConfig(t, "")
	source := mocks.NewMockCardSource(t)
	expectDownload(source, time.Now(), apptesting.BulkFile(t, apptesting.FixtureLines()))

	stdout, stderr, err := runCurve(t, source, curveDeck, "--json", "-")

	require.NoError(t, err)
	assert.Contains(t, stderr, "Downloading card data")

	var res analysis.CurveResult
	require.NoError(t, json.Unmarshal([]byte(stdout), &res), "stdout must be one JSON document")

	assert.Equal(t, 7, res.Spells)
	assert.Equal(t, 4, res.Lands)
	assert.Equal(t, []int{0, 1, 3, 0, 2, 1, 0, 0}, func() []int {
		counts := make([]int, len(res.Curve))
		for i, b := range res.Curve {
			counts[i] = b.Count
		}

		return counts
	}())
	require.NotNil(t, res.AverageManaValue)
	assert.InDelta(t, 20.0/7.0, *res.AverageManaValue, 1e-9)
	assert.Equal(t, 11, res.Resolved)
	assert.Equal(t, 12, res.Total)
	assert.Equal(t, []analysis.Unrecognized{{Name: "Lightnig Bolt", Count: 1}}, res.Unrecognized)
}

func TestCurveCmd_Table(t *testing.T) {
	source := syncedSource(t, time.Now())

	stdout, stderr, err := runCurve(t, source, curveDeck)

	require.NoError(t, err)
	assert.Contains(t, stdout, "7+")
	assert.Contains(t, stdout, "Lands: 4")
	assert.Contains(t, stdout, "Cards found: 11 of 12")
	assert.Contains(t, stderr, "1 card names not found: Lightnig Bolt (x1)")
}

func TestCurveCmd_QuietHidesWarnings(t *testing.T) {
	source := syncedSource(t, time.Now())

	stdout, stderr, err := runCurve(t, source, curveDeck+"0 Sol Ring\n", "--quiet")

	require.NoError(t, err)
	assert.NotEmpty(t, stdout)
	assert.Empty(t, stderr)
}

func TestCurveCmd_WarnsAboutUnreadableLines(t *testing.T) {
	source := syncedSource(t, time.Now())

	_, stderr, err := runCurve(t, source, "1 Storm Crow\n0 Sol Ring\n")

	require.NoError(t, err)
	assert.Contains(t, stderr, "skipped 1 unreadable decklist lines: 2")
}

func TestCurveCmd_WarnsAboutStaleData(t *testing.T) {
	source := syncedSource(t, time.Now().Add(-30*24*time.Hour))

	_, stderr, err := runCurve(t, source, curveDeck)

	require.NoError(t, err)
	assert.Contains(t, stderr, "card data is more than 30 days old")
	assert.Contains(t, stderr, "gomtg sync")
}

func TestCurveCmd_ReadsAFile(t *testing.T) {
	source := syncedSource(t, time.Now())
	path := t.TempDir() + "/deck.txt"
	require.NoError(t, writeFile(path, curveDeck))

	stdout, _, err := runCurve(t, source, "", "--json", path)

	require.NoError(t, err)
	assert.Contains(t, stdout, `"spells": 7`)
}

func TestCurveCmd_Errors(t *testing.T) {
	source := syncedSource(t, time.Now())

	_, _, err := runCurve(t, source, "\n// nothing\n")
	require.ErrorContains(t, err, "no cards found")

	_, _, err = runCurve(t, source, "", t.TempDir()+"/missing.txt")
	require.ErrorContains(t, err, "reading decklist")
}

func writeFile(path, content string) error { return os.WriteFile(path, []byte(content), 0o600) }

func TestCurveCmd_StaleMessageNeverContradictsItself(t *testing.T) {
	source := syncedSource(t, time.Now().Add(-30*24*time.Hour-12*time.Hour))
	t.Setenv("GOMTG_MAX_DATA_AGE", "30")

	_, stderr, err := runCurve(t, source, curveDeck)

	require.NoError(t, err)
	assert.Contains(t, stderr, "card data is more than 30 days old (limit 30)")
}

func TestCurveCmd_WarnsAboutCardsLeftOut(t *testing.T) {
	source := syncedSource(t, time.Now())

	_, stderr, err := runCurve(t, source, "1 Storm Crow\nLands:\n4 Command Tower\n")
	require.NoError(t, err)
	assert.Contains(t, stderr, `ignored 4 cards under the header "Lands:"`)

	_, stderr, err = runCurve(t, source, "1 Storm Crow\n\n4 Command Tower\n")
	require.NoError(t, err)
	assert.Contains(t, stderr, "a blank line started the sideboard")
	assert.Contains(t, stderr, "4 cards after it are not counted")
}

// commanderDeck has a legendary creature on line 1, which the fixture knows.
const commanderDeck = "1 Tinybones, Trinket Thief\n1 Lightning Bolt\n1 Arcane Signet\n4 Command Tower\n"

func TestCurveCmd_AssumesTheCommander(t *testing.T) {
	source := syncedSource(t, time.Now())

	stdout, stderr, err := runCurve(t, source, commanderDeck, "--json", "--format", "commander")

	require.NoError(t, err)
	assert.Contains(t, stderr, "assumed the Commander is Tinybones, Trinket Thief")

	var res analysis.CurveResult
	require.NoError(t, json.Unmarshal([]byte(stdout), &res))
	assert.Equal(t, []string{"Tinybones, Trinket Thief"}, res.Commanders)
}

func TestCurveCmd_CommanderFlagWithACommaInTheName(t *testing.T) {
	source := syncedSource(t, time.Now())
	deckText := "1 Lightning Bolt\n1 Tinybones, Trinket Thief\n"

	stdout, stderr, err := runCurve(t, source, deckText, "--json", "--format", "commander",
		"--commander", "Tinybones, Trinket Thief")

	require.NoError(t, err)
	assert.NotContains(t, stderr, "assumed")

	var res analysis.CurveResult
	require.NoError(t, json.Unmarshal([]byte(stdout), &res))
	assert.Equal(t, []string{"Tinybones, Trinket Thief"}, res.Commanders)
}

func TestCurveCmd_CommanderFlagNotInTheDeckFails(t *testing.T) {
	source := syncedSource(t, time.Now())

	_, _, err := runCurve(t, source, commanderDeck, "--format", "commander", "--commander", "Black Lotus")

	require.ErrorIs(t, err, analysis.ErrCommanderNotInDeck)
}

func TestCurveCmd_UnknownFormatFailsBeforeDownloading(t *testing.T) {
	setDefaultConfig(t, "")
	source := mocks.NewMockCardSource(t) // any call to it fails the test

	_, _, err := runCurve(t, source, commanderDeck, "--format", "modren")

	require.ErrorIs(t, err, format.ErrUnknown)
	require.ErrorContains(t, err, "modren")
}

func TestCurveCmd_WarnsWhenNoCommanderIsFound(t *testing.T) {
	source := syncedSource(t, time.Now())

	_, stderr, err := runCurve(t, source, "1 Lightning Bolt\n1 Storm Crow\n", "--format", "commander")

	require.NoError(t, err)
	assert.Contains(t, stderr, "Warning: no Commander found")
}

func TestCurveCmd_SuggestsTheFormat(t *testing.T) {
	source := syncedSource(t, time.Now())
	deckText := "1 Tinybones, Trinket Thief\n98 Command Tower\n"

	_, stderr, err := runCurve(t, source, deckText)

	require.NoError(t, err)
	assert.Contains(t, stderr, "Note: this deck looks like a Commander deck; use --format commander")
}

func TestCurveCmd_ExplicitFormatAndQuietSilenceTheNotes(t *testing.T) {
	source := syncedSource(t, time.Now())
	deckText := "1 Tinybones, Trinket Thief\n98 Command Tower\n"

	_, stderr, err := runCurve(t, source, deckText, "--format", "standard")
	require.NoError(t, err)
	assert.NotContains(t, stderr, "Commander deck")

	_, stderr, err = runCurve(t, source, deckText, "--quiet")
	require.NoError(t, err)
	assert.Empty(t, stderr)
}
