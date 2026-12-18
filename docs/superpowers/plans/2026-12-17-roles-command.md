# Roles Command Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `sync` downloads Scryfall's `oracle_tags`, stores each Card's Roles, and a new `roles` command shows how many Cards fill each Role.

**Architecture:** `internal/scryfall` reads the tag file and resolves each Role as a root tag's subtree minus exclusion subtrees, then applies a built-in corrections list. The result reaches the database as `card.Card.Roles` through the existing `cardstore.Builder.Add`. `roles` follows the `curve` stack: `cmd` → `app.Roles` → pure `analysis.Roles` → `render.Roles` or JSON.

**Tech Stack:** Go, `modernc.org/sqlite`, `goccy/go-json`, stringer, testify, cobra, lipgloss tables.

**Spec:** GitHub issue #10 (`asphaltbuffet/gomtg`), `docs/design.md` "Roles" and "Card data", `docs/adr/0002-roles-from-community-tags.md`, `CONTEXT.md`. The decisions below came out of the design interview and override the issue text where they differ.

## Global Constraints

- VCS is jujutsu: commit with `jj commit -m "<message>"`. No `git` commands.
- Run `mise run lint` and `mise run test` before each commit; fix all warnings.
- Roles, in this order everywhere: Ramp, Card Draw, Spot Removal, Counterspell, Board Wipe, Tutor, Protection.
- `Role` is a stringer enum (`//go:generate stringer -type=Role -linecomment`), not a string. No `any` casts, no type assertions.
- Tag weights (`median`, `strong`, `very_strong`) are ignored.
- A Role is the Role's root tag plus every descendant, minus every descendant of its excluded tags. Match tags by `slug`, never by `label`. Check slugs against a real file before writing them down: labels such as "spot removal" and "land ramp" have spaces.
- Cards with no tag have no Role. Roles are never guessed from rules text.
- Corrections are Role-level, keyed by Card name (compare with `card.NameKey`), and `Remove` only.
- `roles` counts Commanders plus the main deck, by quantity; the Sideboard is excluded. Lands that carry a Role are counted. Roleless Lands are not listed, only counted.
- JSON tags are public field names. Output is table or JSON from one struct via `OutputWriter.Result`.
- Persistent flags are never redeclared. Styles come only from `internal/styles`.
- Tests isolate the developer's config (`setDefaultConfig` in `cmd`, `isolateEnv` in `internal/config`). Prefer hand-rolled fakes over mocks for internal interfaces.
- Wrap errors with `fmt.Errorf("context: %w", err)`. No magic numbers.

## Review Focus

- A tag file whose `parent_ids`/`child_ids` contain a cycle must not hang `sync`. Expected: terminates and the Roles are still correct.
- Tagging entries for oracle IDs that are not in `default_cards` (tokens, art cards). Expected: ignored silently, sync succeeds.
- A Board Wipe such as Wrath of God must not also be Spot Removal, though `sweeper` is a child of `removal`.
- Cultivate is Ramp and not Tutor. Path to Exile is neither Ramp nor Tutor, but is Spot Removal.
- An empty, truncated, or malformed tag file. Expected: sync fails with a clear message and the old database stays.
- A database with schema version 1 (built before this change). Expected: counts as no database and the next sync rebuilds it without `--force`.
- A deck whose Cards have no Role, an empty deck, and a Commander that fills a Role. Expected: no panic; zero rows still print; Commander counted; Sideboard Cards not counted.
- A name in the corrections list that matches no Card in the data. Expected: a test fails, so a Scryfall rename cannot silently void a correction.

---

## File Structure

- Create `internal/card/role.go`: `Role` enum, `AllRoles`, `ParseRole`. Generated `role_string.go` beside it.
- Modify `internal/card/card.go`: `Card.Roles []Role`.
- Create `internal/scryfall/roles.go`: role definitions and `ReadRoles`.
- Create `internal/scryfall/corrections.go`: the corrections list and `Roles.For`.
- Modify `internal/scryfall/client.go`: `OracleTags`, shared bulk lookup.
- Modify `internal/cardstore/schema.sql`, `builder.go`, `store.go`: `card_roles` table, schema version 2, read and write Roles.
- Modify `internal/app/app.go`, `internal/app/sync.go`: `CardSource.OracleTags`, tags downloaded before the cards.
- Create `internal/analysis/roles.go`, `internal/app/roles.go`, `internal/render/roles.go`, `cmd/roles.go`; modify `cmd/root.go` to register it.
- Modify `internal/apptesting/fixture.go` and `testdata/`: a small tag file and the Cards it needs.
- Docs: `docs/usage.md`, `docs/structure.md`, `docs/architecture.md`, `docs/design.md` via `/makeDoc:makeDoc --update`.

---

### Task 1: The Role type

**Files:**
- Create: `internal/card/role.go`, `internal/card/role_test.go`
- Modify: `internal/card/card.go`
- Generated: `internal/card/role_string.go` (follow how `legality_string.go` is handled)

**Interfaces:**
- Produces: `type Role int` with constants `RoleRamp`, `RoleCardDraw`, `RoleSpotRemoval`, `RoleCounterspell`, `RoleBoardWipe`, `RoleTutor`, `RoleProtection` (iota + 1, in Global Constraints order); `String()` returns "Ramp", "Card Draw", "Spot Removal", "Counterspell", "Board Wipe", "Tutor", "Protection"; `func AllRoles() []Role`; `func ParseRole(s string) (Role, error)` accepting `String()` output; `MarshalText` (so JSON shows text); `Card.Roles []Role` (sorted in `AllRoles` order, empty if none).

- [ ] **Step 1: Write the failing test** `TestRoleString`, `TestParseRole_roundTrip` over `AllRoles()`, `TestParseRole_unknown` (error), `TestRoleMarshalText` (`json.Marshal(RoleCardDraw)` is `"Card Draw"`).
- [ ] **Step 2: Run** `gotestsum -- -run 'Role' ./internal/card/...`. Expected: FAIL, undefined `Role`.
- [ ] **Step 3: Implement** `role.go` on the pattern of `Legality` in `enum.go`; add `Roles []Role` to `Card`; run `mise run generate`.
- [ ] **Step 4: Run** the same command. Expected: PASS.
- [ ] **Step 5: Commit** `jj commit -m "feat: add Role type"`.

### Task 2: Resolve tags into Roles

**Files:**
- Create: `internal/scryfall/roles.go`, `internal/scryfall/corrections.go`, `internal/scryfall/roles_test.go`
- Modify: `internal/scryfall/client.go`

**Interfaces:**
- Consumes: `card.Role`, `card.Card`, `card.NameKey` (Task 1).
- Produces:
  - `type Roles struct{ ... }` holding oracle ID → `[]card.Role`.
  - `func ReadRoles(r io.Reader) (*Roles, error)`: `r` is the **compressed** tag file, like `NewReader`. One JSON tag per line with `slug`, `parent_ids`, `child_ids`, `id`, and `taggings[].oracle_id`. Any unreadable line, or a file with no tags, is an error.
  - `func (r *Roles) For(c *card.Card) []card.Role`: the Roles of `c.ID` in `AllRoles` order, after corrections. Never nil-panics on an empty `Roles`.
  - `func (c *Client) OracleTags(ctx context.Context) (BulkFile, error)`: same as `DefaultCards` for type `oracle_tags`. Extract the shared lookup into `bulkFile(ctx, typ string)`; keep `DefaultCards` behaving and erroring exactly as now.
  - Unexported role table: for each Role, the root slug and excluded slugs. Spot Removal excludes `sweeper` and the multi-removal tag; Tutor excludes `tutor-land`; the rest exclude nothing. Board Wipe's root is `sweeper`.
  - `corrections`: `[]struct{ Name string; Remove []card.Role }`, starting with `{"Path to Exile", {RoleRamp, RoleTutor}}`; exported through `func Corrections() []string` returning the names, for the test in Task 4.

- [ ] **Step 1: Write failing tests** against a tiny in-test tag file (gzip it with a helper) containing a root `ramp` with a child `land-ramp`, `removal` with child `sweeper`, `tutor` with child `tutor-land`, and Cards: `Cultivate`-like (tagged `land-ramp` and `tutor-land`), `Wrath`-like (`sweeper`), `Path`-like (named "Path to Exile", tagged `land-ramp` and `removal`), `Bolt`-like (a child of `removal`). Assertions: Cultivate-like is `[Ramp]`; Wrath-like is `[Board Wipe]` only; Path is `[Spot Removal]`; the unknown ID gives no Roles; the file with `parent_ids` cycle terminates (`TestReadRoles_cycle`); an empty file, a non-gzip body, and a line of invalid JSON each return an error.
- [ ] **Step 2: Run** `gotestsum -- -run 'Roles|OracleTags' ./internal/scryfall/...`. Expected: FAIL.
- [ ] **Step 3: Implement** `ReadRoles`: read all tags, index by `id`, walk descendants of each root through `child_ids` with a visited set, then collect `taggings` of the included tags minus the excluded subtrees' tags. Add `OracleTags` with a test using an `httptest` server like the existing `DefaultCards` test.
- [ ] **Step 4: Run** the same command. Expected: PASS. Then run once against today's real file (`curl` the `jsonl_download_uri` from `/bulk-data` into the scratchpad) and print the count of Cards per Role as a sanity check; check that each root and exclusion slug exists, and fix the slug table if one does not.
- [ ] **Step 5: Commit** `jj commit -m "feat: resolve Scryfall tags into Roles"`.

### Task 3: Store Roles in the database

**Files:**
- Modify: `internal/cardstore/schema.sql`, `internal/cardstore/builder.go`, `internal/cardstore/store.go`, `internal/cardstore/store_test.go`

**Interfaces:**
- Consumes: `Card.Roles`, `card.ParseRole` (Task 1).
- Produces: `schemaVersion = 2`; table `card_roles (card_id TEXT NOT NULL REFERENCES cards (id), role TEXT NOT NULL, PRIMARY KEY (card_id, role)) WITHOUT ROWID`; `Builder.Add` stores `c.Roles` (a partial entry replaced by a full one must not duplicate rows: use `INSERT OR REPLACE`); `Store.Find` fills `Card.Roles` in `AllRoles` order.

- [ ] **Step 1: Write failing tests** `TestFind_roles` (Add a Card with two Roles, Find returns them in order), `TestFind_noRoles` (empty, not an error), `TestOpen_schemaVersion1` (a database with `PRAGMA user_version = 1` wraps `ErrNoDatabase`; reuse the existing "other schema version" case style).
- [ ] **Step 2: Run** `gotestsum -- -run 'Roles|schema' ./internal/cardstore/...`. Expected: FAIL.
- [ ] **Step 3: Implement** the table, the prepared insert in `start`, the write in `addCard`, the read in `Find`, and bump `schemaVersion`.
- [ ] **Step 4: Run** `gotestsum -- ./internal/cardstore/...`. Expected: PASS.
- [ ] **Step 5: Commit** `jj commit -m "feat: store Card Roles in the database"`.

### Task 4: `sync` downloads tags

**Files:**
- Modify: `internal/app/app.go`, `internal/app/sync.go`, `internal/app/sync_test.go`, `internal/apptesting/fixture.go`, `internal/apptesting/testdata/` (add `oracle_tags.jsonl`), and the fake or mock `CardSource` the tests use (regenerate mocks with `mise run generate`)
- Test: `internal/app/sync_test.go`, `internal/scryfall/corrections_test.go`

**Interfaces:**
- Consumes: `scryfall.ReadRoles`, `Roles.For`, `Client.OracleTags`, `scryfall.Corrections` (Task 2); `Builder.Add` with roles (Task 3).
- Produces: `CardSource` gains `OracleTags(ctx context.Context) (scryfall.BulkFile, error)`. `apptesting.FixtureTags() []string` returns tag lines; `apptesting.FixtureTagFile(t)` or equivalent returns them gzipped, like `BulkFile`. The fixture gains Cultivate, Wrath of God and Path to Exile with their real oracle IDs, and `FixtureCards`/`FixturePrintings` are updated.

- [ ] **Step 1: Write failing tests** in `sync_test.go`: `TestSync_storesRoles` (after a sync, `Find("Cultivate")` has `[Ramp]`, "Path to Exile" has `[Spot Removal]`); `TestSync_tagsDownloadFails` (the tags download errors: sync errors, the old database still opens, no temp file left); `TestSync_malformedTags` (same outcome); `TestSync_ignoresTagsForUnknownCards` (a tagging for an oracle ID with no Card: success); `TestSync_oldDatabaseRebuilt` (a schema-1 database at the path is rebuilt without `Force`). In `corrections_test.go`: `TestCorrections_namesExist` loads the fixture database and asserts `Find` succeeds for every name from `scryfall.Corrections()`.
- [ ] **Step 2: Run** `gotestsum -- -run 'Sync|Corrections' ./internal/app/... ./internal/scryfall/...`. Expected: FAIL.
- [ ] **Step 3: Implement** in `rebuild`: before opening the card download, call `OracleTags`, download it, `scryfall.ReadRoles`, close it; any error aborts the rebuild. Tags are fetched without the progress bar (about 6 MB; the bar shows the card file only). In `load`, set `e.Card.Roles = roles.For(&e.Card)` before `b.Add`. Freshness still keys on the `default_cards` date only.
- [ ] **Step 4: Run** `gotestsum -- -race ./internal/...`. Expected: PASS.
- [ ] **Step 5: Commit** `jj commit -m "feat: sync stores Card Roles from community tags"`.

### Task 5: The Roles analysis

**Files:**
- Create: `internal/analysis/roles.go`, `internal/analysis/roles_test.go`

**Interfaces:**
- Consumes: `deck.Resolved`, `card.Card.Roles`; reuse `Unrecognized` and `isLand` from `curve.go`.
- Produces:
  - `type RoleCard struct { Name string \`json:"name"\`; Quantity int \`json:"quantity"\` }`
  - `type RoleCount struct { Role card.Role \`json:"role"\`; Count int \`json:"count"\`; Cards []RoleCard \`json:"cards"\` }`
  - `type RolesResult struct { Roles []RoleCount \`json:"roles"\`; NoRole []RoleCard \`json:"no_role"\`; RolelessLands int \`json:"roleless_lands"\`; Commanders []string \`json:"commanders"\`; Resolved int \`json:"resolved"\`; Total int \`json:"total"\`; Unrecognized []Unrecognized \`json:"unrecognized"\` }`
  - `func Roles(d *deck.Resolved) *RolesResult`. `Roles` always has seven entries in `AllRoles` order; `Cards`, `NoRole`, `Commanders`, `Unrecognized` are never nil. Cards inside a Role and in `NoRole` are sorted by name, one entry per Card with summed quantity. `Count` sums quantities. Commanders and Main are counted, Sideboard is not.

- [ ] **Step 1: Write failing tests** (table-driven, built with `deck.Resolved` literals): a Card with two Roles appears under both and the counts exceed the deck size; a Roleless spell lands in `NoRole`; a Roleless Land only increments `RolelessLands`; a Land with a Role is listed under it; a Commander with a Role is counted and named in `Commanders`; a Sideboard Card is ignored; 4 copies count as 4 with one `RoleCard`; two slots of the same Card merge; an unknown name goes to `Unrecognized` and `Total`; an empty deck gives seven zero rows and non-nil slices.
- [ ] **Step 2: Run** `gotestsum -- -run Roles ./internal/analysis/...`. Expected: FAIL.
- [ ] **Step 3: Implement** `Roles` as a pure function.
- [ ] **Step 4: Run** the same command. Expected: PASS.
- [ ] **Step 5: Commit** `jj commit -m "feat: count Cards by Role"`.

### Task 6: The `roles` command

**Files:**
- Create: `internal/app/roles.go`, `internal/render/roles.go`, `internal/render/roles_test.go`, `cmd/roles.go`, `cmd/roles_test.go`
- Modify: `cmd/root.go` (register `newRolesCmd(open)` beside the others)

**Interfaces:**
- Consumes: `analysis.Roles`, `analysis.RolesResult` (Task 5); `App.OpenDeck`, `reportMessages`, `warnAboutDecklist`, `unrecognizedWarning` from the `curve` command.
- Produces: `func (a *App) Roles(ctx context.Context, lookup CardLookup, list *deck.Decklist, opts DeckOptions) (*analysis.RolesResult, Messages, error)`; `func render.Roles(w io.Writer, res *analysis.RolesResult) error`; `newRolesCmd(open openApp) *cobra.Command` with `Use: "roles [file]"`, the shared deck flags, and the same input, warning, and output flow as `curve`.

- [ ] **Step 1: Write failing tests.** Render: output has all seven Role names in order even at count 0, each Card as `Name ×N`, the exact sentence "A Card can fill several Roles, so these counts can add up to more than the Deck.", a "No Role (N):" line listing names, and "N Lands with no Role" only when N > 0. Command (use the `curve_test.go` setup with the fixture database): `--json` output decodes into `analysis.RolesResult` with `role` shown as text; Cultivate is under Ramp, Path to Exile under Spot Removal and not under Ramp; an unknown name warns on stderr, exit 0.
- [ ] **Step 2: Run** `gotestsum -- -run Roles ./internal/render/... ./cmd/...`. Expected: FAIL.
- [ ] **Step 3: Implement** the four files. Long help text states what is counted (Commanders and main deck, no Sideboard, Roleless Lands only counted) and that Roles come from Scryfall community tags, so a new Card may have none yet.
- [ ] **Step 4: Run** `mise run test`. Expected: PASS.
- [ ] **Step 5: Commit** `jj commit -m "feat: add the roles command"`.

### Task 7: Docs and final checks

**Files:**
- Modify: `docs/usage.md`, `docs/structure.md`, `docs/architecture.md`, `docs/design.md` (add the Role-as-subtree rule, the corrections list, and that weights are ignored), and a `.changes/` changie fragment as other changes do.

- [ ] **Step 1:** Run `/makeDoc:makeDoc --update` and review its diff against the list above.
- [ ] **Step 2:** Run `mise run lint`, then `mise run test`. Expected: both clean.
- [ ] **Step 3:** Run `mise run build`, then `dist/gomtg sync --force` and `dist/gomtg roles` on a small real decklist. Expected: Path to Exile under Spot Removal only; Cultivate under Ramp only; a Wrath-like card under Board Wipe only.
- [ ] **Step 4: Commit** `jj commit -m "docs: document the roles command"`.
