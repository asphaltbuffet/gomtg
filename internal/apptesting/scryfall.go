package apptesting

import (
	"bytes"
	"compress/gzip"
	_ "embed" // for the fixture
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/gomtg/internal/scryfall"
)

// The number of Cards and Printings in the fixture.
const (
	FixtureCards     = 12
	FixturePrintings = 14
)

// fixture holds real entries from Scryfall, cut down to the fields gomtg reads. It
// covers a reversible card, a split card, a land on the back of a spell, a token,
// shared names, a flavor name, and a price for etched foil only.
//
//go:embed testdata/default_cards.jsonl
var fixture string

const (
	listPath = "/bulk-data"
	filePath = "/default-cards.jsonl.gz"

	// stallTimeout is short, so that a test of a stalled download is quick.
	stallTimeout = 200 * time.Millisecond
)

// Scryfall is a stand-in for Scryfall's servers. Set its fields before the request
// they should affect.
type Scryfall struct {
	Lines     []string  // the bulk file; the fixture unless changed
	UpdatedAt time.Time // the date of the bulk file; an hour ago unless changed
	CutOff    bool      // send only half of the file
	Stall     bool      // send half of the file, and then nothing more

	server *httptest.Server

	mu       sync.Mutex
	requests []*http.Request
}

// NewScryfall starts a stand-in that serves the fixture until the test ends.
func NewScryfall(t *testing.T) *Scryfall {
	t.Helper()

	s := &Scryfall{
		Lines:     strings.Split(strings.TrimSpace(fixture), "\n"),
		UpdatedAt: time.Now().Add(-time.Hour),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+listPath, func(w http.ResponseWriter, r *http.Request) {
		s.record(r)
		assert.NoError(t, json.NewEncoder(w).Encode(map[string][]scryfall.BulkFile{"data": {
			{Type: "oracle_cards", URL: s.server.URL + "/wrong", UpdatedAt: time.Now()},
			{Type: "default_cards", URL: s.server.URL + filePath, UpdatedAt: s.UpdatedAt, Size: int64(len(s.file(t)))},
		}}))
	})
	mux.HandleFunc("GET "+filePath, func(w http.ResponseWriter, r *http.Request) {
		s.record(r)
		s.send(w, r, s.file(t))
	})

	s.server = httptest.NewServer(mux)
	t.Cleanup(s.server.Close)

	return s
}

// Client returns a client that talks to s.
func (s *Scryfall) Client() *scryfall.Client {
	client := scryfall.NewClient("test")
	client.BaseURL = s.server.URL
	client.StallTimeout = stallTimeout

	return client
}

// Requests returns the requests received so far.
func (s *Scryfall) Requests() []*http.Request {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]*http.Request(nil), s.requests...)
}

// Downloads returns how often the bulk file was requested.
func (s *Scryfall) Downloads() int {
	n := 0
	for _, r := range s.Requests() {
		if r.URL.Path == filePath {
			n++
		}
	}

	return n
}

// AddTokens appends n tokens, so that one bad line is a small share of the file.
func (s *Scryfall) AddTokens(n int) {
	for range n {
		s.Lines = append(s.Lines, `{"layout":"token","name":"Soldier"}`)
	}
}

func (s *Scryfall) record(r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.requests = append(s.requests, r)
}

func (s *Scryfall) send(w http.ResponseWriter, r *http.Request, file []byte) {
	const half = 2

	if s.CutOff || s.Stall {
		file = file[:len(file)/half]
	}
	_, _ = w.Write(file) // fails when the client has given up, which some tests want

	if s.Stall {
		_ = http.NewResponseController(w).Flush()
		<-r.Context().Done()
	}
}

// file returns the compressed bulk file.
func (s *Scryfall) file(t *testing.T) []byte {
	t.Helper()

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)

	_, err := gz.Write([]byte(strings.Join(s.Lines, "\n") + "\n"))
	assert.NoError(t, err)
	assert.NoError(t, gz.Close())

	return buf.Bytes()
}
