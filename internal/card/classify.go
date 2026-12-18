package card

import (
	"regexp"
	"strings"
)

var (
	reminderRE = regexp.MustCompile(`\([^)]*\)`)

	landWords = `(?:(?:basic|snow) )?(?:land|plains|island|swamp|mountain|forest)`

	// landList is what a search for lands names: "a basic land", "a Plains, Island, or Mountain".
	landList = `(?:up to \w+ )?(?:an? )?(?:` + landWords + `(?:,? (?:or |and )?)?)+ cards?`

	landSearchRE = regexp.MustCompile(`search your library for ` + landList)
	landRampRE   = regexp.MustCompile(
		`search your library for ` + landList + `[^.]*onto the battlefield` +
			`|put a land card from your hand onto the battlefield|play an additional land`)

	drawRE = regexp.MustCompile(
		`\bdraws? (?:a|an|one|two|three|four|five|six|seven|eight|nine|ten|x|\d+) (?:additional )?cards?\b`)

	impulseRE = regexp.MustCompile(
		`exile the top [^.]*cards? of your library\.(?:[^.]*\.){0,2}?[^.]*you may (?:play|cast)` +
			`|exile the top [^.]*cards? of your library[^.]*you may (?:play|cast)` +
			`|(?:look at|reveal) the top [^.]*of your library\.(?:[^.]*\.){0,2}?[^.]*\binto your hand` +
			`|(?:look at|reveal) the top [^.]*of your library[^.]*into your hand` +
			`|reveal the top [^.]*of your library\.(?:[^.]*\.){0,2}[^.]*\bpile\b[^.]*\bhand\b`)

	spotRE = regexp.MustCompile(
		`(?:destroy|exile) (?:up to \w+ )?(?:another )?(?:other )?target (?:[\w-]+ )*(?:creature|permanent|artifact|enchantment|planeswalker)` +
			`|deals? [\dx]+ damage to (?:any target|up to \w+ target|target (?:[\w-]+ )*(?:creature|planeswalker))` +
			`|damage divided as you choose among` +
			`|target (?:[\w-]+ )*creature gets -[1-9x]\d*/-[1-9x]\d*` +
			`|target (?:player|opponent) sacrifices an? ` +
			`|put target [^.]*(?:on top of|into) (?:its|their) owner's library` +
			`|shuffles it into (?:its|their) (?:owner's )?library`,
	)

	counterRE = regexp.MustCompile(`\bcounter (?:target|that|each|all)\b[^.]*\b(?:spell|ability|abilities)\b`)

	wipeRE = regexp.MustCompile(
		`(?:destroy|exile) all (?:[\w-]+ )*(?:creatures|permanents|artifacts|enchantments)` +
			`|deals? [\dx]+ damage to each (?:non[\w-]+ )?creature` +
			`|all creatures get [-+][\dx]+/-[\dx]+` +
			`|each creature gets -`)

	searchRE = regexp.MustCompile(`search your library for`)

	protectRE = regexp.MustCompile(
		`\b(?:gains?|has|have) (?:[a-z ,]{0,30}? )?(?:hexproof|indestructible|shroud|protection from)` +
			`|prevent all damage that would be dealt to|regenerate target|phases? out`)

	// instructionRE matches the text after a name that starts an instruction.
	instructionRE = regexp.MustCompile(`^ (?:target|all|each|up to)\b`)

	// ownRE matches what a removal spell targets that is not an opponent's: your own
	// permanents (a flicker) and cards in a graveyard.
	ownRE = regexp.MustCompile(`\btarget [^.,]*\b(?:you control\b|cards? (?:from|in) [^.,]*graveyard)`)

	// selfRE matches a Card giving itself an ability, which is not Protection.
	selfRE = regexp.MustCompile(`\b(?:this|it) (?:gains?|has|have) [^.]*`)

	// drawTriggerRE matches a trigger or replacement that waits for a draw.
	drawTriggerRE = regexp.MustCompile(
		`\b(?:whenever|if|when|each time|after) (?:you|an opponent|each opponent|a player|each player) (?:would )?draws?\b[^.,]*`,
	)
)

// ClassifyRoles returns the Roles that a Card's rules text gives it, in the order of
// [AllRoles]. Reminder text is ignored, and so is the Card's own name.
func ClassifyRoles(c *Card) []Role {
	ru := rulesOf(c)

	var roles []Role

	for _, r := range AllRoles() {
		if ru.has(r) {
			roles = append(roles, r)
		}
	}

	return roles
}

// rules is what the Roles of a Card are decided from.
type rules struct {
	text string // lower case, without reminder text, the Card's name replaced by "this"
	land bool   // a face is a Land
	mana bool   // the Card is not a Land and makes mana
}

func rulesOf(c *Card) rules {
	var parts []string

	ru := rules{}

	for _, f := range c.Faces {
		parts = append(
			parts,
			reminderRE.ReplaceAllString(replaceName(strings.ToLower(f.RulesText), strings.ToLower(f.Name)), ""),
		)

		ru.land = ru.land || strings.Contains(f.TypeLine, "Land")
	}

	ru.text = strings.Join(parts, "\n")
	ru.mana = c.ProducedMana != "" && !ru.land

	return ru
}

// replaceName replaces the Card's name in text by "this", except where the name is
// also an instruction, as in the card "Exile target nonwhite attacking creature".
func replaceName(text, name string) string {
	if name == "" {
		return text
	}

	var out strings.Builder

	last := 0

	for _, loc := range regexp.MustCompile(`\b`+regexp.QuoteMeta(name)+`\b`).FindAllStringIndex(text, -1) {
		if instructionRE.MatchString(text[loc[1]:]) {
			continue
		}

		out.WriteString(text[last:loc[0]])
		out.WriteString("this")

		last = loc[1]
	}

	out.WriteString(text[last:])

	return out.String()
}

func (ru rules) has(r Role) bool {
	switch r {
	case RoleRamp:
		return ru.mana || (!ru.land && landRampRE.MatchString(ru.text))
	case RoleCardDraw:
		return drawsForYou(drawTriggerRE.ReplaceAllString(ru.text, "")) || impulseRE.MatchString(ru.text)
	case RoleSpotRemoval:
		return !wipeRE.MatchString(ru.text) && spotRE.MatchString(ownRE.ReplaceAllString(ru.text, ""))
	case RoleCounterspell:
		return counterRE.MatchString(ru.text)
	case RoleBoardWipe:
		return wipeRE.MatchString(ru.text)
	case RoleTutor:
		return searchRE.MatchString(landSearchRE.ReplaceAllString(ru.text, ""))
	case RoleProtection:
		return protectRE.MatchString(selfRE.ReplaceAllString(ru.text, ""))
	}

	return false
}

// drawsForYou reports whether text has a draw that is not an opponent's.
func drawsForYou(text string) bool {
	for _, loc := range drawRE.FindAllStringIndex(text, -1) {
		before := text[:loc[0]]
		if !strings.HasSuffix(before, "opponent ") {
			return true
		}
	}

	return false
}
