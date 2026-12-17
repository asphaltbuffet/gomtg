package cardstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/asphaltbuffet/gomtg/internal/card"
)

// schemaVersion is stored in every database. Raise it whenever schema.sql,
// finish.sql, or the meaning of a column changes: older databases are then
// rebuilt instead of being read wrongly.
const schemaVersion = 1

// keywordSeparator goes between keywords in a column. No keyword contains it.
const keywordSeparator = "\n"

var (
	// ErrNoDatabase reports that there is no database this version of gomtg can
	// use: it is missing, damaged, or has another schema version.
	ErrNoDatabase = errors.New("no usable card database")

	// ErrNotFound reports that no Card has the given name.
	ErrNotFound = errors.New("no such card")
)

// Info describes the contents of a database.
type Info struct {
	DataDate  time.Time // when Scryfall made the file
	Cards     int
	Printings int
	Skipped   int // entries that could not be read
}

// Store reads Cards from a finished database.
type Store struct {
	db   *sql.DB
	info Info
}

// Open opens the database at path for reading. The error wraps [ErrNoDatabase] if
// a new one has to be built.
func Open(ctx context.Context, path string) (*Store, error) {
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s does not exist", ErrNoDatabase, path)
		}
		return nil, fmt.Errorf("opening card database: %w", err)
	}

	db, err := openDB(path, "mode=ro")
	if err != nil {
		return nil, err
	}

	info, err := readInfo(ctx, db)
	if err != nil {
		_ = db.Close()
		if isOutOfReach(ctx, err) {
			return nil, fmt.Errorf("opening card database %s: %w", path, err)
		}
		return nil, fmt.Errorf("%w: %s: %w", ErrNoDatabase, path, err)
	}

	return &Store{db: db, info: info}, nil
}

// Check looks for damage in the whole database, which [Open] does not. The error
// wraps [ErrNoDatabase] if there is any.
func (s *Store) Check(ctx context.Context) error {
	var result string

	err := s.db.QueryRowContext(ctx, "PRAGMA quick_check(1)").Scan(&result)
	if err != nil && isOutOfReach(ctx, err) {
		return fmt.Errorf("checking card database: %w", err)
	}
	if err != nil {
		return fmt.Errorf("%w: it is damaged: %w", ErrNoDatabase, err)
	}
	if result != "ok" {
		return fmt.Errorf("%w: it is damaged: %s", ErrNoDatabase, result)
	}

	return nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// Info returns the size and date of the data.
func (s *Store) Info() Info { return s.info }

// Find returns the Card with the given full, front-face, or flavor name. See
// [card.NameKey] for the differences in spelling that are ignored. The error wraps
// [ErrNotFound] if there is no such Card.
func (s *Store) Find(ctx context.Context, name string) (*card.Card, error) {
	var (
		c        card.Card
		keywords string
	)

	err := s.db.QueryRowContext(ctx, `
		SELECT c.id, c.name, c.layout, c.mana_value, c.color_identity, c.produced_mana, c.keywords, c.game_changer
		FROM names AS n
		INNER JOIN cards AS c ON c.id = n.card_id
		WHERE n.key = ?`, card.NameKey(name)).
		Scan(&c.ID, &c.Name, &c.Layout, &c.ManaValue, &c.ColorIdentity, &c.ProducedMana, &keywords, &c.GameChanger)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %q", ErrNotFound, name)
	}
	if err != nil {
		return nil, fmt.Errorf("looking up %q: %w", name, err)
	}

	if keywords != "" {
		c.Keywords = strings.Split(keywords, keywordSeparator)
	}
	if c.Faces, err = s.faces(ctx, c.ID); err != nil {
		return nil, fmt.Errorf("looking up the faces of %q: %w", name, err)
	}
	if c.Legalities, err = s.legalities(ctx, c.ID); err != nil {
		return nil, fmt.Errorf("looking up the legality of %q: %w", name, err)
	}

	return &c, nil
}

// Printings returns every Printing of the Card with the given ID, oldest first.
func (s *Store) Printings(ctx context.Context, cardID string) ([]card.Printing, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, card_id, set_code, collector_number, released, border_color, digital_only, oversized,
			usd, usd_foil, usd_etched, eur, eur_foil
		FROM printings
		WHERE card_id = ?
		ORDER BY released, set_code, CAST(collector_number AS INTEGER), collector_number`, cardID)
	if err != nil {
		return nil, fmt.Errorf("looking up printings: %w", err)
	}
	defer rows.Close()

	var out []card.Printing
	for rows.Next() {
		var (
			p                card.Printing
			released, border string
		)
		err = rows.Scan(&p.ID, &p.CardID, &p.Set, &p.CollectorNumber, &released, &border,
			&p.DigitalOnly, &p.Oversized,
			&p.Prices.USD, &p.Prices.USDFoil, &p.Prices.USDEtched, &p.Prices.EUR, &p.Prices.EURFoil)
		if err != nil {
			return nil, fmt.Errorf("reading a printing: %w", err)
		}
		if p.Released, err = time.Parse(time.DateOnly, released); err != nil {
			return nil, fmt.Errorf("reading a release date: %w", err)
		}
		p.BorderColor = card.ParseBorderColor(border)
		out = append(out, p)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("reading printings: %w", err)
	}

	return out, nil
}

func (s *Store) faces(ctx context.Context, cardID string) ([]card.Face, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT name, mana_cost, type_line, rules_text, power, toughness
		FROM faces
		WHERE card_id = ?
		ORDER BY position`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []card.Face
	for rows.Next() {
		var f card.Face
		if err = rows.Scan(&f.Name, &f.ManaCost, &f.TypeLine, &f.RulesText, &f.Power, &f.Toughness); err != nil {
			return nil, err
		}
		out = append(out, f)
	}

	return out, rows.Err()
}

func (s *Store) legalities(ctx context.Context, cardID string) (map[string]card.Legality, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT format, status FROM legalities WHERE card_id = ?", cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string]card.Legality)
	for rows.Next() {
		var format, status string
		if err = rows.Scan(&format, &status); err != nil {
			return nil, err
		}
		if out[format], err = card.ParseLegality(status); err != nil {
			return nil, err
		}
	}

	return out, rows.Err()
}

// readInfo checks the schema version and reads the details stored with the data.
func readInfo(ctx context.Context, db *sql.DB) (Info, error) {
	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return Info{}, fmt.Errorf("reading schema version: %w", err)
	}
	if version != schemaVersion {
		return Info{}, fmt.Errorf("%w: schema version is %d, not %d", ErrNoDatabase, version, schemaVersion)
	}

	var (
		info Info
		date string
	)
	err := db.QueryRowContext(ctx, "SELECT data_date, cards, printings, skipped FROM info").
		Scan(&date, &info.Cards, &info.Printings, &info.Skipped)
	if err != nil {
		return Info{}, fmt.Errorf("reading details: %w", err)
	}

	info.DataDate, err = time.Parse(time.RFC3339, date)
	if err != nil {
		return Info{}, fmt.Errorf("reading data date: %w", err)
	}

	return info, nil
}

// openDB opens the SQLite file at path. The options are added to its address.
func openDB(path, options string) (*sql.DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("finding card database: %w", err)
	}

	// An address, not a plain path, so that a "?" or "#" in a folder name is safe.
	// On Windows the path needs a slash before the drive letter.
	name := filepath.ToSlash(abs)
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}

	db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: name, RawQuery: options}).String())
	if err != nil {
		return nil, fmt.Errorf("opening card database: %w", err)
	}
	db.SetMaxOpenConns(1)

	return db, nil
}

// isOutOfReach reports whether err says nothing about the state of the database: the
// user stopped the command, or the file could not be read just now. Every other error
// means that the file does not hold what a finished database holds.
func isOutOfReach(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return true
	}

	e, ok := errors.AsType[*sqlite.Error](err)
	if !ok {
		return false
	}

	const primary = 0xff // the low byte; the rest adds detail

	switch e.Code() & primary {
	case sqlite3.SQLITE_PERM, sqlite3.SQLITE_BUSY, sqlite3.SQLITE_LOCKED, sqlite3.SQLITE_NOMEM,
		sqlite3.SQLITE_INTERRUPT, sqlite3.SQLITE_IOERR, sqlite3.SQLITE_CANTOPEN, sqlite3.SQLITE_AUTH:
		return true
	}

	return false
}
