# `curve` and the Deck Path Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add `gomtg curve`, the first command that reads a Decklist. One PR, closing #8.

**Architecture:** `internal/deck` parses a Decklist into entries and holds the resolved deck type. `app.Resolve` looks each distinct name up once through a small `CardLookup` interface, so tests use a hand-written fake. `analysis.Curve` is a pure function from the resolved deck to one result struct, which becomes a table or JSON. `App.OpenCards` gives deck commands a card database, downloading it when none can be used and flagging data past `max_data_age`.

**Tech Stack:** Go 1.27.4, cobra, goccy/go-json, lipgloss v2 tables, testify, stringer, mockery (existing `CardSource` mock only).

**Spec:** GitHub issue #8, `docs/design.md` (sections "Deck input", "Lands and mana", "Architecture"), `CONTEXT.md` (**Curve**, **Land**, **Land MDFC**, **Commander**, **Sideboard**), and the decisions under "Decisions made while designing" below.

## Global Constraints

- Go 1.27.4, no CGo.
- Version control is `jj`. Never run `git`. `jj commit -m` commits everything in the working copy; there is no staging step.
- No `&&` between shell commands; run them as separate calls.
- Never redeclare a persistent flag (`--quiet`, `--json`/`-j`, `--config`, `--no-config`) as a local flag. `curve` has no local flags.
- `testify/assert` for non-fatal assertions, `testify/require` for preconditions.
- Wrap errors: `fmt.Errorf("context: %w", err)`.
- No type assertions or `any` casts, with one exception in Task 6: only an `*os.File` can be a terminal. No magic numbers.
- Prefer hand-rolled fakes for internal interfaces; `mockery` mocks are for external systems only.
- Typed values over strings: stringer enums, `time.Time`.
- Use the glossary's terms in names and help text: **Curve**, **Land**, **Commander**, **Sideboard**.
- Tests never touch the network, the developer's config, or the developer's card database. Command tests start with `setDefaultConfig`.
- `mise run lint` and `mise run test` must pass before each commit. If mise says the sources are unchanged, add `--force`.
- `internal/analysis` does no file, network, or terminal work.

## Decisions made while designing

These were settled with the user and are not open:

1. **Commanders:** only a `Commander` section header is recognized in #8. No `--commander`, no line-1/line-2 guess, no `--format`. The resolved deck keeps commanders in their own list.
2. **The Curve counts Commanders.** Draw odds still use the Library. (`CONTEXT.md` already says so.)
3. **Mana value is the Card's stored `ManaValue`** for every layout, rounded down into a bucket. A split card reads as the sum of its halves. Noted in `docs/decisions.md`.
4. **Unrecognized names** are left out of every count, listed in one stderr warning with copy counts, returned in `unrecognized`, and the exit code stays 0.
5. **Sections:** a recognized header sets the section. `SB:` puts one line in the sideboard. A blank line starts the sideboard only in a file with no headers at all, and only after main-deck cards. Maybeboard cards are dropped.
6. **Printing details** (set, collector number, foil mark) are parsed into typed fields and ignored by `curve`. A line with no quantity counts as 1.
7. **Unreadable lines** (quantity 0 or less, or no name) are skipped with one warning listing line numbers. A file with no cards fails. Skipped lines are not in the JSON.
8. **Card data:** `App.OpenCards` downloads when there is no usable database, and only flags data older than `max_data_age`. It never refreshes stale data.
9. **JSON shape:** `curve[]` of `{mana_value, count, percent}` (8 entries, the last meaning 7 or more), `spells`, `average_mana_value` (`null` with no spells), `lands`, `commanders`, `resolved`, `total`, `unrecognized`. `percent` is a bucket's share of spells, 0 to 100, unrounded.
10. **Input:** no path with a terminal on stdin is an error, never a blocking read. `deck.Parse` takes an `io.Reader`.
11. **Repeated lines** stay separate entries. `app` looks up each distinct `card.NameKey` once and copies are summed by the analysis.

## Decisions to confirm

The design session did not settle these, so check them when reviewing the plan:

- **A header the parser does not know** counts as a header, and its cards are dropped, only when the line ends with `:` and does not start with a digit. Any other line without a quantity is a card named by the whole line. So stray text such as Arena's `About` or `Name My Deck` shows up in the "not found" warning instead of the "unreadable lines" one.
- **Archidekt category tags** (`[Ramp]`) and color markers (`^Red^`) are not stripped.
- **"Stale" means strictly older than `max_data_age` days**, the same comparison `sync` uses, now shared in one helper.
- **A commander that is a Land** counts as a Land, not a spell.

## Review Focus

1. A decklist saved on Windows: CRLF line endings and a byte order mark must not leak into names or headers. (Task 1, `TestParse_WindowsExport`)
2. The same Card on several lines, such as basic lands listed once per printing: one lookup, copies summed. (Task 2, `TestResolve_LooksUpEachNameOnce`)
3. A mana value far above 7 (Gleemax is 1,000,000) or below 1 (half mana): lands in the 7+ or 0 bucket, never out of range. (Task 3, `TestCurve_Buckets`)
4. A deck with no spells, such as only lands: no NaN in the average, and JSON arrays are `[]`, never `null`. (Task 3, `TestCurve_NoSpells`)
5. First run with no database and `--json`: progress goes to stderr and stdout is one valid JSON document. (Task 6, `TestCurveCmd_DownloadsFirst`)

## File Structure

| File | Change | Job |
|---|---|---|
| `internal/deck/doc.go`, `deck.go` | create | Entry, Section, Finish, Decklist, `Parse` |
| `internal/deck/resolved.go` | create | `Slot` and `Resolved`: the deck after lookup |
| `internal/deck/*_string.go` | generate | stringer output for Section and Finish |
| `internal/app/resolve.go` | create | `CardLookup` and `Resolve` |
| `internal/app/cards.go` | create | `Cards` and `App.OpenCards` |
| `internal/app/curve.go` | create | `App.Curve` |
| `internal/app/sync.go` | modify | share the staleness check |
| `internal/apptesting/lookup.go` | create | `FakeLookup`, the hand-written fake |
| `internal/analysis/curve.go` | create | `Curve` and `CurveResult` |
| `internal/render/curve.go` | create | the Curve table |
| `internal/cli/input.go` | create | open a file or stdin |
| `cmd/curve.go`, `cmd/root.go` | create, modify | the command, registered on the root |
| `docs/design.md`, `decisions.md`, `architecture.md`, `structure.md`, `usage.md` | modify | document the command |

---

### Task 1: Parse decklists

**Files:**
- Create: `internal/deck/doc.go`, `internal/deck/deck.go`
- Test: `internal/deck/deck_test.go`

**Interfaces:**
- Consumes: nothing.
- Produces:
  - `type Section int` with `SectionMain`, `SectionCommander`, `SectionSideboard`, and the unexported `sectionIgnored`.
  - `type Finish int` with `FinishNone`, `FinishFoil`, `FinishEtched`.
  - `type Entry struct { Quantity int; Name, Set, Collector string; Finish Finish; Section Section; Line int }`
  - `type Decklist struct { Entries []Entry; Skipped []int }`
  - `var ErrNoCards error`
  - `func Parse(r io.Reader) (*Decklist, error)`

- [ ] **Step 1: Write the failing tests**

Create `internal/deck/deck_test.go`:

```go
package deck_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/deck"
)

func parse(t *testing.T, text string) *deck.Decklist {
	t.Helper()

	dl, err := deck.Parse(strings.NewReader(text))
	require.NoError(t, err)

	return dl
}

// placed lists each entry as "Name/Section".
func placed(dl *deck.Decklist) []string {
	out := make([]string, len(dl.Entries))
	for i, e := range dl.Entries {
		out[i] = e.Name + "/" + e.Section.String()
	}

	return out
}

func TestParse_CardLines(t *testing.T) {
	tests := []struct {
		name string
		text string
		want deck.Entry
	}{
		{
			"plain", "4 Lightning Bolt",
			deck.Entry{Quantity: 4, Name: "Lightning Bolt", Finish: deck.FinishNone},
		},
		{
			"x after the quantity", "4x Lightning Bolt",
			deck.Entry{Quantity: 4, Name: "Lightning Bolt", Finish: deck.FinishNone},
		},
		{
			"no quantity", "Sol Ring",
			deck.Entry{Quantity: 1, Name: "Sol Ring", Finish: deck.FinishNone},
		},
		{
			"moxfield printing and foil", "1 Sol Ring (C21) 263 *F*",
			deck.Entry{Quantity: 1, Name: "Sol Ring", Set: "c21", Collector: "263", Finish: deck.FinishFoil},
		},
		{
			"archidekt etched", "1x Sol Ring (c21) 263 *E*",
			deck.Entry{Quantity: 1, Name: "Sol Ring", Set: "c21", Collector: "263", Finish: deck.FinishEtched},
		},
		{
			"foil word", "1 Sol Ring #foil",
			deck.Entry{Quantity: 1, Name: "Sol Ring", Finish: deck.FinishFoil},
		},
		{
			"arena split card", "1 Fire // Ice (MH2) 290",
			deck.Entry{Quantity: 1, Name: "Fire // Ice", Set: "mh2", Collector: "290", Finish: deck.FinishNone},
		},
		{
			"set without collector number", "2 Island (UNF)",
			deck.Entry{Quantity: 2, Name: "Island", Set: "unf", Finish: deck.FinishNone},
		},
		{
			"name that starts with x", "1 Xenagos, God of Revels",
			deck.Entry{Quantity: 1, Name: "Xenagos, God of Revels", Finish: deck.FinishNone},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dl := parse(t, tt.text)

			tt.want.Section = deck.SectionMain
			tt.want.Line = 1
			assert.Equal(t, []deck.Entry{tt.want}, dl.Entries)
		})
	}
}

func TestParse_Sections(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{
			"arena headers with blank lines",
			"Commander\n1 Atraxa\n\nDeck\n1 Sol Ring\n\nSideboard\n1 Pithing Needle\n",
			[]string{"Atraxa/SectionCommander", "Sol Ring/SectionMain", "Pithing Needle/SectionSideboard"},
		},
		{
			"moxfield upper case with colon",
			"1 Sol Ring\n\nSIDEBOARD:\n1 Pithing Needle\n",
			[]string{"Sol Ring/SectionMain", "Pithing Needle/SectionSideboard"},
		},
		{
			"mtgo blank line",
			"4 Lightning Bolt\n20 Mountain\n\n2 Pithing Needle\n",
			[]string{"Lightning Bolt/SectionMain", "Mountain/SectionMain", "Pithing Needle/SectionSideboard"},
		},
		{
			"blank lines first mean nothing",
			"\n\n4 Lightning Bolt\n",
			[]string{"Lightning Bolt/SectionMain"},
		},
		{
			"sb prefix",
			"4 Lightning Bolt\nSB: 2 Pithing Needle\n1 Mountain\n",
			[]string{"Lightning Bolt/SectionMain", "Pithing Needle/SectionSideboard", "Mountain/SectionMain"},
		},
		{
			"maybeboard is dropped",
			"1 Island\n\nMaybeboard\n1 Sol Ring\n",
			[]string{"Island/SectionMain"},
		},
		{
			"unknown header is dropped",
			"1 Island\nNotes:\n1 Sol Ring\n",
			[]string{"Island/SectionMain"},
		},
		{
			"comments are ignored",
			"// my deck\n# another\n1 Island\n",
			[]string{"Island/SectionMain"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, placed(parse(t, tt.text)))
		})
	}
}

func TestParse_LineNumbers(t *testing.T) {
	dl := parse(t, "// title\n\n1 Island\n2 Swamp\n")

	require.Len(t, dl.Entries, 2)
	assert.Equal(t, 3, dl.Entries[0].Line)
	assert.Equal(t, 4, dl.Entries[1].Line)
}

func TestParse_SkipsUnreadableLines(t *testing.T) {
	dl := parse(t, "1 Island\n0 Sol Ring\n2 Swamp\n99999999999999999999 Forest\n")

	assert.Equal(t, []string{"Island/SectionMain", "Swamp/SectionMain"}, placed(dl))
	assert.Equal(t, []int{2, 4}, dl.Skipped)
}

func TestParse_NoCards(t *testing.T) {
	for _, text := range []string{"", "\n\n", "// nothing here\n", "Maybeboard\n1 Sol Ring\n", "0 Sol Ring\n"} {
		_, err := deck.Parse(strings.NewReader(text))

		require.ErrorIs(t, err, deck.ErrNoCards, "text %q", text)
	}
}

func TestParse_WindowsExport(t *testing.T) {
	dl := parse(t, "﻿Commander\r\n1 Atraxa\r\n\r\nDeck\r\n1 Sol Ring (C21) 263 *F*\r\n")

	assert.Equal(t, []string{"Atraxa/SectionCommander", "Sol Ring/SectionMain"}, placed(dl))
	assert.Equal(t, deck.FinishFoil, dl.Entries[1].Finish)
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `gotestsum -- -race ./internal/deck/...`
Expected: FAIL to build, `package .../internal/deck is not in std` or `undefined: deck.Parse`.

- [ ] **Step 3: Write the implementation**

Create `internal/deck/doc.go`:

```go
// Package deck parses Decklists, the text exported from deck-building sites and game
// clients, and holds a deck after its Cards have been looked up.
package deck
```

Create `internal/deck/deck.go`:

```go
package deck

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

//go:generate stringer -type=Section,Finish

// Section is the part of a Deck that a card is listed in.
type Section int

// The sections. Cards in a maybeboard, and under headers that are not recognized, are
// not part of the Deck, so the parser drops them.
const (
	SectionMain Section = iota + 1
	SectionCommander
	SectionSideboard
	sectionIgnored
)

// Finish is how a printing is marked in a Decklist.
type Finish int

// The finishes.
const (
	FinishNone Finish = iota + 1
	FinishFoil
	FinishEtched
)

// ErrNoCards reports a Decklist without a single card.
var ErrNoCards = errors.New("no cards found in the decklist")

// Entry is one card line of a Decklist.
type Entry struct {
	Quantity  int
	Name      string // as written; look it up with [card.NameKey] rules
	Set       string // lower case, empty if not given
	Collector string // empty if not given
	Finish    Finish
	Section   Section
	Line      int // starting at 1
}

// Decklist is the text of a Deck, split into its cards.
type Decklist struct {
	Entries []Entry
	Skipped []int // numbers of the lines that could not be read
}

var (
	quantityRE = regexp.MustCompile(`^(\d+)\s*[xX]?\s+(\S.*)$`)
	finishRE   = regexp.MustCompile(`(?i)\s+(\*[fe]\*|#foil|\(foil\))$`)
	printingRE = regexp.MustCompile(`^(.+?)\s+\(([A-Za-z0-9]{2,6})\)(?:\s+(\S+))?$`)
	sbPrefixRE = regexp.MustCompile(`(?i)^SB:\s*(\S.*)$`)
)

// Parse reads a Decklist as exported by Moxfield, Archidekt, Arena, or MTGO.
func Parse(r io.Reader) (*Decklist, error) {
	lines, err := readLines(r)
	if err != nil {
		return nil, fmt.Errorf("reading the decklist: %w", err)
	}

	// Blank lines only divide the sideboard from the main deck in a file without headers.
	hasHeaders := slices.ContainsFunc(lines, func(l string) bool {
		_, ok := header(l)
		return ok
	})

	dl := &Decklist{}
	section := SectionMain

	for i, line := range lines {
		number := i + 1

		switch {
		case line == "":
			if !hasHeaders && section == SectionMain && len(dl.Entries) > 0 {
				section = SectionSideboard
			}

			continue
		case strings.HasPrefix(line, "//") || strings.HasPrefix(line, "#"):
			continue
		}

		if s, ok := header(line); ok {
			section = s
			continue
		}

		lineSection := section
		if m := sbPrefixRE.FindStringSubmatch(line); m != nil {
			lineSection, line = SectionSideboard, m[1]
		}

		e, ok := parseCard(line)
		if !ok {
			dl.Skipped = append(dl.Skipped, number)
			continue
		}

		if lineSection == sectionIgnored {
			continue
		}

		e.Section, e.Line = lineSection, number
		dl.Entries = append(dl.Entries, e)
	}

	if len(dl.Entries) == 0 {
		return nil, ErrNoCards
	}

	return dl, nil
}

// readLines returns the trimmed lines, without a byte order mark.
func readLines(r io.Reader) ([]string, error) {
	var lines []string

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		lines = append(lines, strings.TrimSpace(strings.TrimPrefix(sc.Text(), "﻿")))
	}

	return lines, sc.Err()
}

// header reports whether line starts a section, and which one.
func header(line string) (Section, bool) {
	name := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(line, ":")))

	switch name {
	case "commander", "commanders":
		return SectionCommander, true
	case "deck", "main", "mainboard", "main deck":
		return SectionMain, true
	case "sideboard":
		return SectionSideboard, true
	case "maybeboard", "considering":
		return sectionIgnored, true
	}

	if strings.HasSuffix(line, ":") && !unicode.IsDigit([]rune(line)[0]) {
		return sectionIgnored, true
	}

	return 0, false
}

// parseCard reads a card line such as "4x Sol Ring (C21) 263 *F*".
func parseCard(line string) (Entry, bool) {
	e := Entry{Quantity: 1, Finish: FinishNone}

	if m := quantityRE.FindStringSubmatch(line); m != nil {
		q, err := strconv.Atoi(m[1])
		if err != nil || q < 1 {
			return Entry{}, false
		}

		e.Quantity, line = q, m[2]
	}

	if m := finishRE.FindStringSubmatch(line); m != nil {
		e.Finish = finishOf(m[1])
		line = line[:len(line)-len(m[0])]
	}

	if m := printingRE.FindStringSubmatch(line); m != nil {
		line, e.Set, e.Collector = m[1], strings.ToLower(m[2]), m[3]
	}

	e.Name = strings.TrimSpace(line)

	return e, e.Name != ""
}

func finishOf(mark string) Finish {
	if strings.EqualFold(mark, "*E*") {
		return FinishEtched
	}

	return FinishFoil
}
```

- [ ] **Step 4: Generate the stringer files and run the tests**

Run: `mise run generate`
Run: `gotestsum -- -race ./internal/deck/...`
Expected: PASS. If `TestParse_Sections` fails on a `/Section...` name, the generated names differ from the expectations; fix the expectations to match `jj diff` of the generated file, not the other way around.

- [ ] **Step 5: Lint and commit**

Run: `mise run lint`
Run: `jj commit -m "feat: parse decklists from Moxfield, Archidekt, Arena, and MTGO"`

---

### Task 2: Resolve a decklist through a lookup fake

**Files:**
- Create: `internal/deck/resolved.go`, `internal/app/resolve.go`, `internal/apptesting/lookup.go`
- Test: `internal/app/resolve_test.go`

**Interfaces:**
- Consumes: `deck.Decklist`, `deck.Entry`, `deck.Section*` (Task 1); `cardstore.ErrNotFound`; `card.NameKey`.
- Produces:
  - `type deck.Slot struct { Entry Entry; Card *card.Card }`: `Card` is nil when the name was not found.
  - `type deck.Resolved struct { Commanders, Main, Sideboard []Slot }`
  - `type app.CardLookup interface { Find(ctx context.Context, name string) (*card.Card, error) }` (`*cardstore.Store` satisfies it)
  - `func app.Resolve(ctx context.Context, lookup CardLookup, list *deck.Decklist) (*deck.Resolved, error)`
  - `type apptesting.FakeLookup` with `NewFakeLookup(cards ...*card.Card) *FakeLookup`, fields `Calls []string` and `Err error`.

- [ ] **Step 1: Write the fake and the failing tests**

Create `internal/apptesting/lookup.go`:

```go
package apptesting

import (
	"context"
	"fmt"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/cardstore"
)

// FakeLookup finds Cards by their full name, ignoring the spelling differences of
// [card.NameKey]. It records every name it was asked for.
type FakeLookup struct {
	Calls []string
	Err   error // returned by every call when set

	cards map[string]*card.Card
}

// NewFakeLookup returns a lookup that knows cards.
func NewFakeLookup(cards ...*card.Card) *FakeLookup {
	f := &FakeLookup{cards: make(map[string]*card.Card, len(cards))}
	for _, c := range cards {
		f.cards[card.NameKey(c.Name)] = c
	}

	return f
}

// Find returns the Card named name, or an error wrapping [cardstore.ErrNotFound].
func (f *FakeLookup) Find(_ context.Context, name string) (*card.Card, error) {
	f.Calls = append(f.Calls, name)

	if f.Err != nil {
		return nil, f.Err
	}

	c, ok := f.cards[card.NameKey(name)]
	if !ok {
		return nil, fmt.Errorf("%w: %q", cardstore.ErrNotFound, name)
	}

	return c, nil
}
```

Create `internal/app/resolve_test.go`:

```go
package app_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

func parsed(t *testing.T, text string) *deck.Decklist {
	t.Helper()

	dl, err := deck.Parse(strings.NewReader(text))
	require.NoError(t, err)

	return dl
}

func TestResolve_SplitsSections(t *testing.T) {
	atraxa := &card.Card{Name: "Atraxa"}
	ring := &card.Card{Name: "Sol Ring"}
	needle := &card.Card{Name: "Pithing Needle"}
	fake := apptesting.NewFakeLookup(atraxa, ring, needle)

	res, err := app.Resolve(t.Context(), fake,
		parsed(t, "Commander\n1 Atraxa\n\nDeck\n1 Sol Ring\n\nSideboard\n1 Pithing Needle\n"))

	require.NoError(t, err)
	require.Len(t, res.Commanders, 1)
	require.Len(t, res.Main, 1)
	require.Len(t, res.Sideboard, 1)
	assert.Same(t, atraxa, res.Commanders[0].Card)
	assert.Same(t, ring, res.Main[0].Card)
	assert.Same(t, needle, res.Sideboard[0].Card)
}

func TestResolve_LooksUpEachNameOnce(t *testing.T) {
	island := &card.Card{Name: "Island"}
	fake := apptesting.NewFakeLookup(island)

	res, err := app.Resolve(t.Context(), fake,
		parsed(t, "10 Island (UNF) 235\n8 island (SNC) 262\n1 Storm Cro\n1 Storm Cro\n"))

	require.NoError(t, err)
	assert.Equal(t, []string{"Island", "Storm Cro"}, fake.Calls)
	require.Len(t, res.Main, 4)
	assert.Same(t, island, res.Main[0].Card)
	assert.Same(t, island, res.Main[1].Card)
	assert.Nil(t, res.Main[2].Card)
	assert.Nil(t, res.Main[3].Card)
	assert.Equal(t, 10, res.Main[0].Entry.Quantity)
}

func TestResolve_OtherErrorsStop(t *testing.T) {
	fake := apptesting.NewFakeLookup()
	fake.Err = errors.New("disk on fire")

	_, err := app.Resolve(t.Context(), fake, parsed(t, "1 Island\n"))

	require.ErrorContains(t, err, "disk on fire")
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `gotestsum -- -race ./internal/app/...`
Expected: FAIL to build: `undefined: app.Resolve`.

- [ ] **Step 3: Write the implementation**

Create `internal/deck/resolved.go`:

```go
package deck

import "github.com/asphaltbuffet/gomtg/internal/card"

// Slot is one Entry together with the Card it names.
type Slot struct {
	Entry Entry
	Card  *card.Card // nil if no Card has that name
}

// Resolved is a Decklist after its Cards were looked up. Every analysis takes it.
type Resolved struct {
	Commanders []Slot
	Main       []Slot
	Sideboard  []Slot
}
```

Create `internal/app/resolve.go`:

```go
package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/cardstore"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

// CardLookup finds Cards by name. [cardstore.Store] is the real one.
type CardLookup interface {
	// Find returns the Card with the given name. The error wraps [cardstore.ErrNotFound]
	// if there is none.
	Find(ctx context.Context, name string) (*card.Card, error)
}

// Resolve looks up the Card of every entry in list. A name is looked up once, however
// many lines it is on. A name that no Card has leaves the Card of its slots nil.
func Resolve(ctx context.Context, lookup CardLookup, list *deck.Decklist) (*deck.Resolved, error) {
	found := make(map[string]*card.Card) // a nil value means there is no such Card
	res := &deck.Resolved{}

	for _, e := range list.Entries {
		key := card.NameKey(e.Name)

		c, seen := found[key]
		if !seen {
			var err error

			c, err = lookup.Find(ctx, e.Name)
			switch {
			case errors.Is(err, cardstore.ErrNotFound):
				c = nil
			case err != nil:
				return nil, fmt.Errorf("resolving the decklist: %w", err)
			}

			found[key] = c
		}

		s := deck.Slot{Entry: e, Card: c}

		switch e.Section {
		case deck.SectionCommander:
			res.Commanders = append(res.Commanders, s)
		case deck.SectionSideboard:
			res.Sideboard = append(res.Sideboard, s)
		default:
			res.Main = append(res.Main, s)
		}
	}

	return res, nil
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `gotestsum -- -race ./internal/app/... ./internal/deck/...`
Expected: PASS.

- [ ] **Step 5: Lint and commit**

Run: `mise run lint`
Run: `jj commit -m "feat: resolve a decklist through a card lookup"`

---

### Task 3: The curve analysis

**Files:**
- Create: `internal/analysis/curve.go`
- Test: `internal/analysis/curve_test.go`

**Interfaces:**
- Consumes: `deck.Resolved`, `deck.Slot` (Task 2); `card.Card`, `card.Face`, `card.NameKey`.
- Produces:
  - `type analysis.CurveBucket struct { ManaValue int; Count int; Percent float64 }` (JSON `mana_value`, `count`, `percent`)
  - `type analysis.Unrecognized struct { Name string; Count int }`
  - `type analysis.CurveResult struct { Curve []CurveBucket; Spells int; AverageManaValue *float64; Lands int; Commanders []string; Resolved, Total int; Unrecognized []Unrecognized }`
  - `func analysis.Curve(d *deck.Resolved) *CurveResult`

- [ ] **Step 1: Write the failing tests**

Create `internal/analysis/curve_test.go`:

```go
package analysis_test

import (
	"testing"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

func slot(name string, mv float64, typeLine string, quantity int) deck.Slot {
	return deck.Slot{
		Entry: deck.Entry{Name: name, Quantity: quantity},
		Card:  &card.Card{Name: name, ManaValue: mv, Faces: []card.Face{{TypeLine: typeLine}}},
	}
}

func missing(name string, quantity int) deck.Slot {
	return deck.Slot{Entry: deck.Entry{Name: name, Quantity: quantity}}
}

func counts(res *analysis.CurveResult) []int {
	out := make([]int, len(res.Curve))
	for i, b := range res.Curve {
		out[i] = b.Count
	}

	return out
}

func TestCurve_Buckets(t *testing.T) {
	res := analysis.Curve(&deck.Resolved{Main: []deck.Slot{
		slot("Little Girl", 0.5, "Creature", 1),
		slot("Bolt", 1, "Instant", 4),
		slot("Crow", 2, "Creature", 2),
		slot("Eldrazi", 7, "Creature", 1),
		slot("Emrakul", 15, "Creature", 1),
		slot("Gleemax", 1_000_000, "Creature", 1),
	}})

	require.Len(t, res.Curve, 8)
	assert.Equal(t, []int{1, 4, 2, 0, 0, 0, 0, 3}, counts(res))

	for i, b := range res.Curve {
		assert.Equal(t, i, b.ManaValue)
	}

	assert.Equal(t, 10, res.Spells)
	require.NotNil(t, res.AverageManaValue)
	assert.InDelta(t, (0.5+4+4+7+15+1_000_000)/10.0, *res.AverageManaValue, 1e-9)
	assert.InDelta(t, 30.0, res.Curve[7].Percent, 1e-9)
}

func TestCurve_LandsAreNotSpells(t *testing.T) {
	res := analysis.Curve(&deck.Resolved{Main: []deck.Slot{
		slot("Island", 0, "Basic Land — Island", 20),
		slot("Mox Tantalite", 0, "Artifact Land", 1),
		slot("Dryad Arbor", 0, "Land Creature — Forest Dryad", 1),
		slot("Bolt", 1, "Instant", 1),
		slot("Lander", 0, "Artifact Creature — Lander", 1),
	}})

	assert.Equal(t, 22, res.Lands)
	assert.Equal(t, 2, res.Spells)
	assert.Equal(t, []int{1, 1, 0, 0, 0, 0, 0, 0}, counts(res))
}

func TestCurve_LandMDFCIsASpell(t *testing.T) {
	mdfc := deck.Slot{
		Entry: deck.Entry{Name: "Witch Enchanter", Quantity: 1},
		Card: &card.Card{
			Name:      "Witch Enchanter // Witch-Blessed Meadow",
			ManaValue: 4,
			Faces:     []card.Face{{TypeLine: "Creature — Human Warlock"}, {TypeLine: "Land"}},
		},
	}

	res := analysis.Curve(&deck.Resolved{Main: []deck.Slot{mdfc}})

	assert.Equal(t, 1, res.Spells)
	assert.Equal(t, 0, res.Lands)
	assert.Equal(t, 1, res.Curve[4].Count)
}

func TestCurve_CommandersCountSideboardDoesNot(t *testing.T) {
	res := analysis.Curve(&deck.Resolved{
		Commanders: []deck.Slot{slot("Atraxa", 4, "Legendary Creature", 1), missing("Typo Commander", 1)},
		Main:       []deck.Slot{slot("Bolt", 1, "Instant", 1)},
		Sideboard:  []deck.Slot{slot("Needle", 1, "Artifact", 3), missing("Sideboard Typo", 2)},
	})

	assert.Equal(t, []string{"Atraxa"}, res.Commanders)
	assert.Equal(t, 2, res.Spells)
	assert.Equal(t, []int{0, 1, 0, 0, 1, 0, 0, 0}, counts(res))
	assert.Equal(t, 2, res.Resolved)
	assert.Equal(t, 3, res.Total)
	assert.Equal(t, []analysis.Unrecognized{{Name: "Typo Commander", Count: 1}}, res.Unrecognized)
}

func TestCurve_UnrecognizedAreMergedAndLeftOut(t *testing.T) {
	res := analysis.Curve(&deck.Resolved{Main: []deck.Slot{
		slot("Bolt", 1, "Instant", 1),
		missing("Lightnig Bolt", 1),
		missing("lightnig bolt", 2),
		missing("Other", 1),
	}})

	assert.Equal(t, 1, res.Spells)
	assert.Equal(t, 1, res.Resolved)
	assert.Equal(t, 5, res.Total)
	assert.Equal(t, []analysis.Unrecognized{
		{Name: "Lightnig Bolt", Count: 3},
		{Name: "Other", Count: 1},
	}, res.Unrecognized)
}

func TestCurve_NoSpells(t *testing.T) {
	res := analysis.Curve(&deck.Resolved{Main: []deck.Slot{slot("Island", 0, "Basic Land — Island", 5)}})

	assert.Equal(t, 0, res.Spells)
	assert.Nil(t, res.AverageManaValue)

	for _, b := range res.Curve {
		assert.InDelta(t, 0.0, b.Percent, 0)
	}

	out, err := json.Marshal(res)
	require.NoError(t, err)
	assert.Contains(t, string(out), `"average_mana_value":null`)
	assert.Contains(t, string(out), `"commanders":[]`)
	assert.Contains(t, string(out), `"unrecognized":[]`)
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `gotestsum -- -race ./internal/analysis/...`
Expected: FAIL to build: `undefined: analysis.Curve`.

- [ ] **Step 3: Write the implementation**

Create `internal/analysis/curve.go`:

```go
package analysis

import (
	"math"
	"slices"
	"strings"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

const (
	// curveMax is the last mana value of the curve. It also holds every higher one.
	curveMax = 7

	// landType is the type that makes a Card a Land.
	landType = "Land"

	percentOf = 100
)

// CurveBucket counts the spells with one mana value. The last bucket also counts
// every higher mana value.
type CurveBucket struct {
	ManaValue int     `json:"mana_value"`
	Count     int     `json:"count"`
	Percent   float64 `json:"percent"` // share of all spells, 0 to 100
}

// Unrecognized is a name that no Card has.
type Unrecognized struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// CurveResult is the Curve of a Deck. Counts are of copies, not of distinct Cards.
type CurveResult struct {
	Curve            []CurveBucket  `json:"curve"`
	Spells           int            `json:"spells"`
	AverageManaValue *float64       `json:"average_mana_value"` // nil if there are no spells
	Lands            int            `json:"lands"`
	Commanders       []string       `json:"commanders"`
	Resolved         int            `json:"resolved"` // copies whose Card was found
	Total            int            `json:"total"`    // copies in the main deck and Commanders
	Unrecognized     []Unrecognized `json:"unrecognized"`
}

// Curve counts the spells of d by mana value. It counts the Commanders and the main
// deck, leaves out Lands and the Sideboard, and leaves out names that no Card has.
func Curve(d *deck.Resolved) *CurveResult {
	res := &CurveResult{
		Curve:        make([]CurveBucket, curveMax+1),
		Commanders:   []string{},
		Unrecognized: []Unrecognized{},
	}

	for i := range res.Curve {
		res.Curve[i].ManaValue = i
	}

	var (
		total   float64
		missing = make(map[string]int) // by name key, to a position in res.Unrecognized
	)

	count := func(slots []deck.Slot, commander bool) {
		for _, s := range slots {
			q := s.Entry.Quantity
			res.Total += q

			if s.Card == nil {
				key := card.NameKey(s.Entry.Name)
				if i, ok := missing[key]; ok {
					res.Unrecognized[i].Count += q
				} else {
					missing[key] = len(res.Unrecognized)
					res.Unrecognized = append(res.Unrecognized, Unrecognized{Name: s.Entry.Name, Count: q})
				}

				continue
			}

			res.Resolved += q

			if commander {
				res.Commanders = append(res.Commanders, s.Card.Name)
			}

			if isLand(s.Card) {
				res.Lands += q
				continue
			}

			res.Spells += q
			total += s.Card.ManaValue * float64(q)
			res.Curve[bucket(s.Card.ManaValue)].Count += q
		}
	}

	count(d.Commanders, true)
	count(d.Main, false)

	if res.Spells > 0 {
		avg := total / float64(res.Spells)
		res.AverageManaValue = &avg

		for i := range res.Curve {
			res.Curve[i].Percent = float64(res.Curve[i].Count) / float64(res.Spells) * percentOf
		}
	}

	return res
}

// bucket returns the position of mana value mv in the curve.
func bucket(mv float64) int {
	return int(math.Max(0, math.Min(math.Floor(mv), curveMax)))
}

// isLand reports whether the front face of c has the Land type. A Land MDFC has a
// spell in front, so it is not a Land.
func isLand(c *card.Card) bool {
	types, _, _ := strings.Cut(c.Faces[0].TypeLine, "—") // the part before the subtypes

	return slices.Contains(strings.Fields(types), landType)
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `gotestsum -- -race ./internal/analysis/...`
Expected: PASS.

- [ ] **Step 5: Lint and commit**

Run: `mise run lint`
Run: `jj commit -m "feat: count a deck's spells by mana value"`

---

### Task 4: Draw the curve as a table

**Files:**
- Create: `internal/render/curve.go`
- Test: `internal/render/curve_test.go`

**Interfaces:**
- Consumes: `analysis.CurveResult` (Task 3); `styles.DefaultStyles()`; the package constant `percent` (`internal/render/odds.go`).
- Produces: `func render.Curve(w io.Writer, res *analysis.CurveResult) error`

- [ ] **Step 1: Write the failing tests**

Create `internal/render/curve_test.go`:

```go
package render_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func curveResult() *analysis.CurveResult {
	avg := 2.94

	res := &analysis.CurveResult{
		Curve:            make([]analysis.CurveBucket, 8),
		Spells:           62,
		AverageManaValue: &avg,
		Lands:            37,
		Commanders:       []string{},
		Resolved:         99,
		Total:            99,
		Unrecognized:     []analysis.Unrecognized{},
	}

	for i := range res.Curve {
		res.Curve[i].ManaValue = i
	}

	res.Curve[2].Count, res.Curve[2].Percent = 31, 50
	res.Curve[7].Count, res.Curve[7].Percent = 1, 1.6

	return res
}

func TestCurve(t *testing.T) {
	var buf bytes.Buffer

	require.NoError(t, render.Curve(&buf, curveResult()))

	out := buf.String()
	assert.Contains(t, out, "7+")
	assert.Contains(t, out, "50.0%")
	assert.Contains(t, out, "1.6%")
	assert.Contains(t, out, "Spells: 62, average mana value 2.94")
	assert.Contains(t, out, "Lands: 37")
	assert.NotContains(t, out, "Cards found")
	assert.NotContains(t, out, "Commanders")
}

func TestCurve_CommandersAndMissingCards(t *testing.T) {
	res := curveResult()
	res.Commanders = []string{"Atraxa, Praetors' Voice"}
	res.Total = 100
	res.Unrecognized = []analysis.Unrecognized{{Name: "Lightnig Bolt", Count: 1}}

	var buf bytes.Buffer

	require.NoError(t, render.Curve(&buf, res))

	out := buf.String()
	assert.Contains(t, out, "Commanders: Atraxa, Praetors' Voice")
	assert.Contains(t, out, "Cards found: 99 of 100")
}

func TestCurve_NoSpells(t *testing.T) {
	res := curveResult()
	res.Spells, res.AverageManaValue = 0, nil

	var buf bytes.Buffer

	require.NoError(t, render.Curve(&buf, res))

	assert.Contains(t, buf.String(), "Spells: 0")
	assert.NotContains(t, buf.String(), "average")
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `gotestsum -- -race ./internal/render/...`
Expected: FAIL to build: `undefined: render.Curve`.

- [ ] **Step 3: Write the implementation**

Create `internal/render/curve.go`:

```go
package render

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/styles"
)

// curveBarWidth is the width of the bar of a bucket that holds every spell.
const curveBarWidth = 20

// Curve writes res as a table with one row per mana value, and the totals under it.
func Curve(w io.Writer, res *analysis.CurveResult) error {
	st := styles.DefaultStyles()

	rows := table.New().
		Border(lipgloss.NormalBorder()).
		StyleFunc(func(row, _ int) lipgloss.Style {
			if row == table.HeaderRow {
				return st.Key.Padding(0, 1)
			}
			return st.Value.Padding(0, 1)
		}).
		Headers("MV", "Spells", "Share", "")

	last := len(res.Curve) - 1
	for _, b := range res.Curve {
		label := strconv.Itoa(b.ManaValue)
		if b.ManaValue == last {
			label += "+"
		}

		rows.Row(label, strconv.Itoa(b.Count), fmt.Sprintf("%.1f%%", b.Percent), bar(b.Percent))
	}

	var summary strings.Builder

	fmt.Fprintf(&summary, "Spells: %d", res.Spells)
	if res.AverageManaValue != nil {
		fmt.Fprintf(&summary, ", average mana value %.2f", *res.AverageManaValue)
	}

	fmt.Fprintf(&summary, "\nLands: %d", res.Lands)

	if len(res.Commanders) > 0 {
		fmt.Fprintf(&summary, "\nCommanders: %s", strings.Join(res.Commanders, ", "))
	}

	if len(res.Unrecognized) > 0 {
		fmt.Fprintf(&summary, "\nCards found: %d of %d", res.Resolved, res.Total)
	}

	if _, err := lipgloss.Fprintf(w, "%s\n%s\n", rows, summary.String()); err != nil {
		return fmt.Errorf("writing curve: %w", err)
	}

	return nil
}

// bar draws a share of 0 to 100 as a row of blocks.
func bar(share float64) string {
	return strings.Repeat("█", int(math.Round(share/percent*curveBarWidth)))
}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `gotestsum -- -race ./internal/render/...`
Expected: PASS. If a `Contains` fails only because styling inserted escape codes inside a string, assert on the smaller pieces instead (for example `"Lands:"` and `"37"`); do not weaken the numbers themselves.

- [ ] **Step 5: Lint and commit**

Run: `mise run lint`
Run: `jj commit -m "feat: render the curve as a table"`

---

### Task 5: Open the card database for a deck command

**Files:**
- Create: `internal/app/cards.go`, `internal/app/curve.go`
- Modify: `internal/app/sync.go:91`
- Test: `internal/app/cards_test.go`, `internal/app/curve_test.go`

**Interfaces:**
- Consumes: `currentInfo`, `App.Sync`, `Progress`, `SyncOptions` (`internal/app/sync.go`); `cardstore.Open`; `Resolve`, `CardLookup` (Task 2); `analysis.Curve` (Task 3).
- Produces:
  - `type app.Cards struct { CardLookup; AgeDays int; Stale bool }` with `func (c *Cards) Close() error`
  - `func (a *App) OpenCards(ctx context.Context, progress Progress) (*Cards, error)`
  - `func (a *App) Curve(ctx context.Context, lookup CardLookup, list *deck.Decklist) (*analysis.CurveResult, error)`

- [ ] **Step 1: Write the failing tests**

Create `internal/app/cards_test.go` (it reuses `setup`, `build`, `expectDownload`, `progress`, and `day` from `sync_test.go`):

```go
package app_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/apptesting"
)

func TestOpenCards_DownloadsWhenThereIsNoDatabase(t *testing.T) {
	a, source, _ := setup(t)
	expectDownload(source, time.Now(), apptesting.BulkFile(t, apptesting.FixtureLines()))
	p := &progress{}

	cards, err := a.OpenCards(t.Context(), p)

	require.NoError(t, err)
	defer cards.Close()

	assert.Positive(t, p.done)
	assert.Equal(t, 1, p.stopped)
	assert.False(t, cards.Stale)

	c, err := cards.Find(t.Context(), "Lightning Bolt")
	require.NoError(t, err)
	assert.InDelta(t, 1.0, c.ManaValue, 0)
}

func TestOpenCards_UsesAFreshDatabase(t *testing.T) {
	a, source, _ := setup(t)
	build(t, a, source, time.Now())

	// The mock has no more expectations, so any call to Scryfall fails the test.
	cards, err := a.OpenCards(t.Context(), &progress{})

	require.NoError(t, err)
	defer cards.Close()

	assert.False(t, cards.Stale)
}

func TestOpenCards_StaleDataIsFlaggedNotUpdated(t *testing.T) {
	a, source, _ := setup(t)
	build(t, a, source, time.Now().Add(-30*day))

	cards, err := a.OpenCards(t.Context(), &progress{})

	require.NoError(t, err)
	defer cards.Close()

	assert.True(t, cards.Stale)
	assert.InDelta(t, 30, cards.AgeDays, 1)
}

func TestOpenCards_RepairsADamagedDatabase(t *testing.T) {
	a, source, path := setup(t)
	build(t, a, source, time.Now())
	apptesting.DamageDatabase(t, path)
	expectDownload(source, time.Now(), apptesting.BulkFile(t, apptesting.FixtureLines()))

	cards, err := a.OpenCards(t.Context(), &progress{})

	require.NoError(t, err)
	defer cards.Close()

	_, err = cards.Find(t.Context(), "Lightning Bolt")
	require.NoError(t, err)
}
```

Create `internal/app/curve_test.go`:

```go
package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/card"
)

func TestCurve(t *testing.T) {
	a, _, _ := setup(t)
	fake := apptesting.NewFakeLookup(
		&card.Card{Name: "Lightning Bolt", ManaValue: 1, Faces: []card.Face{{TypeLine: "Instant"}}},
		&card.Card{Name: "Island", Faces: []card.Face{{TypeLine: "Basic Land — Island"}}},
	)

	res, err := a.Curve(t.Context(), fake, parsed(t, "4 Lightning Bolt\n10 Island\n1 Lightnig Bolt\n"))

	require.NoError(t, err)
	assert.Equal(t, 4, res.Spells)
	assert.Equal(t, 10, res.Lands)
	assert.Equal(t, 4, res.Curve[1].Count)
	assert.Equal(t, 14, res.Resolved)
	assert.Equal(t, 15, res.Total)
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `gotestsum -- -race ./internal/app/...`
Expected: FAIL to build: `a.OpenCards undefined`.

- [ ] **Step 3: Write the implementation**

Edit `internal/app/sync.go`: replace the freshness check (around line 90):

```go
	// Compared as days, because a huge limit does not fit in a Duration.
	if old != nil && time.Since(old.DataDate).Hours()/day.Hours() <= float64(a.cfg.MaxDataAge) {
```

with:

```go
	if old != nil && !a.isStale(old.DataDate) {
```

and add at the end of the file:

```go
// isStale reports whether data from date is older than the max_data_age setting.
// It compares days, because a huge limit does not fit in a Duration.
func (a *App) isStale(date time.Time) bool {
	return time.Since(date).Hours()/day.Hours() > float64(a.cfg.MaxDataAge)
}
```

Create `internal/app/cards.go`:

```go
package app

import (
	"context"
	"fmt"
	"time"

	"github.com/asphaltbuffet/gomtg/internal/cardstore"
	"github.com/asphaltbuffet/gomtg/internal/config"
)

// Cards is the card database, open for looking Cards up. Close it when done.
type Cards struct {
	CardLookup

	AgeDays int  // how old the data is
	Stale   bool // older than the max_data_age setting

	store *cardstore.Store
}

// Close closes the database.
func (c *Cards) Close() error { return c.store.Close() }

// OpenCards opens the card database for a deck command. If there is none that can be
// used, because it is missing, damaged, or from another schema version, it is
// downloaded first and progress is told about it. Data that is older than
// max_data_age is not updated: the result says it is stale, and `sync` updates it.
func (a *App) OpenCards(ctx context.Context, progress Progress) (*Cards, error) {
	path, err := config.DatabasePath()
	if err != nil {
		return nil, err
	}

	info, err := currentInfo(ctx, path)
	if err != nil {
		return nil, err
	}

	if info == nil {
		// Nothing to compare with, so the check for fresh data is not needed.
		if _, err = a.Sync(ctx, SyncOptions{Force: true, Progress: progress}); err != nil {
			return nil, fmt.Errorf("downloading card data: %w", err)
		}
	}

	store, err := cardstore.Open(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("opening card data: %w", err)
	}

	date := store.Info().DataDate

	return &Cards{
		CardLookup: store,
		AgeDays:    max(0, int(time.Since(date)/day)),
		Stale:      a.isStale(date),
		store:      store,
	}, nil
}
```

Create `internal/app/curve.go`:

```go
package app

import (
	"context"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

// Curve looks up the Cards of list and counts its spells by mana value.
func (a *App) Curve(ctx context.Context, lookup CardLookup, list *deck.Decklist) (*analysis.CurveResult, error) {
	resolved, err := Resolve(ctx, lookup, list)
	if err != nil {
		return nil, err
	}

	return analysis.Curve(resolved), nil
}
```

- [ ] **Step 4: Run all app tests**

Run: `gotestsum -- -race ./internal/app/...`
Expected: PASS, including the existing sync tests (`TestSync_HugeAgeLimit` covers the shared `isStale`).

- [ ] **Step 5: Lint and commit**

Run: `mise run lint`
Run: `jj commit -m "feat: open the card database for deck commands"`

---

### Task 6: The `curve` command

**Files:**
- Create: `internal/cli/input.go`, `cmd/curve.go`
- Modify: `cmd/root.go:73`
- Test: `internal/cli/input_test.go`, `cmd/curve_test.go`

**Interfaces:**
- Consumes: `deck.Parse` (Task 1); `App.OpenCards`, `App.Curve` (Task 5); `render.Curve` (Task 4); `OutputWriter.Warn`, `.Result`, `.DownloadProgress` (existing).
- Produces: `func cli.OpenInput(path string, stdin io.Reader) (io.ReadCloser, error)`, `var cli.ErrNoInput`, and the `curve` command.

- [ ] **Step 1: Write the failing tests**

Create `internal/cli/input_test.go` (package `cli`, to reach the unexported helper):

```go
package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenInput(t *testing.T) {
	file := filepath.Join(t.TempDir(), "deck.txt")
	require.NoError(t, os.WriteFile(file, []byte("from file"), 0o600))

	read := func(t *testing.T, path string, terminal bool) (string, error) {
		t.Helper()

		in, err := openInput(path, strings.NewReader("from stdin"), terminal)
		if err != nil {
			return "", err
		}
		defer in.Close()

		b, err := io.ReadAll(in)
		require.NoError(t, err)

		return string(b), nil
	}

	t.Run("a path is a file", func(t *testing.T) {
		got, err := read(t, file, true)
		require.NoError(t, err)
		assert.Equal(t, "from file", got)
	})

	t.Run("a dash is stdin, even on a terminal", func(t *testing.T) {
		got, err := read(t, "-", true)
		require.NoError(t, err)
		assert.Equal(t, "from stdin", got)
	})

	t.Run("no path reads piped stdin", func(t *testing.T) {
		got, err := read(t, "", false)
		require.NoError(t, err)
		assert.Equal(t, "from stdin", got)
	})

	t.Run("no path on a terminal is an error", func(t *testing.T) {
		_, err := read(t, "", true)
		require.ErrorIs(t, err, ErrNoInput)
	})

	t.Run("a missing file", func(t *testing.T) {
		_, err := read(t, filepath.Join(t.TempDir(), "nope.txt"), false)
		require.ErrorContains(t, err, "reading decklist")
	})
}

func TestIsTerminal_ReaderIsNotAFile(t *testing.T) {
	assert.False(t, isTerminal(strings.NewReader("")))
}
```

Create `cmd/curve_test.go` (it reuses `setDefaultConfig`, `runSync`, and `expectDownload` from the other test files):

```go
package cmd

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/app/mocks"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
)

// curveDeck has 7 spells and 4 Lands that the fixture knows, one name that it does not,
// and a sideboard card that must not count.
const curveDeck = `// my deck
1 Lightning Bolt (2XM) 117 *F*
2 Arcane Signet
1 Everythingamajig
1 Fire // Ice
1 Witch Enchanter
1 Storm Crow
4 Command Tower
1 Lightnig Bolt

Sideboard
1 Tinybones, Trinket Thief
`

func runCurve(t *testing.T, source *mocks.MockCardSource, stdin string, args ...string) (string, string, error) {
	t.Helper()

	var stdout, stderr bytes.Buffer

	root := newRootCmd(source)
	root.SetIn(strings.NewReader(stdin))
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(append([]string{"curve"}, args...))

	err := root.ExecuteContext(t.Context())

	return stdout.String(), stderr.String(), err
}

// syncedSource returns a mock whose database was built from the fixture, as of date.
func syncedSource(t *testing.T, date time.Time) *mocks.MockCardSource {
	t.Helper()

	setDefaultConfig(t, "")

	source := mocks.NewMockCardSource(t)
	expectDownload(source, date, apptesting.BulkFile(t, apptesting.FixtureLines()))
	_, _, err := runSync(t, source)
	require.NoError(t, err)

	return source
}

func TestCurveCmd_DownloadsFirst(t *testing.T) {
	setDefaultConfig(t, "")
	source := mocks.NewMockCardSource(t)
	expectDownload(source, time.Now(), apptesting.BulkFile(t, apptesting.FixtureLines()))

	stdout, stderr, err := runCurve(t, source, curveDeck, "--json", "-")

	require.NoError(t, err)
	assert.Contains(t, stderr, "Downloading card data")

	var res analysis.CurveResult
	require.NoError(t, json.Unmarshal([]byte(stdout), &res), "stdout must be one JSON document")

	assert.Equal(t, 7, res.Spells)
	assert.Equal(t, 4, res.Lands)
	assert.Equal(t, []int{0, 1, 3, 0, 2, 1, 0, 0}, func() []int {
		counts := make([]int, len(res.Curve))
		for i, b := range res.Curve {
			counts[i] = b.Count
		}

		return counts
	}())
	require.NotNil(t, res.AverageManaValue)
	assert.InDelta(t, 20.0/7.0, *res.AverageManaValue, 1e-9)
	assert.Equal(t, 11, res.Resolved)
	assert.Equal(t, 12, res.Total)
	assert.Equal(t, []analysis.Unrecognized{{Name: "Lightnig Bolt", Count: 1}}, res.Unrecognized)
}

func TestCurveCmd_Table(t *testing.T) {
	source := syncedSource(t, time.Now())

	stdout, stderr, err := runCurve(t, source, curveDeck)

	require.NoError(t, err)
	assert.Contains(t, stdout, "7+")
	assert.Contains(t, stdout, "Lands: 4")
	assert.Contains(t, stdout, "Cards found: 11 of 12")
	assert.Contains(t, stderr, "1 card names not found: Lightnig Bolt (x1)")
}

func TestCurveCmd_QuietHidesWarnings(t *testing.T) {
	source := syncedSource(t, time.Now())

	stdout, stderr, err := runCurve(t, source, curveDeck+"0 Sol Ring\n", "--quiet")

	require.NoError(t, err)
	assert.NotEmpty(t, stdout)
	assert.Empty(t, stderr)
}

func TestCurveCmd_WarnsAboutUnreadableLines(t *testing.T) {
	source := syncedSource(t, time.Now())

	_, stderr, err := runCurve(t, source, "1 Storm Crow\n0 Sol Ring\n")

	require.NoError(t, err)
	assert.Contains(t, stderr, "skipped 1 unreadable decklist lines: 2")
}

func TestCurveCmd_WarnsAboutStaleData(t *testing.T) {
	source := syncedSource(t, time.Now().Add(-30*24*time.Hour))

	_, stderr, err := runCurve(t, source, curveDeck)

	require.NoError(t, err)
	assert.Contains(t, stderr, "card data is 30 days old")
	assert.Contains(t, stderr, "gomtg sync")
}

func TestCurveCmd_ReadsAFile(t *testing.T) {
	source := syncedSource(t, time.Now())
	path := t.TempDir() + "/deck.txt"
	require.NoError(t, writeFile(path, curveDeck))

	stdout, _, err := runCurve(t, source, "", "--json", path)

	require.NoError(t, err)
	assert.Contains(t, stdout, `"spells": 7`)
}

func TestCurveCmd_Errors(t *testing.T) {
	source := syncedSource(t, time.Now())

	_, _, err := runCurve(t, source, "\n// nothing\n")
	require.ErrorContains(t, err, "no cards found")

	_, _, err = runCurve(t, source, "", t.TempDir()+"/missing.txt")
	require.ErrorContains(t, err, "reading decklist")
}
```

Also add this helper to `cmd/curve_test.go`, with `"os"` in the imports:

```go
func writeFile(path, content string) error { return os.WriteFile(path, []byte(content), 0o600) }
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `gotestsum -- -race ./internal/cli/... ./cmd/...`
Expected: FAIL to build: `undefined: openInput` and unknown command `curve`.

- [ ] **Step 3: Write the implementation**

Create `internal/cli/input.go`:

```go
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// ErrNoInput reports that no decklist was given and none can be piped in.
var ErrNoInput = errors.New("no decklist: give a file path, or pipe one in (use - for stdin)")

// OpenInput opens the file at path, or stdin if path is "-". An empty path also means
// stdin, but only when it is not a terminal, so a command never waits for typed input
// that the user did not know it wanted.
func OpenInput(path string, stdin io.Reader) (io.ReadCloser, error) {
	return openInput(path, stdin, isTerminal(stdin))
}

func openInput(path string, stdin io.Reader, terminal bool) (io.ReadCloser, error) {
	switch {
	case path == "-":
		return io.NopCloser(stdin), nil
	case path == "" && terminal:
		return nil, ErrNoInput
	case path == "":
		return io.NopCloser(stdin), nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("reading decklist: %w", err)
	}

	return f, nil
}

// isTerminal reports whether r is a terminal. Only a file can be one.
func isTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)

	return ok && term.IsTerminal(int(f.Fd()))
}
```

Create `cmd/curve.go`:

```go
package cmd

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/cli"
	"github.com/asphaltbuffet/gomtg/internal/deck"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func newCurveCmd(open openApp) *cobra.Command {
	return &cobra.Command{
		Use:   "curve [file]",
		Short: "Show the mana curve of a deck",
		Long: `Show how many spells a deck has at each mana value, from 0 to 7 or more, with
the average mana value of the spells and the number of Lands.

The decklist is a plain-text export from Moxfield, Archidekt, Arena, or MTGO. It is
read from a file, or from stdin when the path is - or is left out and a decklist is
piped in. Sideboard cards are not counted, and a maybeboard is ignored. Commanders
are counted, because they are cast every game, and so are land-flipping MDFCs, as
spells. Names that no card has are left out and listed in a warning.

Card data is downloaded the first time it is needed. If it is older than the
max_data_age setting, a warning says so; use "gomtg sync" to update it.`,
		Example: `  gomtg curve deck.txt
  pbpaste | gomtg curve --json`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := open(cmd.Context())
			if err != nil {
				return err
			}

			var path string
			if len(args) == 1 {
				path = args[0]
			}

			in, err := cli.OpenInput(path, cmd.InOrStdin())
			if err != nil {
				return err
			}
			defer in.Close()

			list, err := deck.Parse(in)
			if err != nil {
				return fmt.Errorf("reading decklist: %w", err)
			}

			out := cli.NewOutputWriterFromConfig(cmd.OutOrStdout(), cmd.ErrOrStderr(), a.Config())

			if len(list.Skipped) > 0 {
				out.Warn(skippedLinesWarning(list.Skipped))
			}

			cards, err := a.OpenCards(cmd.Context(), out.DownloadProgress("card data"))
			if err != nil {
				return err
			}
			defer cards.Close()

			if cards.Stale {
				out.Warn(fmt.Sprintf("card data is %d days old (limit %d); run gomtg sync to update it",
					cards.AgeDays, a.Config().MaxDataAge))
			}

			res, err := a.Curve(cmd.Context(), cards, list)
			if err != nil {
				return err
			}

			if len(res.Unrecognized) > 0 {
				out.Warn(unrecognizedWarning(res.Unrecognized))
			}

			return out.Result(res, func(w io.Writer) error { return render.Curve(w, res) })
		},
	}
}

func skippedLinesWarning(lines []int) string {
	parts := make([]string, len(lines))
	for i, n := range lines {
		parts[i] = strconv.Itoa(n)
	}

	return fmt.Sprintf("skipped %d unreadable decklist lines: %s", len(lines), strings.Join(parts, ", "))
}

func unrecognizedWarning(names []analysis.Unrecognized) string {
	parts := make([]string, len(names))
	for i, n := range names {
		parts[i] = fmt.Sprintf("%s (x%d)", n.Name, n.Count)
	}

	return fmt.Sprintf("%d card names not found: %s", len(names), strings.Join(parts, ", "))
}
```

Edit `cmd/root.go`: change

```go
	rootCmd.AddCommand(newOddsCmd(open), newSyncCmd(open))
```

to

```go
	rootCmd.AddCommand(newCurveCmd(open), newOddsCmd(open), newSyncCmd(open))
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `gotestsum -- -race ./internal/cli/... ./cmd/...`
Expected: PASS. The tests that sync first (`syncedSource`) call `runSync`, so the mock expects exactly one download; a second download from `curve` would fail the test.

- [ ] **Step 5: Run the command by hand**

Run: `mise run build`
Run: `printf '4 Lightning Bolt\n20 Mountain\n' | XDG_DATA_HOME=$(mktemp -d) ./dist/gomtg curve --no-config`
Expected: a progress bar on stderr while card data downloads (about 600 MiB, so skip this step on a slow connection and say so in the PR), then the table with 4 spells and 20 Lands. Run it a second time with the same `XDG_DATA_HOME` to see that nothing downloads.

- [ ] **Step 6: Lint and commit**

Run: `mise run lint`
Run: `jj commit -m "feat: add the curve command"`

---

### Task 7: Documentation

**Files:**
- Modify: `docs/design.md`, `docs/decisions.md`, `docs/architecture.md`, `docs/structure.md`, `docs/usage.md`

**Interfaces:**
- Consumes: everything above.
- Produces: docs that match the code.

- [ ] **Step 1: Update `docs/design.md`**

In "Deck input", add these bullets after the existing three:

```markdown
- Sections: a `Commander`, `Deck`, `Sideboard`, or `Maybeboard` header (case ignored, trailing colon optional) sets the section. A `SB:` prefix puts one line in the sideboard. In a file with no headers at all, the first blank line after main-deck cards starts the sideboard. Maybeboard cards, and cards under any other header that ends in a colon, are dropped.
- A card line is `[quantity[x]] name [(SET) [collector number]] [*F*|*E*|#foil|(foil)]`. No quantity means 1. Set, collector number, and foil mark are read and kept, but only `price` uses them. Comment lines start with `//` or `#`.
- A line with a quantity below 1 or no name is skipped, with one warning that lists the line numbers. A file with no cards fails.
```

Add a new section after "Lands and mana":

```markdown
## Curve

- Counts spells at mana values 0 to 7, where 7 means 7 or more. A Card's stored mana value, rounded down, picks the bucket, for every layout, so a split card reads as the sum of its halves.
- Counts Commanders, because they are cast every game, and Land MDFCs. Leaves out Lands (front face has the Land type), the Sideboard, and names no Card has.
- Reports each bucket's share of the spells, the average mana value, the Land count, and how many cards were found out of the total.
- Names no Card has are listed in a warning on stderr and in `unrecognized` in the JSON. The exit code stays 0.
```

- [ ] **Step 2: Update `docs/decisions.md`**

Add a section at the end, in the style of the existing ones:

```markdown
## Curve

### A card's mana value is the stored one for every layout

Scryfall's mana value is the rules value of the whole card. A split card such as Fire // Ice has 4, though a player pays 2 for either half, and an adventure has the creature's value. `curve` uses it as it is, so a split card reads high. Using the front face's cost fixes that, but needs mana cost parsing in `analysis`, so it waits for a use that needs it.

### Commanders are in the curve and not in the Library

A Commander is cast every game, so leaving it out would make a deck with an expensive Commander look cheaper than it plays. Draw odds are over the Library, so they leave it out.

### Names that no Card has do not fail the command

A curve of the cards that were found is still useful, and the result says how many were found, in `resolved` and `total`. The names are in `unrecognized`, so a script sees them without reading stderr.
```

- [ ] **Step 3: Update `docs/architecture.md`**

Add `internal/deck` to the package table ("Parses decklists, and holds the deck after its Cards are looked up."), and add `app.CardLookup`, `app.Resolve`, and `app.OpenCards` to the `internal/app` row. Add a section "What happens when `curve` runs":

```markdown
## What happens when `curve` runs

1. The root command loads the config, as for `odds`.
2. `cli.OpenInput` opens the file or stdin. With no path and a terminal on stdin it fails instead of waiting.
3. `deck.Parse` splits the text into entries and sections. Lines it cannot read are returned, and `curve` warns about them.
4. `App.OpenCards` opens the card database. If none can be used, it runs a forced `Sync` first, with progress on stderr. Data past `max_data_age` is flagged, not updated.
5. `app.Resolve` looks up each distinct name once and returns a `deck.Resolved`, with commanders, main deck, and sideboard apart. A name no Card has leaves a nil Card.
6. `analysis.Curve` counts the spells and returns a `CurveResult`.
7. `OutputWriter.Result` encodes the struct, or calls `render.Curve`.
```

- [ ] **Step 4: Update `docs/structure.md` and `docs/usage.md`**

In `docs/structure.md`, add `cmd/curve.go`, `internal/deck/`, `internal/app/{resolve,cards,curve}.go`, `internal/analysis/curve.go`, `internal/render/curve.go`, `internal/cli/input.go`, and `internal/apptesting/lookup.go` to the tree, each with its one-line job from the File Structure table above.

Then run `/makeDoc:makeDoc --update`, which updates `docs/usage.md` and the README for the new command. Review its changes against the command's help text; they must agree on the sources it reads, the sections it counts, and the warnings.

- [ ] **Step 5: Run everything and commit**

Run: `mise run lint`
Run: `mise run test`
Run: `jj commit -m "docs: document the curve command"`

---

## Finish

- [ ] Run `mise run dev` once, to catch anything the per-task runs missed.
- [ ] Push with `jj git push --bookmark curve-command` (check `jj bookmark create --help` first if the bookmark does not exist yet), open a PR that closes #8, and note in it that the full download in Task 6 Step 5 was or was not run by hand.

## Self-Review

**Spec coverage** (issue #8 criteria):

| Criterion | Task |
|---|---|
| File, or stdin for `-` or omitted with piped input | 6 (`OpenInput`) |
| Moxfield, Archidekt, Arena, MTGO text; set codes, collector numbers, foil marks, comments, headers | 1 |
| Sideboard parsed and left out; maybeboard ignored | 1, 3 |
| Counts for 0 to 7+, average, Land count with the glossary definition | 3, 4 |
| Download first with progress on stderr; stdout clean | 5, 6 (`TestCurveCmd_DownloadsFirst`) |
| Stale data warning, hidden by `--quiet` | 5, 6 |
| Unrecognized names listed in a warning | 3, 6 |
| Tests use a hand-written fake | 2 (`FakeLookup`), 3 to 5 |

**Placeholders:** none. Every code step has the code.

**Type consistency:** `deck.Slot`/`deck.Resolved` (Task 2) are what `analysis.Curve` takes (Task 3). `CurveResult` fields in Task 3 match the render test in Task 4 and the JSON assertions in Task 6. `Cards` embeds `CardLookup`, so `*Cards` is passed to `App.Curve` in Task 6. `isStale` (Task 5) is used by both `Sync` and `OpenCards`.

**Not yet verified:** unlike the earlier plans, this code has not been compiled or run. Expect small fixes from the linter (`mise run lint` is strict) and from the exact stringer output in Task 1. The fixture numbers in Task 6 (7 spells, 4 Lands, buckets `[0 1 3 0 2 1 0 0]`, average 20/7) come from the fixture's mana values and need to be confirmed when that test first runs.
