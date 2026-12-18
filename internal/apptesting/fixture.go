package apptesting

import (
	"bytes"
	"compress/gzip"
	_ "embed" // for the fixture
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The number of Cards and Printings in the fixture.
const (
	FixtureCards     = 15
	FixturePrintings = 17
)

// fixture holds real entries from Scryfall, cut down to the fields gomtg reads. It
// covers a reversible card, a split card, a land on the back of a spell, a token,
// shared names, a flavor name, and a price for etched foil only.
//
//go:embed testdata/default_cards.jsonl
var fixture string

// FixtureLines returns the lines of a small bulk file.
func FixtureLines() []string {
	return strings.Split(strings.TrimSpace(fixture), "\n")
}

// Tokens returns n lines that are not Cards, so that one bad line can be a small
// share of a bulk file.
func Tokens(n int) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = `{"layout":"token","name":"Soldier"}`
	}

	return lines
}

// BulkFile returns lines as a compressed bulk file.
func BulkFile(t *testing.T, lines []string) []byte {
	t.Helper()

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)

	_, err := gz.Write([]byte(strings.Join(lines, "\n")))
	require.NoError(t, err)
	require.NoError(t, gz.Close())

	return buf.Bytes()
}
