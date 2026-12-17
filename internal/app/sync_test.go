package app_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/app/mocks"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/cardstore"
	"github.com/asphaltbuffet/gomtg/internal/config"
	"github.com/asphaltbuffet/gomtg/internal/scryfall"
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

// setup returns an App whose card database is in a temp folder, the mock it downloads
// from, and the path of the database. The mock fails the test on any call that was not
// expected, and on any expected call that was not made.
func setup(t *testing.T) (*app.App, *mocks.MockCardSource, string) {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)

	source := mocks.NewMockCardSource(t)
	a, err := app.New(config.GetDefaults(), source)
	require.NoError(t, err)

	return a, source, filepath.Join(dir, "gomtg", "cards.db")
}

// expectCheck expects one question for the latest file, which is from date.
func expectCheck(source *mocks.MockCardSource, date time.Time, size int) scryfall.BulkFile {
	file := scryfall.BulkFile{URL: "https://example.com/cards", UpdatedAt: date, Size: int64(size)}
	source.EXPECT().DefaultCards(mock.Anything).Return(file, nil).Once()

	return file
}

// expectDownload expects one check and one download, which returns content.
func expectDownload(source *mocks.MockCardSource, date time.Time, content []byte) {
	file := expectCheck(source, date, len(content))
	source.EXPECT().Download(mock.Anything, file).Return(io.NopCloser(bytes.NewReader(content)), nil).Once()
}

// build fills the database with the fixture, as if it came from date.
func build(t *testing.T, a *app.App, source *mocks.MockCardSource, date time.Time) {
	t.Helper()

	expectDownload(source, date, apptesting.BulkFile(t, apptesting.FixtureLines()))
	res, err := sync(t, a, true)
	require.NoError(t, err)
	require.Equal(t, app.SyncUpdated, res.Status)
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
	a, source, path := setup(t)
	date := time.Now().Add(-time.Hour)
	expectDownload(source, date, apptesting.BulkFile(t, apptesting.FixtureLines()))
	p := &progress{}

	res, err := a.Sync(t.Context(), app.SyncOptions{Progress: p})

	require.NoError(t, err)
	assert.Equal(t, &app.SyncResult{
		Status:   app.SyncUpdated,
		DataDate: date.UTC().Truncate(time.Second),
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
	content := apptesting.BulkFile(t, apptesting.FixtureLines())
	now := time.Now()

	tests := map[string]struct {
		date   time.Time // of the data in the database
		force  bool
		expect func(source *mocks.MockCardSource, date time.Time)
		want   app.SyncStatus
	}{
		"fresh": {
			date:   now.Add(-6 * day),
			expect: func(*mocks.MockCardSource, time.Time) {}, // not even a check
			want:   app.SyncFresh,
		},
		"old": {
			date:   now.Add(-8 * day),
			expect: func(source *mocks.MockCardSource, _ time.Time) { expectDownload(source, now, content) },
			want:   app.SyncUpdated,
		},
		"old, none newer": {
			date:   now.Add(-8 * day),
			expect: func(source *mocks.MockCardSource, date time.Time) { expectCheck(source, date, len(content)) },
			want:   app.SyncUnchanged,
		},
		"fresh but forced": {
			date:   now.Add(-day),
			force:  true,
			expect: func(source *mocks.MockCardSource, date time.Time) { expectDownload(source, date, content) },
			want:   app.SyncUpdated,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a, source, _ := setup(t)
			build(t, a, source, tt.date)
			tt.expect(source, tt.date)

			res, err := sync(t, a, tt.force)

			require.NoError(t, err)
			assert.Equal(t, tt.want, res.Status)
			assert.Equal(t, apptesting.FixtureCards, res.Cards)
		})
	}
}

func TestSync_CheckFails(t *testing.T) {
	a, source, _ := setup(t)
	source.EXPECT().DefaultCards(mock.Anything).Return(scryfall.BulkFile{}, errors.New("no network")).Once()

	_, err := sync(t, a, false)

	require.EqualError(t, err, "checking for new card data: no network")
}

func TestSync_AgeLimitComesFromTheConfig(t *testing.T) {
	a, source, _ := setup(t)
	a.Config().MaxDataAge = 30
	build(t, a, source, time.Now().Add(-29*day))

	res, err := sync(t, a, false)

	require.NoError(t, err)
	assert.Equal(t, app.SyncFresh, res.Status)
	assert.Equal(t, 29, res.AgeDays)
}

// Some people write a huge number to mean "never".
func TestSync_HugeAgeLimit(t *testing.T) {
	a, source, _ := setup(t)
	a.Config().MaxDataAge = math.MaxInt
	build(t, a, source, time.Now().Add(-1000*day))

	res, err := sync(t, a, false)

	require.NoError(t, err)
	assert.Equal(t, app.SyncFresh, res.Status)
}

func TestSync_RepairsADamagedDatabase(t *testing.T) {
	a, source, path := setup(t)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("this is only some text, not a database"), 0o600))
	expectDownload(source, time.Now(), apptesting.BulkFile(t, apptesting.FixtureLines()))

	res, err := sync(t, a, false)

	require.NoError(t, err)
	assert.Equal(t, app.SyncUpdated, res.Status)
}

func TestSync_RepairsHiddenDamage(t *testing.T) {
	a, source, path := setup(t)
	build(t, a, source, time.Now())
	apptesting.DamageDatabase(t, path)
	expectDownload(source, time.Now(), apptesting.BulkFile(t, apptesting.FixtureLines()))

	res, err := sync(t, a, false)

	require.NoError(t, err)
	assert.Equal(t, app.SyncUpdated, res.Status, "not fresh, although the data is new")
}

func TestSync_SkipsAFewBadEntries(t *testing.T) {
	a, source, _ := setup(t)
	lines := slices.Concat([]string{"{", "{", "{", "{"}, apptesting.FixtureLines(), apptesting.Tokens(400))
	expectDownload(source, time.Now(), apptesting.BulkFile(t, lines))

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
	content := apptesting.BulkFile(t, apptesting.FixtureLines())
	half := bytes.NewReader(content[:len(content)/2])
	changed := strings.ReplaceAll(strings.Join(apptesting.FixtureLines(), "\n"), "oracle_id", "rules_id")

	tests := map[string]struct {
		download io.Reader
		want     string
	}{
		"cut off": {half, "unexpected EOF"},
		"stalled": {iotest.ErrReader(errors.New("no data received")), "no data received"},
		"format changed": {
			bytes.NewReader(apptesting.BulkFile(t, []string{changed})),
			"14 of 15 entries could not be read",
		},
		"no cards": {bytes.NewReader(apptesting.BulkFile(t, apptesting.Tokens(5))), "has no cards"},
		"empty":    {bytes.NewReader(apptesting.BulkFile(t, nil)), "has no cards"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a, source, path := setup(t)
			build(t, a, source, time.Now())
			before, err := os.ReadFile(path)
			require.NoError(t, err)
			file := expectCheck(source, time.Now(), len(content))
			source.EXPECT().Download(mock.Anything, file).Return(io.NopCloser(tt.download), nil).Once()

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
	a, source, path := setup(t)
	build(t, a, source, time.Now())
	expectDownload(source, time.Now(), apptesting.BulkFile(t, apptesting.FixtureLines()))

	ctx, cancel := context.WithCancel(t.Context())
	p := &progress{onWrite: cancel}

	_, err := a.Sync(ctx, app.SyncOptions{Force: true, Progress: p})

	require.EqualError(t, err, "updating card data: context canceled")
	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, 1, p.stopped)
	onlyDatabase(t, path)
}
