package cardstore_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/cardstore"
)

var dataDate = time.Date(2026, time.December, 16, 22, 6, 39, 315_000_000, time.UTC)

// entry is what one call to Builder.Add stores.
type entry struct {
	card     card.Card
	partial  bool
	printing card.Printing
	flavor   []string
}

// newEntry returns a Card with one face, and a Printing of it.
func newEntry(id, name, released, number string) entry {
	date, err := time.Parse(time.DateOnly, released)
	if err != nil {
		panic(err)
	}

	return entry{
		card: card.Card{ID: id, Name: name, Faces: []card.Face{{Name: name}}},
		printing: card.Printing{
			ID: id + released + number, CardID: id, Set: "tst", CollectorNumber: number, Released: date,
		},
	}
}

func (e entry) legal() entry {
	e.card.Legalities = map[string]card.Legality{"vintage": card.Restricted}
	return e
}

// build creates a database holding entries and returns its path.
func build(t *testing.T, entries ...entry) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "what?#", "cards.db") // a folder name that is unsafe in an address
	b, err := cardstore.Create(t.Context(), path)
	require.NoError(t, err)
	defer b.Discard()

	for _, e := range entries {
		require.NoError(t, b.Add(t.Context(), &e.card, e.partial, &e.printing, e.flavor))
	}
	_, err = b.Finish(t.Context(), dataDate, 2)
	require.NoError(t, err)

	return path
}

func open(t *testing.T, path string) *cardstore.Store {
	t.Helper()

	s, err := cardstore.Open(t.Context(), path)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, s.Close()) })

	return s
}

func TestStore_ReturnsWhatWasStored(t *testing.T) {
	usd, foil := card.Cents(517), card.Cents(0)
	want := entry{
		card: card.Card{
			ID: "c1", Name: "Witch Enchanter // Witch-Blessed Meadow", Layout: "modal_dfc", ManaValue: 4.5,
			ColorIdentity: "W", ProducedMana: "CW", Keywords: []string{"Flying", "First strike"}, GameChanger: true,
			Legalities: map[string]card.Legality{"modern": card.Legal, "commander": card.Banned},
			Faces: []card.Face{
				{
					Name: "Witch Enchanter", ManaCost: "{3}{W}", TypeLine: "Creature", RulesText: "a\nb",
					Power: "*", Toughness: "2",
				},
				{Name: "Witch-Blessed Meadow", TypeLine: "Land"},
			},
		},
		printing: card.Printing{
			ID: "p1", CardID: "c1", Set: "mh3", CollectorNumber: "239a",
			Released:    time.Date(2024, time.June, 14, 0, 0, 0, 0, time.UTC),
			BorderColor: card.BorderGold, DigitalOnly: true, Oversized: true,
			Prices: card.Prices{USD: &usd, USDFoil: &foil},
		},
	}
	s := open(t, build(t, want))

	got, err := s.Find(t.Context(), "witch enchanter")
	require.NoError(t, err)
	assert.Equal(t, &want.card, got)

	printings, err := s.Printings(t.Context(), "c1")
	require.NoError(t, err)
	assert.Equal(t, []card.Printing{want.printing}, printings, "an unknown price is not zero")

	assert.Equal(t, cardstore.Info{
		DataDate: dataDate.Truncate(time.Second), Cards: 1, Printings: 1, Skipped: 2,
	}, s.Info())
}

func TestStore_Find(t *testing.T) {
	double := newEntry("c1", "Front // Back", "2020-01-01", "1")
	double.card.Faces = []card.Face{{Name: "Front"}, {Name: "Back"}}
	flavored := newEntry("c2", "Tinybones", "2020-01-01", "2")
	flavored.flavor = []string{"Benny"}
	s := open(t, build(t, double, flavored))

	for name, want := range map[string]string{
		"front // back": "c1", "Front/Back": "c1", "FRONT": "c1", "Tinybones": "c2", "benny": "c2",
	} {
		c, err := s.Find(t.Context(), name)
		require.NoError(t, err, name)
		assert.Equal(t, want, c.ID, name)
	}

	for _, name := range []string{"Back", "Tinybone", ""} {
		_, err := s.Find(t.Context(), name)
		require.ErrorIs(t, err, cardstore.ErrNotFound, name)
	}
}

func TestStore_SharedName(t *testing.T) {
	tests := map[string][]entry{ // the Card called "want" must be found
		"legal beats older": {
			newEntry("old", "Same", "1999-01-01", "1"),
			newEntry("want", "Same", "2024-01-01", "9").legal(),
		},
		"older beats lower number": {
			newEntry("new", "Same", "2024-01-01", "1"),
			newEntry("want", "Same", "1999-01-01", "9"),
		},
		"earliest of several printings": {
			newEntry("want", "Same", "2024-01-01", "9"),
			newEntry("other", "Same", "2010-01-01", "1"),
			newEntry("want", "Same", "1999-01-01", "9"),
		},
		"lower number, not first in the alphabet": {
			newEntry("ten", "Same", "2017-01-01", "10"),
			newEntry("want", "Same", "2017-01-01", "9"),
		},
		"letter after the number": {
			newEntry("b", "Same", "2017-01-01", "147b"),
			newEntry("want", "Same", "2017-01-01", "147a"),
		},
	}

	for name, entries := range tests {
		t.Run(name, func(t *testing.T) {
			c, err := open(t, build(t, entries...)).Find(t.Context(), "Same")

			require.NoError(t, err)
			assert.Equal(t, "want", c.ID)
		})
	}
}

func TestStore_RealNameBeatsFlavorName(t *testing.T) {
	flavored := newEntry("flavored", "Old Card", "1999-01-01", "1").legal()
	flavored.flavor = []string{"New Card"}
	named := newEntry("named", "New Card", "2024-01-01", "9")

	c, err := open(t, build(t, flavored, named)).Find(t.Context(), "New Card")

	require.NoError(t, err)
	assert.Equal(t, "named", c.ID, "even though the other one is older and legal")
}

func TestBuilder_CompleteDataWins(t *testing.T) {
	complete := newEntry("c1", "Command Tower", "2011-01-01", "1")
	complete.card.ProducedMana = "BGRUW"
	partial := newEntry("c1", "Command Tower", "2023-01-01", "2")
	partial.partial = true

	for name, entries := range map[string][]entry{
		"partial first": {partial, complete},
		"partial last":  {complete, partial},
	} {
		t.Run(name, func(t *testing.T) {
			s := open(t, build(t, entries...))

			c, err := s.Find(t.Context(), "Command Tower")
			require.NoError(t, err)
			assert.Equal(t, "BGRUW", c.ProducedMana)

			printings, err := s.Printings(t.Context(), "c1")
			require.NoError(t, err)
			assert.Len(t, printings, 2)
			assert.Equal(t, 1, s.Info().Cards)
		})
	}
}

// The same Printing twice must not stop a sync.
func TestBuilder_RepeatedPrinting(t *testing.T) {
	e := newEntry("c1", "Sol Ring", "1993-01-01", "1")

	assert.Equal(t, 1, open(t, build(t, e, e)).Info().Printings)
}

func TestBuilder_OldDatabaseStaysUntilFinished(t *testing.T) {
	path := build(t, newEntry("old", "Old", "1993-01-01", "1"))

	b, err := cardstore.Create(t.Context(), path)
	require.NoError(t, err)
	e := newEntry("new", "New", "2024-01-01", "1")
	require.NoError(t, b.Add(t.Context(), &e.card, false, &e.printing, nil))

	_, err = open(t, path).Find(t.Context(), "Old")
	require.NoError(t, err)

	b.Discard()
	files, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	assert.Len(t, files, 1, "only the old database is left")
}

func TestBuilder_DeletesOnlyOldLeftovers(t *testing.T) {
	dir := t.TempDir()
	stale, recent := filepath.Join(dir, "cards-1.tmp"), filepath.Join(dir, "cards-2.tmp")
	for _, path := range []string{stale, recent} {
		require.NoError(t, os.WriteFile(path, nil, 0o600))
	}
	twoDaysAgo := time.Now().Add(-48 * time.Hour)
	require.NoError(t, os.Chtimes(stale, twoDaysAgo, twoDaysAgo))

	b, err := cardstore.Create(t.Context(), filepath.Join(dir, "cards.db"))
	require.NoError(t, err)
	b.Discard()

	assert.NoFileExists(t, stale)
	assert.FileExists(t, recent, "it may belong to a sync that is still running")
}

func TestOpen_NoUsableDatabase(t *testing.T) {
	tests := map[string]func(t *testing.T, path string){
		"missing": func(t *testing.T, path string) {
			t.Helper()
			require.NoError(t, os.Remove(path))
		},
		"empty": func(t *testing.T, path string) {
			t.Helper()
			require.NoError(t, os.Truncate(path, 0))
		},
		"not a database": func(t *testing.T, path string) {
			t.Helper()
			require.NoError(t, os.WriteFile(path, []byte("this is only some text, not a database"), 0o600))
		},
		"cut short": func(t *testing.T, path string) {
			t.Helper()
			require.NoError(t, os.Truncate(path, 5000))
		},
		"other schema version": func(t *testing.T, path string) {
			t.Helper()
			execute(t, path, "PRAGMA user_version = 9999")
		},
		"no details": func(t *testing.T, path string) {
			t.Helper()
			execute(t, path, "DELETE FROM info")
		},
		"no table for the details": func(t *testing.T, path string) {
			t.Helper()
			execute(t, path, "DROP TABLE info")
		},
		"unreadable date": func(t *testing.T, path string) {
			t.Helper()
			execute(t, path, "UPDATE info SET data_date = 'soon'")
		},
	}

	for name, damage := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "cards.db")
			require.NoError(t, os.Rename(build(t, newEntry("c1", "Sol Ring", "1993-01-01", "1")), path))
			damage(t, path)

			_, err := cardstore.Open(t.Context(), path)

			require.ErrorIs(t, err, cardstore.ErrNoDatabase)
		})
	}
}

// Damage to pages that Open does not read is found by Check.
func TestStore_Check(t *testing.T) {
	path := build(t, newEntry("c1", "Sol Ring", "1993-01-01", "1"))
	require.NoError(t, open(t, path).Check(t.Context()))

	apptesting.DamageDatabase(t, path)

	require.ErrorIs(t, open(t, path).Check(t.Context()), cardstore.ErrNoDatabase)
}

// execute runs a statement on the database at path.
func execute(t *testing.T, path, statement string) {
	t.Helper()

	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	defer db.Close()

	_, err = db.ExecContext(t.Context(), statement)
	require.NoError(t, err)
}

func TestOpen_CanceledIsNotAMissingDatabase(t *testing.T) {
	path := build(t, newEntry("c1", "Sol Ring", "1993-01-01", "1"))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := cardstore.Open(ctx, path)

	require.ErrorIs(t, err, context.Canceled)
	assert.NotErrorIs(t, err, cardstore.ErrNoDatabase)
}
