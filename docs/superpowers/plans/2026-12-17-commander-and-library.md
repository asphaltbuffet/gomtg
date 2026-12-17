# Commander Detection and the Library Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the format table, the `--format` and `--commander` flags, and Commander detection, so every deck command knows which Cards are Commanders and which are in the Library. One PR, closing #9.

**Architecture:** A new pure package `internal/format` holds the `Format` enum and its rules table. `internal/analysis` gets `CanCommand` and `CanPair` (eligibility) and `FindCommanders` (precedence: `--commander`, then a `Commander` header, then lines 1 and 2). `FindCommanders` returns data only: a new `Resolved`, a `Source`, and a `Hint`. `app.OpenDeck` picks the format (flag, then config, then `standard`), runs detection, and turns the result into stderr notes and warnings. A shared helper in `internal/cli` registers the two flags; only `curve` uses it for now.

**Tech Stack:** Go 1.27.4, cobra, testify, stringer, goccy/go-json. No new dependencies.

**Spec:** GitHub issue #9 and its design-decisions comment, `docs/design.md` ("Deck input", "Formats and legality", "Flags"), and `CONTEXT.md` (**Commander**, **Pair**, **Library**, **Format**, **Sideboard**).

## Global Constraints

- Go 1.27.4, no CGo.
- Version control is `jj`. Never run `git`. `jj commit -m "<message>"` commits the whole working copy; there is no staging step.
- No `&&` between shell commands; run each as a separate call.
- Never redeclare a persistent flag (`--quiet`, `--json`/`-j`, `--config`, `--no-config`) as a local flag. `--format` and `--commander` are not persistent; they are local flags added by one shared helper.
- `testify/assert` for non-fatal assertions, `testify/require` for preconditions.
- Wrap errors: `fmt.Errorf("context: %w", err)`.
- No type assertions or `any` casts. No magic numbers: name constants.
- Prefer hand-rolled fakes for internal interfaces (`apptesting.FakeLookup`); `mockery` mocks are for external systems only (the existing `CardSource` mock).
- Typed values over strings: stringer enums, not string constants.
- Use the glossary's terms in names, comments, and help text: **Commander**, **Pair**, **Library**, **Format**, **Sideboard**.
- Tests never touch the network, the developer's config, or the developer's card database. Command tests start with `setDefaultConfig`; config tests start with `isolateEnv`.
- `internal/analysis` and `internal/format` do no file, network, or terminal work. Stderr wording lives in `internal/app`; printing lives in `cmd`.
- No new JSON fields in this issue.
- `mise run lint` and `mise run test` must pass before each commit. If mise says the sources are unchanged, add `--force`.
- Timestamps are not involved in this plan.

## Decisions made while designing

These came out of the design session and are posted on #9. Executors should not re-open them.

- `--commander` matches names with `card.NameKey` (or the resolved Card's name), takes one copy from `Main`, else from the sideboard, and **demotes any `Commander`-header cards back to `Main`** first, because the flag wins over the header.
- `--commander` fails with a typed error on: a name not in the decklist, a name no Card has, more than two names, a single Card that cannot be a Commander, and two Cards that cannot be a Pair. In a format with no Commander it is ignored with a warning.
- Line 1 is the first entry in file order across `Main` and `Sideboard`. It qualifies only if it is in `Main`, has quantity 1, has a resolved Card, and passes `CanCommand`. Line 2 qualifies on the same terms and passes `CanPair` with line 1. Nothing further down is scanned.
- A `Commander` header is trusted as written. #10 (`check`) validates it.
- Hints (at most one, silent when `--format` was passed):
  1. Non-Commander format; Commanders + Main is 98 to 101 copies; a `Commander` header exists or line 1 would be assumed in the `commander` format: suggest `commander`.
  2. Commander format; no Commander found; some non-basic Card has more than one copy: suggest a 60-card format.
  3. Commander format other than `standardbrawl`; a Commander found; Commanders + Main is exactly 60 copies: suggest `standardbrawl`.
- `Resolved.Library()` is the one definition of the Library: the main deck, which no longer holds a Commander once detection ran.
- Legendary Vehicles and Spacecraft with power and toughness count as eligible Commanders, as do Cards whose text says "can be your commander". Legendary planeswalkers are eligible only in `brawl` and `standardbrawl`.

## Review Focus

Inputs the design implies but no acceptance criterion names. Each has a test in the task that owns the code.

1. A `--commander` name that contains a comma (`Thrasios, Triton Hero`): a slice flag would split it. Use `StringArray`. Test in Task 6.
2. Line 1 is a name no Card has (nil Card): must not panic or be assumed. Test in Task 4.
3. The first line of the file is a sideboard card (`SB: ...`): not assumed. Test in Task 4.
4. `--commander` names a card with quantity above 1: exactly one copy moves, the rest stay in `Main`. Test in Task 4.
5. The format hint with an explicit `--format`, and with `--quiet`: silent in both. Tests in Tasks 5 and 6.

---

## File structure

| File | Responsibility |
|---|---|
| `internal/format/format.go` (new) | `Format` enum, `Rules`, the table, `Parse`, `All`, `Names`, `Scryfall` |
| `internal/format/format_test.go` (new) | table and parser tests |
| `internal/card/card.go` (modify) | remove `Formats()` |
| `internal/scryfall/entry.go` (modify) | read legality keys from `format.Scryfall()` |
| `internal/config/loader.go` (modify) | validate and normalize the format setting |
| `internal/analysis/eligibility.go` (new) | `CanCommand`, `CanPair` |
| `internal/analysis/eligibility_test.go` (new) | one row per format and per pairing mechanic |
| `internal/analysis/commander.go` (new) | `FindCommanders`, `Source`, `Hint`, errors |
| `internal/analysis/commander_test.go` (new) | detection tests |
| `internal/deck/resolved.go` (modify) | `Library()` |
| `internal/app/deck.go` (new) | `DeckOptions`, `Messages`, `Deck`, `Format`, `OpenDeck` |
| `internal/app/curve.go` (modify) | `Curve` takes `DeckOptions`, returns `Messages` |
| `internal/cli/deckflags.go` (new) | `DeckFlags`, `AddDeckFlags` |
| `internal/cli/output.go` (modify) | `Note` |
| `cmd/curve.go` (modify) | register flags, print messages |

---

### Task 1: The `format` package

**Files:**
- Create: `internal/format/doc.go`, `internal/format/format.go`, `internal/format/format_test.go`
- Generated: `internal/format/format_string.go`

**Interfaces:**
- Produces:
  - `type Format int` with constants `Standard, Pioneer, Modern, Legacy, Vintage, Pauper, Limited, Commander, Brawl, StandardBrawl`; `String()` returns the lower-case name (`"standardbrawl"`).
  - `const Default = Standard`, `const Unlimited = -1`.
  - `type Rules struct { MinSize, MaxSize, Copies int; RestrictedSingle, Commander bool; Sideboard int }`
  - `func (Format) Rules() Rules`, `func (Format) HasCommander() bool`
  - `func Parse(name string) (Format, error)` (case-insensitive; error wraps `ErrUnknown`)
  - `func All() []Format`, `func Names() []string`, `func Scryfall() []Format`
  - `var ErrUnknown error`

- [ ] **Step 1: Write the failing test**

Create `internal/format/format_test.go`:

```go
package format_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/format"
)

func TestParse(t *testing.T) {
	tests := map[string]format.Format{
		"standard":      format.Standard,
		" Commander ":   format.Commander,
		"STANDARDBRAWL": format.StandardBrawl,
		"limited":       format.Limited,
	}

	for in, want := range tests {
		got, err := format.Parse(in)

		require.NoError(t, err, in)
		assert.Equal(t, want, got, in)
	}
}

func TestParse_UnknownListsTheChoices(t *testing.T) {
	_, err := format.Parse("modren")

	require.ErrorIs(t, err, format.ErrUnknown)
	assert.ErrorContains(t, err, `"modren"`)
	assert.ErrorContains(t, err, "standardbrawl")
}

func TestFormat_StringRoundTrips(t *testing.T) {
	for _, f := range format.All() {
		got, err := format.Parse(f.String())

		require.NoError(t, err)
		assert.Equal(t, f, got)
	}
}

func TestRules(t *testing.T) {
	cmdr := format.Commander.Rules()
	assert.Equal(t, 100, cmdr.MinSize)
	assert.Equal(t, 100, cmdr.MaxSize)
	assert.Equal(t, 1, cmdr.Copies)
	assert.True(t, cmdr.Commander)
	assert.Equal(t, 0, cmdr.Sideboard)

	assert.Equal(t, 60, format.StandardBrawl.Rules().MinSize)
	assert.Equal(t, 60, format.StandardBrawl.Rules().MaxSize)

	std := format.Modern.Rules()
	assert.Equal(t, 60, std.MinSize)
	assert.Equal(t, 0, std.MaxSize)
	assert.Equal(t, 4, std.Copies)
	assert.Equal(t, 15, std.Sideboard)
	assert.False(t, std.Commander)

	assert.True(t, format.Vintage.Rules().RestrictedSingle)
	assert.False(t, format.Legacy.Rules().RestrictedSingle)

	lim := format.Limited.Rules()
	assert.Equal(t, 40, lim.MinSize)
	assert.Equal(t, format.Unlimited, lim.Copies)
	assert.Equal(t, format.Unlimited, lim.Sideboard)
}

func TestHasCommander(t *testing.T) {
	for _, f := range []format.Format{format.Commander, format.Brawl, format.StandardBrawl} {
		assert.True(t, f.HasCommander(), f.String())
	}

	for _, f := range []format.Format{format.Standard, format.Vintage, format.Limited, format.Pauper} {
		assert.False(t, f.HasCommander(), f.String())
	}
}

func TestScryfall_LeavesOutLimited(t *testing.T) {
	got := format.Scryfall()

	assert.Len(t, got, 9)
	assert.NotContains(t, got, format.Limited)
	assert.Contains(t, got, format.StandardBrawl)
}

func TestDefault(t *testing.T) {
	assert.Equal(t, format.Standard, format.Default)
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `gotestsum -- -run 'TestParse|TestRules|TestHasCommander|TestScryfall|TestDefault|TestFormat' ./internal/format/`
Expected: FAIL, build error (package has no non-test files).

- [ ] **Step 3: Write the implementation**

Create `internal/format/doc.go`:

```go
// Package format holds the table of Formats: the rules for building a Deck in each one.
// It is pure data and does no file, network, or terminal work.
package format
```

Create `internal/format/format.go`:

```go
package format

import (
	"errors"
	"fmt"
	"strings"
)

//go:generate stringer -type=Format -linecomment

// Format is a named set of rules for building a Deck. Its text is the name used by
// the --format flag, the config file, and Scryfall's legality data.
type Format int

// The Formats.
const (
	Standard      Format = iota + 1 // standard
	Pioneer                         // pioneer
	Modern                          // modern
	Legacy                          // legacy
	Vintage                         // vintage
	Pauper                          // pauper
	Limited                         // limited
	Commander                       // commander
	Brawl                           // brawl
	StandardBrawl                   // standardbrawl
)

// Default is the Format used when neither a flag nor the config file names one.
const Default = Standard

// Unlimited marks a rule with no limit.
const Unlimited = -1

// Sizes and limits that the table below uses.
const (
	constructedMin  = 60
	limitedMin      = 40
	commanderSize   = 100
	standardBrawlSz = 60
	copyLimit       = 4
	sideboardMax    = 15
)

// ErrUnknown reports a name that is not a Format.
var ErrUnknown = errors.New("unknown format")

// Rules says how a Deck is built in one Format.
type Rules struct {
	MinSize          int  // cards in the main deck, with any Commander
	MaxSize          int  // 0 when the size is not capped
	Copies           int  // of one Card, or Unlimited
	RestrictedSingle bool // a restricted Card is limited to one copy
	Commander        bool // the Deck has one or two Commanders
	Sideboard        int  // largest sideboard, 0 for none, or Unlimited
}

var table = map[Format]Rules{
	Standard:      constructed(),
	Pioneer:       constructed(),
	Modern:        constructed(),
	Legacy:        constructed(),
	Pauper:        constructed(),
	Vintage:       {MinSize: constructedMin, Copies: copyLimit, RestrictedSingle: true, Sideboard: sideboardMax},
	Limited:       {MinSize: limitedMin, Copies: Unlimited, Sideboard: Unlimited},
	Commander:     {MinSize: commanderSize, MaxSize: commanderSize, Copies: 1, Commander: true},
	Brawl:         {MinSize: commanderSize, MaxSize: commanderSize, Copies: 1, Commander: true},
	StandardBrawl: {MinSize: standardBrawlSz, MaxSize: standardBrawlSz, Copies: 1, Commander: true},
}

func constructed() Rules {
	return Rules{MinSize: constructedMin, Copies: copyLimit, Sideboard: sideboardMax}
}

// Rules returns the rules of f.
func (f Format) Rules() Rules { return table[f] }

// HasCommander reports whether a Deck in f has a Commander.
func (f Format) HasCommander() bool { return table[f].Commander }

// All returns every Format, in the order of the constants.
func All() []Format {
	all := make([]Format, 0, len(table))
	for f := Standard; f <= StandardBrawl; f++ {
		all = append(all, f)
	}

	return all
}

// Names returns the name of every Format.
func Names() []string {
	all := All()
	names := make([]string, len(all))

	for i, f := range all {
		names[i] = f.String()
	}

	return names
}

// Parse returns the Format called name, ignoring case and surrounding space.
func Parse(name string) (Format, error) {
	key := strings.ToLower(strings.TrimSpace(name))

	for _, f := range All() {
		if f.String() == key {
			return f, nil
		}
	}

	return 0, fmt.Errorf("%w %q; choose one of: %s", ErrUnknown, name, strings.Join(Names(), ", "))
}

// Scryfall returns the Formats that Scryfall gives a legality for. Limited has none:
// only deck size is checked there.
func Scryfall() []Format {
	var out []Format

	for _, f := range All() {
		if f != Limited {
			out = append(out, f)
		}
	}

	return out
}
```

- [ ] **Step 4: Generate the stringer file and run the tests**

Run: `go generate ./internal/format/`
Run: `gotestsum -- -race ./internal/format/`
Expected: PASS. (`format_string.go` now exists; commit it.)

- [ ] **Step 5: Commit**

Run: `mise run lint`
Run: `jj commit -m "feat(format): add the table of Formats"`

---

### Task 2: One table of Formats for Scryfall and the config file

**Files:**
- Modify: `internal/card/card.go` (remove `Formats()`), `internal/scryfall/entry.go:178`, `internal/config/loader.go` (`decode`), `internal/config/config_test.go`

**Interfaces:**
- Consumes: `format.Scryfall()`, `format.Parse`, `format.ErrUnknown` (Task 1).
- Produces: `config.Config.Format` is always a valid, lower-case Format name after loading.

- [ ] **Step 1: Write the failing config tests**

Append to `internal/config/config_test.go` (add the `format` import: `"github.com/asphaltbuffet/gomtg/internal/format"`):

```go
func TestNewWithFS_UnknownFormatIsReported(t *testing.T) {
	fsys := afero.NewMemMapFs()
	writeFile(t, fsys, isolateEnv(t), "format = \"modren\"\n")

	_, err := config.NewWithFS(fsys, "")

	require.ErrorIs(t, err, format.ErrUnknown)
	assert.ErrorContains(t, err, "modren")
}

func TestNewWithFS_FormatIsNormalized(t *testing.T) {
	fsys := afero.NewMemMapFs()
	writeFile(t, fsys, isolateEnv(t), "format = \"Commander\"\n")

	cfg, err := config.NewWithFS(fsys, "")

	require.NoError(t, err)
	assert.Equal(t, "commander", cfg.Format)
}
```

- [ ] **Step 2: Run to verify they fail**

Run: `gotestsum -- -run 'TestNewWithFS_UnknownFormat|TestNewWithFS_FormatIsNormalized' ./internal/config/`
Expected: FAIL (`ErrorIs` fails; "Commander" is kept as written).

- [ ] **Step 3: Implement**

In `internal/config/loader.go`, add the import `"github.com/asphaltbuffet/gomtg/internal/format"` and change `decode`:

```go
	if cfg.Format == "" { // an empty setting in the file means unset
		cfg.Format = DefaultFormat
	}

	f, err := format.Parse(cfg.Format)
	if err != nil {
		return nil, fmt.Errorf("format setting: %w", err)
	}

	cfg.Format = f.String()

	if cfg.MaxDataAge < 1 {
```

Make `DefaultFormat` follow the table. In `internal/config/config.go` replace `const DefaultFormat = "standard"` with `var DefaultFormat = format.Default.String()` (add the import). If the linter objects to a global, keep the constant `"standard"` and add a test in this package asserting `config.DefaultFormat == format.Default.String()` instead.

In `internal/scryfall/entry.go` replace the loop head and body of `legalities`:

```go
	for _, f := range format.Scryfall() {
		key := f.String()

		status, err := card.ParseLegality(e.Legalities[key])
		if err != nil {
			return nil, fmt.Errorf("%w in %s", err, key)
		}
		if status != card.NotLegal {
			out[key] = status
		}
	}
```

(add the `format` import). In `internal/card/card.go` delete the `Formats` function.

- [ ] **Step 4: Run the whole suite**

Run: `gotestsum -- -race ./...`
Expected: PASS. If an existing config test used an unknown format name, change it to a real one (`modern`, `commander`); that test was relying on the old lack of validation.

- [ ] **Step 5: Commit**

Run: `mise run lint`
Run: `jj commit -m "refactor: read the Format list from one table and validate the config setting"`

---

### Task 3: Who can be a Commander, and who can be a Pair

**Files:**
- Create: `internal/analysis/eligibility.go`, `internal/analysis/eligibility_test.go`

**Interfaces:**
- Consumes: `format.Format`, `Format.HasCommander()`, `card.Card`, `card.NameKey`.
- Produces:
  - `func CanCommand(c *card.Card, f format.Format) bool`
  - `func CanPair(a, b *card.Card, f format.Format) bool` (symmetric)

- [ ] **Step 1: Verify the keyword spellings against real data**

The tests build Cards by hand, so a misspelled keyword would pass them and fail on real data. Check Scryfall's spellings once:

Run: `curl -s 'https://api.scryfall.com/cards/named?exact=Tymna+the+Weaver' | jq -c '.keywords'`
Run: `curl -s 'https://api.scryfall.com/cards/named?exact=Pir,+Imaginative+Rascal' | jq -c '.keywords'`
Run: `curl -s 'https://api.scryfall.com/cards/named?exact=Halana,+Kessig+Ranger' | jq -c '.keywords'`
Run: `curl -s 'https://api.scryfall.com/cards/named?exact=Clara+Oswald' | jq -c '.keywords'`
Run: `curl -s 'https://api.scryfall.com/cards/named?exact=Wilson,+Refined+Grizzly' | jq -c '.keywords'`
Run: `curl -s 'https://api.scryfall.com/cards/named?exact=Ellie+and+Abby' | jq -c '.keywords'` (a `Partner—Survivors` card; if the name is wrong, search `o:"Partner—"` on scryfall.com instead)

Expected: the arrays contain `"Partner"`, `"Partner with"`, `"Friends forever"`, `"Doctor's companion"`, `"Choose a Background"` respectively. If a spelling differs, change the `keyword*` constants in Step 3 to match, and use the real spelling in the tests.

- [ ] **Step 2: Write the failing tests**

Create `internal/analysis/eligibility_test.go`:

```go
package analysis_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

// mk builds a one-faced Card.
func mk(name, typeLine, text string, keywords ...string) *card.Card {
	return &card.Card{
		ID:       name,
		Name:     name,
		Keywords: keywords,
		Faces:    []card.Face{{Name: name, TypeLine: typeLine, RulesText: text}},
	}
}

func TestCanCommand(t *testing.T) {
	vehicle := mk("Legendary Ride", "Legendary Artifact — Vehicle", "")
	vehicle.Faces[0].Power, vehicle.Faces[0].Toughness = "4", "4"

	tests := []struct {
		name string
		c    *card.Card
		f    format.Format
		want bool
	}{
		{"legendary creature", mk("Atraxa", "Legendary Creature — Phyrexian Angel", ""), format.Commander, true},
		{"creature that is not legendary", mk("Bear", "Creature — Bear", ""), format.Commander, false},
		{"legendary artifact with no power", mk("Relic", "Legendary Artifact", ""), format.Commander, false},
		{"legendary vehicle with power and toughness", vehicle, format.Commander, true},
		{"text says it can be the commander",
			mk("Teferi", "Legendary Planeswalker — Teferi", "Teferi can be your commander."), format.Commander, true},
		{"planeswalker in commander", mk("Jace", "Legendary Planeswalker — Jace", ""), format.Commander, false},
		{"planeswalker in brawl", mk("Jace", "Legendary Planeswalker — Jace", ""), format.Brawl, true},
		{"planeswalker in standardbrawl", mk("Jace", "Legendary Planeswalker — Jace", ""), format.StandardBrawl, true},
		{"format without a commander", mk("Atraxa", "Legendary Creature — Phyrexian Angel", ""), format.Standard, false},
		{"nil card", nil, format.Commander, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, analysis.CanCommand(tt.c, tt.f))
		})
	}
}

func TestCanCommand_UsesTheFrontFaceType(t *testing.T) {
	// A Card that is legendary only on its back face cannot be a Commander.
	c := &card.Card{Name: "Flip", Faces: []card.Face{
		{Name: "Flip", TypeLine: "Creature — Human"},
		{Name: "Flop", TypeLine: "Legendary Creature — Werewolf"},
	}}

	assert.False(t, analysis.CanCommand(c, format.Commander))
}

func TestCanPair(t *testing.T) {
	partnerA := mk("Tymna", "Legendary Creature — Human", "Partner", "Partner")
	partnerB := mk("Thrasios", "Legendary Creature — Merfolk", "Partner", "Partner")
	plain := mk("Atraxa", "Legendary Creature — Angel", "Flying")

	pirate := mk("Pir", "Legendary Creature — Human", "Partner with Toothy, Imaginary Friend (reminder)", "Partner with")
	toothy := mk("Toothy, Imaginary Friend", "Legendary Creature — Illusion", "Partner with Pir, Imaginative Rascal", "Partner with")
	pirNamed := mk("Pir, Imaginative Rascal", "Legendary Creature — Human", "Partner with Toothy, Imaginary Friend", "Partner with")

	survivorA := mk("Ellie", "Legendary Creature — Human", "Partner—Survivors", "Partner")
	survivorB := mk("Joel", "Legendary Creature — Human", "Partner—Survivors (reminder)", "Partner")
	fatherSon := mk("Father", "Legendary Creature — Human", "Partner—Father & Son", "Partner")

	friendA := mk("Clara", "Legendary Creature — Human", "Friends forever", "Friends forever")
	friendB := mk("Rose", "Legendary Creature — Human", "Friends forever", "Friends forever")

	chooser := mk("Wilson", "Legendary Creature — Bear", "Choose a Background", "Choose a Background")
	background := mk("Raised by Giants", "Legendary Enchantment — Background", "Commander creatures you own have base power and toughness 10/10.")

	companion := mk("Clara Oswald", "Legendary Creature — Human", "Doctor's companion", "Doctor's companion")
	doctor := mk("The Tenth Doctor", "Legendary Creature — Time Lord Doctor", "")

	tests := []struct {
		name string
		a, b *card.Card
		f    format.Format
		want bool
	}{
		{"two partners", partnerA, partnerB, format.Commander, true},
		{"a partner and a plain commander", partnerA, plain, format.Commander, false},
		{"partner with, naming each other", pirNamed, toothy, format.Commander, true},
		{"partner with, not naming each other", pirate, toothy, format.Commander, false},
		{"partner with and a generic partner", pirNamed, partnerA, format.Commander, false},
		{"same partner variant", survivorA, survivorB, format.Commander, true},
		{"different partner variants", survivorA, fatherSon, format.Commander, false},
		{"partner variant and generic partner", survivorA, partnerA, format.Commander, false},
		{"friends forever", friendA, friendB, format.Commander, true},
		{"friends forever and a partner", friendA, partnerA, format.Commander, false},
		{"choose a background", chooser, background, format.Commander, true},
		{"choose a background, other order", background, chooser, format.Commander, true},
		{"two backgrounds", background, background, format.Commander, false},
		{"background with a plain commander", plain, background, format.Commander, false},
		{"doctor's companion", companion, doctor, format.Commander, true},
		{"doctor's companion, other order", doctor, companion, format.Commander, true},
		{"doctor's companion with a plain commander", companion, plain, format.Commander, false},
		{"a card with itself", partnerA, partnerA, format.Commander, false},
		{"format without a commander", partnerA, partnerB, format.Modern, false},
		{"partners in brawl", partnerA, partnerB, format.Brawl, true},
		{"nil card", partnerA, nil, format.Commander, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, analysis.CanPair(tt.a, tt.b, tt.f))
			assert.Equal(t, tt.want, analysis.CanPair(tt.b, tt.a, tt.f), "pairing is symmetric")
		})
	}
}
```

Note: in the "partner with, naming each other" row `pirNamed` is named `"Pir, Imaginative Rascal"` and `toothy` names it, and `pirNamed` names `"Toothy, Imaginary Friend"`. In "not naming each other", `pirate` is named `"Pir"`, so `toothy` does not name it.

- [ ] **Step 3: Run to verify they fail**

Run: `gotestsum -- -run 'TestCanCommand|TestCanPair' ./internal/analysis/`
Expected: FAIL, `undefined: analysis.CanCommand`.

- [ ] **Step 4: Write the implementation**

Create `internal/analysis/eligibility.go`:

```go
package analysis

import (
	"regexp"
	"slices"
	"strings"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

// Scryfall's spelling of the keywords that let two Cards lead a Deck as a Pair.
const (
	keywordPartner     = "Partner"
	keywordPartnerWith = "Partner with"
	keywordFriends     = "Friends forever"
	keywordBackground  = "Choose a Background"
	keywordDoctor      = "Doctor's companion"
)

// Words of type lines.
const (
	typeLegendary    = "Legendary"
	typeCreature     = "Creature"
	typePlaneswalker = "Planeswalker"
	typeBackground   = "Background"
	typeVehicle      = "Vehicle"
	typeSpacecraft   = "Spacecraft"
	typeTimeLord     = "Time"
	typeLordWord     = "Lord"
	typeDoctor       = "Doctor"

	typeSeparator = "—"
	canBeCommand  = "can be your commander"
)

var (
	// partnerWithRE reads the name a "Partner with" Card names.
	partnerWithRE = regexp.MustCompile(`(?mi)^Partner with ([^\n(]+?)\s*(?:\(|$)`)

	// partnerKindRE reads the kind of a restricted partner, as in "Partner—Survivors".
	partnerKindRE = regexp.MustCompile(`(?mi)^Partner\s*—\s*([^\n(]+?)\s*(?:\(|$)`)
)

// CanCommand reports whether c may be a Commander in f. That is a legendary creature,
// a legendary Vehicle or Spacecraft that has power and toughness, or a Card whose text
// says it can be your commander. The brawl formats also allow a legendary planeswalker.
// The type is read from the front face. A Format without a Commander allows nothing.
func CanCommand(c *card.Card, f format.Format) bool {
	if c == nil || len(c.Faces) == 0 || !f.HasCommander() {
		return false
	}

	if saysCommander(c) {
		return true
	}

	types, subtypes := typeWords(c.Faces[0])
	if !slices.Contains(types, typeLegendary) {
		return false
	}

	switch {
	case slices.Contains(types, typeCreature):
		return true
	case slices.Contains(subtypes, typeVehicle) || slices.Contains(subtypes, typeSpacecraft):
		return c.Faces[0].Power != "" && c.Faces[0].Toughness != ""
	case slices.Contains(types, typePlaneswalker):
		return f == format.Brawl || f == format.StandardBrawl
	}

	return false
}

// CanPair reports whether a and b may lead a Deck together in f, by Partner, Partner
// with, Friends forever, Choose a Background, or Doctor's companion. The order of a and
// b does not matter.
func CanPair(a, b *card.Card, f format.Format) bool {
	if a == nil || b == nil || !f.HasCommander() || card.NameKey(a.Name) == card.NameKey(b.Name) {
		return false
	}

	both := CanCommand(a, f) && CanCommand(b, f)

	switch {
	case isPartnerPair(a, b), isPartnerWithPair(a, b), hasKeyword(a, keywordFriends) && hasKeyword(b, keywordFriends):
		return both
	case isBackgroundPair(a, b, f), isBackgroundPair(b, a, f):
		return true
	case isDoctorPair(a, b, f), isDoctorPair(b, a, f):
		return true
	}

	return false
}

// isPartnerPair reports whether a and b are generic partners, or restricted partners
// of the same kind. A "Partner with" Card pairs only with the Card it names.
func isPartnerPair(a, b *card.Card) bool {
	if !hasKeyword(a, keywordPartner) || !hasKeyword(b, keywordPartner) ||
		hasKeyword(a, keywordPartnerWith) || hasKeyword(b, keywordPartnerWith) {
		return false
	}

	return partnerKind(a) == partnerKind(b)
}

// partnerKind returns the kind of a restricted partner, or "" for a generic one.
func partnerKind(c *card.Card) string {
	for _, face := range c.Faces {
		if m := partnerKindRE.FindStringSubmatch(face.RulesText); m != nil {
			return strings.ToLower(m[1])
		}
	}

	return ""
}

// isPartnerWithPair reports whether a and b each name the other.
func isPartnerWithPair(a, b *card.Card) bool {
	return hasKeyword(a, keywordPartnerWith) && hasKeyword(b, keywordPartnerWith) &&
		namesPartner(a, b) && namesPartner(b, a)
}

// namesPartner reports whether c says "Partner with" followed by the name of other.
func namesPartner(c, other *card.Card) bool {
	for _, face := range c.Faces {
		m := partnerWithRE.FindStringSubmatch(face.RulesText)
		if m == nil {
			continue
		}

		named := card.NameKey(m[1])
		if named == card.NameKey(other.Name) || named == card.NameKey(other.Faces[0].Name) {
			return true
		}
	}

	return false
}

// isBackgroundPair reports whether chooser can choose a Background and bg is one.
func isBackgroundPair(chooser, bg *card.Card, f format.Format) bool {
	if !hasKeyword(chooser, keywordBackground) || !CanCommand(chooser, f) || len(bg.Faces) == 0 {
		return false
	}

	_, subtypes := typeWords(bg.Faces[0])

	return slices.Contains(subtypes, typeBackground)
}

// isDoctorPair reports whether companion is a Doctor's companion and doctor is a
// legendary Time Lord Doctor creature.
func isDoctorPair(companion, doctor *card.Card, f format.Format) bool {
	if !hasKeyword(companion, keywordDoctor) || !CanCommand(companion, f) || !CanCommand(doctor, f) {
		return false
	}

	_, subtypes := typeWords(doctor.Faces[0])

	return slices.Contains(subtypes, typeTimeLord) && slices.Contains(subtypes, typeLordWord) &&
		slices.Contains(subtypes, typeDoctor)
}

// hasKeyword reports whether c has the keyword, ignoring case.
func hasKeyword(c *card.Card, keyword string) bool {
	return slices.ContainsFunc(c.Keywords, func(k string) bool { return strings.EqualFold(k, keyword) })
}

// saysCommander reports whether any face says the Card can be your commander.
func saysCommander(c *card.Card) bool {
	return slices.ContainsFunc(c.Faces, func(f card.Face) bool {
		return strings.Contains(strings.ToLower(f.RulesText), canBeCommand)
	})
}

// typeWords splits a face's type line into the words before and after the dash.
func typeWords(f card.Face) ([]string, []string) {
	types, subtypes, _ := strings.Cut(f.TypeLine, typeSeparator)

	return strings.Fields(types), strings.Fields(subtypes)
}
```

Notes for the implementer: `typeTimeLord = "Time"` and `typeLordWord = "Lord"` exist because "Time Lord" is two words on a type line. If the linter dislikes the odd names, rename them `subtypeTime` and `subtypeLord`.

- [ ] **Step 5: Run the tests**

Run: `gotestsum -- -race ./internal/analysis/`
Expected: PASS.

- [ ] **Step 6: Commit**

Run: `mise run lint`
Run: `jj commit -m "feat(analysis): decide who can be a Commander and who can be a Pair"`

---

### Task 4: Find the Commander and the Library

**Files:**
- Create: `internal/analysis/commander.go`, `internal/analysis/commander_test.go`
- Modify: `internal/deck/resolved.go`, `internal/deck/deck_test.go` (or a new `internal/deck/resolved_test.go`)
- Generated: `internal/analysis/source_string.go`, `internal/analysis/hint_string.go`

**Interfaces:**
- Consumes: `CanCommand`, `CanPair` (Task 3); `deck.Resolved`, `deck.Slot`, `deck.Entry` with `Line`, `Quantity`, `Section`; `format.Format`.
- Produces:
  - `func (r *Resolved) Library() []Slot` in `deck`
  - `type Source int`: `SourceNone, SourceFlag, SourceHeader, SourceAssumed`
  - `type Hint int`: `HintNone, HintCommanderDeck, HintConstructedDeck, HintStandardBrawlDeck`
  - `type CommanderOptions struct { Format format.Format; Names []string }`
  - `type CommanderResult struct { Deck *deck.Resolved; Source Source; Hint Hint; FlagIgnored bool }`
  - `func FindCommanders(d *deck.Resolved, opts CommanderOptions) (*CommanderResult, error)`
  - errors `ErrCommanderNotInDeck, ErrCommanderNoCard, ErrTooManyCommanders, ErrNotCommander, ErrNotPair`

- [ ] **Step 1: Write the failing `Library` test**

Create `internal/deck/resolved_test.go`:

```go
package deck_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

func TestResolved_LibraryLeavesOutCommandersAndSideboard(t *testing.T) {
	cmdr := deck.Slot{Card: &card.Card{Name: "Atraxa"}}
	ring := deck.Slot{Card: &card.Card{Name: "Sol Ring"}}
	needle := deck.Slot{Card: &card.Card{Name: "Pithing Needle"}}

	r := &deck.Resolved{Commanders: []deck.Slot{cmdr}, Main: []deck.Slot{ring}, Sideboard: []deck.Slot{needle}}

	assert.Equal(t, []deck.Slot{ring}, r.Library())
}
```

Run: `gotestsum -- -run TestResolved_Library ./internal/deck/` — Expected: FAIL (`Library` undefined).

Add to `internal/deck/resolved.go`:

```go
// Library returns the slots of the cards a player draws from: the main deck. A
// Commander is never in it, because it starts the game outside the Library, and neither
// is the Sideboard. Every draw probability is computed over this.
func (r *Resolved) Library() []Slot { return r.Main }
```

Run the test again. Expected: PASS.

- [ ] **Step 2: Write the failing detection tests**

Create `internal/analysis/commander_test.go`:

```go
package analysis_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

var (
	atraxa  = mk("Atraxa, Praetors' Voice", "Legendary Creature — Phyrexian Angel", "Flying")
	tymna   = mk("Tymna the Weaver", "Legendary Creature — Human", "Partner", "Partner")
	thrasio = mk("Thrasios, Triton Hero", "Legendary Creature — Merfolk", "Partner", "Partner")
	solRing = mk("Sol Ring", "Artifact", "")
	bolt    = mk("Lightning Bolt", "Instant", "")
	forest  = mk("Forest", "Basic Land — Forest", "")
)

// slot builds a slot for line number n.
func slot(n, qty int, section deck.Section, c *card.Card) deck.Slot {
	name := "Unknown Card"
	if c != nil {
		name = c.Name
	}

	return deck.Slot{
		Entry: deck.Entry{Quantity: qty, Name: name, Section: section, Line: n},
		Card:  c,
	}
}

func mainSlot(n int, c *card.Card) deck.Slot { return slot(n, 1, deck.SectionMain, c) }

func names(ss []deck.Slot) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = s.Entry.Name
	}

	return out
}

func find(t *testing.T, d *deck.Resolved, f format.Format, flagged ...string) *analysis.CommanderResult {
	t.Helper()

	res, err := analysis.FindCommanders(d, analysis.CommanderOptions{Format: f, Names: flagged})
	require.NoError(t, err)

	return res
}

func TestFindCommanders_AssumesLineOne(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, atraxa), mainSlot(2, solRing), mainSlot(3, bolt)}}

	res := find(t, d, format.Commander)

	assert.Equal(t, analysis.SourceAssumed, res.Source)
	assert.Equal(t, []string{atraxa.Name}, names(res.Deck.Commanders))
	assert.Equal(t, []string{"Sol Ring", "Lightning Bolt"}, names(res.Deck.Library()))
	assert.Len(t, d.Main, 3, "the input is not changed")
	assert.Empty(t, d.Commanders, "the input is not changed")
}

func TestFindCommanders_AssumesAPair(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, tymna), mainSlot(2, thrasio), mainSlot(3, solRing)}}

	res := find(t, d, format.Commander)

	assert.Equal(t, analysis.SourceAssumed, res.Source)
	assert.Equal(t, []string{tymna.Name, thrasio.Name}, names(res.Deck.Commanders))
	assert.Equal(t, []string{"Sol Ring"}, names(res.Deck.Library()))
}

func TestFindCommanders_LineTwoThatCannotPairStaysInTheLibrary(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, atraxa), mainSlot(2, tymna), mainSlot(3, solRing)}}

	res := find(t, d, format.Commander)

	assert.Equal(t, []string{atraxa.Name}, names(res.Deck.Commanders))
	assert.Equal(t, []string{tymna.Name, "Sol Ring"}, names(res.Deck.Library()))
}

func TestFindCommanders_UndetectedKeepsEveryCardInTheLibrary(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, solRing), mainSlot(2, atraxa), mainSlot(3, bolt)}}

	res := find(t, d, format.Commander)

	assert.Equal(t, analysis.SourceNone, res.Source)
	assert.Empty(t, res.Deck.Commanders)
	assert.Len(t, res.Deck.Library(), 3, "line 1 is not a Commander, and nothing further down is searched")
}

func TestFindCommanders_NonCommanderFormatFindsNothing(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, atraxa), mainSlot(2, solRing)}}

	res := find(t, d, format.Standard)

	assert.Equal(t, analysis.SourceNone, res.Source)
	assert.Empty(t, res.Deck.Commanders)
	assert.Len(t, res.Deck.Library(), 2)
	assert.False(t, res.FlagIgnored)
}

func TestFindCommanders_HeaderIsTrustedAsWritten(t *testing.T) {
	notEligible := mk("Sol Ring", "Artifact", "")
	d := &deck.Resolved{
		Commanders: []deck.Slot{slot(2, 1, deck.SectionCommander, notEligible)},
		Main:       []deck.Slot{mainSlot(4, atraxa)},
	}

	res := find(t, d, format.Commander)

	assert.Equal(t, analysis.SourceHeader, res.Source)
	assert.Equal(t, []string{"Sol Ring"}, names(res.Deck.Commanders))
	assert.Equal(t, []string{atraxa.Name}, names(res.Deck.Library()), "line 1 is not assumed when a header exists")
}

func TestFindCommanders_LineOneThatIsNotInMainIsNotAssumed(t *testing.T) {
	tests := map[string]*deck.Resolved{
		"quantity above one": {Main: []deck.Slot{slot(1, 2, deck.SectionMain, atraxa), mainSlot(2, solRing)}},
		"no card has that name": {Main: []deck.Slot{mainSlot(1, nil), mainSlot(2, solRing)}},
		"first line is in the sideboard": {
			Main:      []deck.Slot{mainSlot(2, atraxa)},
			Sideboard: []deck.Slot{slot(1, 1, deck.SectionSideboard, bolt)},
		},
	}

	for name, d := range tests {
		t.Run(name, func(t *testing.T) {
			res := find(t, d, format.Commander)

			assert.Equal(t, analysis.SourceNone, res.Source)
			assert.Empty(t, res.Deck.Commanders)
		})
	}
}

func TestFindCommanders_Flag(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, solRing), mainSlot(2, atraxa), mainSlot(3, bolt)}}

	res := find(t, d, format.Commander, "atraxa, praetors' voice")

	assert.Equal(t, analysis.SourceFlag, res.Source)
	assert.Equal(t, []string{atraxa.Name}, names(res.Deck.Commanders))
	assert.Equal(t, []string{"Sol Ring", "Lightning Bolt"}, names(res.Deck.Library()))
}

func TestFindCommanders_FlagPair(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, solRing), mainSlot(2, tymna), mainSlot(3, thrasio)}}

	res := find(t, d, format.Commander, thrasio.Name, tymna.Name)

	assert.Equal(t, []string{thrasio.Name, tymna.Name}, names(res.Deck.Commanders))
	assert.Equal(t, []string{"Sol Ring"}, names(res.Deck.Library()))
}

func TestFindCommanders_FlagTakesOneCopy(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{slot(1, 3, deck.SectionMain, atraxa)}}

	res := find(t, d, format.Commander, atraxa.Name)

	require.Len(t, res.Deck.Commanders, 1)
	assert.Equal(t, 1, res.Deck.Commanders[0].Entry.Quantity)
	require.Len(t, res.Deck.Library(), 1)
	assert.Equal(t, 2, res.Deck.Library()[0].Entry.Quantity)
	assert.Equal(t, 3, d.Main[0].Entry.Quantity, "the input is not changed")
}

func TestFindCommanders_FlagTakesFromTheSideboardWhenNotInMain(t *testing.T) {
	d := &deck.Resolved{
		Main:      []deck.Slot{mainSlot(1, solRing)},
		Sideboard: []deck.Slot{slot(2, 1, deck.SectionSideboard, atraxa)},
	}

	res := find(t, d, format.Commander, atraxa.Name)

	assert.Equal(t, []string{atraxa.Name}, names(res.Deck.Commanders))
	assert.Empty(t, res.Deck.Sideboard)
}

func TestFindCommanders_FlagWinsOverTheHeader(t *testing.T) {
	d := &deck.Resolved{
		Commanders: []deck.Slot{slot(1, 1, deck.SectionCommander, tymna)},
		Main:       []deck.Slot{mainSlot(3, atraxa)},
	}

	res := find(t, d, format.Commander, atraxa.Name)

	assert.Equal(t, analysis.SourceFlag, res.Source)
	assert.Equal(t, []string{atraxa.Name}, names(res.Deck.Commanders))
	assert.Equal(t, []string{tymna.Name}, names(res.Deck.Library()), "the header's Card goes back to the main deck")
}

func TestFindCommanders_FlagErrors(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{
		mainSlot(1, atraxa), mainSlot(2, tymna), mainSlot(3, solRing), mainSlot(4, nil),
	}}
	d.Main[3].Entry.Name = "Mystery Card"

	tests := []struct {
		name  string
		names []string
		want  error
	}{
		{"not in the decklist", []string{"Black Lotus"}, analysis.ErrCommanderNotInDeck},
		{"no card has the name", []string{"Mystery Card"}, analysis.ErrCommanderNoCard},
		{"three names", []string{atraxa.Name, tymna.Name, solRing.Name}, analysis.ErrTooManyCommanders},
		{"one card that cannot be a commander", []string{solRing.Name}, analysis.ErrNotCommander},
		{"two cards that cannot be a pair", []string{atraxa.Name, tymna.Name}, analysis.ErrNotPair},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := analysis.FindCommanders(d, analysis.CommanderOptions{Format: format.Commander, Names: tt.names})

			require.ErrorIs(t, err, tt.want)
		})
	}
}

func TestFindCommanders_FlagIsIgnoredWithoutACommanderFormat(t *testing.T) {
	d := &deck.Resolved{Main: []deck.Slot{mainSlot(1, atraxa)}}

	res := find(t, d, format.Modern, atraxa.Name)

	assert.True(t, res.FlagIgnored)
	assert.Empty(t, res.Deck.Commanders)
	assert.Equal(t, analysis.SourceNone, res.Source)
}

// bulk returns a main deck of n basic lands behind the given slots.
func bulk(first []deck.Slot, n int) []deck.Slot {
	return append(first, slot(len(first)+1, n, deck.SectionMain, forest))
}

func TestFindCommanders_Hints(t *testing.T) {
	commanderDeck := &deck.Resolved{Main: bulk([]deck.Slot{mainSlot(1, atraxa)}, 98)} // 99 cards
	constructedDeck := &deck.Resolved{Main: bulk([]deck.Slot{slot(1, 4, deck.SectionMain, bolt)}, 56)}
	sixtyWithCommander := &deck.Resolved{Main: bulk([]deck.Slot{mainSlot(1, atraxa)}, 59)}
	singleton := &deck.Resolved{Main: bulk([]deck.Slot{mainSlot(1, atraxa), mainSlot(2, bolt)}, 97)}

	tests := []struct {
		name string
		d    *deck.Resolved
		f    format.Format
		want analysis.Hint
	}{
		{"a Commander deck in a 60-card format", commanderDeck, format.Standard, analysis.HintCommanderDeck},
		{"a Commander deck in the right format", singleton, format.Commander, analysis.HintNone},
		{"a 60-card deck in a Commander format", constructedDeck, format.Commander, analysis.HintConstructedDeck},
		{"a 60-card deck with a Commander in a Commander format", sixtyWithCommander, format.Commander, analysis.HintStandardBrawlDeck},
		{"a 60-card deck with a Commander in standardbrawl", sixtyWithCommander, format.StandardBrawl, analysis.HintNone},
		{"a constructed deck in a constructed format", constructedDeck, format.Modern, analysis.HintNone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, find(t, tt.d, tt.f).Hint)
		})
	}
}
```

- [ ] **Step 3: Run to verify they fail**

Run: `gotestsum -- ./internal/analysis/`
Expected: FAIL, `undefined: analysis.FindCommanders`.

- [ ] **Step 4: Write the implementation**

Create `internal/analysis/commander.go`:

```go
package analysis

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/deck"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

//go:generate stringer -type=Source,Hint

// Source is how the Commanders of a Deck were found.
type Source int

// The sources, in the order they are tried.
const (
	SourceNone     Source = iota + 1 // no Commander was found
	SourceFlag                       // named with --commander
	SourceHeader                     // listed under a Commander header
	SourceAssumed                    // line 1, and line 2 if it can be paired
)

// Hint says what a Deck looks like when that does not fit its Format.
type Hint int

// The hints.
const (
	HintNone              Hint = iota + 1
	HintCommanderDeck          // a Commander deck in a Format without a Commander
	HintConstructedDeck        // a 60-card deck in a Format with a Commander
	HintStandardBrawlDeck      // a 60-card deck with a Commander in a larger Commander Format
)

// Errors for a --commander name that cannot be used. Each is wrapped with the name.
var (
	ErrCommanderNotInDeck = errors.New("is not in the decklist")
	ErrCommanderNoCard    = errors.New("is not the name of a card")
	ErrTooManyCommanders  = errors.New("a deck has at most two Commanders")
	ErrNotCommander       = errors.New("cannot be a Commander in this format")
	ErrNotPair            = errors.New("cannot be paired")
)

// Sizes used to judge whether a Deck fits its Format, and how many Commanders there are.
const (
	maxCommanders = 2
	hintBelow     = 2 // a Deck this many cards short of 100 may still be a Commander deck
	hintAbove     = 1 // and one card over
	anyNumber     = "any number of cards named"
	basicType     = "Basic"
)

// CommanderOptions is what FindCommanders needs besides the Deck.
type CommanderOptions struct {
	Format format.Format
	Names  []string // from --commander, in the order given
}

// CommanderResult is a Deck with its Commanders found.
type CommanderResult struct {
	Deck        *deck.Resolved // a new Deck; the one passed in is not changed
	Source      Source
	Hint        Hint
	FlagIgnored bool // --commander was given for a Format without a Commander
}

// FindCommanders finds the Commanders of d. The first match wins: the names in opts,
// then a Commander header, then line 1 if that Card can be a Commander, with line 2 if
// the two can be paired. Nothing further down is searched. If none is found, every Card
// stays in the Library. A named Commander that cannot be used is an error.
func FindCommanders(d *deck.Resolved, opts CommanderOptions) (*CommanderResult, error) {
	res := &CommanderResult{Deck: d, Source: SourceNone}

	if !opts.Format.HasCommander() {
		res.FlagIgnored = len(opts.Names) > 0
		if len(d.Commanders) > 0 {
			res.Source = SourceHeader
		}

		res.Hint = hintFor(res, opts.Format)

		return res, nil
	}

	switch {
	case len(opts.Names) > 0:
		named, err := fromFlag(d, opts)
		if err != nil {
			return nil, err
		}

		res.Deck, res.Source = named, SourceFlag
	case len(d.Commanders) > 0:
		res.Source = SourceHeader
	default:
		if assumed := assume(d, opts.Format); assumed != nil {
			res.Deck, res.Source = assumed, SourceAssumed
		}
	}

	res.Hint = hintFor(res, opts.Format)

	return res, nil
}

// fromFlag returns a copy of d whose Commanders are the cards named in opts.
func fromFlag(d *deck.Resolved, opts CommanderOptions) (*deck.Resolved, error) {
	if len(opts.Names) > maxCommanders {
		return nil, fmt.Errorf("%w (got %d --commander names)", ErrTooManyCommanders, len(opts.Names))
	}

	out := &deck.Resolved{
		// Cards under a Commander header go back to the main deck: the flag wins.
		Main:      slices.Concat(d.Commanders, d.Main),
		Sideboard: slices.Clone(d.Sideboard),
	}

	for _, name := range opts.Names {
		s, ok := take(&out.Main, name)
		if !ok {
			s, ok = take(&out.Sideboard, name)
		}

		if !ok {
			return nil, fmt.Errorf("--commander %q %w", name, ErrCommanderNotInDeck)
		}

		if s.Card == nil {
			return nil, fmt.Errorf("--commander %q %w", name, ErrCommanderNoCard)
		}

		out.Commanders = append(out.Commanders, s)
	}

	return out, validate(out.Commanders, opts.Format)
}

// validate checks that cs may lead a Deck in f.
func validate(cs []deck.Slot, f format.Format) error {
	switch len(cs) {
	case 1:
		if !CanCommand(cs[0].Card, f) {
			return fmt.Errorf("--commander %q %w", cs[0].Card.Name, ErrNotCommander)
		}
	case maxCommanders:
		if !CanPair(cs[0].Card, cs[1].Card, f) {
			return fmt.Errorf("--commander %q and %q %w", cs[0].Card.Name, cs[1].Card.Name, ErrNotPair)
		}
	}

	return nil
}

// take removes one copy of the card named name from *list and returns it as a slot of
// one copy. It reports false if the list has no such card.
func take(list *[]deck.Slot, name string) (deck.Slot, bool) {
	key := card.NameKey(name)

	i := slices.IndexFunc(*list, func(s deck.Slot) bool {
		return card.NameKey(s.Entry.Name) == key || (s.Card != nil && card.NameKey(s.Card.Name) == key)
	})
	if i < 0 {
		return deck.Slot{}, false
	}

	one := (*list)[i]
	one.Entry.Quantity = 1

	if (*list)[i].Entry.Quantity > 1 {
		(*list)[i].Entry.Quantity--
	} else {
		*list = slices.Delete(*list, i, i+1)
	}

	return one, true
}

// assume returns a copy of d led by line 1, and line 2 if it can be paired with it. It
// returns nil if line 1 cannot be a Commander.
func assume(d *deck.Resolved, f format.Format) *deck.Resolved {
	first := firstSlots(d)
	if len(first) == 0 || !plainMain(first[0]) || !CanCommand(first[0].Card, f) {
		return nil
	}

	chosen := []deck.Slot{first[0]}
	if len(first) == maxCommanders && plainMain(first[1]) && CanPair(first[0].Card, first[1].Card, f) {
		chosen = append(chosen, first[1])
	}

	main := slices.DeleteFunc(slices.Clone(d.Main), func(s deck.Slot) bool {
		return slices.ContainsFunc(chosen, func(c deck.Slot) bool { return c.Entry.Line == s.Entry.Line })
	})

	return &deck.Resolved{Commanders: chosen, Main: main, Sideboard: d.Sideboard}
}

// firstSlots returns the first two slots of the Decklist in file order.
func firstSlots(d *deck.Resolved) []deck.Slot {
	all := slices.Concat(d.Main, d.Sideboard)
	slices.SortStableFunc(all, func(a, b deck.Slot) int { return cmp.Compare(a.Entry.Line, b.Entry.Line) })

	return all[:min(maxCommanders, len(all))]
}

// plainMain reports whether s is one copy of a known Card in the main deck.
func plainMain(s deck.Slot) bool {
	return s.Entry.Section == deck.SectionMain && s.Entry.Quantity == 1 && s.Card != nil
}

// hintFor says whether the Deck of res looks wrong for f.
func hintFor(res *CommanderResult, f format.Format) Hint {
	d := res.Deck
	total := copies(d.Commanders) + copies(d.Main)

	switch {
	case !f.HasCommander():
		size := format.Commander.Rules().MinSize
		if total >= size-hintBelow && total <= size+hintAbove && looksLikeCommander(d) {
			return HintCommanderDeck
		}
	case res.Source == SourceNone:
		if repeatsNonBasic(d.Main) {
			return HintConstructedDeck
		}
	case total == format.StandardBrawl.Rules().MinSize && f != format.StandardBrawl:
		return HintStandardBrawlDeck
	}

	return HintNone
}

// looksLikeCommander reports whether d has a Commander header, or would have an assumed
// Commander in the commander format.
func looksLikeCommander(d *deck.Resolved) bool {
	return len(d.Commanders) > 0 || assume(d, format.Commander) != nil
}

// repeatsNonBasic reports whether any Card other than a basic land, or one that allows
// any number of copies, has more than one copy.
func repeatsNonBasic(main []deck.Slot) bool {
	counts := make(map[string]int)

	for _, s := range main {
		if s.Card == nil || len(s.Card.Faces) == 0 || allowsAnyNumber(s.Card) {
			continue
		}

		types, _ := typeWords(s.Card.Faces[0])
		if slices.Contains(types, basicType) {
			continue
		}

		key := card.NameKey(s.Card.Name)

		counts[key] += s.Entry.Quantity
		if counts[key] > 1 {
			return true
		}
	}

	return false
}

func allowsAnyNumber(c *card.Card) bool {
	return slices.ContainsFunc(c.Faces, func(f card.Face) bool {
		return strings.Contains(strings.ToLower(f.RulesText), anyNumber)
	})
}

func copies(ss []deck.Slot) int {
	n := 0
	for _, s := range ss {
		n += s.Entry.Quantity
	}

	return n
}
```

Note: `hintFor`'s `switch` has three `case` arms that each return from inside an `if` or directly; the final `return HintNone` covers the fall-through.

- [ ] **Step 5: Generate stringers and run the tests**

Run: `go generate ./internal/analysis/`
Run: `gotestsum -- -race ./internal/analysis/ ./internal/deck/`
Expected: PASS. If a hint test fails on its totals, recount: `bulk` adds one slot of `n` Forests after the given slots, and a total is Commanders plus Main copies.

- [ ] **Step 6: Commit**

Run: `mise run lint`
Run: `jj commit -m "feat(analysis): find the Commander and the Library"`

---

### Task 5: Pick the format and report in `app`

**Files:**
- Create: `internal/app/deck.go`, `internal/app/deck_test.go`
- Modify: `internal/app/curve.go`, `internal/app/curve_test.go`

**Interfaces:**
- Consumes: `analysis.FindCommanders`, `analysis.Source*`, `analysis.Hint*`, `format.Parse`, `app.Resolve`, `CardLookup`, `config.Config.Format`.
- Produces:
  - `type DeckOptions struct { Format string; Commanders []string }`
  - `type Messages struct { Notes, Warnings []string }`
  - `type Deck struct { Resolved *deck.Resolved; Format format.Format; Messages Messages }`
  - `func (a *App) Format(opts DeckOptions) (format.Format, error)`
  - `func (a *App) OpenDeck(ctx context.Context, lookup CardLookup, list *deck.Decklist, opts DeckOptions) (*Deck, error)`
  - `func (a *App) Curve(ctx context.Context, lookup CardLookup, list *deck.Decklist, opts DeckOptions) (*analysis.CurveResult, Messages, error)`

- [ ] **Step 1: Write the failing tests**

Create `internal/app/deck_test.go`:

```go
package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/config"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

func legend(name string) *card.Card {
	return &card.Card{ID: name, Name: name, Faces: []card.Face{{Name: name, TypeLine: "Legendary Creature — Human"}}}
}

func spell(name string) *card.Card {
	return &card.Card{ID: name, Name: name, Faces: []card.Face{{Name: name, TypeLine: "Instant"}}}
}

func appWithFormat(t *testing.T, name string) *app.App {
	t.Helper()

	cfg := config.GetDefaults()
	cfg.Format = name

	a, err := app.New(cfg, nil)
	require.NoError(t, err)

	return a
}

func TestApp_Format_FlagThenConfigThenDefault(t *testing.T) {
	a := appWithFormat(t, "modern")

	got, err := a.Format(app.DeckOptions{Format: "commander"})
	require.NoError(t, err)
	assert.Equal(t, format.Commander, got, "the flag wins")

	got, err = a.Format(app.DeckOptions{})
	require.NoError(t, err)
	assert.Equal(t, format.Modern, got, "then the config file")

	got, err = appWithFormat(t, "").Format(app.DeckOptions{})
	require.NoError(t, err)
	assert.Equal(t, format.Standard, got, "then standard")
}

func TestApp_Format_UnknownFlagIsAnError(t *testing.T) {
	_, err := appWithFormat(t, "modern").Format(app.DeckOptions{Format: "modren"})

	require.ErrorIs(t, err, format.ErrUnknown)
}

func TestApp_OpenDeck_NamesAnAssumedCommander(t *testing.T) {
	a := appWithFormat(t, "commander")
	lookup := apptesting.NewFakeLookup(legend("Atraxa"), spell("Sol Ring"))

	d, err := a.OpenDeck(t.Context(), lookup, parsed(t, "1 Atraxa\n1 Sol Ring\n"), app.DeckOptions{})

	require.NoError(t, err)
	require.Len(t, d.Resolved.Commanders, 1)
	assert.Equal(t, []string{"assumed the Commander is Atraxa; use --commander to name it"}, d.Messages.Notes)
	assert.Empty(t, d.Messages.Warnings)
}

func TestApp_OpenDeck_NamesAssumedPair(t *testing.T) {
	a := appWithFormat(t, "commander")
	tymna := legend("Tymna")
	tymna.Keywords = []string{"Partner"}
	thrasios := legend("Thrasios")
	thrasios.Keywords = []string{"Partner"}

	d, err := a.OpenDeck(t.Context(), apptesting.NewFakeLookup(tymna, thrasios),
		parsed(t, "1 Tymna\n1 Thrasios\n"), app.DeckOptions{})

	require.NoError(t, err)
	assert.Equal(t, []string{"assumed the Commander is Tymna and Thrasios; use --commander to name it"}, d.Messages.Notes)
}

func TestApp_OpenDeck_NoCommanderIsAWarning(t *testing.T) {
	a := appWithFormat(t, "commander")
	lookup := apptesting.NewFakeLookup(spell("Sol Ring"))

	d, err := a.OpenDeck(t.Context(), lookup, parsed(t, "1 Sol Ring\n"), app.DeckOptions{})

	require.NoError(t, err)
	require.Len(t, d.Messages.Warnings, 1)
	assert.Contains(t, d.Messages.Warnings[0], "no Commander found")
	assert.Contains(t, d.Messages.Warnings[0], "--commander")
	assert.Len(t, d.Resolved.Library(), 1)
}

func TestApp_OpenDeck_NoCommanderFormatSaysNothing(t *testing.T) {
	a := appWithFormat(t, "standard")
	lookup := apptesting.NewFakeLookup(spell("Sol Ring"))

	d, err := a.OpenDeck(t.Context(), lookup, parsed(t, "1 Sol Ring\n"), app.DeckOptions{})

	require.NoError(t, err)
	assert.Empty(t, d.Messages.Notes)
	assert.Empty(t, d.Messages.Warnings)
}

func TestApp_OpenDeck_FlagIsIgnoredWithoutACommanderFormat(t *testing.T) {
	a := appWithFormat(t, "standard")
	lookup := apptesting.NewFakeLookup(legend("Atraxa"))

	d, err := a.OpenDeck(t.Context(), lookup, parsed(t, "1 Atraxa\n"), app.DeckOptions{Commanders: []string{"Atraxa"}})

	require.NoError(t, err)
	require.Len(t, d.Messages.Warnings, 1)
	assert.Contains(t, d.Messages.Warnings[0], "--commander is ignored")
	assert.Contains(t, d.Messages.Warnings[0], "standard")
}

func TestApp_OpenDeck_BadFlagNameFails(t *testing.T) {
	a := appWithFormat(t, "commander")
	lookup := apptesting.NewFakeLookup(legend("Atraxa"))

	_, err := a.OpenDeck(t.Context(), lookup, parsed(t, "1 Atraxa\n"), app.DeckOptions{Commanders: []string{"Black Lotus"}})

	require.ErrorIs(t, err, analysis.ErrCommanderNotInDeck)
}

// ninetyNine is a Commander-shaped deck that is run without a Commander format.
const ninetyNine = "1 Atraxa\n98 Forest\n"

func TestApp_OpenDeck_HintsAtTheFormat(t *testing.T) {
	lookup := apptesting.NewFakeLookup(
		legend("Atraxa"),
		&card.Card{ID: "f", Name: "Forest", Faces: []card.Face{{Name: "Forest", TypeLine: "Basic Land — Forest"}}},
	)

	d, err := appWithFormat(t, "standard").OpenDeck(t.Context(), lookup, parsed(t, ninetyNine), app.DeckOptions{})

	require.NoError(t, err)
	require.Len(t, d.Messages.Notes, 1)
	assert.Contains(t, d.Messages.Notes[0], "--format commander")
}

func TestApp_OpenDeck_ExplicitFormatSilencesTheHint(t *testing.T) {
	lookup := apptesting.NewFakeLookup(
		legend("Atraxa"),
		&card.Card{ID: "f", Name: "Forest", Faces: []card.Face{{Name: "Forest", TypeLine: "Basic Land — Forest"}}},
	)

	d, err := appWithFormat(t, "standard").OpenDeck(t.Context(), lookup, parsed(t, ninetyNine), app.DeckOptions{Format: "standard"})

	require.NoError(t, err)
	assert.Empty(t, d.Messages.Notes)
}
```

Replace `internal/app/curve_test.go`:

```go
package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/card"
)

func TestCurve(t *testing.T) {
	a, _, _ := setup(t)
	fake := apptesting.NewFakeLookup(
		&card.Card{Name: "Lightning Bolt", ManaValue: 1, Faces: []card.Face{{TypeLine: "Instant"}}},
		&card.Card{Name: "Island", Faces: []card.Face{{TypeLine: "Basic Land — Island"}}},
	)

	res, msgs, err := a.Curve(t.Context(), fake, parsed(t, "4 Lightning Bolt\n10 Island\n1 Lightnig Bolt\n"), app.DeckOptions{})

	require.NoError(t, err)
	assert.Equal(t, 4, res.Spells)
	assert.Equal(t, 10, res.Lands)
	assert.Equal(t, 4, res.Curve[1].Count)
	assert.Equal(t, 14, res.Resolved)
	assert.Equal(t, 15, res.Total)
	assert.Empty(t, msgs.Notes)
	assert.Empty(t, msgs.Warnings)
}

func TestCurve_CountsAnAssumedCommander(t *testing.T) {
	a, _, _ := setup(t)
	legend := &card.Card{Name: "Atraxa", ManaValue: 4, Faces: []card.Face{{TypeLine: "Legendary Creature — Angel"}}}

	res, msgs, err := a.Curve(t.Context(), apptesting.NewFakeLookup(legend),
		parsed(t, "1 Atraxa\n"), app.DeckOptions{Format: "commander"})

	require.NoError(t, err)
	assert.Equal(t, []string{"Atraxa"}, res.Commanders)
	assert.Equal(t, 1, res.Spells)
	assert.Len(t, msgs.Notes, 1)
}
```

- [ ] **Step 2: Run to verify they fail**

Run: `gotestsum -- ./internal/app/`
Expected: FAIL, `undefined: app.DeckOptions`.

- [ ] **Step 3: Write the implementation**

Create `internal/app/deck.go`:

```go
package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/deck"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

// DeckOptions are the flags every deck command shares.
type DeckOptions struct {
	Format     string   // from --format; empty when not given
	Commanders []string // from --commander, in the order given
}

// Messages is what to tell the user about a Deck, as lines for stderr. Notes are
// information; warnings say that something may be wrong.
type Messages struct {
	Notes    []string
	Warnings []string
}

// Deck is a Decklist after its Cards were looked up and its Commanders found.
type Deck struct {
	Resolved *deck.Resolved
	Format   format.Format
	Messages Messages
}

// Format returns the Format to use: --format, then the config file, then standard.
func (a *App) Format(opts DeckOptions) (format.Format, error) {
	name := opts.Format
	if name == "" {
		name = a.cfg.Format
	}

	if name == "" {
		return format.Default, nil
	}

	f, err := format.Parse(name)
	if err != nil {
		return 0, fmt.Errorf("choosing the format: %w", err)
	}

	return f, nil
}

// OpenDeck looks up the Cards of list and finds its Commanders.
func (a *App) OpenDeck(ctx context.Context, lookup CardLookup, list *deck.Decklist, opts DeckOptions) (*Deck, error) {
	f, err := a.Format(opts)
	if err != nil {
		return nil, err
	}

	resolved, err := Resolve(ctx, lookup, list)
	if err != nil {
		return nil, err
	}

	found, err := analysis.FindCommanders(resolved, analysis.CommanderOptions{Format: f, Names: opts.Commanders})
	if err != nil {
		return nil, fmt.Errorf("finding the Commander: %w", err)
	}

	return &Deck{Resolved: found.Deck, Format: f, Messages: messagesFor(found, f, opts.Format != "")}, nil
}

// messagesFor words what FindCommanders found. The format hint is left out when the
// user chose the Format with --format.
func messagesFor(r *analysis.CommanderResult, f format.Format, explicit bool) Messages {
	var m Messages

	if r.FlagIgnored {
		m.Warnings = append(m.Warnings, fmt.Sprintf("--commander is ignored: the %s format has no Commander", f))
	}

	switch {
	case r.Source == analysis.SourceAssumed:
		m.Notes = append(m.Notes, fmt.Sprintf("assumed the Commander is %s; use --commander to name it", commanderNames(r.Deck)))
	case r.Source == analysis.SourceNone && f.HasCommander():
		m.Warnings = append(m.Warnings, "no Commander found, so every card is counted as part of the Library; "+
			"add a Commander header, put the Commander on the first line, or use --commander")
	}

	if !explicit {
		if hint := hintText(r.Hint); hint != "" {
			m.Notes = append(m.Notes, hint)
		}
	}

	return m
}

func commanderNames(d *deck.Resolved) string {
	names := make([]string, len(d.Commanders))
	for i, s := range d.Commanders {
		names[i] = s.Card.Name
	}

	return strings.Join(names, " and ")
}

func hintText(h analysis.Hint) string {
	switch h {
	case analysis.HintCommanderDeck:
		return "this deck looks like a Commander deck; use --format commander to analyze it as one"
	case analysis.HintConstructedDeck:
		return "this deck has more than one copy of some cards and no Commander; use --format standard or another 60-card format"
	case analysis.HintStandardBrawlDeck:
		return "this 60-card deck has a Commander; use --format standardbrawl to analyze it as one"
	case analysis.HintNone:
		return ""
	}

	return ""
}
```

Replace `internal/app/curve.go`:

```go
package app

import (
	"context"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/deck"
)

// Curve looks up the Cards of list, finds its Commanders, and counts its spells by mana
// value. The messages are for stderr.
func (a *App) Curve(
	ctx context.Context, lookup CardLookup, list *deck.Decklist, opts DeckOptions,
) (*analysis.CurveResult, Messages, error) {
	d, err := a.OpenDeck(ctx, lookup, list, opts)
	if err != nil {
		return nil, Messages{}, err
	}

	return analysis.Curve(d.Resolved), d.Messages, nil
}
```

- [ ] **Step 4: Run the tests**

Run: `gotestsum -- -race ./internal/app/`
Expected: PASS. (`cmd` does not build yet because `Curve` changed; that is Task 6.)

- [ ] **Step 5: Commit**

Run: `jj commit -m "feat(app): choose the format and report on the Commander"`

(Lint will flag `cmd/curve.go` until Task 6. If the commit hook runs `mise run lint`, do Tasks 5 and 6 together and commit once at the end of Task 6.)

---

### Task 6: The flags and the `curve` command

**Files:**
- Create: `internal/cli/deckflags.go`, `internal/cli/deckflags_test.go`
- Modify: `internal/cli/output.go`, `cmd/curve.go`, `cmd/curve_test.go`

**Interfaces:**
- Consumes: `app.DeckOptions`, `app.Messages`, `App.Format`, `App.Curve` (Task 5); `format.Names()`.
- Produces:
  - `type DeckFlags struct { Format string; Commanders []string }`
  - `func AddDeckFlags(cmd *cobra.Command) *DeckFlags`
  - `func (w *OutputWriter) Note(msg string)` (stderr, `Note: ` prefix, hidden by `--quiet`)

- [ ] **Step 1: Write the failing tests**

Create `internal/cli/deckflags_test.go`:

```go
package cli_test

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/cli"
)

func TestAddDeckFlags(t *testing.T) {
	cmd := &cobra.Command{Use: "x", RunE: func(*cobra.Command, []string) error { return nil }}
	flags := cli.AddDeckFlags(cmd)

	cmd.SetArgs([]string{"--format", "modern", "--commander", "Thrasios, Triton Hero", "--commander", "Tymna the Weaver"})
	require.NoError(t, cmd.Execute())

	assert.Equal(t, "modern", flags.Format)
	assert.Equal(t, []string{"Thrasios, Triton Hero", "Tymna the Weaver"}, flags.Commanders,
		"a comma in a card name must not split it")
}

func TestAddDeckFlags_DefaultsAreEmpty(t *testing.T) {
	cmd := &cobra.Command{Use: "x", RunE: func(*cobra.Command, []string) error { return nil }}
	flags := cli.AddDeckFlags(cmd)

	cmd.SetArgs(nil)
	require.NoError(t, cmd.Execute())

	assert.Empty(t, flags.Format)
	assert.Empty(t, flags.Commanders)
}
```

Append to `cmd/curve_test.go` (add imports as needed: `strings` is already imported):

```go
// commanderDeck has a legendary creature on line 1, which the fixture knows.
const commanderDeck = "1 Tinybones, Trinket Thief\n1 Lightning Bolt\n1 Arcane Signet\n4 Command Tower\n"

func TestCurveCmd_AssumesTheCommander(t *testing.T) {
	source := syncedSource(t, time.Now())

	stdout, stderr, err := runCurve(t, source, commanderDeck, "--json", "--format", "commander")

	require.NoError(t, err)
	assert.Contains(t, stderr, "assumed the Commander is Tinybones, Trinket Thief")

	var res analysis.CurveResult
	require.NoError(t, json.Unmarshal([]byte(stdout), &res))
	assert.Equal(t, []string{"Tinybones, Trinket Thief"}, res.Commanders)
}

func TestCurveCmd_CommanderFlagWithACommaInTheName(t *testing.T) {
	source := syncedSource(t, time.Now())
	deckText := "1 Lightning Bolt\n1 Tinybones, Trinket Thief\n"

	stdout, stderr, err := runCurve(t, source, deckText, "--json", "--format", "commander",
		"--commander", "Tinybones, Trinket Thief")

	require.NoError(t, err)
	assert.NotContains(t, stderr, "assumed")

	var res analysis.CurveResult
	require.NoError(t, json.Unmarshal([]byte(stdout), &res))
	assert.Equal(t, []string{"Tinybones, Trinket Thief"}, res.Commanders)
}

func TestCurveCmd_CommanderFlagNotInTheDeckFails(t *testing.T) {
	source := syncedSource(t, time.Now())

	_, _, err := runCurve(t, source, commanderDeck, "--format", "commander", "--commander", "Black Lotus")

	require.ErrorIs(t, err, analysis.ErrCommanderNotInDeck)
}

func TestCurveCmd_UnknownFormatFailsBeforeDownloading(t *testing.T) {
	setDefaultConfig(t, "")
	source := mocks.NewMockCardSource(t) // any call to it fails the test

	_, _, err := runCurve(t, source, commanderDeck, "--format", "modren")

	require.ErrorIs(t, err, format.ErrUnknown)
	assert.ErrorContains(t, err, "modren")
}

func TestCurveCmd_WarnsWhenNoCommanderIsFound(t *testing.T) {
	source := syncedSource(t, time.Now())

	_, stderr, err := runCurve(t, source, "1 Lightning Bolt\n1 Storm Crow\n", "--format", "commander")

	require.NoError(t, err)
	assert.Contains(t, stderr, "Warning: no Commander found")
}

func TestCurveCmd_SuggestsTheFormat(t *testing.T) {
	source := syncedSource(t, time.Now())
	deckText := "1 Tinybones, Trinket Thief\n98 Command Tower\n"

	_, stderr, err := runCurve(t, source, deckText)

	require.NoError(t, err)
	assert.Contains(t, stderr, "Note: this deck looks like a Commander deck; use --format commander")
}

func TestCurveCmd_ExplicitFormatAndQuietSilenceTheNotes(t *testing.T) {
	source := syncedSource(t, time.Now())
	deckText := "1 Tinybones, Trinket Thief\n98 Command Tower\n"

	_, stderr, err := runCurve(t, source, deckText, "--format", "standard")
	require.NoError(t, err)
	assert.NotContains(t, stderr, "Commander deck")

	_, stderr, err = runCurve(t, source, deckText, "--quiet")
	require.NoError(t, err)
	assert.Empty(t, stderr)
}
```

Add the import `"github.com/asphaltbuffet/gomtg/internal/format"` to `cmd/curve_test.go`.

- [ ] **Step 2: Run to verify they fail**

Run: `gotestsum -- ./internal/cli/ ./cmd/`
Expected: FAIL (`undefined: cli.AddDeckFlags`; `cmd` does not build).

- [ ] **Step 3: Write the implementation**

Create `internal/cli/deckflags.go`:

```go
package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/asphaltbuffet/gomtg/internal/format"
)

// DeckFlags holds the flags that every deck command takes.
type DeckFlags struct {
	Format     string   // empty when --format was not given
	Commanders []string // --commander, in the order given
}

// AddDeckFlags adds --format and --commander to cmd and returns where their values go.
// These are local flags, not persistent ones: they mean something only to a command
// that reads a decklist.
func AddDeckFlags(cmd *cobra.Command) *DeckFlags {
	f := &DeckFlags{}

	cmd.Flags().StringVar(&f.Format, "format", "",
		"deck format: "+strings.Join(format.Names(), ", ")+" (default: the config file's setting, then standard)")

	// A string array, not a slice: a slice would split "Thrasios, Triton Hero" at its comma.
	cmd.Flags().StringArrayVar(&f.Commanders, "commander", nil,
		"name the Commander instead of finding it; give it twice for a Pair")

	return f
}
```

In `internal/cli/output.go` add after `Warn`:

```go
// Note prints a note to stderr (suppressed in quiet mode). A note tells the user
// something that was decided for them; a warning says something may be wrong.
func (w *OutputWriter) Note(msg string) {
	if w.quietMode {
		return
	}
	fmt.Fprintln(w.err, "Note: "+msg)
}
```

In `cmd/curve.go`: change `newCurveCmd` so the command is built first, then flags are added.

```go
func newCurveCmd(open openApp) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "curve [file]",
		// ... Short, Long, Example, Args unchanged ...
	}

	flags := cli.AddDeckFlags(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		a, err := open(cmd.Context())
		if err != nil {
			return err
		}

		opts := app.DeckOptions{Format: flags.Format, Commanders: flags.Commanders}

		// A misspelled format fails before any card data is downloaded.
		if _, err = a.Format(opts); err != nil {
			return err
		}

		// ... the existing body, unchanged, up to and including the stale-data warning ...

		res, msgs, err := a.Curve(cmd.Context(), cards, list, opts)
		if err != nil {
			return err
		}

		reportMessages(out, msgs)

		if len(res.Unrecognized) > 0 {
			out.Warn(unrecognizedWarning(res.Unrecognized))
		}

		return out.Result(res, func(w io.Writer) error { return render.Curve(w, res) })
	}

	return cmd
}

// reportMessages prints what the app has to say about the deck.
func reportMessages(out *cli.OutputWriter, m app.Messages) {
	for _, w := range m.Warnings {
		out.Warn(w)
	}

	for _, n := range m.Notes {
		out.Note(n)
	}
}
```

Add `"github.com/asphaltbuffet/gomtg/internal/app"` to the imports. Update the `Long` text: append a paragraph:

```
In a Format with a Commander, the Commander is the first of: the cards named with
--commander (give it twice for a Pair), the cards under a Commander header, or line 1
of the decklist if that card can be a Commander, with line 2 if the two can be
paired. The Format comes from --format, then the config file, then standard.
```

and extend `Example` with `gomtg curve --format commander deck.txt` and `gomtg curve --commander "Tymna the Weaver" --commander "Thrasios, Triton Hero" deck.txt`.

- [ ] **Step 4: Run the full suite**

Run: `gotestsum -- -race ./...`
Expected: PASS. If `TestCurveCmd_SuggestsTheFormat` fails because `Command Tower` is not a known card in the fixture, it is (the existing `curveDeck` uses it); if `Tinybones` fails to resolve, check the fixture name with `rg Tinybones internal/apptesting/testdata/default_cards.jsonl`.

- [ ] **Step 5: Commit**

Run: `mise run lint`
Run: `mise run test`
Run: `jj commit -m "feat(curve): add --format and --commander and find the Commander"`

---

### Task 7: Documentation

**Files:**
- Modify: `docs/design.md`, `docs/usage.md`, `docs/architecture.md`, `docs/structure.md` (only where they describe `curve`, flags, or packages)

- [ ] **Step 1: Bring `docs/design.md` in line**

In "Deck input", replace the commander bullet with the decided behavior:

```
- The commander is the first match of: `--commander` (repeatable for a pair); a `Commander` section header; line 1 if it can be a commander, plus line 2 if the two can be paired, with a note on stderr naming them. Only lines 1 and 2 are tried. `--commander` names a card that is in the decklist, takes one copy out of the main deck (or the sideboard if it is only there), and fails if the name is missing, is not a card, or cannot lead the deck. It is ignored, with a warning, in a format without a commander. If none is found, `check` fails and other commands warn and treat every card as library.
```

In "Formats and legality", after the first paragraph add:

```
The note suggesting `--format` appears at most once, never when `--format` was given, and only in three cases: a deck of 98 to 101 cards with a commander in a format without one; a deck with no commander and repeated non-basic cards in a format with one; a 60-card deck with a commander in `commander` or `brawl`.
```

- [ ] **Step 2: Update the generated docs**

Run: `/makeDoc:makeDoc --update` (this is a skill; invoke it with the Skill tool), then read `git`-free the diff with `jj diff --stat` and check that `docs/usage.md` lists `--format` and `--commander` under `curve`.

- [ ] **Step 3: Commit**

Run: `jj commit -m "docs: describe --format, --commander, and Commander detection"`

---

## Self-review

**Spec coverage (issue #9 acceptance criteria):**

| Criterion | Task |
|---|---|
| `--format` wins, then config, then `standard` | 5 (`App.Format`), 6 (flag) |
| First match wins: `--commander`, header, line 1 | 4 (`FindCommanders`) |
| Line 2 included when pairable | 3 (`CanPair`), 4 |
| Assumed Commander named on stderr | 5 (`messagesFor`), 6 |
| None found: warn, all Library | 4, 5, 6 |
| Library excludes Commanders | 4 (`Library()`) |
| Note suggests `--format` when the Deck does not fit | 4 (`hintFor`), 5, 6 |
| Tests: single, paired, undetected, non-Commander | 4 (`AssumesLineOne`, `AssumesAPair`, `UndetectedKeeps...`, `NonCommanderFormat...`) |

**Types:** `FindCommanders` returns `*CommanderResult` with `Deck`, `Source`, `Hint`, `FlagIgnored` (Task 4); Task 5 reads exactly those. `DeckOptions` and `Messages` are defined in Task 5 and used by Task 6. `format.Names()` is used by `AddDeckFlags` and defined in Task 1.

**Placeholders:** none. Task 6 Step 3 elides the unchanged middle of `RunE` on purpose; the implementer keeps the existing lines between "open the app" and "the stale-data warning".

**Known gap to flag at review:** `hintText` and the message strings are plain strings in `app`, not typed values; they are output text, so this matches the "wording lives in `app`" decision.
