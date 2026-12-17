# `sync` and the Card Database Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add `gomtg sync`, which downloads Scryfall's `default_cards` file and builds a local SQLite database of Cards and their Printings. One PR, closing #7.

**Architecture:** `internal/scryfall` downloads the file and turns each line into a Card and a Printing. `internal/cardstore` writes them to a temporary database and renames it into place when complete. `App.Sync` connects the two: it decides whether a download is needed, skips bad entries, and returns one result struct that becomes text or JSON. The data is streamed, so the 627 MiB of JSON is never in memory at once.

**Tech Stack:** Go 1.27.4, `modernc.org/sqlite` v1.64.0 (no CGo), `github.com/schollz/progressbar/v3` v3.19.1, `golang.org/x/text` v0.45.0, `golang.org/x/term` v0.49.0, goccy/go-json, cobra, viper, testify.

**Spec:** `docs/design.md` (section "Card data"), `CONTEXT.md` for terms, ADR 0001, and GitHub issue #7.

## Global Constraints

- Go 1.27.4, no CGo.
- Version control is `jj`. Never run `git`. `jj commit -m` commits everything in the working copy; there is no staging step.
- No `&&` between shell commands; run them as separate calls.
- Never redeclare a persistent flag (`--quiet`, `--json`, `--config`, `--no-config`) as a local flag.
- `testify/assert` for non-fatal assertions, `testify/require` for preconditions.
- Wrap errors: `fmt.Errorf("context: %w", err)`.
- No magic numbers. No type assertions or `any` casts, with one exception in Task 7: only an `*os.File` can be a terminal.
- Timestamps: RFC 3339 with a UTC `Z` suffix.
- Use the glossary's **Card** and **Printing**. Tokens, emblems, art cards, and similar objects are not Cards.
- Database path: `$XDG_DATA_HOME/gomtg/cards.db`, or `~/.local/share/gomtg/cards.db` when that is not set, on every platform.
- Requests use the client name `gomtg/<version>` and contain nothing about the user.
- Tests never touch the network, the developer's config, or the developer's card database.
- `mise run lint` and `mise run test` must pass before each commit. If mise says the sources are unchanged, add `--force`.

## Review Focus

1. A damaged or empty database file: `sync` rebuilds it and does not need `--force`. (Task 4, `TestOpen_NoUsableDatabase`; Task 6, `TestSync_RepairsADamagedDatabase`)
2. Scryfall renames a format: the entries count as unreadable. They must not turn into "not legal", which would be a wrong answer with no warning. (Task 3, `TestReader_SkipsBadLines`)
3. A slow disk: time spent storing Cards must not count as a stalled download. (Task 2, `TestClient_SlowReaderIsNotAStall`)
4. The same Printing twice in the file: it must not stop the sync. (Task 4, `TestBuilder_RepeatedPrinting`)
5. A home folder with `?` or `#` in its name: SQLite gets an address, in which both have a meaning. (Task 4, the path in `build`)

## Decisions to confirm

The design does not settle these, so check them when reviewing the plan:

- **The result has an extra field, `age_days`.** The text output says "Card data is 3 days old", and the project rule is that the text never shows a number that the JSON lacks.
- **Every failure to read a price, ID, name, set, collector number, or legality makes an entry "unreadable".** The design names only the ID and name.
- **More than 1% means 1% of all lines**, tokens included.
- **Legal "in some format" means one of the nine formats gomtg supports.**
- **A second Ctrl-C ends the program at once,** without cleaning up. The next sync deletes the leftover file once it is a day old.

## How this plan was checked

The code below was built and run in a scratch copy of the repository. Each task was replayed in order on a clean copy, and after each one all tests passed and the linter reported nothing. On 2026-12-16 the finished command loaded the real file in 11 seconds: 35,068 Cards, 113,033 Printings, nothing skipped, 54 MiB on disk. It also cross-compiles for Windows and macOS, but was run only on Linux.

## File Structure

| File | Change | Job |
|---|---|---|
| `internal/card/card.go`, `name.go` | create | Card, Printing, and price types; the form of a name used for lookups |
| `internal/scryfall/client.go` | create | Find and download the bulk file |
| `internal/scryfall/entry.go`, `reader.go` | create | Turn each line into a Card and a Printing |
| `internal/cardstore/schema.sql`, `finish.sql` | create | Tables; indexes and the rule for shared names |
| `internal/cardstore/builder.go` | create | Write a new database and swap it in |
| `internal/cardstore/store.go` | create | Open a database and look Cards up |
| `internal/apptesting/scryfall.go`, `testdata/` | create | A stand-in for Scryfall that serves a fixture |
| `internal/config/config.go`, `loader.go` | modify | `max_data_age` and the database path |
| `internal/app/sync.go` | create | Decide, download, and report |
| `internal/app/app.go`, `cmd/root.go`, `cmd/odds.go` | modify | Hand the Scryfall client to the App |
| `internal/cli/progress.go` | create | The progress bar, or plain lines |
| `internal/render/sync.go`, `cmd/sync.go` | create | The text output and the command |
| `main.go` | modify | Stop cleanly on Ctrl-C |
| `README.md`, `docs/`, `.changes/unreleased/` | modify | Documentation and changelog |

Changes to existing files are shown as diffs. Files that a task creates are shown whole.

---

### Task 1: Card types and name matching

**Files:**
- Create: `internal/card/doc.go`, `internal/card/card.go`, `internal/card/name.go`
- Test: `internal/card/name_test.go`
- Modify: `go.mod`, `go.sum`

**Interfaces:**
- Consumes: nothing
- Produces: types `card.Card`, `card.Face`, `card.Printing`, `card.Prices`, `card.Cents`, `card.Legality` (constants `NotLegal`, `Legal`, `Banned`, `Restricted`); `func Formats() []string`; `func NameKey(name string) string`

- [ ] **Step 1: Add the dependency**

Run: `go get golang.org/x/text@v0.45.0`

- [ ] **Step 2: Write the failing test**

`internal/card/name_test.go`:

```go
package card_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/asphaltbuffet/gomtg/internal/card"
)

func TestNameKey(t *testing.T) {
	tests := map[string]struct {
		typed string
		name  string
	}{
		"case":             {"lightning BOLT", "Lightning Bolt"},
		"accent":           {"Lim-Dul's Cohort", "Lim-Dûl's Cohort"},
		"split accent":     {"Lim-Dûl's Cohort", "Lim-Dûl's Cohort"},
		"curly apostrophe": {"Urza’s Saga", "Urza's Saga"},
		"one slash":        {"Fire/Ice", "Fire // Ice"},
		"tight slashes":    {"Fire//Ice", "Fire // Ice"},
		"three slashes":    {"Fire /// Ice", "Fire // Ice"},
		"slash in a name":  {"Summon: Choco / Mog", "Summon: Choco/Mog"},
		"spacing":          {"  Sol   Ring ", "Sol Ring"},
		"ligature":         {"aether Vial", "Æther Vial"},
		"letter colon":     {"Ratonhnhake:ton", "Ratonhnhaké꞉ton"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, card.NameKey(tt.name), card.NameKey(tt.typed))
		})
	}
}

func TestNameKey_KeepsDifferentNamesApart(t *testing.T) {
	assert.NotEqual(t, card.NameKey("Fire // Ice"), card.NameKey("Fire Ice"))
	assert.NotEqual(t, card.NameKey("Urza's Saga"), card.NameKey("Urzas Saga"))
	assert.Empty(t, card.NameKey("  "))
}
```

- [ ] **Step 3: Run the test to make sure it fails**

Run: `go test ./internal/card`
Expected: FAIL, because the package has no non-test files.

- [ ] **Step 4: Write the package**

`internal/card/doc.go`:

```go
// Package card defines the types that describe Cards and their Printings.
package card
```

`internal/card/card.go`:

```go
package card

// Legality is a Card's status in one Format.
type Legality string

// The statuses a Card can have. Cards that are not legal have no entry in
// [Card.Legalities], so that status reads as the empty string.
const (
	NotLegal   Legality = ""
	Legal      Legality = "legal"
	Banned     Legality = "banned"
	Restricted Legality = "restricted"
)

// Formats returns the names of the Formats whose legality is known.
func Formats() []string {
	return []string{
		"brawl", "commander", "legacy", "modern", "pauper",
		"pioneer", "standard", "standardbrawl", "vintage",
	}
}

// Card is a distinct Magic card as defined by its rules.
type Card struct {
	ID            string // Scryfall's oracle ID
	Name          string // the full name, such as "Fire // Ice"
	Layout        string // Scryfall's layout, such as "normal" or "modal_dfc"
	ManaValue     float64
	ColorIdentity string // letters from WUBRG, such as "GW"
	ProducedMana  string // letters from WUBRG and C
	Keywords      []string
	GameChanger   bool
	Legalities    map[string]Legality // by Format; Cards that are not legal are left out
	Faces         []Face              // never empty; the front face is first
}

// Face is one face of a Card. A single-faced Card has one.
type Face struct {
	Name      string
	ManaCost  string
	TypeLine  string
	RulesText string
	Power     string // text, because it can be "*"
	Toughness string
}

// Cents is an amount of money in hundredths of a dollar or euro.
type Cents int64

// Prices holds what one Printing costs. A nil price is unknown, not zero.
type Prices struct {
	USD       *Cents
	USDFoil   *Cents
	USDEtched *Cents
	EUR       *Cents
	EURFoil   *Cents
}

// Printing is one published version of a Card.
type Printing struct {
	ID              string // Scryfall's card ID
	CardID          string
	Set             string // the set code, such as "mh2"
	CollectorNumber string // text, because it can be "12a"
	Released        string // a date, such as "2021-06-18"
	BorderColor     string
	DigitalOnly     bool
	Oversized       bool
	Prices          Prices
}
```

`NameKey` splits accents off their letters with Unicode's NFD form and drops them. `æ` and the colon-like letter in Ratonhnhaké꞉ton do not split, so they are handled by hand.

`internal/card/name.go`:

```go
package card

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// faceSeparator is any spelling of the slashes between face names.
var faceSeparator = regexp.MustCompile(`\s*/+\s*`)

// NameKey reduces a name to the form used for lookups. Names that differ only in
// case, accents, apostrophe style, spacing, or slashes have the same key.
func NameKey(name string) string {
	var b strings.Builder

	for _, r := range norm.NFD.String(name) {
		switch {
		case unicode.Is(unicode.Mn, r): // an accent, split off its letter by NFD
		case r == '‘' || r == '’':
			b.WriteByte('\'')
		case r == '꞉': // the letter in Ratonhnhaké꞉ton, which looks like a colon
			b.WriteByte(':')
		case r == 'æ' || r == 'Æ':
			b.WriteString("ae")
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}

	return strings.Join(strings.Fields(faceSeparator.ReplaceAllString(b.String(), " // ")), " ")
}
```

- [ ] **Step 5: Run the test to make sure it passes**

Run: `go test ./internal/card`
Expected: PASS

- [ ] **Step 6: Tidy, lint, test, and commit**

Run: `go mod tidy`
Run: `mise run lint`
Run: `mise run test`
Run: `jj commit -m "feat: add card types and name matching"`

---

### Task 2: Scryfall client

**Files:**
- Create: `internal/scryfall/doc.go`, `internal/scryfall/client.go`
- Create: `internal/apptesting/scryfall.go`, `internal/apptesting/testdata/default_cards.jsonl`
- Test: `internal/scryfall/client_test.go`

**Interfaces:**
- Consumes: nothing
- Produces:
  - `type Client struct { BaseURL, UserAgent string; StallTimeout time.Duration }` and `func NewClient(version string) *Client`
  - `type BulkFile struct { Type string; UpdatedAt time.Time; URL string; Size int64 }`
  - `func (c *Client) DefaultCards(ctx context.Context) (BulkFile, error)`
  - `func (c *Client) Download(ctx context.Context, f BulkFile) (io.ReadCloser, error)`
  - for tests: `apptesting.NewScryfall(t) *Scryfall` with fields `Lines`, `UpdatedAt`, `CutOff`, `Stall` and methods `Client()`, `Requests()`, `Downloads()`, `AddTokens(n)`; constants `FixtureCards` (12) and `FixturePrintings` (14)

- [ ] **Step 1: Add the fixture**

These are real entries from Scryfall, cut down to the fields gomtg reads. Each entry is one line. The order matters: the reversible Command Tower comes before the normal one, and tests use line 7 (the first Lightning Bolt).

`internal/apptesting/testdata/default_cards.jsonl`:

```json
{"id":"bffbe9ec-edbc-43ed-a3bf-60635e7e625c","name":"Command Tower // Command Tower","layout":"reversible_card","color_identity":[],"produced_mana":["B","G","R","U","W"],"keywords":[],"game_changer":false,"set":"rex","collector_number":"26","released_at":"2023-11-17","border_color":"borderless","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"legal","modern":"legal","legacy":"legal","pauper":"legal","vintage":"legal","commander":"legal","brawl":"legal","standardbrawl":"legal"},"prices":{"usd":"4.01","usd_foil":"9.49","usd_etched":null,"eur":"2.82","eur_foil":"8.88"},"card_faces":[{"oracle_id":"0895c9b7-ae7d-4bb3-af17-3b75deb50a25","name":"Command Tower","layout":"normal","cmc":0.0,"mana_cost":"","type_line":"Land","oracle_text":"{T}: Add one mana of any color in your commander's color identity."},{"oracle_id":"0895c9b7-ae7d-4bb3-af17-3b75deb50a25","name":"Command Tower","layout":"normal","cmc":0.0,"mana_cost":"","type_line":"Land","oracle_text":"{T}: Add one mana of any color in your commander's color identity."}]}
{"id":"7910ce6c-5cde-436e-8d28-62723f0fd592","oracle_id":"0bc7f093-bef0-4f1a-852c-4b75ebf54838","name":"Arcane Signet","layout":"normal","mana_cost":"{2}","cmc":2.0,"type_line":"Artifact","oracle_text":"{T}: Add one mana of any color in your commander's color identity.","color_identity":[],"produced_mana":["B","G","R","U","W"],"keywords":[],"game_changer":false,"set":"p30m","collector_number":"1F★","released_at":"2022-10-28","border_color":"black","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"legal","modern":"legal","legacy":"legal","pauper":"legal","vintage":"legal","commander":"legal","brawl":"legal","standardbrawl":"legal"},"prices":{"usd":null,"usd_foil":null,"usd_etched":"29.75","eur":null,"eur_foil":null}}
{"id":"46982091-cc78-4171-8b3d-d07592684728","oracle_id":"0895c9b7-ae7d-4bb3-af17-3b75deb50a25","name":"Command Tower","layout":"normal","mana_cost":"","cmc":0.0,"type_line":"Land","oracle_text":"{T}: Add one mana of any color in your commander's color identity.","color_identity":[],"produced_mana":["B","G","R","U","W"],"keywords":[],"game_changer":false,"set":"cmd","collector_number":"269","released_at":"2011-06-17","border_color":"black","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"legal","modern":"legal","legacy":"legal","pauper":"legal","vintage":"legal","commander":"legal","brawl":"legal","standardbrawl":"legal"},"prices":{"usd":"0.84","usd_foil":null,"usd_etched":null,"eur":"0.79","eur_foil":null}}
{"id":"e09bef24-a186-4697-bd33-446fe6e25376","oracle_id":"41beff6c-1496-4d74-a5d6-0459c2704072","name":"Everythingamajig","layout":"normal","mana_cost":"{5}","cmc":5.0,"type_line":"Artifact","oracle_text":"{2}, {T}: Move a counter from one permanent onto another. If the second permanent refers to any kind of counter, the moved counter becomes one of those counters. Otherwise, it becomes a +1/+1 counter.\n{3}, {T}: Put a +1/+1 counter on target creature.\n{4}, {T}: Proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)","color_identity":[],"keywords":["Proliferate"],"game_changer":false,"set":"ust","collector_number":"147a","released_at":"2017-12-08","border_color":"silver","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"not_legal","modern":"not_legal","legacy":"not_legal","pauper":"not_legal","vintage":"not_legal","commander":"not_legal","brawl":"not_legal","standardbrawl":"not_legal"},"prices":{"usd":"4.86","usd_foil":"5.48","usd_etched":null,"eur":"1.83","eur_foil":"4.52"}}
{"id":"b3ab7126-4191-4632-be2b-3e972a96bc30","oracle_id":"03d38eac-5240-4ca3-bfc7-0ba2fecc2c93","name":"Everythingamajig","layout":"normal","mana_cost":"{5}","cmc":5.0,"type_line":"Artifact","oracle_text":"{2}, {T}: Draw a card. Activate only if you have no cards in hand.\n{8}, {T}: You gain 10 life.\n{4}, {T}, Sacrifice this artifact: You may put a silver-bordered or acorn permanent card from your hand onto the battlefield.","color_identity":[],"keywords":[],"game_changer":false,"set":"ust","collector_number":"147b","released_at":"2017-12-08","border_color":"silver","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"not_legal","modern":"not_legal","legacy":"not_legal","pauper":"not_legal","vintage":"not_legal","commander":"not_legal","brawl":"not_legal","standardbrawl":"not_legal"},"prices":{"usd":"1.15","usd_foil":null,"usd_etched":null,"eur":"1.65","eur_foil":"6.38"}}
{"id":"f98f4538-5b5b-475d-b98f-49d01dae6f04","oracle_id":"ae92942b-919c-4ea9-b693-85fcef765d5a","name":"Fire // Ice","layout":"split","mana_cost":"{1}{R} // {1}{U}","cmc":4.0,"type_line":"Instant // Instant","color_identity":["R","U"],"keywords":[],"game_changer":false,"set":"apc","collector_number":"128","released_at":"2001-06-04","border_color":"black","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"not_legal","modern":"legal","legacy":"legal","pauper":"legal","vintage":"legal","commander":"legal","brawl":"not_legal","standardbrawl":"not_legal"},"prices":{"usd":"3.20","usd_foil":"60.00","usd_etched":null,"eur":"1.52","eur_foil":"94.68"},"card_faces":[{"name":"Fire","mana_cost":"{1}{R}","type_line":"Instant","oracle_text":"Fire deals 2 damage divided as you choose among one or two targets."},{"name":"Ice","mana_cost":"{1}{U}","type_line":"Instant","oracle_text":"Tap target permanent.\nDraw a card."}]}
{"id":"d573ef03-4730-45aa-93dd-e45ac1dbaf4a","oracle_id":"4457ed35-7c10-48c8-9776-456485fdf070","name":"Lightning Bolt","layout":"normal","mana_cost":"{R}","cmc":1.0,"type_line":"Instant","oracle_text":"Lightning Bolt deals 3 damage to any target.","color_identity":["R"],"keywords":[],"game_changer":false,"set":"lea","collector_number":"161","released_at":"1993-08-05","border_color":"black","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"not_legal","modern":"legal","legacy":"legal","pauper":"legal","vintage":"legal","commander":"legal","brawl":"legal","standardbrawl":"not_legal"},"prices":{"usd":"630.00","usd_foil":null,"usd_etched":null,"eur":"375.46","eur_foil":null}}
{"id":"07883c5d-1732-4322-8c67-b6dcc74bb629","oracle_id":"4457ed35-7c10-48c8-9776-456485fdf070","name":"Lightning Bolt","layout":"normal","mana_cost":"{R}","cmc":1.0,"type_line":"Instant","oracle_text":"Lightning Bolt deals 3 damage to any target.","color_identity":["R"],"keywords":[],"game_changer":false,"set":"prm","collector_number":"72886","released_at":"2019-06-30","border_color":"black","digital":true,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"not_legal","modern":"legal","legacy":"legal","pauper":"legal","vintage":"legal","commander":"legal","brawl":"legal","standardbrawl":"not_legal"},"prices":{"usd":null,"usd_foil":null,"usd_etched":null,"eur":null,"eur_foil":null}}
{"id":"3d0006f6-2f96-453d-9145-eaefa588efbc","oracle_id":"1e3b97d2-8fda-4510-9697-f36ca9ca2ab0","name":"Lim-Dûl's Cohort","layout":"normal","mana_cost":"{1}{B}{B}","cmc":3.0,"type_line":"Creature — Zombie","oracle_text":"Whenever this creature blocks or becomes blocked by a creature, that creature can't be regenerated this turn.","power":"2","toughness":"3","color_identity":["B"],"keywords":[],"game_changer":false,"set":"ice","collector_number":"145","released_at":"1995-06-03","border_color":"black","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"not_legal","modern":"not_legal","legacy":"legal","pauper":"legal","vintage":"legal","commander":"legal","brawl":"not_legal","standardbrawl":"not_legal"},"prices":{"usd":"0.20","usd_foil":null,"usd_etched":null,"eur":"0.08","eur_foil":null}}
{"id":"a4dd30b7-b4a9-418c-8a31-be04f291838a","oracle_id":"0e99efaf-6402-44c5-ae8b-1f5bb1b68333","name":"Red Herring","layout":"normal","mana_cost":"{1}{R}","cmc":2.0,"type_line":"Creature — Fish","oracle_text":"{1}{U}: Exchange Red Herring from your hand with a permanent you control on the battlefield or a spell you control on the stack. If that permanent or spell was the target of a spell or ability, change that target to Red Herring.","power":"2","toughness":"2","color_identity":["R","U"],"keywords":[],"game_changer":false,"set":"cmb1","collector_number":"62","released_at":"2019-11-07","border_color":"black","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"not_legal","modern":"not_legal","legacy":"not_legal","pauper":"not_legal","vintage":"not_legal","commander":"not_legal","brawl":"not_legal","standardbrawl":"not_legal"},"prices":{"usd":"0.40","usd_foil":null,"usd_etched":null,"eur":"0.90","eur_foil":null}}
{"id":"6c137a44-9ab6-4e59-8324-34d9dca8f5a6","oracle_id":"f0ee45b5-697b-48f8-b1a6-cb3ae75e4a29","name":"Red Herring","layout":"normal","mana_cost":"{1}{R}","cmc":2.0,"type_line":"Artifact Creature — Clue Fish","oracle_text":"Haste\nThis creature attacks each combat if able.\n{2}, Sacrifice this creature: Draw a card.","power":"2","toughness":"2","color_identity":["R"],"keywords":["Haste"],"game_changer":false,"set":"mkm","collector_number":"142","released_at":"2024-02-09","border_color":"black","digital":false,"oversized":false,"legalities":{"standard":"legal","pioneer":"legal","modern":"legal","legacy":"legal","pauper":"legal","vintage":"legal","commander":"legal","brawl":"legal","standardbrawl":"legal"},"prices":{"usd":"0.09","usd_foil":"0.22","usd_etched":null,"eur":"0.12","eur_foil":"0.08"}}
{"id":"a2d4ea78-16f1-46ac-8a60-db20c37aad5e","oracle_id":"000d5588-5a4c-434e-988d-396632ade42c","name":"Storm Crow","layout":"normal","mana_cost":"{1}{U}","cmc":2.0,"type_line":"Creature — Bird","oracle_text":"Flying (This creature can't be blocked except by creatures with flying or reach.)","power":"1","toughness":"2","color_identity":["U"],"keywords":["Flying"],"game_changer":false,"set":"all","collector_number":"36a","released_at":"1996-06-10","border_color":"black","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"not_legal","modern":"legal","legacy":"legal","pauper":"legal","vintage":"legal","commander":"legal","brawl":"not_legal","standardbrawl":"not_legal"},"prices":{"usd":"0.13","usd_foil":null,"usd_etched":null,"eur":"0.08","eur_foil":null}}
{"id":"32c73960-1dd9-4f11-81b3-2ae4d3a5e283","oracle_id":"38d87b87-0c67-47a5-8093-b49aa11f6196","name":"Storm Crow","layout":"token","mana_cost":"","cmc":0.0,"type_line":"Token Creature — Bird","oracle_text":"Flying","power":"1","toughness":"2","color_identity":["U"],"keywords":["Flying"],"game_changer":false,"set":"tunf","collector_number":"5","released_at":"2022-10-07","border_color":"black","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"not_legal","modern":"not_legal","legacy":"not_legal","pauper":"not_legal","vintage":"not_legal","commander":"not_legal","brawl":"not_legal","standardbrawl":"not_legal"},"prices":{"usd":"0.38","usd_foil":null,"usd_etched":null,"eur":"0.31","eur_foil":null}}
{"id":"8e462172-6efe-46ad-a97a-fa43ee52c831","oracle_id":"008eda1f-b913-4f04-8c29-5e87c270149e","name":"Tinybones, Trinket Thief","flavor_name":"Benny, Platinum Thief","layout":"normal","mana_cost":"{1}{B}","cmc":2.0,"type_line":"Legendary Creature — Skeleton Rogue","oracle_text":"At the beginning of each end step, if an opponent discarded a card this turn, you draw a card and you lose 1 life.\n{4}{B}{B}: Each opponent with no cards in hand loses 10 life.","power":"1","toughness":"2","color_identity":["B"],"keywords":[],"game_changer":false,"set":"sld","collector_number":"2458","released_at":"2026-01-26","border_color":"borderless","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"not_legal","modern":"not_legal","legacy":"legal","pauper":"not_legal","vintage":"legal","commander":"legal","brawl":"legal","standardbrawl":"not_legal"},"prices":{"usd":"4.42","usd_foil":"4.23","usd_etched":null,"eur":"7.43","eur_foil":"8.40"}}
{"id":"62061e7c-cf19-4f03-b8fa-2bdba62d6b0b","oracle_id":"0355249a-8e4e-41db-9cea-1b901faffbe6","name":"Witch Enchanter // Witch-Blessed Meadow","layout":"modal_dfc","cmc":4.0,"type_line":"Creature — Human Warlock // Land","color_identity":["W"],"produced_mana":["W"],"keywords":[],"game_changer":false,"set":"mh3","collector_number":"239","released_at":"2024-06-14","border_color":"black","digital":false,"oversized":false,"legalities":{"standard":"not_legal","pioneer":"not_legal","modern":"legal","legacy":"legal","pauper":"not_legal","vintage":"legal","commander":"legal","brawl":"legal","standardbrawl":"not_legal"},"prices":{"usd":"5.17","usd_foil":"8.26","usd_etched":null,"eur":"4.27","eur_foil":"6.72"},"card_faces":[{"name":"Witch Enchanter","mana_cost":"{3}{W}","type_line":"Creature — Human Warlock","oracle_text":"When this creature enters, destroy target artifact or enchantment an opponent controls.","power":"2","toughness":"2"},{"name":"Witch-Blessed Meadow","mana_cost":"","type_line":"Land","oracle_text":"As this land enters, you may pay 3 life. If you don't, it enters tapped.\n{T}: Add {W}."}]}
```

- [ ] **Step 2: Add the stand-in for Scryfall**

It is a real HTTP server on the local machine, so the tests use the real client.

`internal/apptesting/scryfall.go`:

```go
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
```

- [ ] **Step 3: Write the failing test**

`internal/scryfall/client_test.go`:

```go
package scryfall_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/scryfall"
)

func TestClient_DefaultCards(t *testing.T) {
	server := apptesting.NewScryfall(t)

	file, err := server.Client().DefaultCards(t.Context())

	require.NoError(t, err)
	assert.Equal(t, "default_cards", file.Type)
	assert.WithinDuration(t, server.UpdatedAt, file.UpdatedAt, 0)
	assert.Positive(t, file.Size)
}

func TestClient_SaysOnlyWhatProgramItIs(t *testing.T) {
	server := apptesting.NewScryfall(t)
	client := server.Client()

	file, err := client.DefaultCards(t.Context())
	require.NoError(t, err)
	body, err := client.Download(t.Context(), file)
	require.NoError(t, err)
	require.NoError(t, body.Close())

	require.Len(t, server.Requests(), 2)
	for _, r := range server.Requests() {
		assert.Equal(t, http.Header{
			"User-Agent":      {"gomtg/test"},
			"Accept":          {"*/*"},
			"Accept-Encoding": {"gzip"},
		}, r.Header)
		assert.Empty(t, r.URL.RawQuery)
	}
}

func TestClient_BadAnswers(t *testing.T) {
	tests := map[string]struct {
		status int
		body   string
		want   string
	}{
		"server error":     {http.StatusServiceUnavailable, "", "503"},
		"not JSON":         {http.StatusOK, "<html>", "reading the list"},
		"no default_cards": {http.StatusOK, `{"data":[{"type":"rulings"}]}`, "no default_cards"},
		"no address": {
			http.StatusOK,
			`{"data":[{"type":"default_cards","updated_at":"2026-12-16T22:06:39Z"}]}`,
			"no download address",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()

			client := scryfall.NewClient("test")
			client.BaseURL = server.URL

			_, err := client.DefaultCards(t.Context())

			require.ErrorContains(t, err, tt.want)
		})
	}
}

func TestClient_GivesUpWhenNothingArrives(t *testing.T) {
	t.Run("during the download", func(t *testing.T) {
		server := apptesting.NewScryfall(t)
		server.Stall = true
		client := server.Client()

		file, err := client.DefaultCards(t.Context())
		require.NoError(t, err)
		body, err := client.Download(t.Context(), file)
		require.NoError(t, err)
		defer body.Close()

		_, err = io.Copy(io.Discard, body)

		require.ErrorContains(t, err, "no data received for 200ms")
	})

	t.Run("before the answer", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		}))
		defer server.Close()

		client := scryfall.NewClient("test")
		client.BaseURL = server.URL
		client.StallTimeout = 50 * time.Millisecond

		_, err := client.DefaultCards(t.Context())

		require.ErrorContains(t, err, "no data received for 50ms")
	})
}

// A reader that is busy storing cards must not look like a stalled download.
func TestClient_SlowReaderIsNotAStall(t *testing.T) {
	server := apptesting.NewScryfall(t)
	client := server.Client()
	client.StallTimeout = 50 * time.Millisecond

	file, err := client.DefaultCards(t.Context())
	require.NoError(t, err)
	body, err := client.Download(t.Context(), file)
	require.NoError(t, err)
	defer body.Close()

	time.Sleep(2 * client.StallTimeout)
	n, err := io.Copy(io.Discard, body)

	require.NoError(t, err)
	assert.Equal(t, file.Size, n)
}

func TestClient_Canceled(t *testing.T) {
	server := apptesting.NewScryfall(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := server.Client().DefaultCards(ctx)

	require.ErrorIs(t, err, context.Canceled)
}
```

- [ ] **Step 4: Run the test to make sure it fails**

Run: `go test ./internal/scryfall`
Expected: FAIL, because `internal/scryfall` has no non-test files.

- [ ] **Step 5: Write the client**

`internal/scryfall/doc.go`:

```go
// Package scryfall downloads Scryfall's bulk data and turns it into Cards and
// Printings. No other package knows Scryfall's file format.
package scryfall
```

There is no limit on total time, because a slow connection is fine. Instead, a timer runs during each read and cancels the request after 30 seconds without data. It does not run between reads, so a slow disk cannot look like a stalled download.

`internal/scryfall/client.go`:

```go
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
```

- [ ] **Step 6: Run the test to make sure it passes**

Run: `go test ./internal/scryfall`
Expected: PASS

- [ ] **Step 7: Lint, test, and commit**

Run: `mise run lint`
Run: `mise run test`
Run: `jj commit -m "feat: download bulk data from Scryfall"`

---

### Task 3: Read Cards and Printings from the bulk file

**Files:**
- Create: `internal/scryfall/entry.go`, `internal/scryfall/reader.go`
- Test: `internal/scryfall/reader_test.go`

**Interfaces:**
- Consumes: the types from Task 1; `apptesting.NewScryfall(t).Lines` from Task 2
- Produces:
  - `type Entry struct { Card card.Card; Printing card.Printing; FlavorNames []string; Partial bool }`
  - `func NewReader(r io.Reader) (*Reader, error)`, which takes the compressed file
  - `func (r *Reader) Next() (*Entry, error)`, which returns `io.EOF` at the end and `*EntryError` for a line to skip
  - `func (r *Reader) Lines() int`
  - `type EntryError struct { Line int; Err error }`

- [ ] **Step 1: Write the failing test**

`internal/scryfall/reader_test.go`:

```go
package scryfall_test

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/scryfall"
)

func compress(t *testing.T, text string) []byte {
	t.Helper()

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, err := io.WriteString(gz, text)
	require.NoError(t, err)
	require.NoError(t, gz.Close())

	return buf.Bytes()
}

// readAll returns every entry and every skipped line in the given bulk file.
func readAll(t *testing.T, lines ...string) ([]*scryfall.Entry, []*scryfall.EntryError) {
	t.Helper()

	r, err := scryfall.NewReader(bytes.NewReader(compress(t, strings.Join(lines, "\n"))))
	require.NoError(t, err)

	var (
		entries []*scryfall.Entry
		skipped []*scryfall.EntryError
	)
	for {
		var e *scryfall.Entry
		e, err = r.Next()
		if errors.Is(err, io.EOF) {
			return entries, skipped
		}
		if bad, ok := errors.AsType[*scryfall.EntryError](err); ok {
			skipped = append(skipped, bad)
			continue
		}
		require.NoError(t, err)
		entries = append(entries, e)
	}
}

// find returns the fixture's entry for the given Printing.
func find(t *testing.T, set, number string) *scryfall.Entry {
	t.Helper()

	entries, skipped := readAll(t, apptesting.NewScryfall(t).Lines...)
	require.Empty(t, skipped)

	for _, e := range entries {
		if e.Printing.Set == set && e.Printing.CollectorNumber == number {
			return e
		}
	}
	require.Failf(t, "not in the fixture", "%s %s", set, number)

	return nil
}

func TestReader_SingleFacedCard(t *testing.T) {
	e := find(t, "lea", "161")

	assert.Equal(t, "Lightning Bolt", e.Card.Name)
	assert.InDelta(t, 1, e.Card.ManaValue, 0)
	assert.Equal(t, "R", e.Card.ColorIdentity)
	assert.Equal(t, card.Legal, e.Card.Legalities["modern"])
	assert.Equal(t, card.NotLegal, e.Card.Legalities["standard"])
	assert.False(t, e.Partial)
	assert.Equal(t, []card.Face{{
		Name: "Lightning Bolt", ManaCost: "{R}", TypeLine: "Instant",
		RulesText: "Lightning Bolt deals 3 damage to any target.",
	}}, e.Card.Faces)

	assert.Equal(t, e.Card.ID, e.Printing.CardID)
	assert.Equal(t, "1993-08-05", e.Printing.Released)
	assert.Equal(t, "black", e.Printing.BorderColor)
	assert.Equal(t, card.Prices{USD: new(card.Cents(63000)), EUR: new(card.Cents(37546))}, e.Printing.Prices)
}

func TestReader_DoubleFacedCard(t *testing.T) {
	e := find(t, "mh3", "239")

	assert.Equal(t, "Witch Enchanter // Witch-Blessed Meadow", e.Card.Name)
	assert.Equal(t, "modal_dfc", e.Card.Layout)
	assert.Equal(t, "W", e.Card.ProducedMana)
	require.Len(t, e.Card.Faces, 2)
	assert.Equal(t, "Witch Enchanter", e.Card.Faces[0].Name)
	assert.Equal(t, "2", e.Card.Faces[0].Power)
	assert.Equal(t, "Land", e.Card.Faces[1].TypeLine)
}

func TestReader_ReversibleCardIsItsNormalCard(t *testing.T) {
	reversible := find(t, "rex", "26")
	normal := find(t, "cmd", "269")

	assert.True(t, reversible.Partial)
	assert.Equal(t, normal.Card.ID, reversible.Card.ID)
	assert.Equal(t, "Command Tower", reversible.Card.Name)
	assert.Len(t, reversible.Card.Faces, 1)
}

func TestReader_OddPrintings(t *testing.T) {
	assert.True(t, find(t, "prm", "72886").Printing.DigitalOnly)
	assert.Equal(t, card.Prices{USDEtched: new(card.Cents(2975))}, find(t, "p30m", "1F★").Printing.Prices)
	assert.Equal(t, []string{"Benny, Platinum Thief"}, find(t, "sld", "2458").FlavorNames)
}

func TestReader_LeavesOutWhatIsNotACard(t *testing.T) {
	entries, skipped := readAll(t,
		`{"layout":"token","name":"Soldier"}`,
		`{"layout":"art_series","name":"Purple Worm // Purple Worm"}`,
		`{"layout":"front_card","name":"Inferno"}`,
		`{"layout":"normal","name":"Undercity","type_line":"Dungeon — Undercity"}`,
		`{"layout":"normal","name":"Wicked","type_line":"Token Enchantment — Aura Role"}`,
		``,
	)

	assert.Empty(t, entries)
	assert.Empty(t, skipped)
}

func TestReader_FlavorNamesOfTwoSides(t *testing.T) {
	line := func(layout string) string {
		return `{"id":"p","oracle_id":"c","name":"A // B","layout":"` + layout + `","set":"s","collector_number":"1",
			"legalities":{"brawl":"legal","commander":"legal","legacy":"legal","modern":"legal","pauper":"legal",
			"pioneer":"legal","standard":"legal","standardbrawl":"legal","vintage":"legal"},
			"card_faces":[{"oracle_id":"c","name":"A","flavor_name":"X"},{"oracle_id":"c","name":"B","flavor_name":"Y"}]}`
	}
	oneLine := func(layout string) string { return strings.ReplaceAll(line(layout), "\n", "") }

	entries, skipped := readAll(t, oneLine("transform"), oneLine("reversible_card"))

	require.Empty(t, skipped)
	require.Len(t, entries, 2)
	assert.Equal(t, []string{"X"}, entries[0].FlavorNames, "the back of a double-faced card")
	assert.Equal(t, []string{"X", "Y"}, entries[1].FlavorNames, "both sides are fronts")
}

func TestReader_SkipsBadLines(t *testing.T) {
	good := apptesting.NewScryfall(t).Lines[6] // the first Lightning Bolt

	tests := map[string]struct {
		old, new string
		want     string
	}{
		"not JSON":             {`{`, ``, "line 1: "},
		"no ID":                {`"oracle_id"`, `"renamed"`, "line 1: no ID"},
		"no name":              {`"name"`, `"renamed"`, "line 1: no name"},
		"no set":               {`"set"`, `"renamed"`, "line 1: no set"},
		"no legality":          {`"pauper"`, `"renamed"`, `line 1: unknown legality "" in pauper`},
		"price in other style": {`"usd":"`, `"usd":"$`, "is not a number"},
		"price without cents":  {`"usd":"`, `"usd":"1","x":"`, "does not have two decimals"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			require.Contains(t, good, tt.old)
			bad := strings.ReplaceAll(good, tt.old, tt.new)

			entries, skipped := readAll(t, bad, good)

			require.Len(t, skipped, 1)
			require.ErrorContains(t, skipped[0], tt.want)
			assert.Len(t, entries, 1, "reading goes on after the bad line")
		})
	}
}

func TestReader_DamagedFile(t *testing.T) {
	t.Run("not compressed", func(t *testing.T) {
		_, err := scryfall.NewReader(strings.NewReader("<html>sorry</html>"))

		require.ErrorContains(t, err, "decompressing")
	})

	t.Run("cut off", func(t *testing.T) {
		file := compress(t, strings.Join(apptesting.NewScryfall(t).Lines, "\n"))
		r, err := scryfall.NewReader(bytes.NewReader(file[:len(file)-10]))
		require.NoError(t, err)

		for err == nil {
			_, err = r.Next()
		}

		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	})
}
```

- [ ] **Step 2: Run the test to make sure it fails**

Run: `go test ./internal/scryfall`
Expected: FAIL with `undefined: scryfall.Entry` and `undefined: scryfall.NewReader`

- [ ] **Step 3: Convert one entry**

Scryfall's reversible cards, such as "Command Tower // Command Tower", are one Card printed on both sides. Their ID and rules data are on the faces, and some fields are missing, so they are marked `Partial`.

`internal/scryfall/entry.go`:

```go
package scryfall

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/asphaltbuffet/gomtg/internal/card"
)

const layoutReversible = "reversible_card"

// Entry is one Printing together with the Card it belongs to.
type Entry struct {
	Card     card.Card
	Printing card.Printing

	// FlavorNames are alternate names printed on this Printing.
	FlavorNames []string

	// Partial reports that Card lacks some rules data, because Scryfall leaves it
	// out of reversible cards. Another entry for the same Card is better.
	Partial bool
}

// face holds the fields that both a card and its faces can have.
type face struct {
	OracleID   string  `json:"oracle_id"`
	Name       string  `json:"name"`
	FlavorName string  `json:"flavor_name"`
	Layout     string  `json:"layout"`
	ManaValue  float64 `json:"cmc"`
	ManaCost   string  `json:"mana_cost"`
	TypeLine   string  `json:"type_line"`
	OracleText string  `json:"oracle_text"`
	Power      string  `json:"power"`
	Toughness  string  `json:"toughness"`
}

// entry is one line of the bulk file. The top level of a card has the same
// fields as a face, which are read into Front.
type entry struct {
	face

	ID              string            `json:"id"`
	Faces           []face            `json:"card_faces"`
	ColorIdentity   []string          `json:"color_identity"`
	ProducedMana    []string          `json:"produced_mana"`
	Keywords        []string          `json:"keywords"`
	GameChanger     bool              `json:"game_changer"`
	Legalities      map[string]string `json:"legalities"`
	Set             string            `json:"set"`
	CollectorNumber string            `json:"collector_number"`
	Released        string            `json:"released_at"`
	BorderColor     string            `json:"border_color"`
	Digital         bool              `json:"digital"`
	Oversized       bool              `json:"oversized"`
	Prices          struct {
		USD       string `json:"usd"`
		USDFoil   string `json:"usd_foil"`
		USDEtched string `json:"usd_etched"`
		EUR       string `json:"eur"`
		EURFoil   string `json:"eur_foil"`
	} `json:"prices"`
}

// isCard reports whether e is a Card, not a token or other object that cannot go
// in a Deck.
func (e *entry) isCard() bool {
	switch e.Layout {
	case "token", "double_faced_token", "emblem", "art_series", "front_card", "planar", "scheme", "vanguard":
		return false
	}

	// A few of these objects have an ordinary layout.
	kind, _, _ := strings.Cut(e.TypeLine, " ")
	switch kind {
	case "Token", "Card", "Emblem", "Dungeon", "Stickers":
		return false
	}

	return true
}

// convert checks e and turns it into a Card and a Printing.
func (e *entry) convert() (*Entry, error) {
	out := &Entry{Partial: e.Layout == layoutReversible}

	main := e.face
	faces := e.Faces

	if len(faces) == 0 {
		faces = []face{e.face}
	}

	// A reversible card is one Card printed on both sides. Its rules data is on
	// the faces, and only there.
	if out.Partial {
		main = faces[0]
		faces = faces[:1]
	}

	switch {
	case main.OracleID == "" || e.ID == "":
		return nil, errors.New("no ID")
	case main.Name == "":
		return nil, errors.New("no name")
	case e.Set == "" || e.CollectorNumber == "":
		return nil, errors.New("no set or collector number")
	}

	legalities, err := e.legalities()
	if err != nil {
		return nil, err
	}

	prices, err := e.prices()
	if err != nil {
		return nil, err
	}

	out.Card = card.Card{
		ID:            main.OracleID,
		Name:          main.Name,
		Layout:        main.Layout,
		ManaValue:     main.ManaValue,
		ColorIdentity: strings.Join(e.ColorIdentity, ""),
		ProducedMana:  strings.Join(e.ProducedMana, ""),
		Keywords:      e.Keywords,
		GameChanger:   e.GameChanger,
		Legalities:    legalities,
	}
	for _, f := range faces {
		out.Card.Faces = append(out.Card.Faces, card.Face{
			Name:      f.Name,
			ManaCost:  f.ManaCost,
			TypeLine:  f.TypeLine,
			RulesText: f.OracleText,
			Power:     f.Power,
			Toughness: f.Toughness,
		})
	}

	out.Printing = card.Printing{
		ID:              e.ID,
		CardID:          main.OracleID,
		Set:             e.Set,
		CollectorNumber: e.CollectorNumber,
		Released:        e.Released,
		BorderColor:     e.BorderColor,
		DigitalOnly:     e.Digital,
		Oversized:       e.Oversized,
		Prices:          prices,
	}
	out.FlavorNames = e.flavorNames()

	return out, nil
}

// legalities returns e's status in each supported Format. A missing Format is an
// error: treating it as not legal would turn a change at Scryfall into wrong answers.
func (e *entry) legalities() (map[string]card.Legality, error) {
	out := make(map[string]card.Legality)

	for _, format := range card.Formats() {
		switch status := e.Legalities[format]; status {
		case "not_legal":
		case "legal", "banned", "restricted":
			out[format] = card.Legality(status)
		default:
			return nil, fmt.Errorf("unknown legality %q in %s", status, format)
		}
	}

	return out, nil
}

// flavorNames returns the alternate names a player can look the Card up by. Like
// ordinary names, they do not include the back of a double-faced Card.
func (e *entry) flavorNames() []string {
	names := []string{e.FlavorName}

	for i, f := range e.Faces {
		if i == 0 || e.Layout == layoutReversible { // both sides of these are fronts
			names = append(names, f.FlavorName)
		}
	}

	return slices.DeleteFunc(names, func(s string) bool { return s == "" })
}

func (e *entry) prices() (card.Prices, error) {
	var out card.Prices

	for _, p := range []struct {
		text string
		to   **card.Cents
	}{
		{e.Prices.USD, &out.USD},
		{e.Prices.USDFoil, &out.USDFoil},
		{e.Prices.USDEtched, &out.USDEtched},
		{e.Prices.EUR, &out.EUR},
		{e.Prices.EURFoil, &out.EURFoil},
	} {
		if p.text == "" {
			continue
		}

		cents, err := parseCents(p.text)
		if err != nil {
			return card.Prices{}, err
		}
		*p.to = &cents
	}

	return out, nil
}

// parseCents reads a price such as "12.34" without going through a float.
func parseCents(s string) (card.Cents, error) {
	units, fraction, _ := strings.Cut(s, ".")

	const digits = 2
	if len(fraction) != digits {
		return 0, fmt.Errorf("price %q does not have two decimals", s)
	}

	n, err := strconv.ParseUint(units+fraction, 10, 63)
	if err != nil {
		return 0, fmt.Errorf("price %q is not a number", s)
	}

	return card.Cents(n), nil
}
```

- [ ] **Step 4: Read the file line by line**

`internal/scryfall/reader.go`:

```go
package scryfall

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"

	"github.com/goccy/go-json"
)

// EntryError reports a line of the bulk file that could not be used. Reading can
// go on after it.
type EntryError struct {
	Line int
	Err  error
}

// Error implements error.
func (e *EntryError) Error() string { return fmt.Sprintf("line %d: %v", e.Line, e.Err) }

// Unwrap returns the reason the line could not be used.
func (e *EntryError) Unwrap() error { return e.Err }

// Reader reads Cards and Printings from a bulk file.
type Reader struct {
	lines *bufio.Reader
	line  int
}

// NewReader returns a Reader for a compressed bulk file, as returned by
// [Client.Download].
func NewReader(r io.Reader) (*Reader, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("decompressing card data: %w", err)
	}

	return &Reader{lines: bufio.NewReader(gz)}, nil
}

// Lines returns the number of lines read so far.
func (r *Reader) Lines() int { return r.line }

// Next returns the next Printing of a Card, passing over tokens and other objects
// that are not Cards. It returns [io.EOF] at the end, an [EntryError] for a line
// that has to be skipped, and any other error if the file cannot be read further.
func (r *Reader) Next() (*Entry, error) {
	for {
		text, err := r.lines.ReadBytes('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("reading card data: %w", err)
		}

		text = bytes.TrimSpace(text)
		if len(text) == 0 {
			if err != nil {
				return nil, io.EOF
			}
			continue
		}
		r.line++

		var e entry
		if err = json.Unmarshal(text, &e); err != nil {
			return nil, &EntryError{Line: r.line, Err: err}
		}
		if !e.isCard() {
			continue
		}

		out, err := e.convert()
		if err != nil {
			return nil, &EntryError{Line: r.line, Err: err}
		}

		return out, nil
	}
}
```

- [ ] **Step 5: Run the test to make sure it passes**

Run: `go test ./internal/scryfall`
Expected: PASS

- [ ] **Step 6: Lint, test, and commit**

Run: `mise run lint`
Run: `mise run test`
Run: `jj commit -m "feat: read cards and printings from bulk data"`

---

### Task 4: The card database

**Files:**
- Create: `internal/cardstore/doc.go`, `internal/cardstore/schema.sql`, `internal/cardstore/finish.sql`, `internal/cardstore/builder.go`, `internal/cardstore/store.go`
- Test: `internal/cardstore/store_test.go`
- Modify: `go.mod`, `go.sum`

**Interfaces:**
- Consumes: the types and `card.NameKey` from Task 1
- Produces:
  - `func Create(ctx context.Context, path string) (*Builder, error)`
  - `func (b *Builder) Add(ctx context.Context, c *card.Card, partial bool, p *card.Printing, flavorNames []string) error`
  - `func (b *Builder) Finish(ctx context.Context, dataDate time.Time, skipped int) (Info, error)` and `func (b *Builder) Discard()`
  - `func Open(ctx context.Context, path string) (*Store, error)`, whose error wraps `ErrNoDatabase` when a new database is needed
  - `func (s *Store) Info() Info`, `Find(ctx, name) (*card.Card, error)`, `Printings(ctx, cardID) ([]card.Printing, error)`, `Close() error`
  - `type Info struct { DataDate time.Time; Cards, Printings, Skipped int }`; errors `ErrNoDatabase` and `ErrNotFound`

- [ ] **Step 1: Add the dependency**

Run: `go get modernc.org/sqlite@v1.64.0`

- [ ] **Step 2: Write the failing test**

`internal/cardstore/store_test.go`:

```go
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
	return entry{
		card: card.Card{ID: id, Name: name, Faces: []card.Face{{Name: name}}},
		printing: card.Printing{
			ID: id + released + number, CardID: id, Set: "tst", CollectorNumber: number, Released: released,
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
			ID: "p1", CardID: "c1", Set: "mh3", CollectorNumber: "239a", Released: "2024-06-14",
			BorderColor: "black", DigitalOnly: true, Oversized: true,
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
			setVersion(t, path)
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

// setVersion gives the database at path a schema version from the future.
func setVersion(t *testing.T, path string) {
	t.Helper()

	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	defer db.Close()

	_, err = db.ExecContext(t.Context(), "PRAGMA user_version = 9999")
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
```

- [ ] **Step 3: Run the test to make sure it fails**

Run: `go test ./internal/cardstore`
Expected: FAIL, because the package has no non-test files.

- [ ] **Step 4: Write the SQL**

`internal/cardstore/schema.sql`:

```sql
CREATE TABLE info (
    data_date TEXT    NOT NULL, -- when Scryfall made the file, in RFC 3339
    cards     INTEGER NOT NULL,
    printings INTEGER NOT NULL,
    skipped   INTEGER NOT NULL
);

CREATE TABLE cards (
    id             TEXT PRIMARY KEY, -- Scryfall's oracle ID
    name           TEXT    NOT NULL,
    layout         TEXT    NOT NULL,
    mana_value     REAL    NOT NULL,
    color_identity TEXT    NOT NULL,
    produced_mana  TEXT    NOT NULL,
    keywords       TEXT    NOT NULL, -- one per line
    game_changer   INTEGER NOT NULL
) WITHOUT ROWID;

CREATE TABLE faces (
    card_id    TEXT    NOT NULL REFERENCES cards (id),
    position   INTEGER NOT NULL, -- 0 is the front
    name       TEXT    NOT NULL,
    mana_cost  TEXT    NOT NULL,
    type_line  TEXT    NOT NULL,
    rules_text TEXT    NOT NULL,
    power      TEXT    NOT NULL,
    toughness  TEXT    NOT NULL,
    PRIMARY KEY (card_id, position)
) WITHOUT ROWID;

-- A Card has no row for a Format in which it is not legal.
CREATE TABLE legalities (
    card_id TEXT NOT NULL REFERENCES cards (id),
    format  TEXT NOT NULL,
    status  TEXT NOT NULL,
    PRIMARY KEY (card_id, format)
) WITHOUT ROWID;

-- Prices are in cents. NULL means that the price is unknown.
CREATE TABLE printings (
    id               TEXT PRIMARY KEY, -- Scryfall's card ID
    card_id          TEXT    NOT NULL REFERENCES cards (id),
    set_code         TEXT    NOT NULL,
    collector_number TEXT    NOT NULL,
    released         TEXT    NOT NULL,
    border_color     TEXT    NOT NULL,
    digital_only     INTEGER NOT NULL,
    oversized        INTEGER NOT NULL,
    usd              INTEGER,
    usd_foil         INTEGER,
    usd_etched       INTEGER,
    eur              INTEGER,
    eur_foil         INTEGER
) WITHOUT ROWID;

-- Every name that a Card can be found by, as made by card.NameKey.
CREATE TABLE names (
    key     TEXT NOT NULL,
    card_id TEXT NOT NULL REFERENCES cards (id),
    PRIMARY KEY (key, card_id)
) WITHOUT ROWID;
```

`internal/cardstore/finish.sql`:

```sql
CREATE INDEX printings_by_card ON printings (card_id);

CREATE INDEX printings_by_number ON printings (set_code, collector_number);

-- When Cards share a name, keep one: legal somewhere, then printed first, then
-- the lowest collector number. The last two columns only make ties repeatable.
DELETE FROM names
WHERE (key, card_id) NOT IN (
    SELECT key, card_id
    FROM (
        SELECT
            n.key,
            n.card_id,
            row_number() OVER (
                PARTITION BY n.key
                ORDER BY
                    EXISTS (SELECT 1 FROM legalities AS l WHERE l.card_id = n.card_id) DESC,
                    p.released,
                    CAST(p.collector_number AS INTEGER),
                    p.collector_number,
                    n.card_id
            ) AS place
        FROM names AS n
        INNER JOIN printings AS p ON p.card_id = n.card_id
    )
    WHERE place = 1
);
```

- [ ] **Step 5: Write the builder**

`internal/cardstore/doc.go`:

```go
// Package cardstore keeps Cards and their Printings in a local SQLite database.
package cardstore
```

`internal/cardstore/builder.go`:

```go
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
		if err := b.addName(ctx, c.ID, name); err != nil {
			return fmt.Errorf("storing the name %q: %w", name, err)
		}
	}

	_, err := b.ins.printing.ExecContext(ctx, p.ID, p.CardID, p.Set, p.CollectorNumber, p.Released, p.BorderColor,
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
		{&b.ins.name, "INSERT OR IGNORE INTO names VALUES (?, ?)"},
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
		if _, err = b.ins.legality.ExecContext(ctx, c.ID, format, string(status)); err != nil {
			return err
		}
	}

	for _, name := range []string{c.Name, c.Faces[0].Name} {
		if err = b.addName(ctx, c.ID, name); err != nil {
			return err
		}
	}

	return nil
}

func (b *Builder) addName(ctx context.Context, cardID, name string) error {
	_, err := b.ins.name.ExecContext(ctx, card.NameKey(name), cardID)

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
```

- [ ] **Step 6: Write the store**

`internal/cardstore/store.go`:

```go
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
		if isDamaged(err) {
			return nil, fmt.Errorf("%w: %s is damaged: %w", ErrNoDatabase, path, err)
		}
		return nil, fmt.Errorf("opening card database %s: %w", path, err)
	}

	return &Store{db: db, info: info}, nil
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
		var p card.Printing
		err = rows.Scan(&p.ID, &p.CardID, &p.Set, &p.CollectorNumber, &p.Released, &p.BorderColor,
			&p.DigitalOnly, &p.Oversized,
			&p.Prices.USD, &p.Prices.USDFoil, &p.Prices.USDEtched, &p.Prices.EUR, &p.Prices.EURFoil)
		if err != nil {
			return nil, fmt.Errorf("reading a printing: %w", err)
		}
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
		var (
			format string
			status card.Legality
		)
		if err = rows.Scan(&format, &status); err != nil {
			return nil, err
		}
		out[format] = status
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

// isDamaged reports whether err means that the file is not a working database.
func isDamaged(err error) bool {
	e, ok := errors.AsType[*sqlite.Error](err)

	if !ok {
		return false
	}

	const primary = 0xff // the low byte; the rest adds detail
	code := e.Code() & primary

	return code == sqlite3.SQLITE_NOTADB || code == sqlite3.SQLITE_CORRUPT
}
```

- [ ] **Step 7: Run the test to make sure it passes**

Run: `go test ./internal/cardstore`
Expected: PASS

- [ ] **Step 8: Tidy, lint, test, and commit**

Run: `go mod tidy`
Run: `mise run lint`
Run: `mise run test`
Run: `jj commit -m "feat: add the card database"`

---

### Task 5: The age limit and the database path

**Files:**
- Modify: `internal/config/config.go`, `internal/config/loader.go`
- Test: `internal/config/config_test.go`

**Interfaces:**
- Consumes: nothing
- Produces: field `Config.MaxDataAge int` (days); constant `config.DefaultMaxDataAge` (7); `func DatabasePath() (string, error)`

- [ ] **Step 1: Write the failing tests**

`internal/config/config_test.go`:

```diff
@@ -27,4 +27,5 @@
 	t.Setenv("GOMTG_CONFIG", "")
 	t.Setenv("GOMTG_FORMAT", "")
+	t.Setenv("GOMTG_MAX_DATA_AGE", "")
 
 	return filepath.Join(dir, "gomtg", "gomtg.toml")
@@ -187,2 +188,55 @@
 	})
 }
+
+func TestNewWithFS_MaxDataAge(t *testing.T) {
+	tests := map[string]struct {
+		file string
+		env  string
+		want int
+	}{
+		"default":         {want: 7},
+		"file":            {file: "max_data_age = 30\n", want: 30},
+		"variable":        {env: "1", want: 1},
+		"variable better": {file: "max_data_age = 30\n", env: "2", want: 2},
+	}
+
+	for name, tt := range tests {
+		t.Run(name, func(t *testing.T) {
+			fsys := afero.NewMemMapFs()
+			writeFile(t, fsys, isolateEnv(t), tt.file)
+			t.Setenv("GOMTG_MAX_DATA_AGE", tt.env)
+
+			cfg, err := config.NewWithFS(fsys, "")
+
+			require.NoError(t, err)
+			assert.Equal(t, tt.want, cfg.MaxDataAge)
+		})
+	}
+}
+
+func TestNew_BadMaxDataAgeIsReported(t *testing.T) {
+	for _, value := range []string{"0", "-1", "week"} {
+		t.Run(value, func(t *testing.T) {
+			isolateEnv(t)
+			t.Setenv("GOMTG_MAX_DATA_AGE", value)
+
+			_, err := config.NewWithoutFile()
+
+			require.ErrorContains(t, err, "max_data_age")
+		})
+	}
+}
+
+func TestDatabasePath(t *testing.T) {
+	t.Setenv("HOME", "/home/someone")
+
+	t.Setenv("XDG_DATA_HOME", "/data")
+	path, err := config.DatabasePath()
+	require.NoError(t, err)
+	assert.Equal(t, filepath.Join("/data", "gomtg", "cards.db"), path)
+
+	t.Setenv("XDG_DATA_HOME", "")
+	path, err = config.DatabasePath()
+	require.NoError(t, err)
+	assert.Equal(t, filepath.Join("/home/someone", ".local", "share", "gomtg", "cards.db"), path)
+}
```

- [ ] **Step 2: Run the tests to make sure they fail**

Run: `go test ./internal/config`
Expected: FAIL with `cfg.MaxDataAge undefined` and `undefined: config.DatabasePath`

- [ ] **Step 3: Add the setting and the path**

`internal/config/config.go`:

```diff
@@ -17,4 +17,7 @@
 const DefaultFormat = "standard"
 
+// DefaultMaxDataAge is how many days card data stays fresh when nothing is configured.
+const DefaultMaxDataAge = 7
+
 // Config holds the complete application configuration.
 type Config struct {
@@ -22,4 +25,7 @@
 	Format string `mapstructure:"format" toml:"format"`
 
+	// MaxDataAge is how many days old card data may be before it needs a sync.
+	MaxDataAge int `mapstructure:"max_data_age" toml:"max_data_age"`
+
 	// Output is set from flags and environment variables, never from the file.
 	Output OutputConfig `mapstructure:"-" toml:"-"`
@@ -50,5 +56,5 @@
 // GetDefaults returns a Config populated with default values.
 func GetDefaults() *Config {
-	return &Config{Format: DefaultFormat}
+	return &Config{Format: DefaultFormat, MaxDataAge: DefaultMaxDataAge}
 }
 
@@ -72,8 +78,23 @@
 }
 
+// DatabasePath returns the XDG-compliant path of the card database.
+func DatabasePath() (string, error) {
+	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
+		return filepath.Join(xdg, "gomtg", "cards.db"), nil
+	}
+
+	home, err := os.UserHomeDir()
+	if err != nil {
+		return "", fmt.Errorf("finding the data folder: %w", err)
+	}
+
+	return filepath.Join(home, ".local", "share", "gomtg", "cards.db"), nil
+}
+
 // Ensure Config implements the [fmt.Stringer] interface for debugging.
 var _ fmt.Stringer = (*Config)(nil)
 
 func (c *Config) String() string {
-	return fmt.Sprintf("Config{format:%s json:%t quiet:%t}", c.Format, c.Output.JSON, c.Output.Quiet)
+	return fmt.Sprintf("Config{format:%s max_data_age:%d json:%t quiet:%t}",
+		c.Format, c.MaxDataAge, c.Output.JSON, c.Output.Quiet)
 }
```

`internal/config/loader.go`:

```diff
@@ -42,4 +42,5 @@
 	v.SetConfigType("toml")
 	v.SetDefault("format", DefaultFormat) // also lets GOMTG_FORMAT apply when no file sets it
+	v.SetDefault("max_data_age", DefaultMaxDataAge)
 
 	return v
@@ -55,4 +56,7 @@
 		cfg.Format = DefaultFormat
 	}
+	if cfg.MaxDataAge < 1 {
+		return nil, fmt.Errorf("max_data_age must be at least 1 day, got %d", cfg.MaxDataAge)
+	}
 
 	return &cfg, nil
```

- [ ] **Step 4: Run the tests to make sure they pass**

Run: `go test ./internal/config`
Expected: PASS

- [ ] **Step 5: Lint, test, and commit**

Run: `mise run lint`
Run: `mise run test`
Run: `jj commit -m "feat: add the max_data_age setting and the database path"`

---

### Task 6: `App.Sync`

**Files:**
- Create: `internal/app/sync.go`
- Modify: `internal/app/app.go`, `internal/apptesting/apptesting.go`, `cmd/root.go`, `cmd/odds.go`, `cmd/root_test.go`
- Test: `internal/app/sync_test.go`

**Interfaces:**
- Consumes: `scryfall.Client`, `scryfall.NewReader`, and `scryfall.EntryError` (Tasks 2 and 3); `cardstore.Create`, `Open`, `Info`, and `ErrNoDatabase` (Task 4); `config.DatabasePath` and `Config.MaxDataAge` (Task 5)
- Produces:
  - `func New(cfg *config.Config, client *scryfall.Client) (*App, error)`, where `client` may be nil for commands that need no card data
  - `func (a *App) Sync(ctx context.Context, opts SyncOptions) (*SyncResult, error)`
  - `type SyncOptions struct { Force bool; Progress Progress }`; `Progress` must not be nil
  - `type Progress interface { io.Writer; Start(total int64); Stop() }`
  - `type SyncResult` with `Status`, `DataDate`, `AgeDays`, `Cards`, `Printings`, `Skipped`, `Path`, `SkippedDetails`; statuses `SyncUpdated`, `SyncFresh`, `SyncUnchanged`
  - in `cmd`: `type openApp func(ctx context.Context) (*app.App, error)` and `func newRootCmd(client *scryfall.Client) *cobra.Command`

- [ ] **Step 1: Write the failing test**

`internal/app/sync_test.go`:

```go
package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/cardstore"
	"github.com/asphaltbuffet/gomtg/internal/config"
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

// setup returns an App whose card database is in a temp folder, the stand-in it
// downloads from, and the path of the database.
func setup(t *testing.T) (*app.App, *apptesting.Scryfall, string) {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)

	server := apptesting.NewScryfall(t)
	a, err := app.New(config.GetDefaults(), server.Client())
	require.NoError(t, err)

	return a, server, filepath.Join(dir, "gomtg", "cards.db")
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
	a, server, path := setup(t)
	p := &progress{}

	res, err := a.Sync(t.Context(), app.SyncOptions{Progress: p})

	require.NoError(t, err)
	assert.Equal(t, &app.SyncResult{
		Status:   app.SyncUpdated,
		DataDate: server.UpdatedAt.UTC().Truncate(time.Second),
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
	tests := map[string]struct {
		age           time.Duration // of the data in the database
		newer         bool          // whether Scryfall has a newer file
		force         bool
		wantStatus    app.SyncStatus
		wantRequests  int
		wantDownloads int
	}{
		"fresh":            {age: 6 * day, newer: true, wantStatus: app.SyncFresh},
		"old":              {age: 8 * day, newer: true, wantStatus: app.SyncUpdated, wantRequests: 2, wantDownloads: 1},
		"old, none newer":  {age: 8 * day, wantStatus: app.SyncUnchanged, wantRequests: 1},
		"fresh but forced": {age: day, force: true, wantStatus: app.SyncUpdated, wantRequests: 2, wantDownloads: 1},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a, server, _ := setup(t)
			server.UpdatedAt = time.Now().Add(-tt.age)
			_, err := sync(t, a, false)
			require.NoError(t, err)
			requests, downloads := len(server.Requests()), server.Downloads()
			if tt.newer {
				server.UpdatedAt = time.Now()
			}

			res, err := sync(t, a, tt.force)

			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, res.Status)
			assert.Equal(t, apptesting.FixtureCards, res.Cards)
			assert.Equal(t, tt.wantRequests, len(server.Requests())-requests)
			assert.Equal(t, tt.wantDownloads, server.Downloads()-downloads)
		})
	}
}

func TestSync_AgeLimitComesFromTheConfig(t *testing.T) {
	a, server, _ := setup(t)
	a.Config().MaxDataAge = 30
	server.UpdatedAt = time.Now().Add(-29 * day)
	_, err := sync(t, a, false)
	require.NoError(t, err)

	res, err := sync(t, a, false)

	require.NoError(t, err)
	assert.Equal(t, app.SyncFresh, res.Status)
	assert.Equal(t, 29, res.AgeDays)
}

func TestSync_RepairsADamagedDatabase(t *testing.T) {
	a, _, path := setup(t)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("this is only some text, not a database"), 0o600))

	res, err := sync(t, a, false)

	require.NoError(t, err)
	assert.Equal(t, app.SyncUpdated, res.Status)
}

func TestSync_SkipsAFewBadEntries(t *testing.T) {
	a, server, _ := setup(t)
	server.Lines = append([]string{"{", "{", "{", "{"}, server.Lines...)
	server.AddTokens(400)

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
	tests := map[string]struct {
		breakIt func(*apptesting.Scryfall)
		want    string
	}{
		"cut off": {func(s *apptesting.Scryfall) { s.CutOff = true }, "unexpected EOF"},
		"stalled": {func(s *apptesting.Scryfall) { s.Stall = true }, "no data received"},
		"format changed": {func(s *apptesting.Scryfall) {
			for i := range s.Lines {
				s.Lines[i] = strings.ReplaceAll(s.Lines[i], "oracle_id", "rules_id")
			}
		}, "14 of 15 entries could not be read"},
		"no cards": {func(s *apptesting.Scryfall) { s.Lines = nil; s.AddTokens(5) }, "has no cards"},
		"empty":    {func(s *apptesting.Scryfall) { s.Lines = nil }, "has no cards"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a, server, path := setup(t)
			_, err := sync(t, a, false)
			require.NoError(t, err)
			before, err := os.ReadFile(path)
			require.NoError(t, err)
			tt.breakIt(server)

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
	a, _, path := setup(t)
	_, err := sync(t, a, false)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	p := &progress{onWrite: cancel}

	_, err = a.Sync(ctx, app.SyncOptions{Force: true, Progress: p})

	require.EqualError(t, err, "updating card data: context canceled")
	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, 1, p.stopped)
	onlyDatabase(t, path)
}
```

- [ ] **Step 2: Run the test to make sure it fails**

Run: `go test ./internal/app`
Expected: FAIL with `too many arguments in call to app.New` and `undefined: app.SyncOptions`

- [ ] **Step 3: Give the App a Scryfall client**

`internal/app/app.go`:

```diff
@@ -4,14 +4,17 @@
 	"github.com/asphaltbuffet/gomtg/internal/analysis"
 	"github.com/asphaltbuffet/gomtg/internal/config"
+	"github.com/asphaltbuffet/gomtg/internal/scryfall"
 )
 
 // App is the business logic layer. It owns all domain operations.
 type App struct {
-	cfg *config.Config
+	cfg      *config.Config
+	scryfall *scryfall.Client
 }
 
-// New creates an App backed by the given config.
-func New(cfg *config.Config) (*App, error) {
-	return &App{cfg: cfg}, nil
+// New creates an App backed by the given config. Card data is downloaded through
+// client.
+func New(cfg *config.Config, client *scryfall.Client) (*App, error) {
+	return &App{cfg: cfg, scryfall: client}, nil
 }
 
```

`internal/apptesting/apptesting.go`:

```diff
@@ -9,5 +9,5 @@
 
 // OpenApp creates an App instance suitable for use in tests.
-// It uses default config; extend as needed when the App gains real dependencies.
+// It uses the default config and cannot download anything; extend as needed when the App gains real dependencies.
 func OpenApp(t *testing.T) *app.App {
 	t.Helper()
@@ -15,5 +15,5 @@
 	cfg := config.GetDefaults()
 
-	a, err := app.New(cfg)
+	a, err := app.New(cfg, nil)
 	if err != nil {
 		t.Fatalf("apptesting.OpenApp: %v", err)
```

`cmd/root.go`:

```diff
@@ -13,8 +13,18 @@
 	"github.com/asphaltbuffet/gomtg/internal/cli"
 	"github.com/asphaltbuffet/gomtg/internal/config"
+	"github.com/asphaltbuffet/gomtg/internal/scryfall"
+	"github.com/asphaltbuffet/gomtg/internal/version"
 )
 
+// openApp creates the App for a command from the config in its context.
+type openApp func(ctx context.Context) (*app.App, error)
+
 // NewRootCmd builds the gomtg command tree.
 func NewRootCmd() *cobra.Command {
+	return newRootCmd(scryfall.NewClient(version.ShortVersion()))
+}
+
+// newRootCmd builds the command tree with the given source of card data.
+func newRootCmd(client *scryfall.Client) *cobra.Command {
 	rootCmd := &cobra.Command{
 		Use:   "gomtg",
@@ -59,5 +69,7 @@
 	rootCmd.PersistentFlags().Bool("no-config", false, "skip config file loading")
 
-	rootCmd.AddCommand(newOddsCmd())
+	open := func(ctx context.Context) (*app.App, error) { return newApp(ctx, client) }
+
+	rootCmd.AddCommand(newOddsCmd(open))
 
 	return rootCmd
@@ -70,5 +82,5 @@
 
 // newApp creates an App from the config that PersistentPreRunE stored in ctx.
-func newApp(ctx context.Context) (*app.App, error) {
+func newApp(ctx context.Context, client *scryfall.Client) (*app.App, error) {
 	cfg, ok := cli.GetConfig(ctx)
 	if !ok {
@@ -76,5 +88,5 @@
 	}
 
-	return app.New(cfg)
+	return app.New(cfg, client)
 }
 
```

`cmd/odds.go`:

```diff
@@ -11,5 +11,5 @@
 )
 
-func newOddsCmd() *cobra.Command {
+func newOddsCmd(open openApp) *cobra.Command {
 	var opts analysis.OddsOptions
 
@@ -31,5 +31,5 @@
 		Args: cobra.NoArgs,
 		RunE: func(cmd *cobra.Command, _ []string) error {
-			a, err := newApp(cmd.Context())
+			a, err := open(cmd.Context())
 			if err != nil {
 				return err
```

The test helper also has to keep command tests away from the developer's card database:

`cmd/root_test.go`:

```diff
@@ -15,6 +15,6 @@
 
 // setDefaultConfig clears gomtg's environment variables and points the default
-// config location at a temp directory, so the developer's own settings are never
-// read. It writes content there unless empty.
+// config and data locations at temp directories, so the developer's own settings and
+// card database are never touched. It writes content there unless empty.
 func setDefaultConfig(t *testing.T, content string) {
 	t.Helper()
@@ -23,5 +23,9 @@
 	t.Setenv("XDG_CONFIG_HOME", dir)
 
-	for _, name := range []string{"GOMTG_CONFIG", "GOMTG_FORMAT", "GOMTG_JSON", "GOMTG_QUIET"} {
+	t.Setenv("XDG_DATA_HOME", t.TempDir())
+
+	for _, name := range []string{
+		"GOMTG_CONFIG", "GOMTG_FORMAT", "GOMTG_JSON", "GOMTG_MAX_DATA_AGE", "GOMTG_QUIET",
+	} {
 		t.Setenv(name, "")
 	}
@@ -47,5 +51,5 @@
 		Use: "probe",
 		RunE: func(cmd *cobra.Command, _ []string) error {
-			a, err := newApp(cmd.Context())
+			a, err := newApp(cmd.Context(), nil)
 			if err != nil {
 				return err
```

- [ ] **Step 4: Write the sync**

`internal/app/sync.go`:

```go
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

// SyncStatus says what a sync did.
type SyncStatus string

// The possible outcomes of a sync.
const (
	SyncUpdated   SyncStatus = "updated"   // a new database was built
	SyncFresh     SyncStatus = "fresh"     // the data is within its age limit
	SyncUnchanged SyncStatus = "unchanged" // the data is past the limit, but there is none newer
)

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

	if old != nil && time.Since(old.DataDate) <= time.Duration(a.cfg.MaxDataAge)*day {
		return newSyncResult(SyncFresh, *old, path), nil
	}

	latest, err := a.scryfall.DefaultCards(ctx)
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

	body, err := a.scryfall.Download(ctx, file)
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
	store, err := cardstore.Open(ctx, path)
	if errors.Is(err, cardstore.ErrNoDatabase) {
		return nil, nil //nolint:nilnil // having no database is normal, and nil says so
	}
	if err != nil {
		return nil, err
	}
	defer store.Close()

	info := store.Info()

	return &info, nil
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
```

- [ ] **Step 5: Run the tests to make sure they pass**

Run: `go test ./internal/app ./cmd`
Expected: PASS

- [ ] **Step 6: Lint, test, and commit**

Run: `mise run lint`
Run: `mise run test`
Run: `jj commit -m "feat: build the card database from Scryfall's data"`

---

### Task 7: Progress and warnings

**Files:**
- Create: `internal/cli/progress.go`
- Modify: `internal/cli/output.go`, `go.mod`, `go.sum`
- Test: `internal/cli/progress_test.go`

**Interfaces:**
- Consumes: nothing. `*DownloadProgress` satisfies `app.Progress` from Task 6.
- Produces: `func (w *OutputWriter) DownloadProgress(what string) *DownloadProgress` and `func (w *OutputWriter) Warn(msg string)`

- [ ] **Step 1: Add the dependencies**

Run: `go get github.com/schollz/progressbar/v3@v3.19.1 golang.org/x/term@v0.49.0`

- [ ] **Step 2: Write the failing test**

This test is in package `cli` itself, because a test cannot give the command a real terminal.

`internal/cli/progress_test.go`:

```go
package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testTotal = 3 * mebibyte

// download sends n bytes through p, the first mebibyte on its own.
func download(t *testing.T, p *DownloadProgress, n int) {
	t.Helper()

	p.Start(testTotal)
	for _, part := range []int{mebibyte, n - mebibyte} {
		written, err := p.Write(make([]byte, part))
		require.NoError(t, err)
		assert.Equal(t, part, written)
	}
	p.Stop()
}

func TestDownloadProgress_Lines(t *testing.T) {
	var stdout, stderr bytes.Buffer
	w := NewOutputWriter(&stdout, &stderr, true, false)

	download(t, w.DownloadProgress("card data"), testTotal)

	assert.Equal(t, "Downloading card data (3.0 MiB)\nDownloaded card data\n", stderr.String())
	assert.Empty(t, stdout.String())
}

func TestDownloadProgress_Unfinished(t *testing.T) {
	var stderr bytes.Buffer

	download(t, NewOutputWriter(nil, &stderr, false, false).DownloadProgress("card data"), mebibyte)

	assert.Contains(t, stderr.String(), "Download stopped after 1.0 MiB of 3.0 MiB\n")
}

func TestDownloadProgress_Quiet(t *testing.T) {
	var stderr bytes.Buffer

	download(t, NewOutputWriter(nil, &stderr, false, true).DownloadProgress("card data"), testTotal)

	assert.Empty(t, stderr.String())
}

func TestDownloadProgress_Bar(t *testing.T) {
	for name, n := range map[string]int{
		"unfinished":              mebibyte,
		"complete":                testTotal,
		"more data than promised": 2 * testTotal,
	} {
		t.Run(name, func(t *testing.T) {
			var stderr bytes.Buffer

			download(t, &DownloadProgress{out: &stderr, what: "card data", terminal: true}, n)

			assert.Contains(t, stderr.String(), "Downloading card data")
			assert.NotContains(t, stderr.String(), "\n", "the bar stays on one line")
			assert.Regexp(t, `\r *\r$`, stderr.String(), "the bar is wiped at the end")
		})
	}
}
```

- [ ] **Step 3: Run the test to make sure it fails**

Run: `go test ./internal/cli`
Expected: FAIL with `undefined: DownloadProgress`

- [ ] **Step 4: Write the display**

The bar keeps the terminal's own text color, because styles belong in `internal/styles` only.

`internal/cli/progress.go`:

```go
package cli

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/schollz/progressbar/v3"
	"golang.org/x/term"
)

const (
	mebibyte = 1 << 20

	// redrawEvery keeps the bar from slowing the download down.
	redrawEvery = 100 * time.Millisecond

	// barWidth is fixed, because the size of the terminal is not always known.
	barWidth = 30
)

// DownloadProgress shows how far a download is: as a bar on a terminal, and
// otherwise as one line at the start and one at the end.
type DownloadProgress struct {
	out      io.Writer
	what     string
	terminal bool

	bar         *progressbar.ProgressBar // nil unless out is a terminal
	done, total int64
}

// DownloadProgress returns a display on stderr for downloading what. In quiet mode
// it shows nothing.
func (w *OutputWriter) DownloadProgress(what string) *DownloadProgress {
	if w.quietMode {
		return &DownloadProgress{out: io.Discard, what: what}
	}

	f, ok := w.err.(*os.File) // only a file can be a terminal

	return &DownloadProgress{out: w.err, what: what, terminal: ok && term.IsTerminal(int(f.Fd()))}
}

// Start shows that the download begins, with the number of bytes to expect.
func (p *DownloadProgress) Start(total int64) {
	p.total = total

	if !p.terminal {
		fmt.Fprintf(p.out, "Downloading %s (%s)\n", p.what, mebibytes(total))
		return
	}

	p.bar = progressbar.NewOptions64(total,
		progressbar.OptionSetWriter(p.out),
		progressbar.OptionSetDescription("Downloading "+p.what),
		progressbar.OptionShowBytes(true),
		progressbar.OptionUseIECUnits(true),
		progressbar.OptionThrottle(redrawEvery),
		progressbar.OptionShowCount(),
		progressbar.OptionSetWidth(barWidth),
		progressbar.OptionClearOnFinish(),
	)
}

// Write counts data that has arrived. It never fails, because a display problem must
// not stop a download.
func (p *DownloadProgress) Write(data []byte) (int, error) {
	p.done += int64(len(data))

	if p.bar != nil {
		_ = p.bar.Set64(min(p.done, p.total))
	}

	return len(data), nil
}

// Stop removes the bar, or says how the download ended.
func (p *DownloadProgress) Stop() {
	switch {
	case p.bar != nil:
		_ = p.bar.Clear()
	case p.done < p.total:
		fmt.Fprintf(p.out, "Download stopped after %s of %s\n", mebibytes(p.done), mebibytes(p.total))
	default:
		fmt.Fprintf(p.out, "Downloaded %s\n", p.what)
	}
}

func mebibytes(n int64) string { return fmt.Sprintf("%.1f MiB", float64(n)/mebibyte) }
```

`internal/cli/output.go`:

```diff
@@ -52,4 +52,12 @@
 }
 
+// Warn prints a warning to stderr (suppressed in quiet mode).
+func (w *OutputWriter) Warn(msg string) {
+	if w.quietMode {
+		return
+	}
+	fmt.Fprintln(w.err, "Warning: "+msg)
+}
+
 // JSON encodes v as JSON to stdout.
 func (w *OutputWriter) JSON(v any) error {
```

- [ ] **Step 5: Run the test to make sure it passes**

Run: `go test ./internal/cli`
Expected: PASS

- [ ] **Step 6: Tidy, lint, test, and commit**

Run: `go mod tidy`
Run: `mise run lint`
Run: `mise run test`
Run: `jj commit -m "feat: show download progress"`

---

### Task 8: The `sync` command

**Files:**
- Create: `internal/render/sync.go`, `cmd/sync.go`
- Modify: `cmd/root.go`, `main.go`
- Test: `internal/render/sync_test.go`, `cmd/sync_test.go`

**Interfaces:**
- Consumes: `App.Sync`, `SyncOptions`, `SyncResult`, `openApp`, and `newRootCmd` (Task 6); `DownloadProgress` and `Warn` (Task 7)
- Produces: `func render.Sync(w io.Writer, res *app.SyncResult) error`; the command `gomtg sync [--force]`

- [ ] **Step 1: Write the failing tests**

`internal/render/sync_test.go`:

```go
package render_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func TestSync(t *testing.T) {
	tests := map[string]struct {
		status app.SyncStatus
		age    int
		want   string
	}{
		"updated":     {app.SyncUpdated, 0, "Card data updated.\n"},
		"fresh":       {app.SyncFresh, 3, "Card data is 3 days old; use --force to update anyway.\n"},
		"fresh today": {app.SyncFresh, 0, "Card data is less than a day old; use --force to update anyway.\n"},
		"unchanged":   {app.SyncUnchanged, 1, "Card data is 1 day old, but Scryfall has nothing newer.\n"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer

			require.NoError(t, render.Sync(&buf, &app.SyncResult{
				Status:    tt.status,
				AgeDays:   tt.age,
				DataDate:  time.Date(2026, time.December, 16, 22, 6, 39, 0, time.UTC),
				Cards:     35068,
				Printings: 113033,
				Skipped:   2,
				Path:      "/data/cards.db",
			}))

			assert.Equal(t, tt.want+`
Data from: 2026-12-16
Cards:     35068
Printings: 113033
Skipped:   2
Database:  /data/cards.db
`, buf.String())
		})
	}
}
```

`cmd/sync_test.go`:

```go
package cmd

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/config"
)

// runSync executes gomtg sync against server and returns stdout and stderr.
func runSync(t *testing.T, server *apptesting.Scryfall, args ...string) (string, string, error) {
	t.Helper()

	var stdout, stderr bytes.Buffer

	root := newRootCmd(server.Client())
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(append([]string{"sync"}, args...))

	err := root.ExecuteContext(t.Context())

	return stdout.String(), stderr.String(), err
}

func TestSyncCmd(t *testing.T) {
	setDefaultConfig(t, "")
	server := apptesting.NewScryfall(t)

	out, stderr, err := runSync(t, server)
	require.NoError(t, err)
	assert.Contains(t, out, "Card data updated.")
	assert.Contains(t, stderr, "Downloaded card data\n")

	out, stderr, err = runSync(t, server)
	require.NoError(t, err)
	assert.Contains(t, out, "use --force to update anyway")
	assert.Empty(t, stderr)

	out, _, err = runSync(t, server, "--force")
	require.NoError(t, err)
	assert.Contains(t, out, "Card data updated.")
	assert.Equal(t, 2, server.Downloads())
}

// Scripts read these names, so a rename must be deliberate.
func TestSyncCmd_JSONFieldNames(t *testing.T) {
	setDefaultConfig(t, "")
	server := apptesting.NewScryfall(t)
	server.UpdatedAt = time.Now().Add(-49 * time.Hour)

	out, stderr, err := runSync(t, server, "--json")

	require.NoError(t, err)
	assert.Contains(t, stderr, "Downloading card data", "progress does not mix with the JSON")
	assert.JSONEq(t, fmt.Sprintf(`{
		"status": "updated",
		"data_date": %q,
		"age_days": 2,
		"cards": %d,
		"printings": %d,
		"skipped": 0,
		"path": %q
	}`, server.UpdatedAt.UTC().Format(time.RFC3339), apptesting.FixtureCards, apptesting.FixturePrintings,
		databasePath(t)), out)
}

func TestSyncCmd_SkippedEntries(t *testing.T) {
	setDefaultConfig(t, "")
	server := apptesting.NewScryfall(t)
	server.Lines = append(server.Lines, "{", "{", "{", "{")
	server.AddTokens(400)

	_, stderr, err := runSync(t, server)
	require.NoError(t, err)
	assert.Contains(t, stderr, "Warning: skipped 4 entries that could not be read: line 16: ")
	assert.Contains(t, stderr, "; and 1 more\n")

	out, stderr, err := runSync(t, server, "--force", "--quiet")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, out, "Skipped:   4")
}

func TestSyncCmd_Failure(t *testing.T) {
	setDefaultConfig(t, "")
	server := apptesting.NewScryfall(t)
	server.CutOff = true

	out, stderr, err := runSync(t, server)

	require.Error(t, err)
	assert.Empty(t, out)
	assert.Contains(t, stderr, "Error: updating card data: ")
	assert.NotContains(t, stderr, "Usage:")
	assert.NoFileExists(t, databasePath(t))
}

func databasePath(t *testing.T) string {
	t.Helper()

	path, err := config.DatabasePath()
	require.NoError(t, err)

	return path
}
```

- [ ] **Step 2: Run the tests to make sure they fail**

Run: `go test ./internal/render ./cmd`
Expected: FAIL. `render` reports `undefined: render.Sync`, and the `cmd` tests fail with `unknown command "sync"`.

- [ ] **Step 3: Write the text output and the command**

`internal/render/sync.go`:

```go
package render

import (
	"fmt"
	"io"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/asphaltbuffet/gomtg/internal/app"
)

// Sync writes what a sync did and what the card database now holds.
func Sync(w io.Writer, res *app.SyncResult) error {
	_, err := lipgloss.Fprintf(w, "%s\n\nData from: %s\nCards:     %d\nPrintings: %d\nSkipped:   %d\nDatabase:  %s\n",
		syncSummary(res), res.DataDate.Format(time.DateOnly), res.Cards, res.Printings, res.Skipped, res.Path)
	if err != nil {
		return fmt.Errorf("writing sync result: %w", err)
	}

	return nil
}

func syncSummary(res *app.SyncResult) string {
	switch res.Status {
	case app.SyncFresh:
		return fmt.Sprintf("Card data is %s old; use --force to update anyway.", days(res.AgeDays))
	case app.SyncUnchanged:
		return fmt.Sprintf("Card data is %s old, but Scryfall has nothing newer.", days(res.AgeDays))
	case app.SyncUpdated:
		return "Card data updated."
	}

	return string(res.Status)
}

func days(n int) string {
	switch n {
	case 0:
		return "less than a day"
	case 1:
		return "1 day"
	}

	return fmt.Sprintf("%d days", n)
}
```

`cmd/sync.go`:

```go
package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/cli"
	"github.com/asphaltbuffet/gomtg/internal/render"
)

func newSyncCmd(open openApp) *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Update the card database",
		Long: `Download card data from Scryfall and build the local card database.

Nothing is downloaded while the data is fresh: at most 7 days old, or the
max_data_age setting. Use --force to get the latest prices, sets, and bans
sooner. If a sync fails, the old database stays as it was.`,
		Example: `  gomtg sync
  gomtg sync --force`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := open(cmd.Context())
			if err != nil {
				return err
			}

			out := cli.NewOutputWriterFromConfig(cmd.OutOrStdout(), cmd.ErrOrStderr(), a.Config())

			res, err := a.Sync(cmd.Context(), app.SyncOptions{
				Force:    force,
				Progress: out.DownloadProgress("card data"),
			})
			if err != nil {
				return err
			}

			if len(res.SkippedDetails) > 0 {
				out.Warn(skippedWarning(res))
			}

			return out.Result(res, func(w io.Writer) error { return render.Sync(w, res) })
		},
	}

	cmd.Flags().BoolVar(&force, "force", false, "update even if the data is fresh")

	return cmd
}

func skippedWarning(res *app.SyncResult) string {
	msg := fmt.Sprintf("skipped %d entries that could not be read: %s",
		res.Skipped, strings.Join(res.SkippedDetails, "; "))

	if more := res.Skipped - len(res.SkippedDetails); more > 0 {
		msg += fmt.Sprintf("; and %d more", more)
	}

	return msg
}
```

`cmd/root.go`:

```diff
@@ -71,5 +71,5 @@
 	open := func(ctx context.Context) (*app.App, error) { return newApp(ctx, client) }
 
-	rootCmd.AddCommand(newOddsCmd(open))
+	rootCmd.AddCommand(newOddsCmd(open), newSyncCmd(open))
 
 	return rootCmd
```

- [ ] **Step 4: Stop cleanly on Ctrl-C**

`main.go`:

```go
// Package main is the entrypoint of the gomtg application.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/asphaltbuffet/gomtg/cmd"
)

func main() {
	// The first Ctrl-C lets the command clean up; a second one ends it at once.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop)

	err := cmd.Execute(ctx)
	stop()

	if err != nil {
		os.Exit(1)
	}
}
```

- [ ] **Step 5: Run the tests to make sure they pass**

Run: `go test ./internal/render ./cmd`
Expected: PASS

- [ ] **Step 6: Lint, test, and commit**

Run: `mise run lint`
Run: `mise run test`
Run: `jj commit -m "feat: add the sync command"`

---

### Task 9: Try it for real, then document it

**Files:**
- Modify: `README.md`, `docs/usage.md`, `docs/api.md`, `docs/architecture.md`, `docs/structure.md`, `docs/testing.md`, `docs/design.md`, `gomod2nix.toml`
- Create: one file in `.changes/unreleased/`

**Interfaces:**
- Consumes: the finished command
- Produces: nothing that code depends on

- [ ] **Step 1: Run the real command once**

This downloads about 53 MiB from Scryfall, so do not repeat it needlessly. The folder is temporary, so that your own database is not touched.

Run: `mise run build`
Run: `XDG_DATA_HOME=$(mktemp -d) ./dist/gomtg sync`
Expected: `Card data updated.`, about 35,000 Cards and 113,000 Printings, and `Skipped:   0`. On a terminal a bar shows while it runs and is gone at the end.

If entries are skipped, read the warning: Scryfall has changed something since this plan was written. Report it and do not raise the limit.

- [ ] **Step 2: Check Ctrl-C**

Run this in a terminal and press Ctrl-C after a second or two. In a session without one, start it in the background and send it `kill -INT`.

Run: `XDG_DATA_HOME=/tmp/gomtg-interrupt ./dist/gomtg sync`
Expected: `Error: updating card data: context canceled`, exit code 1, and an empty `/tmp/gomtg-interrupt/gomtg` folder.

- [ ] **Step 3: Update the Nix dependency list**

Run: `mise run mod-tidy`
Expected: `gomod2nix.toml` lists the new modules. This needs Nix.

- [ ] **Step 4: Add the command to the reference**

In `docs/api.md`, add these rows to the environment variable table:

```markdown
| `GOMTG_MAX_DATA_AGE` | days before card data counts as old, at least 1 | |
| `XDG_DATA_HOME` | base directory of the card database | |
```

Add this section after `gomtg odds`:

````markdown
## `gomtg sync`

Downloads card data from Scryfall and builds the local card database.

```
gomtg sync [--force]
```

| Flag | Default | Meaning |
|---|---|---|
| `--force` | `false` | update even if the data is fresh |

Data is fresh while it is at most `max_data_age` days old, 7 by default. Age counts from the day Scryfall made the file. A missing or damaged database, or one from a gomtg version with a different layout, is always rebuilt.

The database is `$XDG_DATA_HOME/gomtg/cards.db`, or `~/.local/share/gomtg/cards.db`. A sync that fails or is interrupted leaves the old one as it was.

### JSON result

```json
{
  "status": "updated",
  "data_date": "2026-12-16T22:06:39Z",
  "age_days": 0,
  "cards": 35068,
  "printings": 113033,
  "skipped": 0,
  "path": "/home/you/.local/share/gomtg/cards.db"
}
```

| Field | Type | Meaning |
|---|---|---|
| `status` | string | `updated`: a new database was built. `fresh`: the data is within the age limit, so nothing was checked. `unchanged`: the data is past the limit, but Scryfall has nothing newer. |
| `data_date` | string | when Scryfall made the file |
| `age_days` | number | full days since then |
| `cards`, `printings` | number | what the database holds |
| `skipped` | number | entries that could not be read when the database was built |
| `path` | string | the database file |

Progress and warnings go to stderr, and `--quiet` hides them. If more than 1% of the entries cannot be read, the sync fails.
````

- [ ] **Step 5: Update the other documents**

Run: `/makeDoc:makeDoc --update`

Then check that the result says all of the following, and correct it by hand where it does not:

- `README.md`: there are two commands, `odds` and `sync`. Only `sync` uses the network.
- `docs/usage.md`: how to run `sync`, when to use `--force` (new sets, ban announcements, current prices), and the `max_data_age` setting next to `format`.
- `docs/architecture.md`: the packages `card`, `scryfall`, and `cardstore`; what happens when `sync` runs; that only `scryfall` knows Scryfall's file format.
- `docs/structure.md`: the new folders and files.
- `docs/testing.md`: `apptesting.NewScryfall` and its fixture; that `setDefaultConfig` also moves the card database to a temporary folder; that `app` and `cli` now have tests.

- [ ] **Step 6: Match the design to the result struct**

In `docs/design.md`, in the line that starts with "`sync` reports a status on stdout", replace "It also gives the data date, the number of Cards and Printings, and the database path." with "It also gives the data date and age, the number of Cards and Printings, the number of skipped entries, and the database path."

- [ ] **Step 7: Add the changelog entry**

Run: `changie new --kind Added --body "Add the sync command, which builds a local card database from Scryfall's data" --custom Issue='#7' --interactive=false`
Expected: a new file in `.changes/unreleased/`

- [ ] **Step 8: Final check and commit**

Run: `mise run --force lint`
Run: `mise run --force test`
Run: `jj commit -m "docs: document the sync command"`
