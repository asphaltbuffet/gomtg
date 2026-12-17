package cardstore

import (
	"context"
	"database/sql"
	_ "embed" // for the SQL files
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/asphaltbuffet/gomtg/internal/card"
)

const (
	tempPattern = "cards-*.tmp"

	// staleAfter is the age at which a temporary file must be left over from a
	// sync that was killed, and not from one that is still running.
	staleAfter = 24 * time.Hour

	dirMode = 0o700
)

//go:embed schema.sql
var schemaSQL string

//go:embed finish.sql
var finishSQL string

// Builder fills a new database in a temporary file. The database at the final path
// is not touched until [Builder.Finish] has succeeded.
type Builder struct {
	path string
	temp string
	db   *sql.DB
	tx   *sql.Tx
	ins  inserts

	// cards holds the ID of every Card added so far, and whether its data was
	// only partial.
	cards     map[string]bool
	printings map[string]struct{}
}

type inserts struct {
	card, face, legality, printing, name *sql.Stmt
}

// Create starts a new database that will end up at path. Call [Builder.Discard]
// when done, whether or not it was finished.
func Create(ctx context.Context, path string) (*Builder, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return nil, fmt.Errorf("creating card database folder: %w", err)
	}
	removeStale(dir)

	f, err := os.CreateTemp(dir, tempPattern)
	if err != nil {
		return nil, fmt.Errorf("creating card database: %w", err)
	}
	if err = f.Close(); err != nil {
		return nil, fmt.Errorf("creating card database: %w", err)
	}

	b := &Builder{
		path:      path,
		temp:      f.Name(),
		cards:     make(map[string]bool),
		printings: make(map[string]struct{}),
	}

	if err = b.start(ctx); err != nil {
		b.Discard()
		return nil, fmt.Errorf("creating card database: %w", err)
	}

	return b, nil
}

// Add stores p and, unless it is already there, its Card c. Data marked partial is
// replaced when the same Card is added with complete data.
func (b *Builder) Add(ctx context.Context, c *card.Card, partial bool, p *card.Printing, flavorNames []string) error {
	if wasPartial, ok := b.cards[c.ID]; !ok || (wasPartial && !partial) {
		if err := b.addCard(ctx, c); err != nil {
			return fmt.Errorf("storing %q: %w", c.Name, err)
		}
		b.cards[c.ID] = partial
	}

	for _, name := range flavorNames {
		if err := b.addName(ctx, c.ID, name, true); err != nil {
			return fmt.Errorf("storing the name %q: %w", name, err)
		}
	}

	_, err := b.ins.printing.ExecContext(ctx, p.ID, p.CardID, p.Set, p.CollectorNumber,
		p.Released.Format(time.DateOnly), p.BorderColor.String(),
		p.DigitalOnly, p.Oversized,
		p.Prices.USD, p.Prices.USDFoil, p.Prices.USDEtched, p.Prices.EUR, p.Prices.EURFoil)
	if err != nil {
		return fmt.Errorf("storing printing %s %s of %q: %w", p.Set, p.CollectorNumber, c.Name, err)
	}
	b.printings[p.ID] = struct{}{}

	return nil
}

// Finish completes the database and moves it to its final path, replacing the one
// that was there. It returns the details that were stored with it.
func (b *Builder) Finish(ctx context.Context, dataDate time.Time, skipped int) (Info, error) {
	info := Info{
		DataDate:  dataDate.UTC().Truncate(time.Second),
		Cards:     len(b.cards),
		Printings: len(b.printings),
		Skipped:   skipped,
	}

	_, err := b.tx.ExecContext(ctx, "INSERT INTO info (data_date, cards, printings, skipped) VALUES (?, ?, ?, ?)",
		info.DataDate.Format(time.RFC3339), info.Cards, info.Printings, info.Skipped)
	if err != nil {
		return Info{}, fmt.Errorf("storing card database details: %w", err)
	}
	if _, err = b.tx.ExecContext(ctx, finishSQL); err != nil {
		return Info{}, fmt.Errorf("indexing card database: %w", err)
	}
	if err = b.tx.Commit(); err != nil {
		return Info{}, fmt.Errorf("saving card database: %w", err)
	}
	if err = b.db.Close(); err != nil {
		return Info{}, fmt.Errorf("closing card database: %w", err)
	}
	if err = flush(b.temp); err != nil {
		return Info{}, fmt.Errorf("saving card database: %w", err)
	}
	if err = os.Rename(b.temp, b.path); err != nil {
		return Info{}, fmt.Errorf("replacing card database (if another gomtg is using it, try again): %w", err)
	}

	return info, nil
}

// Discard deletes the temporary file. After a successful Finish it does nothing.
func (b *Builder) Discard() {
	if b.tx != nil {
		_ = b.tx.Rollback()
	}
	if b.db != nil {
		_ = b.db.Close()
	}
	_ = os.Remove(b.temp)
}

// start creates the tables and prepares the inserts. Everything happens in one
// transaction, and without a journal, because an unfinished file is thrown away.
func (b *Builder) start(ctx context.Context) error {
	var err error

	b.db, err = openDB(b.temp, "_pragma=journal_mode(OFF)&_pragma=synchronous(OFF)")
	if err != nil {
		return err
	}
	if _, err = b.db.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)); err != nil {
		return err
	}
	if b.tx, err = b.db.BeginTx(ctx, nil); err != nil {
		return err
	}
	if _, err = b.tx.ExecContext(ctx, schemaSQL); err != nil {
		return err
	}

	for _, s := range []struct {
		to    **sql.Stmt
		query string
	}{
		{&b.ins.card, "INSERT OR REPLACE INTO cards VALUES (?, ?, ?, ?, ?, ?, ?, ?)"},
		{&b.ins.face, "INSERT OR REPLACE INTO faces VALUES (?, ?, ?, ?, ?, ?, ?, ?)"},
		{&b.ins.legality, "INSERT OR REPLACE INTO legalities VALUES (?, ?, ?)"},
		{&b.ins.printing, "INSERT OR REPLACE INTO printings VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"},
		{&b.ins.name, "INSERT OR IGNORE INTO names VALUES (?, ?, ?)"},
	} {
		//nolint:sqlclosecheck // closed with the transaction
		*s.to, err = b.tx.PrepareContext(ctx, s.query)
		if err != nil {
			return err
		}
	}

	return nil
}

func (b *Builder) addCard(ctx context.Context, c *card.Card) error {
	if len(c.Faces) == 0 {
		return errors.New("the card has no faces")
	}

	_, err := b.ins.card.ExecContext(ctx, c.ID, c.Name, c.Layout, c.ManaValue, c.ColorIdentity, c.ProducedMana,
		strings.Join(c.Keywords, keywordSeparator), c.GameChanger)
	if err != nil {
		return err
	}

	for i, f := range c.Faces {
		_, err = b.ins.face.ExecContext(ctx, c.ID, i, f.Name, f.ManaCost, f.TypeLine, f.RulesText, f.Power, f.Toughness)
		if err != nil {
			return err
		}
	}

	for format, status := range c.Legalities {
		if _, err = b.ins.legality.ExecContext(ctx, c.ID, format, status.String()); err != nil {
			return err
		}
	}

	for _, name := range []string{c.Name, c.Faces[0].Name} {
		if err = b.addName(ctx, c.ID, name, false); err != nil {
			return err
		}
	}

	return nil
}

func (b *Builder) addName(ctx context.Context, cardID, name string, flavor bool) error {
	_, err := b.ins.name.ExecContext(ctx, card.NameKey(name), cardID, flavor)

	return err
}

// flush makes sure that the file's contents have reached the disk, so that a power
// failure just after the rename cannot leave an incomplete database in place.
func flush(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}

	return errors.Join(f.Sync(), f.Close())
}

// removeStale deletes temporary files that a killed sync left behind. Failing to do
// so must not stop the new sync.
func removeStale(dir string) {
	paths, _ := filepath.Glob(filepath.Join(dir, tempPattern))

	for _, path := range paths {
		if st, err := os.Stat(path); err == nil && time.Since(st.ModTime()) > staleAfter {
			_ = os.Remove(path)
		}
	}
}
