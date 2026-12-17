package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/asphaltbuffet/gomtg/internal/cardstore"
	"github.com/asphaltbuffet/gomtg/internal/config"
	"github.com/asphaltbuffet/gomtg/internal/scryfall"
)

const (
	day = 24 * time.Hour

	// maxSkippedPercent is the share of unreadable entries above which Scryfall has
	// probably changed its format, so the old database is the better one.
	maxSkippedPercent = 1

	// maxSkippedDetails is how many unreadable entries are described.
	maxSkippedDetails = 3

	percent = 100
)

//go:generate stringer -type=SyncStatus -linecomment

// SyncStatus says what a sync did. Its text is part of the JSON output.
type SyncStatus int

// The possible outcomes of a sync: a new database was built, the data is within its
// age limit, or it is past the limit but there is none newer.
const (
	SyncUpdated   SyncStatus = iota + 1 // updated
	SyncFresh                           // fresh
	SyncUnchanged                       // unchanged
)

// MarshalText implements [encoding.TextMarshaler], so that JSON shows the text and
// not the number.
func (s SyncStatus) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

// Progress follows a download. It is told about the data by writing to it.
type Progress interface {
	io.Writer

	// Start is called before the first write, with the number of bytes to expect.
	Start(total int64)

	// Stop is called once after Start, also when the download fails.
	Stop()
}

// SyncOptions controls a sync.
type SyncOptions struct {
	Force    bool // update even if the data is fresh
	Progress Progress
}

// SyncResult describes the card database after a sync.
type SyncResult struct {
	Status    SyncStatus `json:"status"`
	DataDate  time.Time  `json:"data_date"`
	AgeDays   int        `json:"age_days"`
	Cards     int        `json:"cards"`
	Printings int        `json:"printings"`
	Skipped   int        `json:"skipped"`
	Path      string     `json:"path"`

	// SkippedDetails describes the first few entries that this sync skipped.
	SkippedDetails []string `json:"-"`
}

// Sync brings the card database up to date, unless its data is fresh enough.
func (a *App) Sync(ctx context.Context, opts SyncOptions) (*SyncResult, error) {
	path, err := config.DatabasePath()
	if err != nil {
		return nil, err
	}

	var old *cardstore.Info // nil if a new database is needed in any case
	if !opts.Force {
		if old, err = currentInfo(ctx, path); err != nil {
			return nil, err
		}
	}

	if old != nil && !a.isStale(old.DataDate) {
		return newSyncResult(SyncFresh, *old, path), nil
	}

	latest, err := a.source.DefaultCards(ctx)
	if err != nil {
		return nil, fmt.Errorf("checking for new card data: %w", err)
	}

	// The stored date has whole seconds.
	if old != nil && !latest.UpdatedAt.Truncate(time.Second).After(old.DataDate) {
		return newSyncResult(SyncUnchanged, *old, path), nil
	}

	info, details, err := a.rebuild(ctx, path, latest, opts.Progress)
	if ctx.Err() != nil && err != nil {
		// Whatever failed first, it was because of this.
		return nil, fmt.Errorf("updating card data: %w", ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("updating card data: %w", err)
	}

	res := newSyncResult(SyncUpdated, info, path)
	res.SkippedDetails = details

	return res, nil
}

// rebuild downloads file into a new database at path. It also describes the first
// few entries that were skipped.
func (a *App) rebuild(
	ctx context.Context, path string, file scryfall.BulkFile, progress Progress,
) (cardstore.Info, []string, error) {
	b, err := cardstore.Create(ctx, path)
	if err != nil {
		return cardstore.Info{}, nil, err
	}
	defer b.Discard()

	body, err := a.source.Download(ctx, file)
	if err != nil {
		return cardstore.Info{}, nil, err
	}
	defer body.Close()

	progress.Start(file.Size)
	defer progress.Stop()

	r, err := scryfall.NewReader(io.TeeReader(body, progress))
	if err != nil {
		return cardstore.Info{}, nil, err
	}

	skipped, details, err := load(ctx, b, r)
	if err != nil {
		return cardstore.Info{}, nil, err
	}

	info, err := b.Finish(ctx, file.UpdatedAt, skipped)
	if err != nil {
		return cardstore.Info{}, nil, err
	}

	return info, details, nil
}

// load copies every entry from r to b. It returns how many entries were skipped and
// describes the first few.
func load(ctx context.Context, b *cardstore.Builder, r *scryfall.Reader) (int, []string, error) {
	var (
		added, skipped int
		details        []string
	)

	for {
		e, err := r.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if bad, ok := errors.AsType[*scryfall.EntryError](err); ok {
			skipped++
			if len(details) < maxSkippedDetails {
				details = append(details, bad.Error())
			}
			continue
		}
		if err != nil {
			return 0, nil, err
		}

		if err = b.Add(ctx, &e.Card, e.Partial, &e.Printing, e.FlavorNames); err != nil {
			return 0, nil, err
		}
		added++
	}

	if skipped*percent > r.Lines()*maxSkippedPercent {
		return 0, nil, fmt.Errorf(
			"%d of %d entries could not be read, so Scryfall may have changed its format; "+
				"check for a new version of gomtg (first problem: %s)", skipped, r.Lines(), details[0])
	}
	if added == 0 {
		return 0, nil, errors.New("the downloaded file has no cards")
	}

	return skipped, details, nil
}

// currentInfo describes the database at path. It returns nil if there is none that
// can be used.
func currentInfo(ctx context.Context, path string) (*cardstore.Info, error) {
	info, err := checkedInfo(ctx, path)
	if errors.Is(err, cardstore.ErrNoDatabase) {
		return nil, nil //nolint:nilnil // having no database is normal, and nil says so
	}
	if err != nil {
		return nil, err
	}

	return &info, nil
}

// checkedInfo describes the database at path after looking for damage, so that a
// sync never calls a broken database fresh.
func checkedInfo(ctx context.Context, path string) (cardstore.Info, error) {
	store, err := cardstore.Open(ctx, path)
	if err != nil {
		return cardstore.Info{}, err
	}
	defer store.Close()

	if err = store.Check(ctx); err != nil {
		return cardstore.Info{}, err
	}

	return store.Info(), nil
}

func newSyncResult(status SyncStatus, info cardstore.Info, path string) *SyncResult {
	return &SyncResult{
		Status:    status,
		DataDate:  info.DataDate,
		AgeDays:   max(0, int(time.Since(info.DataDate)/day)),
		Cards:     info.Cards,
		Printings: info.Printings,
		Skipped:   info.Skipped,
		Path:      path,
	}
}

// isStale reports whether data from date is older than the max_data_age setting.
// It compares days, because a huge limit does not fit in a Duration.
func (a *App) isStale(date time.Time) bool {
	return time.Since(date).Hours()/day.Hours() > float64(a.cfg.MaxDataAge)
}
