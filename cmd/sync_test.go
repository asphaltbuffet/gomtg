package cmd

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/config"
)

// runSync executes gomtg sync against server and returns stdout and stderr.
func runSync(t *testing.T, server *apptesting.Scryfall, args ...string) (string, string, error) {
	t.Helper()

	var stdout, stderr bytes.Buffer

	root := newRootCmd(server.Client())
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(append([]string{"sync"}, args...))

	err := root.ExecuteContext(t.Context())

	return stdout.String(), stderr.String(), err
}

func TestSyncCmd(t *testing.T) {
	setDefaultConfig(t, "")
	server := apptesting.NewScryfall(t)

	out, stderr, err := runSync(t, server)
	require.NoError(t, err)
	assert.Contains(t, out, "Card data updated.")
	assert.Contains(t, stderr, "Downloaded card data\n")

	out, stderr, err = runSync(t, server)
	require.NoError(t, err)
	assert.Contains(t, out, "use --force to update anyway")
	assert.Empty(t, stderr)

	out, _, err = runSync(t, server, "--force")
	require.NoError(t, err)
	assert.Contains(t, out, "Card data updated.")
	assert.Equal(t, 2, server.Downloads())
}

// Scripts read these names, so a rename must be deliberate.
func TestSyncCmd_JSONFieldNames(t *testing.T) {
	setDefaultConfig(t, "")
	server := apptesting.NewScryfall(t)
	server.UpdatedAt = time.Now().Add(-49 * time.Hour)

	out, stderr, err := runSync(t, server, "--json")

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
	}`, server.UpdatedAt.UTC().Format(time.RFC3339), apptesting.FixtureCards, apptesting.FixturePrintings,
		databasePath(t)), out)
}

func TestSyncCmd_SkippedEntries(t *testing.T) {
	setDefaultConfig(t, "")
	server := apptesting.NewScryfall(t)
	server.Lines = append(server.Lines, "{", "{", "{", "{")
	server.AddTokens(400)

	_, stderr, err := runSync(t, server)
	require.NoError(t, err)
	assert.Contains(t, stderr, "Warning: skipped 4 entries that could not be read: line 16: ")
	assert.Contains(t, stderr, "; and 1 more\n")

	out, stderr, err := runSync(t, server, "--force", "--quiet")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, out, "Skipped:   4")
}

func TestSyncCmd_Failure(t *testing.T) {
	setDefaultConfig(t, "")
	server := apptesting.NewScryfall(t)
	server.CutOff = true

	out, stderr, err := runSync(t, server)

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
