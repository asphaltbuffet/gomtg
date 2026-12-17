package app_test

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/cardstore"
	"github.com/asphaltbuffet/gomtg/internal/config"
)

const day = 24 * time.Hour

// progress is a fake that records what it was told.
type progress struct {
	total, done int64
	stopped     int
	onWrite     func()
}

func (p *progress) Start(total int64) { p.total = total }
func (p *progress) Stop()             { p.stopped++ }

func (p *progress) Write(data []byte) (int, error) {
	p.done += int64(len(data))
	if p.onWrite != nil {
		p.onWrite()
	}

	return len(data), nil
}

// setup returns an App whose card database is in a temp folder, the stand-in it
// downloads from, and the path of the database.
func setup(t *testing.T) (*app.App, *apptesting.Scryfall, string) {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)

	server := apptesting.NewScryfall(t)
	a, err := app.New(config.GetDefaults(), server.Client())
	require.NoError(t, err)

	return a, server, filepath.Join(dir, "gomtg", "cards.db")
}

func sync(t *testing.T, a *app.App, force bool) (*app.SyncResult, error) {
	t.Helper()

	return a.Sync(t.Context(), app.SyncOptions{Force: force, Progress: &progress{}})
}

// onlyDatabase checks that a sync left no temporary files next to the database.
func onlyDatabase(t *testing.T, path string) {
	t.Helper()

	files, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	require.Len(t, files, 1)
	assert.Equal(t, filepath.Base(path), files[0].Name())
}

func TestSync_BuildsTheDatabase(t *testing.T) {
	a, server, path := setup(t)
	p := &progress{}

	res, err := a.Sync(t.Context(), app.SyncOptions{Progress: p})

	require.NoError(t, err)
	assert.Equal(t, &app.SyncResult{
		Status:   app.SyncUpdated,
		DataDate: server.UpdatedAt.UTC().Truncate(time.Second),
		Cards:    apptesting.FixtureCards, Printings: apptesting.FixturePrintings, Path: path,
	}, res)
	assert.Equal(t, p.total, p.done)
	assert.Equal(t, 1, p.stopped)
	onlyDatabase(t, path)

	store, err := cardstore.Open(t.Context(), path)
	require.NoError(t, err)
	defer store.Close()

	for typed, want := range map[string]string{
		"lim-dul's cohort":      "Lim-Dûl's Cohort",
		"Fire/Ice":              "Fire // Ice",
		"Witch Enchanter":       "Witch Enchanter // Witch-Blessed Meadow",
		"Benny, Platinum Thief": "Tinybones, Trinket Thief",
		"Storm Crow":            "Storm Crow",
	} {
		c, findErr := store.Find(t.Context(), typed)
		require.NoError(t, findErr)
		assert.Equal(t, want, c.Name)
	}

	tower, err := store.Find(t.Context(), "Command Tower")
	require.NoError(t, err)
	assert.Equal(t, "BGRUW", tower.ProducedMana, "from the normal entry, which comes after the reversible one")

	herring, err := store.Find(t.Context(), "Red Herring")
	require.NoError(t, err)
	assert.Equal(t, "Artifact Creature — Clue Fish", herring.Faces[0].TypeLine, "the legal one")
}

func TestSync_DownloadsOnlyWhenNeeded(t *testing.T) {
	tests := map[string]struct {
		age           time.Duration // of the data in the database
		newer         bool          // whether Scryfall has a newer file
		force         bool
		wantStatus    app.SyncStatus
		wantRequests  int
		wantDownloads int
	}{
		"fresh":            {age: 6 * day, newer: true, wantStatus: app.SyncFresh},
		"old":              {age: 8 * day, newer: true, wantStatus: app.SyncUpdated, wantRequests: 2, wantDownloads: 1},
		"old, none newer":  {age: 8 * day, wantStatus: app.SyncUnchanged, wantRequests: 1},
		"fresh but forced": {age: day, force: true, wantStatus: app.SyncUpdated, wantRequests: 2, wantDownloads: 1},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a, server, _ := setup(t)
			server.UpdatedAt = time.Now().Add(-tt.age)
			_, err := sync(t, a, false)
			require.NoError(t, err)
			requests, downloads := len(server.Requests()), server.Downloads()
			if tt.newer {
				server.UpdatedAt = time.Now()
			}

			res, err := sync(t, a, tt.force)

			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, res.Status)
			assert.Equal(t, apptesting.FixtureCards, res.Cards)
			assert.Equal(t, tt.wantRequests, len(server.Requests())-requests)
			assert.Equal(t, tt.wantDownloads, server.Downloads()-downloads)
		})
	}
}

func TestSync_AgeLimitComesFromTheConfig(t *testing.T) {
	a, server, _ := setup(t)
	a.Config().MaxDataAge = 30
	server.UpdatedAt = time.Now().Add(-29 * day)
	_, err := sync(t, a, false)
	require.NoError(t, err)

	res, err := sync(t, a, false)

	require.NoError(t, err)
	assert.Equal(t, app.SyncFresh, res.Status)
	assert.Equal(t, 29, res.AgeDays)
}

// Some people write a huge number to mean "never".
func TestSync_HugeAgeLimit(t *testing.T) {
	a, server, _ := setup(t)
	a.Config().MaxDataAge = math.MaxInt
	server.UpdatedAt = time.Now().Add(-1000 * day)
	_, err := sync(t, a, false)
	require.NoError(t, err)

	res, err := sync(t, a, false)

	require.NoError(t, err)
	assert.Equal(t, app.SyncFresh, res.Status)
}

func TestSync_RepairsADamagedDatabase(t *testing.T) {
	a, _, path := setup(t)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("this is only some text, not a database"), 0o600))

	res, err := sync(t, a, false)

	require.NoError(t, err)
	assert.Equal(t, app.SyncUpdated, res.Status)
}

func TestSync_RepairsHiddenDamage(t *testing.T) {
	a, _, path := setup(t)
	_, err := sync(t, a, false)
	require.NoError(t, err)
	apptesting.DamageDatabase(t, path)

	res, err := sync(t, a, false)

	require.NoError(t, err)
	assert.Equal(t, app.SyncUpdated, res.Status, "not fresh, although the data is new")
}

func TestSync_SkipsAFewBadEntries(t *testing.T) {
	a, server, _ := setup(t)
	server.Lines = append([]string{"{", "{", "{", "{"}, server.Lines...)
	server.AddTokens(400)

	res, err := sync(t, a, false)

	require.NoError(t, err)
	assert.Equal(t, apptesting.FixtureCards, res.Cards)
	assert.Equal(t, 4, res.Skipped)
	require.Len(t, res.SkippedDetails, 3)
	assert.Contains(t, res.SkippedDetails[0], "line 1: ")

	again, err := sync(t, a, false)
	require.NoError(t, err)
	assert.Equal(t, 4, again.Skipped, "the count is kept")
	assert.Empty(t, again.SkippedDetails)
}

func TestSync_FailureKeepsTheOldDatabase(t *testing.T) {
	tests := map[string]struct {
		breakIt func(*apptesting.Scryfall)
		want    string
	}{
		"cut off": {func(s *apptesting.Scryfall) { s.CutOff = true }, "unexpected EOF"},
		"stalled": {func(s *apptesting.Scryfall) { s.Stall = true }, "no data received"},
		"format changed": {func(s *apptesting.Scryfall) {
			for i := range s.Lines {
				s.Lines[i] = strings.ReplaceAll(s.Lines[i], "oracle_id", "rules_id")
			}
		}, "14 of 15 entries could not be read"},
		"no cards": {func(s *apptesting.Scryfall) { s.Lines = nil; s.AddTokens(5) }, "has no cards"},
		"empty":    {func(s *apptesting.Scryfall) { s.Lines = nil }, "has no cards"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a, server, path := setup(t)
			_, err := sync(t, a, false)
			require.NoError(t, err)
			before, err := os.ReadFile(path)
			require.NoError(t, err)
			tt.breakIt(server)

			_, err = sync(t, a, true)

			require.ErrorContains(t, err, tt.want)
			after, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, before, after)
			onlyDatabase(t, path)
		})
	}
}

func TestSync_Canceled(t *testing.T) {
	a, _, path := setup(t)
	_, err := sync(t, a, false)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	p := &progress{onWrite: cancel}

	_, err = a.Sync(ctx, app.SyncOptions{Force: true, Progress: p})

	require.EqualError(t, err, "updating card data: context canceled")
	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, 1, p.stopped)
	onlyDatabase(t, path)
}
