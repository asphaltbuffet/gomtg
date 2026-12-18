# Roles From Rules Text Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the community-tag source of Roles with a rules-text classifier, keep deck-export categories as an additive source, and document what each Role means.

**Architecture:** `card.ClassifyRoles(*Card) []Role` is a pure function over a Card's faces, produced mana and type line. `analysis.Roles` unions that with the Roles named by the entry's categories. The tag pipeline built in PR #29 (`oracle_tags` download, `scryfall.Roles`, corrections, `card_roles` table, `Card.Roles`) is deleted, and `schemaVersion` goes to 3 so old databases rebuild.

**Tech Stack:** Go 1.27.4, `regexp`, testify, jj (never git), mise tasks.

**Spec:** `docs/adr/0003-roles-from-rules-text.md`, the Role and Category entries of `CONTEXT.md`, and the decisions below (made with the user in the design interview).

## Global Constraints

- Use `jj commit -m`, never `git`. No `&&` between shell commands. Run `mise run lint` and `mise run test` before every commit.
- No `any`, no type assertions, no magic numbers; wrap errors with `%w`; testify (`require` for preconditions).
- Roles keep their seven names and listing order from `card.AllRoles()`; the JSON shape of `RolesResult` does not change.
- Rules text decides every Card's Roles. A category (`deck.Entry.Categories`, via `card.RoleOfCategory`) only adds a Role, never removes one.
- Protection means a card that keeps you or your other permanents from being removed or targeted. A creature that only has protection, hexproof or indestructible itself is not Protection.
- Spot Removal: destroy, exile, tuck (put on a library), edict, damage to a target creature/planeswalker/any target, and -X/-X on one target. Bounce is excluded. Anything that hits all or each creature is Board Wipe, not Spot Removal.
- Tutor excludes searches for lands only. Ramp includes non-land mana producers and searches that put lands onto the battlefield. The searcher must be "you" ("search your library"), so Path to Exile is neither.
- There is no corrections list. A wrong Role is fixed in the rules, with a test. This drops the corrections item of issue #10; say so in the final message.
- Reminder text (text in parentheses) is ignored; the card's own name is replaced by `this` before matching.
- No new `CONTEXT.md` terms are needed; the Role, Category, and Protection wording is already committed.

## Review Focus

- Cultivate is Ramp and not Tutor; Demonic Tutor is Tutor and not Ramp.
- Path to Exile is Spot Removal only (its controller searches, not you).
- Wrath of God is Board Wipe only; Swords to Plowshares is Spot Removal only.
- "+1/+1 counter" text is not Counterspell; "Counterspell" itself and Mana Leak are.
- Cycling and landcycling reminder text ("draw a card", "search your library") does not make a card Card Draw or Tutor.
- A land that taps for mana (Forest) has no Role; a mana rock (Sol Ring) is Ramp.
- Double-faced and modal cards use the text of every face.
- A database from before this change (`schemaVersion` 2) is rebuilt by the next `sync` without `--force`.

---

### Task 1: The classifier

**Files:**
- Create: `internal/card/classify.go`, `internal/card/classify_test.go`

**Interfaces:**
- Consumes: `card.Card` (`Faces[].RulesText`, `Faces[].TypeLine`, `Faces[].Name`, `ProducedMana`), `card.Role` constants, `card.AllRoles()`.
- Produces: `func ClassifyRoles(c *Card) []Role`, in the order of `AllRoles()`, nil when none.

- [ ] **Step 1: Write the failing tests** in `classify_test.go` (package `card_test`): a table `TestClassifyRoles` of `{name, typeLine, text, produced string; want []card.Role}` built as a `card.Card` with one face (name used for self-reference replacement). Use these real Oracle texts and expectations:
  - Sol Ring (`Artifact`, `{T}: Add {C}{C}.`, produced `C`) → Ramp
  - Forest (`Basic Land — Forest`, `({T}: Add {G}.)`, produced `G`) → none
  - Cultivate (`Sorcery`, `Search your library for up to two basic land cards, reveal those cards, put one onto the battlefield tapped and the other into your hand, then shuffle.`) → Ramp
  - Demonic Tutor (`Sorcery`, `Search your library for a card, put that card into your hand, then shuffle.`) → Tutor
  - Path to Exile (`Instant`, `Exile target creature. Its controller may search their library for a basic land card, put that card onto the battlefield tapped, then shuffle.`) → Spot Removal
  - Swords to Plowshares (`Exile target creature. Its controller gains life equal to its power.`) → Spot Removal
  - Lightning Bolt (`Lightning Bolt deals 3 damage to any target.`) → Spot Removal
  - Excommunicate (`Put target creature on top of its owner's library.`) → Spot Removal
  - Diabolic Edict (`Target player sacrifices a creature.`) → Spot Removal
  - Wrath of God (`Destroy all creatures. They can't be regenerated.`) → Board Wipe
  - Anger of the Gods (`Anger of the Gods deals 3 damage to each creature. If a creature dealt damage this way would die this turn, exile it instead.`) → Board Wipe
  - Counterspell (`Counter target spell.`) → Counterspell
  - Mana Leak (`Counter target spell unless its controller pays {3}.`) → Counterspell
  - Divination (`Draw two cards.`) → Card Draw
  - Pentarch Ward (`Enchantment — Aura`, `Enchant creature\nWhen Pentarch Ward enters the battlefield, draw a card.\nEnchanted creature has protection from the color of your choice. This effect doesn't remove Pentarch Ward.`) → Card Draw, Protection
  - Heroic Intervention (`Permanents you control gain hexproof and indestructible until end of turn.`) → Protection
  - Palace Guard (`Creature — Human Soldier`, `Palace Guard can block any number of creatures.`) → none; Silver Knight (`Protection from red`) → none
  - Rhox Pikemaster (`Other Soldier creatures you control have first strike.`) → none
  - Cycling noise: Eternal Dragon-style text `Flying\nPlainscycling {3} ({3}, Discard this card: Search your library for a Plains card, reveal it, put it into your hand, then shuffle.)` → none
  - Counter noise: `Put a +1/+1 counter on target creature.` → none
  - Elvish Mystic (`Creature — Elf Druid`, `{T}: Add {G}.`, produced `G`) → Ramp
  - Dark Ritual (`Add {B}{B}{B}.`, produced `B`, `Instant`) → Ramp
  - Return-to-hand noise: Unsummon (`Return target creature to its owner's hand.`) → none
  - A two-face card (`modal_dfc`) with `Faces` of a spell face (`Destroy target creature.`) and a Land face → Spot Removal
- [ ] **Step 2: Run** `gotestsum -- -run TestClassifyRoles ./internal/card/`. Expected: FAIL, `undefined: card.ClassifyRoles`.
- [ ] **Step 3: Implement `ClassifyRoles(c *Card) []Role`** in `classify.go`. Build one lower-case text from all faces joined by newline, with parenthesized text removed (`\([^)]*\)`) and each face name replaced by `this`. Keep a `[]struct{role Role; match func(text string) bool}` table, one regexp per rule below, applied to that text; return matches in `AllRoles()` order. Rules (regexps are yours to write; these are the decisions):
  - Ramp: `ProducedMana != ""` and no face type line contains `Land`; or text matches `search your library for [^.]*\b(basic )?(land|plains|island|swamp|mountain|forest)\b[^.]*onto the battlefield`; or `put a land card from your hand onto the battlefield`; or `play an additional land`.
  - Card Draw: `\bdraws? (a|an|one|two|three|four|five|x|\d+) (additional )?cards?\b` but not preceded by `each opponent ` / `target opponent `; or `exile the top [^.]*cards? of your library[^.]*you may (play|cast)`.
  - Spot Removal: not Board Wipe (below) and text matches one of `(destroy|exile) target (?:\w+ )*(creature|permanent|artifact|enchantment|planeswalker)`, `deals? \w+ damage to (target|any target|up to \w+ target)[^.]*(creature|planeswalker)|deals? \w+ damage to any target`, `target creature gets -[\dx]+/-[\dx]+`, `target (player|opponent) sacrifices a`, `on top of (its owner's|their owner's) library|into its owner's library` with `target`.
  - Counterspell: `\bcounter (target|that|each|all)\b[^.]*\b(spell|ability|abilities)\b`.
  - Board Wipe: `(destroy|exile) all (\w+ )*(creatures|permanents|artifacts|enchantments)`, `deals? \w+ damage to each (non\w+ )?creature`, `all creatures get [-+][\dx]+/-[\dx]+`, `each creature gets -`.
  - Tutor: text contains `search your library for` and it is not a land-only search: remove every match of `search your library for [^.,]*\b(basic )?(land|plains|island|swamp|mountain|forest)\b card` first, then test for the remaining `search your library for`.
  - Protection: `\b(gains?|ha(?:s|ve)) (hexproof|indestructible|shroud|protection from)`, `prevent all damage that would be dealt to`, `regenerate target`, `phases? out`.
- [ ] **Step 4: Run** the same command. Expected: PASS. Also run `mise run lint`; fix findings (dupl/golines apply).
- [ ] **Step 5: Run the classifier on real data.** Build, then `XDG_DATA_HOME=<scratchpad>/data ./dist/gomtg sync --force` is NOT needed yet (the old DB still works for text). Write a throwaway Go test or script in the scratchpad (not the repo) that opens the existing database at `~/.local/share/...` or the scratchpad one from the earlier run and prints each Card of `/home/grue/Documents/Hobbies/mtg/xwhite.txt` with its classified Roles. Read the output; for every card that looks wrong, add its real text to the table, watch it fail, and adjust the rule. Expected: Path, Excommunicate, Reciprocate Spot Removal; Pentarch Ward Card Draw + Protection; Knight of the White Orchid Ramp.
- [ ] **Step 6: Commit.** `mise run lint`, `mise run test`, then `jj commit -m "feat: classify a Card's Roles from its rules text"`.

---

### Task 2: Use the classifier in `roles`

**Files:**
- Modify: `internal/analysis/roles.go`, `internal/analysis/roles_test.go`, `internal/render/roles_test.go`, `cmd/roles_test.go` (as needed)

**Interfaces:**
- Consumes: `card.ClassifyRoles`, `card.RoleOfCategory`, `deck.Entry.Categories`.
- Produces: `analysis.Roles(*deck.Resolved) *RolesResult` unchanged in shape; `rolesOf(deck.Slot) []card.Role` is the union of the classifier's and the categories' Roles in `AllRoles()` order.

- [ ] **Step 1: Write failing tests** in `analysis/roles_test.go`: replace the `withRoles`-based tests so a Card's Roles come from its text (build slots with real rules text): a Card whose text is `Destroy target creature.` is Spot Removal; the same Card with category `Ramp` is Spot Removal and Ramp (union); category `Protection` on a Card whose text gives no Role adds Protection; a category that names no Role changes nothing; a Land with no Role still counts in `RolelessLands`. Delete `TestRoles_CategoryOverridesTags` (the rule is now additive).
- [ ] **Step 2: Run** `gotestsum -- ./internal/analysis/`. Expected: FAIL (the old `rolesOf` reads `Card.Roles`).
- [ ] **Step 3: Change `rolesOf`** to union `card.ClassifyRoles(s.Card)` and the category Roles, ordered by `AllRoles()`; stop reading `Card.Roles`.
- [ ] **Step 4: Run** `gotestsum -- ./internal/analysis/ ./internal/render/ ./cmd/`. Fix tests that set `Card.Roles` directly to use real text instead. Expected: PASS.
- [ ] **Step 5: Commit** `jj commit -m "feat: roles classifies cards from rules text and adds category Roles"`.

---

### Task 3: Remove the tag pipeline

**Files:**
- Delete: `internal/scryfall/roles.go`, `internal/scryfall/roles_test.go`, `internal/scryfall/corrections.go`, `internal/apptesting/testdata/oracle_tags.jsonl`
- Modify: `internal/scryfall/client.go` (+ test), `internal/app/app.go`, `internal/app/sync.go` (+ test), `internal/cardstore/schema.sql`, `store.go`, `builder.go` (+ tests), `internal/card/card.go`, `internal/apptesting/fixture.go`, `database.go`, `cmd/sync.go`, `cmd/sync_test.go`, `cmd/roles_test.go`, mocks via `mise run generate`

**Interfaces:**
- Produces: `CardSource` without `OracleTags`; `SyncResult` without `Warnings`; `card.Card` without `Roles`; `cardstore.schemaVersion = 3`.

- [ ] **Step 1: Write the failing test first:** in `cardstore/store_test.go` change `TestOpen_BeforeRoles` to build a version-2 database (a `card_roles` table, `schemaVersion` 2) and assert `Open` treats it as no database; run it. Expected: FAIL while `schemaVersion` is 2.
- [ ] **Step 2: Delete and edit** everything in the file list: remove `OracleTags`/`oracleTags` and `bulkFile`'s tag use from the client (keep `bulkFile` if `default_cards` uses it); remove `downloadRoles`, the `rebuilt` struct's warnings, `Warnings` and `Roles.For` use in `app/sync.go`; remove `card_roles` from `schema.sql`, its read in `Store.Find`, its insert/delete in the builder; set `schemaVersion = 3` with a comment that old databases are rebuilt; remove `Card.Roles`; remove tag fixtures (`FixtureTagLines`, `TagFile`) and the tag expectations in sync and cmd tests; keep `WriteOldSchemaDatabase`, now writing a version-2 database. Run `mise run generate`.
- [ ] **Step 3: Run** `mise run lint` and `mise run test`. Expected: both clean. Check `cmd/sync_test.go` skipped-entries line numbers against the real output and update them.
- [ ] **Step 4: Run the binary** end to end: `XDG_DATA_HOME=<scratchpad>/data2 ./dist/gomtg sync --force`, then `./dist/gomtg roles /home/grue/Documents/Hobbies/mtg/xwhite.txt`. Expected: sync downloads only the cards; No Role has far fewer than 23 spells; read every line against the Protection and Spot Removal rules above.
- [ ] **Step 5: Commit** `jj commit -m "refactor: remove the community tag pipeline"`.

---

### Task 4: Documentation, including what each Role means

**Files:**
- Create: `docs/roles.md`
- Modify: `README.md`, `docs/usage.md`, `docs/api.md`, `docs/architecture.md`, `docs/structure.md`, `docs/design.md`, `docs/decisions.md`, `.changes/unreleased/Added-20261217-230000.yaml`, `.changes/unreleased/Added-20261218-003000.yaml`, `.changes/unreleased/Fixed-20261218-001500.yaml` (leave as is unless wrong)

- [ ] **Step 1: Write `docs/roles.md`** for a player. For each of the seven Roles: one-sentence meaning, what counts (with example cards), what does not (with example cards), and the rule's edge cases. Cover: Ramp (mana rocks, dorks, rituals, land searches onto the battlefield; lands themselves are not Ramp), Card Draw (draw effects and impulse draw; opponent draws excluded; cycling ignored), Spot Removal (the list from Global Constraints; bounce excluded; sweepers excluded), Counterspell, Board Wipe, Tutor (any non-land search; land searches are Ramp), Protection (protect you or your other permanents; a creature with its own protection does not count). Then: a card can have several Roles; categories from an Archidekt export add Roles (list the accepted names and aliases from `card.RoleOfCategory`) and never remove them; lands with no Role are only counted; Roles are computed from the text, so a card may be missed or wrongly included, and how to report it (an issue). Example output of `gomtg roles` from a real run.
- [ ] **Step 2: Update the other docs** to remove every claim about community tags, the 6 MiB tag download, the corrections list, the "A card nobody tagged has no Role" wording, and the `card_roles` table: README line, usage section (link to `docs/roles.md`), api (`gomtg roles` and sync sections), architecture sync flow, structure tree (`internal/card/classify.go`), design Roles section. Link `docs/roles.md` from README's documentation table and from `docs/usage.md` and `docs/api.md`. Reword the two unreleased changelog entries so they describe the rules-text classifier and categories.
- [ ] **Step 3: Run** `mise run lint` and `mise run test`. Check by search that no doc outside the ADRs and `docs/superpowers/` still mentions `oracle_tags`, "community tags", or corrections.
- [ ] **Step 4: Commit** `jj commit -m "docs: explain what each Role means"`.
