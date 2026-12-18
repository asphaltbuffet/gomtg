package cmd

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/app/mocks"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/config"
	"github.com/asphaltbuffet/gomtg/internal/scryfall"
)

// runSync executes gomtg sync with the given source and returns stdout and stderr.
func runSync(t *testing.T, source *mocks.MockCardSource, args ...string) (string, string, error) {
	t.Helper()

	var stdout, stderr bytes.Buffer

	root := newRootCmd(source)
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(append([]string{"sync"}, args...))

	err := root.ExecuteContext(t.Context())

	return stdout.String(), stderr.String(), err
}

// expectDownload expects one sync that gets as far as downloading content.
func expectDownload(source *mocks.MockCardSource, date time.Time, content []byte) {
	file := scryfall.BulkFile{URL: "https://example.com/cards", UpdatedAt: date, Size: int64(len(content))}
	source.EXPECT().DefaultCards(mock.Anything).Return(file, nil).Once()
	source.EXPECT().Download(mock.Anything, file).Return(io.NopCloser(bytes.NewReader(content)), nil).Once()
}

func TestSyncCmd(t *testing.T) {
	setDefaultConfig(t, "")
	source := mocks.NewMockCardSource(t)
	content := apptesting.BulkFile(t, apptesting.FixtureLines())

	expectDownload(source, time.Now(), content)
	out, stderr, err := runSync(t, source)
	require.NoError(t, err)
	assert.Contains(t, out, "Card data updated.")
	assert.Contains(t, stderr, "Downloaded card data\n")

	out, stderr, err = runSync(t, source) // nothing expected, so a download would fail the test
	require.NoError(t, err)
	assert.Contains(t, out, "use --force to update anyway")
	assert.Empty(t, stderr)

	expectDownload(source, time.Now(), content)
	out, _, err = runSync(t, source, "--force")
	require.NoError(t, err)
	assert.Contains(t, out, "Card data updated.")
}

// Scripts read these names, so a rename must be deliberate.
func TestSyncCmd_JSONFieldNames(t *testing.T) {
	setDefaultConfig(t, "")
	source := mocks.NewMockCardSource(t)
	date := time.Now().Add(-49 * time.Hour)
	expectDownload(source, date, apptesting.BulkFile(t, apptesting.FixtureLines()))

	out, stderr, err := runSync(t, source, "--json")

	require.NoError(t, err)
	assert.Contains(t, stderr, "Downloading card data", "progress does not mix with the JSON")
	assert.JSONEq(t, fmt.Sprintf(`{
		"status": "updated",
		"data_date": %q,
		"age_days": 2,
		"cards": %d,
		"printings": %d,
		"skipped": 0,
		"path": %q
	}`, date.UTC().Format(time.RFC3339), apptesting.FixtureCards, apptesting.FixturePrintings, databasePath(t)), out)
}

func TestSyncCmd_SkippedEntries(t *testing.T) {
	setDefaultConfig(t, "")
	source := mocks.NewMockCardSource(t)
	content := apptesting.BulkFile(t,
		slices.Concat(apptesting.FixtureLines(), []string{"{", "{", "{", "{"}, apptesting.Tokens(400)))

	expectDownload(source, time.Now(), content)
	_, stderr, err := runSync(t, source)
	require.NoError(t, err)
	assert.Contains(t, stderr, "Warning: skipped 4 entries that could not be read: line 19: ")
	assert.Contains(t, stderr, "; and 1 more\n")

	expectDownload(source, time.Now(), content)
	out, stderr, err := runSync(t, source, "--force", "--quiet")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, out, "Skipped:   4")
}

func TestSyncCmd_Failure(t *testing.T) {
	setDefaultConfig(t, "")
	source := mocks.NewMockCardSource(t)
	content := apptesting.BulkFile(t, apptesting.FixtureLines())
	expectDownload(source, time.Now(), content[:len(content)/2])

	out, stderr, err := runSync(t, source)

	require.Error(t, err)
	assert.Empty(t, out)
	assert.Contains(t, stderr, "Error: updating card data: ")
	assert.NotContains(t, stderr, "Usage:")
	assert.NoFileExists(t, databasePath(t))
}

func databasePath(t *testing.T) string {
	t.Helper()

	path, err := config.DatabasePath()
	require.NoError(t, err)

	return path
}
