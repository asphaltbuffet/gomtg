package scryfall

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/goccy/go-json"
)

const (
	// DefaultURL is the address of Scryfall's API.
	DefaultURL = "https://api.scryfall.com"

	// DefaultStallTimeout is how long a request may go without receiving anything.
	DefaultStallTimeout = 30 * time.Second

	defaultCards = "default_cards"
)

var errStalled = errors.New("no data received")

// Client downloads bulk data from Scryfall.
type Client struct {
	BaseURL      string
	UserAgent    string
	StallTimeout time.Duration
}

// BulkFile describes the latest version of a bulk data file.
type BulkFile struct {
	Type      string    `json:"type"`
	UpdatedAt time.Time `json:"updated_at"`
	URL       string    `json:"jsonl_download_uri"`
	Size      int64     `json:"compressed_size"`
}

// NewClient returns a client for Scryfall that identifies itself as gomtg and
// the given version, and says nothing about the user.
func NewClient(version string) *Client {
	return &Client{
		BaseURL:      DefaultURL,
		UserAgent:    "gomtg/" + version,
		StallTimeout: DefaultStallTimeout,
	}
}

// DefaultCards looks up the latest file with every Printing in English, or in
// its own language if it has no English version.
func (c *Client) DefaultCards(ctx context.Context) (BulkFile, error) {
	body, err := c.get(ctx, c.BaseURL+"/bulk-data")
	if err != nil {
		return BulkFile{}, err
	}
	defer body.Close()

	var list struct {
		Data []BulkFile `json:"data"`
	}
	if err = json.NewDecoder(body).Decode(&list); err != nil {
		return BulkFile{}, fmt.Errorf("reading the list of bulk files: %w", err)
	}

	for _, f := range list.Data {
		if f.Type != defaultCards {
			continue
		}
		if f.URL == "" || f.UpdatedAt.IsZero() {
			return BulkFile{}, fmt.Errorf("the entry for %s has no download address or date", defaultCards)
		}
		return f, nil
	}

	return BulkFile{}, fmt.Errorf("the list of bulk files has no %s", defaultCards)
}

// Download starts downloading f. The caller reads the compressed file from the
// result and must close it.
func (c *Client) Download(ctx context.Context, f BulkFile) (io.ReadCloser, error) {
	return c.get(ctx, f.URL)
}

func (c *Client) get(ctx context.Context, url string) (io.ReadCloser, error) {
	ctx, cancel := context.WithCancelCause(ctx)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		cancel(nil)
		return nil, fmt.Errorf("preparing request: %w", err)
	}
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Accept", "*/*")

	b := &body{ctx: ctx, cancel: cancel, stall: c.StallTimeout}

	stop := b.watch()
	resp, err := http.DefaultClient.Do(req)
	stop()

	if err != nil {
		err = b.explain(err)
		cancel(nil)
		return nil, fmt.Errorf("contacting Scryfall: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		cancel(nil)
		return nil, fmt.Errorf("scryfall answered %s for %s", resp.Status, url)
	}

	b.body = resp.Body

	return b, nil
}

// body is a response body that gives up when no data arrives for a while. Time
// the caller spends between reads does not count.
type body struct {
	ctx    context.Context //nolint:containedctx // belongs to the one request that this body is part of
	cancel context.CancelCauseFunc
	body   io.ReadCloser
	stall  time.Duration
}

// Read implements [io.Reader].
func (b *body) Read(p []byte) (int, error) {
	stop := b.watch()
	n, err := b.body.Read(p)
	stop()

	if err != nil && !errors.Is(err, io.EOF) {
		err = b.explain(err)
	}

	return n, err //nolint:wrapcheck // readers depend on seeing io.EOF unchanged
}

// Close implements [io.Closer].
func (b *body) Close() error {
	defer b.cancel(nil)

	return b.body.Close()
}

// watch cancels the request unless the returned function is called in time.
func (b *body) watch() func() bool {
	return time.AfterFunc(b.stall, func() {
		b.cancel(fmt.Errorf("%w for %s", errStalled, b.stall))
	}).Stop
}

// explain replaces the vague error of a canceled request with its cause.
func (b *body) explain(err error) error {
	if cause := context.Cause(b.ctx); cause != nil {
		return cause
	}

	return err
}
